<p align="center">
  <img src="custom_components/navidrome_nowplaying/brand/icon.png" alt="Navidrome" width="128" />
</p>

<h1 align="center">Navidrome Now Playing</h1>

<p align="center">
  <a href="https://conventionalcommits.org"><img src="https://img.shields.io/badge/Conventional%20Commits-1.0.0-yellow.svg" alt="Conventional Commits" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/simplyRoba/ha-navidrome-now-playing" alt="License" /></a>
  <a href="https://github.com/simplyRoba/ha-navidrome-now-playing/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/simplyRoba/ha-navidrome-now-playing/ci.yml" alt="GitHub Workflow Status" /></a>
  <a href="https://github.com/simplyRoba/ha-navidrome-now-playing/releases"><img src="https://img.shields.io/github/v/release/simplyRoba/ha-navidrome-now-playing" alt="Release" /></a> 
  <img alt="GitHub Issues" src="https://img.shields.io/github/issues/simplyroba/ha-navidrome-now-playing">
  <img src="https://img.shields.io/github/stars/simplyRoba/ha-navidrome-now-playing" alt="GitHub Repo stars" />
</p>

Display Navidrome playback in Home Assistant as a `media_player` entity.

## Features

- Track title, artist, album and artwork
- Playback state, position and duration
- Username and player filters
- Playback updates pushed from Navidrome without API polling

The entity is read-only. Playback controls remain in your music client.

## Requirements

- Home Assistant 2026.2.3+ with HACS
- Navidrome 0.64.2+ with plugins enabled
- A Home Assistant URL reachable from Navidrome
- A music client that reports current playback to Navidrome via `reportPlayback` or `scrobble(submission=false)`. Reporting only completed plays is not enough.

## Quick start

Already have a Home Assistant entry? [Upgrade in place](#upgrade-in-place) instead of adding another integration.

### Home Assistant

1. In HACS, open **Custom repositories**.
2. Add `https://github.com/simplyRoba/ha-navidrome-now-playing` with type **Integration**.
3. Download **Navidrome Now Playing**.
4. Restart Home Assistant.

### Navidrome

The release package requests HTTP access to any host (`*`) so you can choose your Home Assistant address. To limit access, [build with a restricted host list](navidrome-plugin/README.md#security) instead of downloading the package.

1. Download `navidrome-nowplaying.ndp` from the [latest release](https://github.com/simplyRoba/ha-navidrome-now-playing/releases/latest).
2. Place it in Navidrome’s configured plugins folder.
3. Open **Plugins → Rescan**.
4. Keep **Home Assistant Now Playing** disabled until pairing is complete.

### Pairing

Use HTTPS unless you trust the entire network path between Navidrome and Home Assistant. HTTP sends the pairing secret and playback data without encryption.

1. In Home Assistant, open **Settings → Devices & services → Add integration → Navidrome Now Playing**.
2. Enter the Home Assistant URL reachable from Navidrome.
3. Copy the displayed **Push URL** and **secret** into the Navidrome plugin settings.
4. Grant the plugin access to the account used by your playback client, review and approve its permissions, then save.
5. Select **Finish** in Home Assistant, then enable the Navidrome plugin.

### Verify playback

Start a new track and check the **Navidrome** media player in Home Assistant. The title should appear first; artwork loads separately.

If the track doesn’t appear, open **Developer tools → States** and find the entity (usually `media_player.navidrome`).

| State | What to check |
| --- | --- |
| `unavailable` | Home Assistant is waiting for its first update or hasn’t accepted a new one in five minutes. Check that the plugin is enabled, Navidrome can reach the Push URL and the secret matches. After an upgrade, check for [saved filters](#upgrade-in-place). |
| `idle` with `selection_status: no_match` | No playback matches. Check that the client sends now-playing reports, its account has plugin access and both [filters](#configuration) match or are blank. |
| `idle` with `selection_status: ambiguous` | Set **Playback username** to follow one user. [After filtering](navidrome-plugin/README.md#selection-and-filters), multiple users are playing or starting, or only paused players from different users remain. |

## Configuration

Configure playback filters in the Navidrome plugin.

| Field | Description |
| --- | --- |
| Push URL | Receiver URL displayed during HA pairing. |
| Secret | Pairing secret displayed by HA. |
| Playback username | Optional exact, case-sensitive username. |
| Player name | Optional exact, case-sensitive player name. |

Both filters apply when set. Leave **Player name** blank to follow playback across players.

Use **Reconfigure** in Home Assistant to change its URL or generate a new pairing secret.

## Upgrade in place

Keep the existing Home Assistant entry to preserve the entity ID. Update the integration through HACS and restart Home Assistant. Install the [Navidrome plugin](#navidrome) from the same release. If replacing an existing `.ndp`, keep its filename and rescan. Home Assistant no longer accepts v1 updates.

- **Already using push:** Keep the Push URL and secret. Re-enable the plugin if needed. If the entity stays `unavailable`, open **Reconfigure** on the existing entry and confirm the Home Assistant URL to check for saved filters.
- **Switching from polling:** Open **Reconfigure** on the existing entry and follow [Pairing](#pairing) from step 2. Selecting **Finish** removes the old Navidrome account credentials from the entry.

If **Reconfigure** shows saved filters, copy them into the plugin exactly, including spaces. Leave blank fields blank. Home Assistant rejects updates until both filters match. Once the entity shows `idle` or playback, you can change filters in Navidrome alone.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and tests, and the [plugin README](navidrome-plugin/README.md) for source builds.

Copyright (C) 2026 simplyRoba.

**This project is developed spec-driven with AI assistance, reviewed by a critical human.**
