//go:build !minimal

package customerbot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	hosttelegram "github.com/AviaryDevs/solovey-host/componentkit/telegram"
)

type pollStore struct {
	enabled bool
	initial int64
	saved   []int64
}

func (s *pollStore) GetPaidSubEnabled() (bool, error)       { return s.enabled, nil }
func (*pollStore) GetPaidSubBotToken() (string, error)      { return "fixture", nil }
func (*pollStore) GetPaidSubBotPollSeconds() (int, error)   { return 15, nil }
func (s *pollStore) GetPaidSubUpdateOffset() (int64, error) { return s.initial, nil }
func (s *pollStore) SetPaidSubUpdateOffset(offset int64) error {
	s.saved = append(s.saved, offset)
	return nil
}

func TestReceiverAdvancesOnlyCompletedUpdates(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var observed []int64
	store := &pollStore{initial: 11}
	poll := PollBindings{
		Settings: store,
		Open: func(token string, seconds int) (FetchUpdates, error) {
			if token != "fixture" || seconds != 15 {
				t.Fatal("transport was not initialized from the admitted settings")
			}
			return func(received context.Context, offset int64, timeout int) ([]Update, error) {
				if received != ctx || offset != 11 || timeout != seconds {
					t.Fatal("getUpdates used a different generation context or cursor")
				}
				return []Update{{UpdateID: 11}, {UpdateID: 12}, {UpdateID: 13}}, nil
			}, nil
		},
		BindHandler: func() UpdateHandler {
			return func(ctx context.Context, update *Update) {
				observed = append(observed, update.UpdateID)
				if update.UpdateID == 12 {
					cancel()
				}
			}
		},
	}
	if wait, backoff := poll.Iterate(ctx, time.Second); wait != 5*time.Second || backoff != time.Second {
		t.Fatal("disabled receiver unexpectedly reached transport")
	}
	store.enabled = true
	if wait, backoff := poll.Iterate(ctx, 4*time.Second); wait != 0 || backoff != time.Second {
		t.Fatalf("successful poll did not reset backoff: %v %v", wait, backoff)
	}
	if !reflect.DeepEqual(observed, []int64{11, 12}) || !reflect.DeepEqual(store.saved, []int64{12}) {
		t.Fatalf("partly handled update would not be redelivered: observed=%v saved=%v", observed, store.saved)
	}
}

func TestReceiverUsesExactBackoffWithoutLeakingTransportDetails(t *testing.T) {
	for _, row := range []struct {
		err  error
		wait time.Duration
	}{
		{&hosttelegram.APIError{Code: http.StatusConflict}, 30 * time.Second},
		{&hosttelegram.APIError{Code: http.StatusUnauthorized}, 60 * time.Second},
		{&hosttelegram.APIError{Code: http.StatusTooManyRequests, RetryAfter: 7}, 7 * time.Second},
		{errors.New("private transport fixture"), 45 * time.Second},
	} {
		var logs string
		store := &pollStore{enabled: true}
		poll := PollBindings{Settings: store,
			Open: func(string, int) (FetchUpdates, error) {
				return func(context.Context, int64, int) ([]Update, error) { return nil, row.err }, nil
			},
			Warning: func(values ...any) { logs += fmt.Sprint(values...) },
		}
		if wait, next := poll.Iterate(context.Background(), 45*time.Second); wait != row.wait || next != 60*time.Second {
			t.Fatalf("backoff changed: wait=%v next=%v", wait, next)
		}
		if len(store.saved) != 0 || strings.Contains(logs, "private transport fixture") {
			t.Fatal("failed poll changed the offset or exposed private details")
		}
	}
}

func TestReceiverStopsWithoutStartingAnotherIteration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	RunPolling(ctx, func(_ context.Context, backoff time.Duration) (time.Duration, time.Duration) {
		calls++
		if backoff != time.Second {
			t.Fatal("initial backoff changed")
		}
		cancel()
		return time.Hour, 2 * time.Second
	})
	if calls != 1 {
		t.Fatalf("canceled loop called the generation owner %d times", calls)
	}
}
