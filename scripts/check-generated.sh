#!/usr/bin/env bash
set -eu
snapshot=$(mktemp -d)
trap 'rm -rf "$snapshot"' EXIT
cp openapi.json "$snapshot/"
cp -R web/src/generated "$snapshot/"
for pass in 1 2; do
  make generate
  cmp "$snapshot/openapi.json" openapi.json
  diff -ru "$snapshot/generated" web/src/generated
done
