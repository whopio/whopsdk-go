#!/usr/bin/env bash
# whopsdk-go's CI: .github/workflows/ci.yml runs it, publish-main.yml runs it before it tags a release,
# and whop-monorepo's SDK pipeline runs it over every build it delivers, in two parallel jobs: `lint`
# runs golangci-lint alone and `test` runs the rest. Given nothing, it runs all of it. golangci-lint,
# Go and Docker come from the caller.
set -euo pipefail
cd "$(dirname "$0")/.."

part="${1:-all}"
case "$part" in
  all | lint | test) ;;
  *)
    echo "::error::scripts/ci.sh runs lint, test, or all of it given nothing, not $part"
    exit 2
    ;;
esac

echo "scripts/ci.sh: started at $(date -u +%T)"

# The go command waits for a module proxy's answer with no time limit and does not retry it, and a
# part's build, tests and golangci-lint all download modules. So the script downloads them first,
# printing each request, each attempt at most 3 minutes wherever there is a `timeout` (a Mac may have
# none), and nothing after it may download one.
for attempt in 1 2 3; do
  echo "scripts/ci.sh: downloading modules, attempt $attempt of 3, at $(date -u +%T)"
  status=0
  if command -v timeout >/dev/null; then
    timeout 180 go mod download -x || status=$?
  else
    go mod download -x || status=$?
  fi
  if [ "$status" = 0 ]; then
    break
  elif [ "$status" = 124 ]; then
    echo "::warning::scripts/ci.sh: downloading modules took over 3 minutes; stopped it"
  else
    echo "::warning::scripts/ci.sh: go mod download exited $status"
  fi
  if [ "$attempt" = 3 ]; then
    echo "::error::scripts/ci.sh: could not download the modules in 3 attempts"
    exit 1
  fi
done
echo "scripts/ci.sh: downloaded modules at $(date -u +%T)"
export GOPROXY=off

if [ "$part" != lint ]; then
  go build ./...

  unformatted=$(gofmt -l .)
  if [ -n "$unformatted" ]; then
    echo "::error::These files are not gofmt-clean:"
    printf '%s\n' "$unformatted"
    exit 1
  fi

  go vet ./...
fi

if [ "$part" != test ]; then
  golangci-lint run
fi

if [ "$part" != lint ]; then
  # The generated tests expect a wiremock server, from wiremock/docker-compose.test.yml.
  if [ -f wiremock/docker-compose.test.yml ]; then
    compose=(docker compose -p "whopsdk-go-ci-$$" -f wiremock/docker-compose.test.yml)
    trap '"${compose[@]}" down --remove-orphans' EXIT
    echo "scripts/ci.sh: starting wiremock at $(date -u +%T)"
    "${compose[@]}" up -d --wait
    echo "scripts/ci.sh: started wiremock at $(date -u +%T)"
    published="$("${compose[@]}" port wiremock 8080 | head -n1)"
    WIREMOCK_URL="http://localhost:${published##*:}"
    export WIREMOCK_URL
  fi
  go test ./...
fi
