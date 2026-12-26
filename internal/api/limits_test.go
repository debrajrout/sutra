package api

import (
	"math"
	"strings"
	"testing"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestValidateQueueLimits(t *testing.T) {
	n := func(v int) *int { return &v }
	rate := func(v float64) *float64 { return &v }
	tests := []struct {
		name  string
		q     api.QueueSettings
		field string // named by the message; empty = accepted
	}{
		{"no limits", api.QueueSettings{}, ""},
		{"max_running 0", api.QueueSettings{MaxRunning: n(0)}, ""},
		{"max_running at the column maximum", api.QueueSettings{MaxRunning: n(math.MaxInt32)}, ""},
		{"max_running above the column maximum", api.QueueSettings{MaxRunning: n(math.MaxInt32 + 1)}, "max_running"},
		{"max_running negative", api.QueueSettings{MaxRunning: n(-1)}, "max_running"},
		{"burst 0 is stored as 1", api.QueueSettings{Burst: 0}, ""},
		{"burst negative is stored as 1", api.QueueSettings{Burst: -5}, ""},
		{"burst at the column maximum", api.QueueSettings{Burst: math.MaxInt32}, ""},
		{"burst above the column maximum", api.QueueSettings{Burst: math.MaxInt32 + 1}, "burst"},
		{"max_rate positive", api.QueueSettings{MaxRate: rate(0.5)}, ""},
		{"max_rate 0", api.QueueSettings{MaxRate: rate(0)}, "max_rate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := validateQueueLimits(tt.q)
			if tt.field == "" && msg != "" {
				t.Fatalf("refused: %s", msg)
			}
			if tt.field != "" && !strings.HasPrefix(msg, tt.field+" ") {
				t.Fatalf("message %q does not name %s", msg, tt.field)
			}
		})
	}
}
