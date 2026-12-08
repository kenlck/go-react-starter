#!/usr/bin/env bash
set -eu
bin/air -c .air.toml &
air_pid=$!
(cd web && exec ./node_modules/.bin/vite) &
vite_pid=$!
trap 'kill "$air_pid" "$vite_pid" 2>/dev/null || true' EXIT
trap 'exit 130' INT TERM
wait -n "$air_pid" "$vite_pid"
