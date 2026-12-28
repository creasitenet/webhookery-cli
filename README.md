# webhookery CLI

Read the webhooks captured by [Webhookery](https://webhookery.com) from a terminal: follow them
live, relay them to a local server, or send one again.

The service only reaches public addresses. A capture that has to land on `localhost` goes through
this command: it runs on your machine, not on the server.

- One static binary, no runtime dependency.
- The relayed request keeps the method, the path, the query, the body and the end-to-end headers
  of the capture — including the provider signature, so your handler can verify it.
- MIT licence.

## Install

### From a release

```bash
curl -fsSL https://raw.githubusercontent.com/creasitenet/webhookery-cli/main/install.sh | sh
```

The script picks the binary for your system, checks its SHA-256 against the checksums published
with the release, and installs it in `/usr/local/bin` (or `~/.local/bin` when that one is not
writable).

You can also download the archive by hand from the
[releases](https://github.com/creasitenet/webhookery-cli/releases): `webhookery` for macOS and
Linux, `webhookery.exe` for Windows.

### With Go

```bash
go install github.com/creasitenet/webhookery-cli@latest
```

`go install` names the binary after the module, so it is `webhookery-cli`.

## Use

Every command needs an endpoint and a credential.

- `--url` : the inspection URL of a bin. The view key is read from the fragment of the URL, so it
  never leaves your machine.
- `--endpoint` with `--api-key` : an endpoint of a workspace, with a key `wk_…`.

The environment is read as well: `WEBHOOKERY_URL`, `WEBHOOKERY_ENDPOINT`, `WEBHOOKERY_VIEW_KEY`,
`WEBHOOKERY_API_KEY` and `WEBHOOKERY_BASE_URL` (the address of the service,
`https://webhookery.com` by default).

### tail — follow the captures

```bash
webhookery tail --url "https://webhookery.com/e/<id>#<view key>.<token>"
```

One line per capture: the time, the method, the path, the size of the body, the status the
service answered and the signature verdict. `--last N` prints the last captures before following,
`--count N` stops after N lines, and `--json` prints JSON lines instead, for a script.

### listen — relay to a local server

```bash
webhookery listen --url "https://webhookery.com/e/<id>#<view key>.<token>" --to http://localhost:3000/webhooks
```

Every capture is sent to the local address as it arrives. `--header "Name: value"` adds a header
and can be repeated.

### replay — send one capture again

```bash
webhookery replay --url "https://webhookery.com/e/<id>#<view key>.<token>" --last --to http://localhost:3000/webhooks
```

`--request <id>` replays a given capture, `--last` the most recent one. With `--to`, the command
sends it, which reaches `localhost`. Without `--to`, but with `--destination <id>`, the service
replays it to a destination it knows — the only way to reach a public address.

## What is sent

The relayed request keeps the method, the path, the query, the body and the end-to-end headers of
the capture. The headers of the original connection (`Host`, `Content-Length`, `Connection`…) are
not sent again, and the signature of the provider is kept, so the local server can verify it.

The body is sent as it was received, byte for byte.

## Build from source

```bash
git clone https://github.com/creasitenet/webhookery-cli.git
cd webhookery-cli
go build -o webhookery .
```

The binary is static (`CGO_ENABLED=0`) and needs nothing but the Go toolchain. The version and the
commit are written into the binary at build time:

```bash
go build -ldflags "-X main.version=0.1.0 -X main.commit=abc1234" -o webhookery .
```

## Tests

```bash
go vet ./...
go test ./...
```

## Licence

MIT. See [LICENSE](LICENSE).
