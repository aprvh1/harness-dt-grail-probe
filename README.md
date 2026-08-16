# dt-grail-probe

A lightweight, containerized Go probe that queries **Dynatrace Grail** via DQL
(Dynatrace Query Language) and prints a single scalar value to `stdout` for
evaluation by [Harness Chaos Engineering](https://developer.harness.io/docs/chaos-engineering/)
command probes.

On success the probe emits **only** the resolved scalar (no trailing newline, nothing
on `stderr`) — Harness cmdProbe reads the container's combined stdout+stderr, so any
diagnostic line would poison the value its comparator parses. Set `PROBE_DEBUG=1` to
also log the query and result to `stderr` for local debugging. Errors always go to
`stderr` with a non-zero exit code so the chaos probe fails loudly.

## Environment variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DT_TENANT_URL` | **Yes** | — | Base Grail URL, e.g. `https://<tenant>.apps.dynatrace.com` |
| `DT_PLATFORM_TOKEN` | **Yes** | — | Bearer platform token with `storage:metrics:read` scope |
| `CHECK_TYPE` | **Yes** | — | `RESPONSE_TIME`, `FAILURE_RATE`, `HOST_CPU`, `HOST_MEMORY`, `SLO_STATUS`, `CUSTOM_DQL` |
| `ENTITY_NAME` | Conditional | — | Display name of the target service/host (e.g. `easyTravel Customer Frontend`) |
| `ENTITY_ID` | Conditional | — | Specific entity ID (e.g. `SERVICE-0139EC786D42D330`); preferred over `ENTITY_NAME` |
| `SLO_ID` | Conditional | — | Target SLO ID; required when `CHECK_TYPE=SLO_STATUS` |
| `CUSTOM_DQL` | Conditional | — | Raw DQL string; required when `CHECK_TYPE=CUSTOM_DQL` |
| `TIMEFRAME_LOOKBACK` | No | `10m` | Lookback window, e.g. `5m`, `15m`, `1h` |
| `REQUEST_TIMEOUT_MS` | No | `10000` | Grail synchronous query timeout, in milliseconds |
| `PROBE_DEBUG` | No | _(off)_ | Any non-empty value logs `[INFO]` query/result to `stderr`; leave unset for Harness so only the scalar is captured |

Metric check types always aggregate with `avg` — the only aggregation Grail
supports for these selectors. `RESPONSE_TIME` is additionally converted from
microseconds to milliseconds.

## Build

```bash
docker build -t harness-dt-grail-probe:v1 .
```

## Run

Create a `.env` from the template (plain `KEY=VALUE`, **no quotes, no inline
comments** — `--env-file` keeps the rest of the line verbatim):

```bash
cp .env.example .env   # then fill in DT_TENANT_URL + DT_PLATFORM_TOKEN
docker run --rm --env-file .env harness-dt-grail-probe:v1
```

### Behind a TLS-inspection proxy (e.g. Zscaler)

The shipped image trusts only public CAs. For local runs behind a corporate
proxy, export the proxy root once and mount it:

```bash
security find-certificate -a -c Zscaler -p \
  /System/Library/Keychains/SystemRootCertificates.keychain > zscaler-root.crt

docker run --rm --env-file .env \
  -v "$PWD/zscaler-root.crt":/extra-certs/zscaler.crt:ro \
  -e SSL_CERT_DIR=/etc/ssl/certs:/extra-certs \
  harness-dt-grail-probe:v1
```

`.env` and `*.crt` are gitignored — never commit them.

## Test

Offline query-shape and scalar-extraction tests (no network) run in a Go
container, since Go isn't required on the host:

```bash
docker run --rm -v "$PWD":/app -w /app golang:1.25-alpine \
  sh -c 'gofmt -l . && go vet ./... && go test ./...'
```

`scripts/run-matrix.sh` exercises every `CHECK_TYPE` against a live tenant and
prints a result table (requires a populated `.env`).

## Layout

```text
.
├── main.go              # entrypoint: read env, build query, execute, print scalar
├── dql/builder.go       # CHECK_TYPE -> DQL string
├── client/dynatrace.go  # Grail query:execute HTTP client + scalar extraction
├── scripts/run-matrix.sh
└── Dockerfile           # multi-stage build -> minimal alpine runtime
```
