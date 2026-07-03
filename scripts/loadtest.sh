#!/usr/bin/env bash
# Fires requests against /ping and prints the status code + rate limit headers.
# With default config (10 requests/60s), the first 10 succeed and the rest get 429.
#
# Usage: ./scripts/loadtest.sh [host] [count]

HOST=${1:-localhost:8080}
COUNT=${2:-15}

echo "Firing $COUNT requests at $HOST/ping..."
echo "---"

for i in $(seq 1 "$COUNT"); do
  response=$(curl -s -D - -o /dev/null -w "%{http_code}" "$HOST/ping" 2>/dev/null)
  status=$(echo "$response" | tail -1)
  headers=$(echo "$response" | grep -i "x-ratelimit\|retry-after")

  printf "Request %2d: HTTP %s\n" "$i" "$status"
  echo "$headers" | sed 's/^/           /'
  echo ""
done
