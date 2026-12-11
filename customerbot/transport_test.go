//go:build !minimal

package customerbot

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type telegramRoundTrip func(*http.Request) (*http.Response, error)

func (f telegramRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCustomerPollingRequestsPaymentAndCallbackUpdates(t *testing.T) {
	bot := NewTelegramTransport("42:test", &http.Client{Transport: telegramRoundTrip(func(request *http.Request) (*http.Response, error) {
		query := request.URL.Query()
		if request.Method != http.MethodGet || request.URL.Path != "/bot42:test/getUpdates" || query.Get("offset") != "13" || query.Get("timeout") != "17" || query.Get("allowed_updates") != `["message","callback_query","pre_checkout_query"]` {
			t.Fatalf("unexpected poll request %s %s", request.Method, request.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":[{"update_id":77}]}`))}, nil
	})})
	updates, err := bot.GetUpdates(t.Context(), 13, 17)
	if err != nil || !reflect.DeepEqual(updates, []Update{{UpdateID: 77}}) {
		t.Fatalf("invalid poll response: %+v (%v)", updates, err)
	}
}
