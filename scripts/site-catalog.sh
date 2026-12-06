#!/bin/sh
# Writes the website's bundle catalog data from bundles/, so the catalog page
# never drifts from the bundles it describes. Run from anywhere; make site runs it.
set -eu
cd "$(dirname "$0")/.."
mkdir -p site/data
go run ./cmd/setup bundle list --json > site/data/catalog.json
cp bundles/sources.yaml site/data/sources.yaml
