# Changelog

## [1.0.1](https://github.com/simplyRoba/ha-navidrome-now-playing/compare/v1.0.0...v1.0.1) (2026-12-12)


### Bug Fixes

* acknowledge retried snapshots without extending playback availability ([fae4354](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/fae435489dde6fdef20de45f27f35ec33c6d9c2a))
* clarify when saved playback filters can be changed ([3854a02](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/3854a0287a377930395bfdd347c9c60277079d74))
* distinguish playback and cover upload failures in Navidrome logs ([ae372b9](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/ae372b998fa8bfc9240de4b2edc7e1685f419717))
* load and retry album covers separately from playback updates ([9771fbb](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/9771fbb6fa92693fd0d3f12b23a0386d72317a6b))
* preserve existing Docker build output directory permissions ([377cc97](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/377cc97beb64702e1ff397dc9005d69d6768eeed))
* recheck playback after a retry before sending a fresh update ([215b956](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/215b956af4e40c6d87e5338cb609c59f338b086c))
* reject old cover uploads after a change of selection ([e002181](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/e002181549142710607f1e9bdf6d908206ce353f))
* reject stale pairing forms after reconfiguration ([366b407](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/366b4078cb3360154542c4ccb31a365f35e123b7))
* retry unsaved playback reports in order before publishing state ([8a76a59](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/8a76a598a3409ef2282333f3cf1eafabd4e8fc4c))
* show saved filters during pairing and preserve exact values ([47a2800](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/47a2800e53492e31d438c69613fcabb36e70108f))
* warn when pairing over unencrypted HTTP ([a13752d](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/a13752df4c066d8b34d369191e0d6d6d30bd9ca1))


### Documentation

* clarify HTTP permissions for local Home Assistant addresses ([a68dc35](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/a68dc35a02af2b0dbda711cdf1f93bd5e72b56a4))
* explain how paused players affect selection and stream counts ([3d37f1b](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/3d37f1b8a304b60658c511288ef6e66750d6a563))
* explain playback reporting and diagnose missing tracks ([ab5746c](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/ab5746cd195e915662825dbaf083bae508c0a3b6))
* guide existing installations through push upgrades ([f2f9414](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/f2f94144add626c1f35d28eb96ca0c988403ebbc))


### Dependencies

* build the Navidrome plugin with Go 1.26.12 ([0c6cdbd](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/0c6cdbd3d601953c945b1b49890d440cde4160e6))
* use the Navidrome 0.65.0 SDK to free host response memory ([9b35a14](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/9b35a147536724774ca23c213312b00c41606dec))

## [1.0.0](https://github.com/simplyRoba/ha-navidrome-now-playing/compare/v0.4.1...v1.0.0) (2026-11-13)


### ⚠ BREAKING CHANGES

* initial release

### Features

* initial release ([9e79480](https://github.com/simplyRoba/ha-navidrome-now-playing/commit/9e79480f55cc2f08abce8150d94aa6c2f12f422b))
