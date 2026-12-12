package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Fail one operation without breaking collection. A retry that only scans KV
// would report success and publish the old song in both cases.
type writeFaultHost struct {
	*fakeHost
	failRead, failWrite bool
	onWrite             func()
}

func (h *writeFaultHost) KVGet(key string) ([]byte, bool, error) {
	if h.failRead {
		return nil, false, errors.New("read failed")
	}
	return h.fakeHost.KVGet(key)
}

func (h *writeFaultHost) KVSetWithTTL(key string, data []byte, ttl int64) error {
	if h.failWrite {
		return errors.New("write failed")
	}
	if f := h.onWrite; f != nil {
		h.onWrite = nil
		f()
	}
	return h.fakeHost.KVSetWithTTL(key, data, ttl)
}

func TestUncommittedStopSurvivesReadOrWriteFailure(t *testing.T) {
	for _, op := range []string{"read", "write"} {
		t.Run(op, func(t *testing.T) {
			h := &writeFaultHost{fakeHost: emptyFixture()}
			e := Engine{h}
			put(t, h.fakeHost, report(h.fakeHost, "p", "paused", "track"))
			tick(t, h.fakeHost)
			h.failRead, h.failWrite = op == "read", op == "write"
			if e.Report(report(h.fakeHost, "p", "stopped", "track")) == nil {
				t.Fatal("missing storage error")
			}
			h.now = h.now.Add(90 * time.Second)
			if err := e.Tick(); err == nil || len(h.requests) != 1 {
				t.Fatal("old pause was heartbeated during a failed save")
			}
			h.failRead, h.failWrite = false, false
			if err := e.Callback("refresh"); err != nil {
				t.Fatal(err)
			}
			if got := latest(t, h.fakeHost); got.Status != "no_match" || got.Sequence != 2 || h.kvWrites != 2 {
				t.Fatal("stop not recovered", got)
			}
			if err := e.Tick(); err != nil || h.kvWrites != 2 {
				t.Fatal("committed report replayed twice", err)
			}
		})
	}
}

func TestStopDuringRetryACKPrecedesFreshSequence(t *testing.T) {
	for _, storageOffline := range []bool{false, true} {
		name := "saved"
		if storageOffline {
			name = "queued"
		}
		t.Run(name, func(t *testing.T) {
			h := fixture()
			e := Engine{h}
			h.send = func(Request) (*Response, error) { return nil, errors.New("reply lost") }
			tick(t, h)
			h.now = h.now.Add(91 * time.Second)
			h.send = func(r Request) (*Response, error) {
				h.send = nil
				if storageOffline {
					h.kvError = errors.New("offline")
				}
				err := e.Report(report(h, "stable-client", "stopped", "song"))
				if (err != nil) != storageOffline {
					t.Fatal("unexpected stop result", err)
				}
				return ack(snap(t, r), nil), nil
			}
			err := e.Tick()
			if storageOffline {
				if len(h.requests) != 2 || !errors.Is(err, h.kvError) {
					t.Fatal("sent a fresh sequence with an unsaved stop", len(h.requests), err)
				}
				h.kvError = nil
				h.now = h.now.Add(2 * time.Second)
				tick(t, h)
			} else if err != nil {
				t.Fatal(err)
			}
			if len(h.requests) != 3 || string(h.requests[0].Body) != string(h.requests[1].Body) {
				t.Fatal("expected an identical retry and one fresh update")
			}
			if got := latest(t, h); got.Sequence != 2 || got.Status != "no_match" {
				t.Fatal("fresh update missed stop", got)
			}
		})
	}
}

func TestReportAppendedDuringRetryWinsSameSecond(t *testing.T) {
	h := &writeFaultHost{fakeHost: fixture(), failWrite: true}
	e := Engine{h}
	tick(t, h.fakeHost)
	if e.Report(report(h.fakeHost, "stable-client", "stopped", "song")) == nil {
		t.Fatal("expected failed stop")
	}
	h.failWrite = false
	h.onWrite = func() {
		if err := e.Report(report(h.fakeHost, "stable-client", "playing", "new")); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Tick(); err != nil || len(h.requests) != 1 {
		t.Fatal("partial replay published", err)
	}
	if err := e.Tick(); err != nil || latest(t, h.fakeHost).Selected["id"] != "new" {
		t.Fatal("concurrent new track lost", err)
	}
}

func TestFailedStopRecoversFromScheduledWakeAlone(t *testing.T) {
	h := harness()
	h.put(t, "playing", "song")
	h.start(t)
	h.advance(t, 3*time.Second)
	h.kvError = errors.New("offline")
	if (Engine{h}).Report(report(h.fakeHost, "player", "stopped", "song")) == nil {
		t.Fatal("expected a failed stop")
	}
	h.advance(t, 5*time.Second)
	h.kvError = nil
	h.advance(t, 8*time.Second)
	if latest(t, h.fakeHost).Status != "no_match" || h.kvWrites != 2 {
		t.Fatal("scheduled retry did not persist the stop")
	}
}

func TestRetryBufferOverflowWithholdsIncompleteSelection(t *testing.T) {
	h := &writeFaultHost{fakeHost: fixture(), failWrite: true}
	e := Engine{h}
	tick(t, h.fakeHost)
	r := report(h.fakeHost, "stable-client", "playing", "song")
	r.Track.Title = strings.Repeat("&", 4096)
	for i := 0; i < maxQueuedReports; i++ {
		_ = e.Report(r)
		if len(h.cache["report-queue"]) > maxSnapshot {
			t.Fatal("unbounded retry buffer")
		}
		q, err := e.reportQueue()
		if err != nil {
			t.Fatal(err)
		}
		if q.GapAt != 0 {
			break
		}
	}
	h.failWrite = false
	if err := e.Tick(); err != nil || len(h.requests) != 1 {
		t.Fatal("published a partial selection", err)
	}
	h.now = h.now.Add(3 * time.Minute)
	if err := e.Tick(); err != nil || latest(t, h.fakeHost).Status != "no_match" {
		t.Fatal("did not recover after all uncertain samples expired", err)
	}
}
