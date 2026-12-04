#!/usr/bin/env bash
set -ex; set -o pipefail

SCRIPT_DIR=$( cd -- "$( dirname -- "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )

TMPDIR=$(mktemp -d)
pids=()

cleanup() {
    for pid in "${pids[@]}"; do
        if kill -0 "${pid}" 2>/dev/null; then
            kill "${pid}" 2>/dev/null || true
        fi
    done
    for pid in "${pids[@]}"; do
        for _ in 1 2 3 4 5 6 7 8 9 10; do
            kill -0 "${pid}" 2>/dev/null || break
            sleep 0.2
        done
        if kill -0 "${pid}" 2>/dev/null; then
            kill -9 "${pid}" 2>/dev/null || true
        fi
        wait "${pid}" 2>/dev/null || true
    done
    rm -rf "${TMPDIR}"
}
trap cleanup EXIT INT TERM

pushd "${SCRIPT_DIR}/.."
go mod download
go build -o "${TMPDIR}/orb-rps-server" ./cmd/orb-rps-server
go build -o "${TMPDIR}/orb-rps-client" ./cmd/orb-rps-client

GOMAXPROCS=1 "${TMPDIR}/orb-rps-server" &
pids+=("$!")
sleep 3

for i in "drpc" "grpc" "grpcs" "h2c" "http" "https" "http3"; do
    "${TMPDIR}/orb-rps-client" --threads=2 --duration=5 --connections=6 --transport="${i}"
    sleep 2
done
popd
