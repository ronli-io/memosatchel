#!/usr/bin/env bash
# Test the committed tree only. No host mounts, daemon socket or credentials.
set -euo pipefail
revision=$(git rev-parse HEAD)
base=${MS_SEARCH_BASE:-}
if [[ -n "$base" ]]; then
  if [[ ! "$base" =~ ^[a-f0-9]+$ || ${#base} -ne ${#revision} ]] || ! git merge-base --is-ancestor "$base" "$revision"; then
    echo "Expected the full commit ID of a trusted ancestor" >&2
    exit 1
  fi
  if [[ $(git ls-tree "$base" internal/app/search.go) != "100644 blob "* ]] ||
      git diff --quiet "$base" "$revision" -- internal/app/search.go; then
    echo "Expected a different regular search.go in the baseline" >&2
    exit 1
  fi
  echo "search_baseline=$base candidate=$revision"
fi

image=$(git archive "$revision" scripts/linux.Dockerfile go.mod go.sum |
  docker build --quiet --file scripts/linux.Dockerfile -)

sources() {
  git archive "$revision" cmd internal docs/pilot/TASKS.md go.mod go.sum scripts/linux_context.sh scripts/linux_keyring_test.sh
  if [[ -n "$base" ]]; then
    git archive --prefix=_baseline/ "$base" internal/app/search.go
  fi
}

verify() {
  docker run --rm -i --network none --read-only --cap-drop ALL \
    --security-opt no-new-privileges --user 65534:65534 \
    --tmpfs /tmp:rw,exec,nosuid,nodev,size=3g,mode=1777 \
    --tmpfs /mnt/ms-fault:rw,noexec,nosuid,nodev,size=16m,mode=1777 \
    --tmpfs /mnt/ms-backup:rw,noexec,nosuid,nodev,size=4m,mode=1777 \
    --tmpfs /mnt/ms-identity:rw,noexec,nosuid,nodev,size=4m,mode=1777 \
    --env MS_TEST_TMPFS=/mnt/ms-fault --env MS_TEST_ISOLATED=1 \
    "$image" sh -ec '
      mkdir src
      cd src
      # GNU tar -i reads through the zero blocks between the two archives.
      tar -ixf -
      {
        go version
        openssl version
        LD_LIBRARY_PATH=/opt/cipher/lib /opt/cipher/bin/sqlite3 :memory: "pragma cipher_version;" | grep "^4[.]22[.]0 "
        go build -o /tmp/candidate ./cmd/memosatchel
        go test -count=3 -v -run "^Test(IsolatedHandoff|UpgradeENOSPC)$" ./cmd/memosatchel ./internal/app > /tmp/focused.log || {
          cat /tmp/focused.log
          exit 1
        }
        cat /tmp/focused.log
        for name in TestIsolatedHandoff TestUpgradeENOSPC; do
          test "$(grep -c "^--- PASS: $name " /tmp/focused.log)" = 3
        done
        go vet ./...
        go test -count=1 ./...
        go test -count=1 -race ./...
        timeout 120 sh scripts/linux_keyring_test.sh
      } >&2

      snapshot() {
        printf "after=%s " "$1" >&2
        sh scripts/linux_context.sh >&2
      }
      if [ -d _baseline ]; then
        # Replace just this file inside the disposable container after building
        # and testing the candidate. Both executables use the same benchmark.
        cp _baseline/internal/app/search.go internal/app/search.go
        go build -o /tmp/baseline ./cmd/memosatchel
        snapshot build
        for trial in baseline candidate candidate baseline; do
          echo "trial=$trial"
          "/tmp/$trial" bench
          snapshot "$trial"
        done
      else
        snapshot build
        /tmp/candidate bench
        snapshot candidate
      fi
    '
}

if [[ -n "$base" ]]; then
  sources | verify | python3 scripts/compare_bench.py
else
  sources | verify | python3 scripts/compare_bench.py --single
fi
