# Private offline installation on macOS

This local exercise packages a trusted build for another owner-controlled directory or matching Apple Silicon Mac. Use synthetic data. The target needs macOS, an available login Keychain for persistent vaults and a compatible OS version. Use the same OS build for verification. The target does not need Homebrew, Go, Python or a downloaded module cache.

For the native app and bundled helper, follow the [desktop build and acceptance steps](DESKTOP.md). The following steps package the CLI alone.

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

## Isolated Linux checks

On a trusted development machine with Git, Bash, Python 3.10+ and Docker for Linux containers, run `bash scripts/linux_test.sh` from the repository root. Check Docker disk space first. The script tests committed HEAD only. Image preparation downloads a pinned Go base image, Debian packages, checksum-verified SQLCipher source and locked Go modules. Allow space for image layers and build cache. The script never prunes Docker data.

Only the build has external networking. The non-root test container receives selected source files via stdin, with no host mounts, no capabilities, a read-only root and a 3 GiB temporary build area. It checks for loopback-only interfaces and absent IPv4 and IPv6 routes using numeric documentation addresses before running the two-client handoff. Loopback remains available to local OAuth tests. This exercise cannot detect every attempted network operation or prove remote isolation.

A separate empty 16 MiB tmpfs receives the encrypted fixture and a bounded filler. The test requires a kernel ENOSPC response before exercising migration with zero and 128 KiB free. It verifies the locked state, denied reads, intact schema 7 grants and successful retry and restart. Never point fault tests at host storage. The container exits after vet, normal and race tests and the synthetic benchmark. The default build rejects persistent key operations. A separate [experimental tagged build](LINUX.md) tests key persistence and recovery with private D-Bus sessions and two disposable GNOME login keyrings inside the same disconnected container. Two additional 4 MiB tmpfs mounts hold synthetic backup archives and identities separately. Never substitute host mounts.

## Hosted clipboard check

The disposable GitHub-hosted macOS job explicitly enables TestHostedClipboard. It overwrites the general pasteboard with synthetic content, copies an approved UTF-8 brief through the owner command and compares pasted bytes. After withdrawal the marker must remain unchanged. The test skips by default. Never enable it on a personal machine. This check does not cover clipboard history, sync or Keychain storage.

## Compare two search implementations

Use a trusted checkout with both revisions available, Python 3.10+, Bash, Git and Docker. The candidate is committed HEAD. The baseline replaces **only** `internal/app/search.go` inside the disposable container after the candidate build and tests. The historical file must compile with the current tree. Review it before use. An ancestor relationship alone does not establish trust.

For the change in PR #13, use the following from a checkout that contains this harness and still has the corresponding candidate query.

```sh
MS_SEARCH_BASE=$(git rev-parse --verify 8faf2d5^{commit}) || exit 1
MS_SEARCH_BASE="$MS_SEARCH_BASE" bash scripts/linux_test.sh
```

The ordinary Linux job applies [single-run validation](BENCHMARK.md#single-run-validation) outside the container. Malformed or incomplete reports fail the job. Host-dependent target misses remain visible in the log.

Alternatively run the **Repository checks** workflow manually on a trusted candidate branch and supply the full ancestor commit ID in `search_base`. Only this opt-in mode requests full history. Missing, abbreviated, unrelated or unchanged search baselines fail validation when a nonempty ID is supplied. Omitting the input runs the usual single benchmark.

The script builds both executables with one toolchain and alternates baseline, candidate, candidate, baseline. Each trial starts new fixtures. Context lines label the build and each completed trial. They report a fixed CPU family label, visible system memory in MiB and cgroup v2 quota and throttling counters where readable. Missing values appear as unknown. Counters are cumulative within the container. The paired timing report is buffered until validation completes. Discard any failed job.

The [paired measurements](BENCHMARK.md#paired-linux-recall) include both raw trial files. Reproduce their comparisons offline from the repository root.

```sh
python3 scripts/compare_bench.py < docs/benchmarks/linux-paired-push.txt
python3 scripts/compare_bench.py < docs/benchmarks/linux-paired-pr.txt
```
