package main

import (
	"encoding/json"
	"mime"
	"net/url"
	"slices"
	"strings"
)

const artworkIDHeader = "X-Navidrome-Artwork-ID"

// Only the metadata owner writes Art. An artwork callback may take the entire
// host invocation budget; it never owns the delivery lease or writes session.
type artworkState struct {
	Job      string
	Attempts int
	RetryAt  int64
	Resolved bool
}

type artworkResult struct{ Job, Cover string }

func (st *session) keepArtwork(next Stream) {
	old := st.Snapshot.Selected
	if next == nil || old == nil || next["id"] != old["id"] || next["username"] != old["username"] || next["playerId"] != old["playerId"] {
		st.Art = artworkState{}
		return
	}
	if cover, ok := old["coverArt"]; ok {
		next["coverArt"] = cover
	}
}

// Commit the ACK before starting a separate one-shot. HA asks again for any
// missing upload on its next ACK. Discovery gets three tries, even if killed.
func (e Engine) saveAndScheduleArt(st session, missing []string) error {
	s := st.Snapshot.Selected
	id, _ := s["id"].(string)
	cover, _ := s["coverArt"].(string)
	if cover != "" {
		st.Art.Resolved = true
		if !slices.Contains(missing, cover) || strings.ContainsAny(cover, "\r\n") {
			st.Art.Job = ""
			return e.save(st)
		}
	} else {
		if id == "" || st.Art.Resolved || st.Art.Attempts >= 3 || st.Art.RetryAt > e.H.Now().Unix() {
			return e.save(st)
		}
		st.Art.Job = ""
		st.Art.Attempts++
		st.Art.RetryAt = 0
		if st.Art.Attempts < 3 {
			// Allow the host's 30-second invocation deadline to pass first.
			st.Art.RetryAt = e.H.Now().Unix() + 32
		}
	}
	if st.Art.Job == "" {
		job, err := e.H.ID()
		if err != nil {
			return e.save(st)
		}
		st.Art.Job = job
	}
	if err := e.save(st); err != nil {
		return err
	}
	_ = e.H.Schedule("art-"+st.Art.Job, "art:"+st.Art.Job, 0)
	return nil
}

// Apply a completed lookup to the latest sample, never the pending retry.
func (e Engine) applyArtwork(st *session) bool {
	if st.Art.Job == "" || st.Art.Resolved {
		return false
	}
	data, ok, err := e.H.Get("art-result")
	var result artworkResult
	if err != nil || !ok || json.Unmarshal(data, &result) != nil || result.Job != st.Art.Job {
		return false
	}
	st.Art = artworkState{Resolved: true}
	if result.Cover != "" {
		st.Snapshot.Selected["coverArt"] = result.Cover
		st.Newest = st.Pending != nil
		if !st.Newest {
			st.Next = 0
		}
	}
	return true
}

// Recheck after each slow host call. A new selection, changed permissions,
// unprocessed report or rotated pairing makes the result obsolete.
func (e Engine) currentArtwork(job string, c Config) Stream {
	data, ok, err := e.H.Get("session")
	var st session
	if err != nil || !ok || json.Unmarshal(data, &st) != nil || job == "" || st.Art.Job != job || st.RefreshFailed || st.Expiry > 0 && st.Expiry <= e.H.Now().Unix() {
		return nil
	}
	users, err := e.H.Users()
	if err != nil || c != e.H.Config() || configFingerprint(c, users) != st.Fingerprint {
		return nil
	}
	q, err := e.reportQueue()
	if err != nil || len(q.Reports) != 0 {
		return nil
	}
	token, _, err := e.H.Get("refresh")
	if err != nil || string(token) != st.Seen {
		return nil
	}
	return st.Snapshot.Selected
}

func (e Engine) artwork(job string) error {
	c := e.H.Config()
	s := e.currentArtwork(job, c)
	user, _ := s["username"].(string)
	if user == "" {
		return nil
	}
	cover, _ := s["coverArt"].(string)
	if cover == "" {
		id, _ := s["id"].(string)
		raw, err := e.H.JSON("getSong?u=" + url.QueryEscape(user) + "&id=" + url.QueryEscape(id))
		if err != nil {
			return nil
		}
		art, err := songArtwork(raw, id)
		if err != nil || e.currentArtwork(job, c) == nil {
			return nil
		}
		data, _ := json.Marshal(artworkResult{Job: job, Cover: art})
		if err := e.H.Set("art-result", data); err != nil {
			return err
		}
		return e.wake("report", 1)
	}
	contentType, body, err := e.H.Raw("getCoverArt?id=" + url.QueryEscape(cover) + "&size=1000&u=" + url.QueryEscape(user))
	if err != nil || !validImage(contentType, body) || e.currentArtwork(job, c) == nil {
		return nil
	}
	contentType, _, _ = mime.ParseMediaType(contentType)
	req := request(c.URL+"/artwork", c.Secret, contentType, body)
	req.Headers[artworkIDHeader] = cover
	_, _ = e.H.Send(req)
	return nil
}
