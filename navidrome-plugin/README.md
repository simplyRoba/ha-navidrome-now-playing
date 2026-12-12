# Navidrome push plugin

[Installation and pairing](../README.md#quick-start).

## Docker build

Requires Docker and POSIX shell. From the repository root:

```sh
./navidrome-plugin/build.sh
```

Output: `build/navidrome-plugin/navidrome-nowplaying.ndp`. `build/` is gitignored. No running Navidrome container is needed; the script does not install or copy into one.

Optional host output directory:

```sh
./navidrome-plugin/build.sh /absolute/output/directory
```

Build failures retain the previous package. Mount only `build/navidrome-plugin/navidrome-nowplaying.ndp` at `/data/plugins/navidrome-nowplaying.ndp:ro`; keep other plugins and the configured plugin folder unchanged.

> [!IMPORTANT]
> Recreate Navidrome after every rebuild, then rescan and re-enable the plugin if its binary changed. Rescan alone does not refresh the single-file bind.

## Native build

Requires Go 1.26.12+, `make`, and Python 3 for tests/verification. The WASI p1 build uses the SDK from Navidrome 0.65.0 (`b2debbb31c4c`) and targets host APIs available in Navidrome 0.64.2.

From `navidrome-plugin/`:

```sh
make test
make
make verify
```

Set `GO=/absolute/path/to/go` for a custom executable. Output uses the same `build/navidrome-plugin/` directory at the repository root. `make clean` removes this plugin's generated files, not other packages or the directory.

## Selection and filters

The plugin tracks reports by username and stable player ID. Username and Player name filters are exact and case-sensitive; both must match when set. Leave Player name empty to follow changes between players.

Pause, stop and expiry reports update only their own player. `matching_stream_count` counts all matching players with an unexpired `playing`, `starting` or `paused` report.

The plugin first looks for `playing` or `starting` players. If it finds none, it looks for paused players instead. If the group contains players from multiple users, the result is `ambiguous`. For a single user, the newest report wins. If neither group has a match, the result is `no_match`.

For example, if Alice is playing and Bob is paused, both players count but the plugin selects Alice. If Alice pauses too, the count stays at two and the result becomes `ambiguous`.

Reports and expiry state persist across restarts. A fresh installation waits for its first playback report. Playing sessions expire after the remaining track duration plus five seconds, adjusted for playback rate; paused sessions expire after 30 minutes.

## Delivery failures and limits

- Missing playback events: check assigned users, library access and scrobble filters. Supported triggers: `reportPlayback` and legacy `scrobble(submission=false)`.
- Storage errors suspend updates. Unsaved reports retry in memory (128 reports / 1 MiB); reloads lose them. More than 128 matching players fails rather than truncates.
- Covers load separately. Failed lookups retry twice, 32 seconds apart.
- Timing: one-shot timers for playback reports (coalesced within one second), source expiry, retries and 90-second heartbeats. No recurring idle clock. Retry backoff is 2–32 seconds; HTTP timeout is seven seconds; delivery lease is 120 seconds.
- Limits: 128 matching players, one selected stream / 1 MiB per snapshot, 2 MiB playback store, 4 MiB host JSON, 10 MiB per image.

[Protocol contract](../protocol/README.md).

## Security

Use HTTPS with a certificate trusted by Navidrome outside a trusted network. Redirects are disabled. Set Push URL to the full receiver URL: no trailing slash, query, fragment or embedded credentials.

The release package allows HTTP requests to any host (`"requiredHosts": ["*"]`). Protect the saved secret and plugin settings.

To restrict access, edit `permissions.http.requiredHosts` in [manifest.json](manifest.json) before building. For a public address, list the Home Assistant hostname. For a local address, [Navidrome also checks the resolved IP](https://github.com/navidrome/navidrome/blob/v0.64.2/plugins/README.md#http). A hostname alone won’t allow a private, loopback or link-local address.

For example, if `ha.example.org` resolves to `192.168.1.50`, use `"requiredHosts": ["ha.example.org", "192.168.1.50"]`. If the Push URL uses the IP directly, list just the IP. Use a narrow CIDR range instead of a single IP only if the address changes.

Rebuild and install the package, then [verify playback](../README.md#verify-playback).

Host references: [scheduler](https://github.com/navidrome/navidrome/blob/v0.64.2/plugins/host_scheduler.go), [legacy playback callbacks](https://github.com/navidrome/navidrome/blob/v0.64.2/server/subsonic/media_annotation.go).
