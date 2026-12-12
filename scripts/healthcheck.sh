#!/usr/bin/env bash
set -euo pipefail

TARGET_URL="${1:-http://localhost:8080/healthz}"
MAX_RETRIES="${MAX_RETRIES:-5}"
SLEEP_SECONDS="${SLEEP_SECONDS:-2}"

echo "[healthcheck] Checking ${TARGET_URL} (max retries: ${MAX_RETRIES})..."

for attempt in $(seq 1 "${MAX_RETRIES}"); do
  if response=$(curl -fsS --max-time 3 "${TARGET_URL}" 2>/dev/null); then
    echo "[healthcheck] OK on attempt ${attempt}: ${response}"
    exit 0
  fi

  echo "[healthcheck] Attempt ${attempt}/${MAX_RETRIES} failed. Retrying in ${SLEEP_SECONDS}s..." >&2
  sleep "${SLEEP_SECONDS}"
done

echo "[healthcheck] FAILED after ${MAX_RETRIES} attempts: ${TARGET_URL}" >&2
exit 1
