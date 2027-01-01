#!/usr/bin/env bash
# Test the committed tree only. No host mounts, daemon socket or credentials.
set -euo pipefail
revision=$(git rev-parse HEAD)
image=$(git archive "$revision" scripts/linux.Dockerfile go.mod go.sum |
  docker build --quiet --file scripts/linux.Dockerfile -)
git archive "$revision" cmd internal docs/pilot/TASKS.md go.mod go.sum |
  docker run --rm -i --network none --read-only --cap-drop ALL \
    --security-opt no-new-privileges --user 65534:65534 \
    --tmpfs /tmp:rw,exec,nosuid,nodev,size=3g,mode=1777 \
    --tmpfs /mnt/ms-fault:rw,noexec,nosuid,nodev,size=16m,mode=1777 \
    --env MS_TEST_TMPFS=/mnt/ms-fault --env MS_TEST_ISOLATED=1 \
    "$image" sh -ec '
      mkdir src
      cd src
      tar -xf -
      go version
      openssl version
      LD_LIBRARY_PATH=/opt/cipher/lib /opt/cipher/bin/sqlite3 :memory: "pragma cipher_version;" | grep "^4[.]22[.]0 "
      go build -o /tmp/memosatchel ./cmd/memosatchel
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
      /tmp/memosatchel bench
    '
