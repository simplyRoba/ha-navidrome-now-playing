package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/navidrome/navidrome/plugins/pdk/go/host"
	"github.com/navidrome/navidrome/plugins/pdk/go/lifecycle"
	"github.com/navidrome/navidrome/plugins/pdk/go/pdk"
	"github.com/navidrome/navidrome/plugins/pdk/go/scheduler"
	"github.com/navidrome/navidrome/plugins/pdk/go/scrobbler"
)

type runtimeHost struct{}

func (runtimeHost) Config() Config {
	return readConfig(pdk.GetConfig)
}

func readConfig(get func(string) (string, bool)) Config {
	u, _ := get("push_url")
	s, _ := get("secret")
	username, _ := get("playback_username")
	player, _ := get("player_name")
	return Config{URL: u, Secret: s, Username: username, PlayerName: player}
}
func (runtimeHost) Users() ([]string, error) {
	users, err := host.UsersGetUsers()
	names := make([]string, 0, len(users))
	for _, u := range users {
		names = append(names, u.UserName)
	}
	return names, err
}
func (runtimeHost) Get(key string) ([]byte, bool, error)   { return host.CacheGetBytes(key) }
func (runtimeHost) Set(key string, b []byte) error         { return host.CacheSetBytes(key, b, 0) }
func (runtimeHost) KVGet(key string) ([]byte, bool, error) { return host.KVStoreGet(key) }
func (runtimeHost) KVSetWithTTL(key string, b []byte, ttl int64) error {
	return host.KVStoreSetWithTTL(key, b, ttl)
}
func (runtimeHost) KVList(prefix string) ([]string, error) { return host.KVStoreList(prefix) }
func (runtimeHost) KVGetMany(keys []string) (map[string][]byte, error) {
	return host.KVStoreGetMany(keys)
}
func (runtimeHost) Schedule(id, payload string, seconds int32) error {
	_, err := host.SchedulerScheduleOneTime(seconds, payload, id)
	return err
}
func (runtimeHost) Cancel(id string) error                 { return host.SchedulerCancelSchedule(id) }
func (runtimeHost) JSON(uri string) (string, error)        { return host.SubsonicAPICall(uri) }
func (runtimeHost) Raw(uri string) (string, []byte, error) { return host.SubsonicAPICallRaw(uri) }
func (runtimeHost) Send(r Request) (*Response, error) {
	response, err := host.HTTPSend(host.HTTPRequest{Method: "POST", URL: r.URL, Headers: r.Headers, Body: r.Body, TimeoutMs: r.TimeoutMs, NoFollowRedirects: r.NoFollowRedirects})
	if err != nil || response == nil {
		// Host errors can include URLs. Log only the operation and HTTP status.
		pdk.Log(pdk.LogWarn, pushWarning(r, 0))
		return nil, err
	}
	if response.StatusCode != 200 {
		pdk.Log(pdk.LogWarn, pushWarning(r, int(response.StatusCode)))
	}
	return &Response{Status: int(response.StatusCode), Body: response.Body}, nil
}

func pushWarning(r Request, status int) string {
	_, artwork := r.Headers[artworkIDHeader]
	if status == 409 {
		if artwork {
			return "HA rejected the cover upload (HTTP 409). The cover is no longer requested. Playback updates can continue."
		}
		return "HA rejected the playback update (HTTP 409). Open Reconfigure in Home Assistant and copy the saved filters into the Navidrome plugin."
	}
	if status == 0 {
		if artwork {
			return "HA cover upload failed. The plugin will retry if Home Assistant requests the cover again."
		}
		return "HA playback update failed. The plugin will retry."
	}
	if artwork {
		return fmt.Sprintf("HA cover upload failed (HTTP %d).", status)
	}
	return fmt.Sprintf("HA playback update failed (HTTP %d).", status)
}

func (runtimeHost) Now() time.Time { return time.Now() }
func (runtimeHost) ID() (string, error) {
	var b [24]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}

type plugin struct{}

func (plugin) OnInit() error { return (Engine{runtimeHost{}}).Init() }
func (plugin) IsAuthorized(r scrobbler.IsAuthorizedRequest) (bool, error) {
	return (Engine{runtimeHost{}}).Authorized(r.Username)
}
func (plugin) NowPlaying(scrobbler.NowPlayingRequest) error { return nil }
func (plugin) Scrobble(scrobbler.ScrobbleRequest) error     { return nil }
func (plugin) PlaybackReport(r scrobbler.PlaybackReportRequest) error {
	return (Engine{runtimeHost{}}).Report(sanitizeReport(r))
}
func sanitizeReport(r scrobbler.PlaybackReportRequest) PlaybackReport {
	return PlaybackReport{
		Username: r.Username,
		Track:    TrackInfo{ID: r.Track.ID, Title: r.Track.Title, Artist: r.Track.Artist, Album: r.Track.Album, Duration: float64(r.Track.Duration)},
		State:    r.State, PositionMs: r.PositionMs, PlaybackRate: r.PlaybackRate,
		PlayerId: r.PlayerId, PlayerName: r.PlayerName, Timestamp: r.Timestamp,
	}
}
func (plugin) OnCallback(r scheduler.SchedulerCallbackRequest) error {
	return (Engine{runtimeHost{}}).Callback(r.Payload)
}
func init() { p := plugin{}; lifecycle.Register(p); scrobbler.Register(p); scheduler.Register(p) }
func main() {}
