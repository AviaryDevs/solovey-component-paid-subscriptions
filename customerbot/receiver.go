//go:build !minimal

package customerbot

import (
	"context"
	"errors"
	"net/http"
	"time"

	hosttelegram "github.com/AviaryDevs/solovey-host/componentkit/telegram"
)

// PollSettings is the persisted customer-bot state on an admitted database generation.
type PollSettings interface {
	GetPaidSubEnabled() (bool, error)
	GetPaidSubBotToken() (string, error)
	GetPaidSubBotPollSeconds() (int, error)
	GetPaidSubUpdateOffset() (int64, error)
	SetPaidSubUpdateOffset(int64) error
}

type FetchUpdates func(context.Context, int64, int) ([]Update, error)
type UpdateHandler func(context.Context, *Update)

// PollBindings crosses only the Panel's transport, audit and stored-state seams.
// The caller holds its database generation for one iteration, not during backoff.
type PollBindings struct {
	Settings    PollSettings
	Open        func(token string, seconds int) (FetchUpdates, error)
	BindHandler func() UpdateHandler
	Warning     func(...any)
}

func (b PollBindings) warn(values ...any) {
	if b.Warning != nil {
		b.Warning(values...)
	}
}

// sleepCtx sleeps for d or until ctx is cancelled. Returns true if cancelled.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return true
	case <-t.C:
		return false
	}
}

// RunPolling drives the existing receiver until cancellation. It does not
// start a goroutine or hold caller resources while waiting between iterations.
func RunPolling(ctx context.Context, iterate func(context.Context, time.Duration) (time.Duration, time.Duration)) {
	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		wait, next := iterate(ctx, backoff)
		backoff = next
		if ctx.Err() != nil || (wait > 0 && sleepCtx(ctx, wait)) {
			return
		}
	}
}

// Iterate runs one finite poll on the admitted generation. An interrupted
// update is redelivered; only completed updates advance the persisted cursor.
func (b PollBindings) Iterate(ctx context.Context, backoff time.Duration) (time.Duration, time.Duration) {
	const maxBackoff = 60 * time.Second
	enabled, err := b.Settings.GetPaidSubEnabled()
	if err != nil || !enabled {
		return 5 * time.Second, backoff
	}
	token, err := b.Settings.GetPaidSubBotToken()
	if err != nil || token == "" {
		return 5 * time.Second, backoff
	}
	poll, _ := b.Settings.GetPaidSubBotPollSeconds()
	getUpdates, err := b.Open(token, poll)
	if err != nil {
		b.warn("paidsub: build http client: ", err)
		return backoff, nextBackoff(backoff, maxBackoff)
	}
	offset, err := b.Settings.GetPaidSubUpdateOffset()
	if err != nil || offset < 0 {
		b.warn("paidsub: read update offset: invalid persisted value")
		return backoff, nextBackoff(backoff, maxBackoff)
	}
	updates, err := getUpdates(ctx, offset, poll)
	if err != nil {
		if ctx.Err() != nil {
			return 0, backoff
		}
		return b.classifyError(err, backoff), nextBackoff(backoff, maxBackoff)
	}
	maxID := offset
	handle := b.BindHandler()
	for i := range updates {
		if ctx.Err() != nil {
			break
		}
		handle(ctx, &updates[i])
		if ctx.Err() != nil {
			// Redeliver the interrupted update. Durable payment transitions
			// are idempotent even if cancellation followed a successful commit.
			break
		}
		if updates[i].UpdateID >= maxID {
			maxID = updates[i].UpdateID + 1
		}
	}
	if maxID != offset {
		if err := b.Settings.SetPaidSubUpdateOffset(maxID); err != nil {
			b.warn("paidsub: persist offset: ", err)
		}
	}
	return 0, time.Second
}

func nextBackoff(cur, max time.Duration) time.Duration {
	cur *= 2
	if cur > max {
		return max
	}
	return cur
}

// classifyError returns how long to wait after a getUpdates failure, handling
// 409 (a second consumer / webhook set) and 401 (revoked token) specially. It
// never logs the token (APIError carries only code and description).
func (b PollBindings) classifyError(err error, backoff time.Duration) time.Duration {
	var apiErr *hosttelegram.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case http.StatusConflict: // 409: another getUpdates consumer or webhook
			b.warn("paidsub: getUpdates conflict (409); another consumer or webhook is active")
			return 30 * time.Second
		case http.StatusUnauthorized: // 401: token revoked/invalid
			b.warn("paidsub: bot token unauthorized (401); pausing until settings change")
			return 60 * time.Second
		case http.StatusTooManyRequests:
			if apiErr.RetryAfter > 0 {
				return time.Duration(apiErr.RetryAfter) * time.Second
			}
		}
		b.warn("paidsub: getUpdates error: ", apiErr.Error())
		return backoff
	}
	b.warn("paidsub: getUpdates failed")
	return backoff
}
