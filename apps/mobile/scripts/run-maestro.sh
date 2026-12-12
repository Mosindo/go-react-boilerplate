#!/usr/bin/env bash
# Runs the native Maestro flow against an installed development build.
# Requires: maestro CLI, a running emulator/device, and the API reachable from it.
set -euo pipefail

APP_ID="${APP_ID:-app.lueur.mobile}"
TEST_EMAIL="${TEST_EMAIL:-maestro.$(date +%s)@e2e.lueur.invalid}"
TEST_PASSWORD="${TEST_PASSWORD:-Maestro-password-1}"

cd "$(dirname "$0")/.."
maestro test \
  -e APP_ID="$APP_ID" \
  -e TEST_EMAIL="$TEST_EMAIL" \
  -e TEST_PASSWORD="$TEST_PASSWORD" \
  e2e/maestro/critical-flow.yaml
