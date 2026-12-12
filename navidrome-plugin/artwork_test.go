package main

import (
	"errors"
	"testing"
	"time"
)

func TestCoverLookupRecoveryWithoutNewReports(t *testing.T) {
	h := harness()
	h.put(t, "paused", "song")
	h.jsonError = errors.New("temporary failure")
	h.start(t)
	first := latest(t, h.fakeHost)
	if first.Selected["id"] != "song" || first.Selected["coverArt"] != nil || h.jsonCalls != 1 {
		t.Fatal("expected immediate metadata without art", first)
	}
	h.jsonError = nil
	h.advance(t, 33*time.Second)
	got := latest(t, h.fakeHost)
	if got.Sequence != 2 || got.At != first.At || got.Selected["coverArt"] != "al-1" {
		t.Fatal("cover did not reach HA as a new sequence", got)
	}
	h.advance(t, 3*time.Minute)
	if h.jsonCalls != 2 || len(h.schedules) != 1 {
		t.Fatal("successful lookup repeated")
	}
}

func TestCoverLookupBudget(t *testing.T) {
	for _, tc := range []struct {
		response string
		calls    int
	}{{`{"status":"ok","song":{"id":"song"}}`, 1}, {`{"status":"failed"}`, 3}} {
		h := harness()
		h.put(t, "paused", "song")
		h.raw = tc.response
		h.start(t)
		h.advance(t, 5*time.Minute)
		if h.jsonCalls != tc.calls || len(h.requests) != 4 || len(h.schedules) != 1 {
			t.Fatal("unexpected lookups or heartbeats", h.jsonCalls, len(h.requests), h.schedules)
		}
	}
}

func TestArtworkRechecksAccessAfterResize(t *testing.T) {
	for _, change := range []func(*schedulerHarness){
		func(h *schedulerHarness) { h.users = nil },
		func(h *schedulerHarness) { h.secret = "rotated" },
		func(h *schedulerHarness) { h.playerName = "another player" },
	} {
		h := harness()
		h.put(t, "playing", "song")
		h.send = func(r Request) (*Response, error) {
			return ack(snap(t, r), []string{"al-1"}), nil
		}
		h.rawHook = func() { change(h) }
		h.start(t)
		h.advance(t, time.Second)
		if len(h.uris) != 2 || len(h.requests) != 2 {
			t.Fatal("obsolete artwork sent or resize never reached")
		}
	}
}
