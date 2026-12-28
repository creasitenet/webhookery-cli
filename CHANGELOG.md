# Changelog

All notable changes to the webhookery CLI are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the versions follow
[semantic versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-28

First public release.

### Added

- `tail` follows the captures of an endpoint as they arrive, one line each, with `--last`,
  `--count` and `--json`.
- `listen` relays every capture to a local server as it arrives: the method, the path, the query,
  the body and the end-to-end headers are kept, including the provider signature.
- `replay` sends one capture again, to a local server (`--to`) or to a destination the service
  knows (`--destination`).
- The endpoint and the credential come from the inspection URL — the view key is read from its
  fragment and never leaves the machine — from `--view-key`, or from an API key (`--api-key`).
- The live stream is resumed from the last capture seen when the connection drops, with a new
  stream token at every reconnection.
- `version` prints the version of the command.
- The public service (`https://webhookery.com`) is the default address; `--base-url` and
  `WEBHOOKERY_BASE_URL` point the command somewhere else.
