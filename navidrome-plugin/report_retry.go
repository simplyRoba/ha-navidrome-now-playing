package main

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
)

const maxQueuedReports = 128

var errNotify = errors.New("saved playback but failed to notify delivery")

// Navidrome serializes report callbacks but never retries a failed callback.
// Only that worker writes the queue. Only the delivery lease owner advances
// the offset, so a report arriving during a retry cannot be overwritten.
type reportQueue struct {
	Offset          uint64
	Reports         []PlaybackReport
	GapAt, GapUntil int64
}

func (e Engine) reportQueue() (reportQueue, error) {
	var q reportQueue
	data, exists, err := e.H.Get("report-queue")
	if err != nil || !exists {
		return q, err
	}
	if err := json.Unmarshal(data, &q); err != nil {
		return q, err
	}
	data, exists, err = e.H.Get("report-offset")
	if err != nil || !exists {
		return q, err
	}
	done, err := strconv.ParseUint(string(data), 10, 64)
	if err != nil || done < q.Offset {
		return q, errors.New("invalid report retry offset")
	}
	q.Reports = q.Reports[min(done-q.Offset, uint64(len(q.Reports))):]
	q.Offset = done
	return q, nil
}

func (e Engine) Report(r PlaybackReport) error {
	allowed, err := e.Authorized(r.Username)
	if err != nil || !allowed {
		return err
	}
	if err := validateReport(r); err != nil {
		return err
	}
	if r.PlaybackRate <= 0 {
		r.PlaybackRate = 1
	}
	q, err := e.reportQueue()
	if err != nil {
		return err
	}
	// No queued writes means the retry worker has finished touching KV.
	// Otherwise append in receipt order, including same-second stop/play pairs.
	if len(q.Reports) == 0 {
		if q.Reports != nil {
			// Compact a drained queue on the next producer call. The consumer
			// cannot clear it because a new append may already be in progress.
			q.Reports = nil
			data, _ := json.Marshal(q)
			_ = e.H.Set("report-queue", data)
		}
		err = e.storeReport(r)
		if err == nil || errors.Is(err, errNotify) {
			// A failed notification after commit needs a scan, not another write.
			if err == nil {
				err = e.wake("report", 1)
			}
			if err != nil {
				_ = e.wake("report-retry", 2)
			}
			return err
		}
	}
	q.Reports = append(q.Reports, r)
	data, encodeErr := json.Marshal(q)
	if encodeErr != nil {
		return encodeErr
	}
	if len(q.Reports) > maxQueuedReports || len(data) > maxSnapshot-64 {
		// Withhold partial selections until missing samples would have expired
		// and older live records have been replaced or expired (see collect).
		now := e.H.Now().Unix()
		q.GapAt = max(q.GapAt, now)
		q.GapUntil = max(q.GapUntil, reportExpiry(r, now))
		q.Reports = q.Reports[:len(q.Reports)-1]
		data, encodeErr = json.Marshal(q)
		if encodeErr != nil {
			return encodeErr
		}
		err = errors.New("playback retry buffer full")
	}
	if saveErr := e.H.Set("report-queue", data); saveErr != nil {
		return saveErr
	}
	return errors.Join(err, e.wake("report-retry", 2))
}

func (e Engine) replayReports(users []string) (bool, error) {
	q, err := e.reportQueue()
	if err != nil {
		return false, err
	}
	for _, r := range q.Reports {
		if slices.Contains(users, r.Username) {
			if err := e.storeReport(r); err != nil {
				return false, err
			}
		}
		q.Offset++
		if err := e.H.Set("report-offset", []byte(strconv.FormatUint(q.Offset, 10))); err != nil {
			return false, err
		}
	}
	return len(q.Reports) != 0, nil
}
