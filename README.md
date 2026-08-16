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

| Variable | Required | Example | Notes |
| --- | --- | --- | --- |
| `DT_TENANT_URL` | **Yes** | `https://<tenant>.apps.dynatrace.com` | Grail base URL |
| `DT_PLATFORM_TOKEN` | **Yes** | `dt0s16.XXXXXXXX.YYYY…` _(placeholder)_ | Platform token, scope `storage:metrics:read`. Pass as a secret — never inline |
| `CHECK_TYPE` | **Yes** | `RESPONSE_TIME` | One of the accepted values below |
| `ENTITY_NAME` | Conditional | `easyTravel Customer Frontend` | Display-name filter for metric checks |
| `ENTITY_ID` | Conditional | `SERVICE-0139EC786D42D330` | Entity ID filter; preferred over `ENTITY_NAME` |
| `SLO_ID` | Conditional | `1234abcd-5678-…` | Required when `CHECK_TYPE=SLO_STATUS` |
| `CUSTOM_DQL` | Conditional | `timeseries x = avg(dt.host.cpu.usage), from: now()-5m` | Required when `CHECK_TYPE=CUSTOM_DQL` |
| `TIMEFRAME_LOOKBACK` | No | `15m` (default `10m`) | Lookback window, e.g. `5m`, `15m`, `1h` |
| `REQUEST_TIMEOUT_MS` | No | `60000` (default `10000`) | Grail synchronous query timeout, in ms |
| `PROBE_DEBUG` | No | `1` (default off) | Any non-empty value logs `[INFO]` to `stderr`; leave unset for Harness so only the scalar is captured |

**Accepted `CHECK_TYPE` values:**

| Value | Emits | Filter var |
| --- | --- | --- |
| `RESPONSE_TIME` | avg service response time, **ms** | `ENTITY_NAME` / `ENTITY_ID` |
| `FAILURE_RATE` | avg service failure rate | `ENTITY_NAME` / `ENTITY_ID` |
| `HOST_CPU` | avg host CPU usage | `ENTITY_NAME` / `ENTITY_ID` |
| `HOST_MEMORY` | avg host memory usage | `ENTITY_NAME` / `ENTITY_ID` |
| `SLO_STATUS` | SLO status | `SLO_ID` |
| `CUSTOM_DQL` | first scalar of your query | `CUSTOM_DQL` |

Metric check types resolve to a single `avg` scalar (the only aggregation Grail
supports for these selectors); `RESPONSE_TIME` is additionally converted from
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

## Use as a Harness Chaos containerProbe

Reference the pushed image from a `containerProbe`. Harness runs the container,
reads its logs as the "actual value", and applies the `comparator` against the
scalar the probe prints:

```yaml
id: dt-grail-custom-probe
name: dt-grail-custom-probe
type: containerProbe
containerProbe/inputs:
  comparator:
    type: float
    value: "50.0"
    criteria: <=
  image: pkg.harness.io/pt_ya3ayqt6g6zw7mzomjw/dt-custom-probe/harness-dt-grail-probe:4
  imagePullPolicy: IfNotPresent
  command:
    - /bin/sh
    - -c
  args: /usr/local/bin/probe
  env:
    - name: DT_TENANT_URL
      value: https://cbh68071.apps.dynatrace.com
    - name: DT_PLATFORM_TOKEN
      value: secrets.getValue("account.DYNATRACE_API_TOKEN")
    - name: CHECK_TYPE
      value: <+probe.variables.CHECK_TYPE>
    - name: ENTITY_NAME
      value: <+probe.variables.ENTITY_NAME>
    - name: TIMEFRAME_LOOKBACK
      value: <+probe.variables.TIMEFRAME_LOOKBACK>
    - name: REQUEST_TIMEOUT_MS
      value: "60000"
  namespace: harness-delegate-ng
  serviceAccountName: chaos-delegate
  labels: {}
  imagePullSecrets:
    - arti-reg-pull-secret-new
  affinity: {}
  hostNetwork: false
  hostPID: false
  hostIPC: false
  podSecurityContext:
    runAsUser: 10001
    runAsNonRoot: true
  containerSecurityContext:
    capabilities: {}
    readOnlyRootFilesystem: true
runProperties:
  timeout: 2m
  interval: 2m
  attempt: 1
  pollingInterval: 30s
  initialDelay: 5s
  verbosity: debug
```

Key fields:

- `comparator` — `type: float` (or `int`/`string`), `criteria` (`<=`, `>=`, `==`, …) and
  `value` are matched against the printed scalar.
- Bump the `image` tag on every rebuild — `imagePullPolicy: IfNotPresent` reuses a cached
  image otherwise.
- `runAsUser: 10001` matches the Dockerfile `USER`; `readOnlyRootFilesystem: true` is safe
  because the probe writes nothing to disk.
- Supply `DT_PLATFORM_TOKEN` via `secrets.getValue("account.…")` — never inline a token.

## Test

Offline query-shape and scalar-extraction tests (no network) run in a Go
container, since Go isn't required on the host:

```bash
docker run --rm -v "$PWD":/app -w /app golang:1.25-alpine \
  sh -c 'gofmt -l . && go vet ./... && go test ./...'
```

`scripts/run-matrix.sh` exercises every `CHECK_TYPE` against a live tenant and
prints a result table (requires a populated `.env`).

## FAQ

**The probe passes but the value looks wrong (or shows `0`).**
Harness compares against the container's entire log output, so any extra line
throws off the `float` comparator (it reads `0`). Leave `PROBE_DEBUG` unset in
production so only the scalar is emitted.

**`query succeeded but returned 0 records`.**
No data points in the window. Widen `TIMEFRAME_LOOKBACK`, confirm the entity has
recent traffic, and check that `ENTITY_NAME` / `ENTITY_ID` match exactly — names
are space- and case-sensitive.

**My rebuilt image isn't being used.**
`imagePullPolicy: IfNotPresent` serves the cached image. Push a **new tag** and
reference it in the probe.

**`unsupported CHECK_TYPE`.**
Use one of the six accepted values (see the table above).

**How do I run an arbitrary query?**
Set `CHECK_TYPE=CUSTOM_DQL` and `CUSTOM_DQL=<your query>`; the probe prints the
first scalar of the result.

**Does it need root?**
No. It runs as UID `10001` with `readOnlyRootFilesystem: true` — the probe writes
nothing to disk.

## Layout

```text
.
├── main.go              # entrypoint: read env, build query, execute, print scalar
├── dql/builder.go       # CHECK_TYPE -> DQL string
├── client/dynatrace.go  # Grail query:execute HTTP client + scalar extraction
├── scripts/run-matrix.sh
└── Dockerfile           # multi-stage build -> minimal alpine runtime
```
