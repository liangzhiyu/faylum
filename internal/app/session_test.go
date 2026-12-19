package app

import (
	"context"
	"testing"
	"time"

	"faylum/internal/config"
)

func TestSessionExpiry(t *testing.T) {
	now := time.Now()
	for _, minutes := range []int{-1, 0, 1, 10, 30} {
		t.Run(time.Duration(minutes).String(), func(t *testing.T) {
			a := &app{config: config.Config{SessionTimeoutMinutes: minutes}}
			a.markHidden(now)
			a.markHidden(now.Add(time.Second)) // Repeated hide must not extend the interval.
			if a.hiddenAt != now {
				t.Fatal("hide timestamp moved")
			}
			elapsed := time.Duration(minutes) * time.Minute
			if minutes == 0 {
				elapsed = 24 * time.Hour
			} else if minutes > 0 {
				if a.expireOnShow(now.Add(elapsed - time.Nanosecond)) {
					t.Fatal("expired early")
				}
				a.markHidden(now)
			}
			if minutes == -1 {
				elapsed = 0
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a.cancel = cancel
			a.requestID = "old-request"
			expired := a.expireOnShow(now.Add(elapsed))
			if expired != (minutes != 0) {
				t.Fatal("wrong expiry")
			}
			if minutes != 0 && (a.requestID != "" || a.cancel != nil || ctx.Err() == nil || a.conversationVersion != 1) {
				t.Fatal("incomplete reset")
			}
			if minutes == 0 && (a.conversationVersion != 0 || ctx.Err() != nil) {
				t.Fatal("retained session changed")
			}
			if a.expireOnShow(now.Add(48 * time.Hour)) {
				t.Fatal("visible session expired")
			}
		})
	}
}
