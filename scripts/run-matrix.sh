#!/usr/bin/env bash
#
# run-matrix.sh — exercise the probe across every CHECK_TYPE against the live
# Dynatrace tenant and print a result table (exit code, stdout, last stderr line).
#
# Requires: the image built (docker build -t harness-dt-grail-probe:v1 .) and a
# populated .env (DT_TENANT_URL + DT_PLATFORM_TOKEN). For local runs behind a TLS
# inspection proxy (e.g. Zscaler), export the proxy root once so it can be mounted:
#
#   security find-certificate -a -c Zscaler -p /System/Library/Keychains/SystemRootCertificates.keychain > zscaler-root.crt
#
# then run:  bash scripts/run-matrix.sh
set -u

cd "$(dirname "$0")/.." || exit 1

IMAGE="harness-dt-grail-probe:v1"
ENV_FILE=".env"
CERT="zscaler-root.crt"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "missing $ENV_FILE (needs DT_TENANT_URL + DT_PLATFORM_TOKEN)" >&2
  exit 1
fi

# Optional corporate-CA mount for local runs. Skipped automatically if absent.
cert_args=()
if [[ -f "$CERT" ]]; then
  cert_args=(-v "$PWD/$CERT":/extra-certs/zscaler.crt:ro -e SSL_CERT_DIR=/etc/ssl/certs:/extra-certs)
fi

# CHECK_TYPE|extra-env pairs. RESPONSE_TIME targets a known-populated service so the
# happy path returns a value; the rest exercise no-data / unsupported paths.
declare -a rows=(
  "RESPONSE_TIME|ENTITY_NAME=easyTravel Customer Frontend"
  "FAILURE_RATE|"
  "HOST_CPU|"
  "HOST_MEMORY|"
  "SLO_STATUS|SLO_ID=does-not-exist"
  "CUSTOM_DQL|CUSTOM_DQL=timeseries m = avg(dt.service.request.response_time), from: now()-15m, by: {dt.service.name}"
)

errfile=$(mktemp)
trap 'rm -f "$errfile"' EXIT

printf '%-15s %-5s %-14s %s\n' "CHECK_TYPE" "EXIT" "STDOUT" "STDERR(last)"
printf '%.0s-' {1..90}; echo

for row in "${rows[@]}"; do
  ct="${row%%|*}"; extra="${row#*|}"
  extra_args=()
  [[ -n "$extra" ]] && extra_args=(-e "$extra")

  out=$(docker run --rm --env-file "$ENV_FILE" \
        -e "CHECK_TYPE=$ct" \
        "${extra_args[@]}" "${cert_args[@]}" "$IMAGE" 2>"$errfile")
  rc=$?
  # Last stderr line is the meaningful one (the result on success, the error on failure).
  err=$(tail -n1 "$errfile" | sed 's/^[0-9/]* [0-9:]* //')
  printf '%-15s %-5s %-14s %s\n' "$ct" "$rc" "${out:-—}" "${err:0:60}"
done
