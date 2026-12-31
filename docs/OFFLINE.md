# Private offline installation on macOS

This local exercise packages a trusted build for another owner-controlled directory or matching Apple Silicon Mac. Use synthetic data. The target needs macOS, an available login Keychain for persistent vaults and a compatible OS version. Use the same OS build for verification. The target does not need Homebrew, Go, Python or a downloaded module cache.

## Prepare on the build Mac

Follow the [build instructions](../README.md) from the checkout root. Use Python 3.10+ and the Xcode command line tools. Choose a fresh output path. Keep all vault directories outside the package.

```sh
. scripts/env.sh
go build -o bin/memosatchel ./cmd/memosatchel
bash scripts/offline_test.sh
bash scripts/offline.sh "$HOME/MemoSatchel-local"
```

The packager inspects Mach-O dependencies, copies SQLCipher and any linked Homebrew OpenSSL crypto and SQLite libraries, switches their load paths to sibling files, applies ad hoc signatures and verifies those signatures and load paths. Messages about replacing invalidated signatures are expected during rewriting. Unknown non-system links stop packaging. Discard any partial directory after a failure. Rebuild after security updates to the native libraries.

The smoke test uses a temporary package, verifies refusal to overwrite an existing directory, moves it to a path containing a space, verifies checksums and runs the synthetic history command with an empty home and system-only PATH. This checks relocation on the build Mac. A separate machine and enforced network isolation require distinct testing.

## Install without a network

Transfer the whole directory using trusted offline media. Keep the directory private and writable only by its owner. On the target, copy it into a **new** path, then verify it from inside that directory. Replace the media path with your own.

```sh
umask 077
mkdir "$HOME/MemoSatchel-local" &&
  cp -R /Volumes/Transfer/MemoSatchel-local/. "$HOME/MemoSatchel-local/"
cd "$HOME/MemoSatchel-local"
shasum -a 256 -c SHA256SUMS
```

Stop if any check fails. A checksum file traveling with a bundle detects accidental corruption. Ad hoc signatures do not establish publisher identity. Use only a build you can authenticate independently. Do not bypass platform security prompts or distribute this private package as a release.

```sh
./memosatchel history > "$HOME/ms-history.html"
./memosatchel init "$HOME/.ms-offline"
./memosatchel owner "$HOME/.ms-offline"
```

Use a fresh vault path. Type `unlock` in the owner terminal. For local MCP clients, point the executable at the absolute path of the installed `memosatchel` file and use the absolute path of the new vault. See the [local walkthrough](../README.md) for commands. Run `quit` before removing a test installation. The vault, Keychain item and manually copied data live separately. Follow the README cleanup instructions only for disposable fixtures.
