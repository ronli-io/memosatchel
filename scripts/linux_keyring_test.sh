#!/bin/sh
# Only run in the disconnected, non-root verification container.
set -eu
[ "${MS_TEST_ISOLATED:-}" = 1 ] && [ -f /.dockerenv ] && [ "$(id -u)" = 65534 ] &&
  [ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ] || exit 1
umask 077
export HOME
HOME=$(mktemp -d)
export XDG_DATA_HOME="$HOME/data" XDG_CONFIG_HOME="$HOME/config" MS_TEST_SECRET_SERVICE=1
export GOFLAGS=-tags=libsqlite3,libsecret
pkg-config --modversion libsecret-1
dpkg-query -W gnome-keyring dbus-daemon
script --version
export SHELL=/bin/sh
go vet ./internal/owner ./cmd/memosatchel
go build -o /tmp/ms-owner ./cmd/memosatchel
go test -race -c -o /tmp/owner.test ./internal/owner
go test -race -c -o /tmp/cli.test ./cmd/memosatchel
/tmp/cli.test -test.run '^TestRecoveryMounts$' -test.v > "$HOME/mounts.log"
grep '^--- PASS: TestRecoveryMounts ' "$HOME/mounts.log"
# Check requested backup permissions independently of the private harness
# umask. This test uses its own temporary vault and no desktop key service.
(umask 022 && /tmp/owner.test -test.run "^TestFileCommands$" -test.v) > "$HOME/mode.log"
grep '^--- PASS: TestFileCommands ' "$HOME/mode.log"
/tmp/owner.test -test.run '^Test(SecretServiceUnavailable|KeyRuntimeLock)$' -test.v > "$HOME/unavailable.log" || {
  cat "$HOME/unavailable.log"
  exit 1
}
grep '^--- PASS: TestKeyRuntimeLock ' "$HOME/unavailable.log"
grep '^--- PASS: TestSecretServiceUnavailable ' "$HOME/unavailable.log"
# Reuse a disposable login password through stdin only. Each session starts
# its own daemon and runtime directory. No host mounts or host bus.
password=$(openssl rand -hex 32)
for stage in create reopen independent verify; do
  if [ "$stage" = independent ]; then
    export MS_TEST_SOURCE_HOME="$HOME"
    HOME=$(mktemp -d)
    export XDG_DATA_HOME="$HOME/data" XDG_CONFIG_HOME="$HOME/config"
    password=$(openssl rand -hex 32)
  fi
  export MS_TEST_KEY_STAGE="$stage" XDG_RUNTIME_DIR="$HOME/$stage-runtime"
  mkdir -m 700 "$XDG_RUNTIME_DIR"
  printf '%s' "$password" | dbus-run-session -- sh -ec '
    gnome-keyring-daemon --unlock --components=secrets >/dev/null
    case "$MS_TEST_KEY_STAGE" in
      independent|verify)
        echo "Testing recovery stage $MS_TEST_KEY_STAGE"
        /tmp/cli.test -test.v -test.run "^TestIndependentRecovery$" > "$HOME/cli.log" || {
          cat "$HOME/cli.log"
          exit 1
        }
        grep "^--- PASS: TestIndependentRecovery " "$HOME/cli.log"
        exit 0
        ;;
    esac
    if [ "$MS_TEST_KEY_STAGE" = create ]; then
      /tmp/cli.test -test.v -test.run "^TestBackupCapacity$" > "$HOME/capacity.log" || {
        cat "$HOME/capacity.log"
        exit 1
      }
      for case_name in archive identity; do
        grep "^ *--- PASS: TestBackupCapacity/$case_name " "$HOME/capacity.log"
      done
      /tmp/cli.test -test.run "^TestRecoveryMounts$" -test.v > "$HOME/empty.log"
      grep "^--- PASS: TestRecoveryMounts " "$HOME/empty.log"
      /tmp/owner.test -test.v -test.run "^Test(KeychainRoundTrip|NativeBinaryKey|SecretServiceConcurrentCreate|LocalInstallation|KeychainRecovery)$" > "$HOME/test.log" || {
        cat "$HOME/test.log"
        exit 1
      }
      for name in TestKeychainRoundTrip TestNativeBinaryKey TestSecretServiceConcurrentCreate TestLocalInstallation TestKeychainRecovery; do
        grep "^--- PASS: $name " "$HOME/test.log"
      done
    fi
    restart_test() {
      echo "Testing keyring stage $1"
      MS_TEST_KEY_STAGE="$1" /tmp/owner.test -test.v -test.run "^TestSecretServiceRestart$" > "$HOME/restart.log" || {
        cat "$HOME/restart.log"
        exit 1
      }
      grep "^--- PASS: TestSecretServiceRestart " "$HOME/restart.log"
      MS_TEST_KEY_STAGE="$1" /tmp/cli.test -test.v -test.run "^TestNativeHandoff$" > "$HOME/cli.log" || {
        cat "$HOME/cli.log"
        exit 1
      }
      grep "^--- PASS: TestNativeHandoff " "$HOME/cli.log"
      if [ "$1" = reopen ]; then
        for case_name in restore restore/unacknowledged restore/missing restore/wrong restore/damaged; do
          grep "^ *--- PASS: TestNativeHandoff/$case_name " "$HOME/cli.log"
        done
      fi
    }
    restart_test "$MS_TEST_KEY_STAGE"
    if [ "$MS_TEST_KEY_STAGE" = create ]; then
      gdbus call --session --dest org.freedesktop.secrets --object-path /org/freedesktop/secrets \
        --method org.freedesktop.Secret.Service.Lock "[objectpath \"/org/freedesktop/secrets/collection/login\"]" >/dev/null
      restart_test locked
    fi
  '
done
