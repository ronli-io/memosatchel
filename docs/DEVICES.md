# One encrypted vault across devices

**Experimental, synthetic data only.** This is the first remote option for people with a trusted, reachable computer. Keep one SQLCipher vault on that host. Use another Mac or a compatible assistant that launches a local MCP stdio process to search and propose changes over SSH. All approvals, classification decisions and encryption keys stay on the host. Each device has its own SSH credential. No MemoSatchel cloud account or new server installation.

**Availability matters.** The host must be awake, reachable, running MemoSatchel and unlocked. The desktop locks after five minutes of inactivity, including while only a remote device is active. For a supervised longer test use the [owner terminal](OWNER.md) instead. Never disable screen security or leave an unlocked account unattended. The app has no offline replica. A disconnected client cannot fetch updates. A host administrator or an assistant receiving a result can see plaintext. Earlier results can be retained.

## Try the encrypted flow without a remote machine

Use the prepared checkout from the [desktop guide](DESKTOP.md). Leave SSH services and your personal settings alone.

```sh
. scripts/env.sh
go test -v -count=1 -run '^TestDeviceHandoff$' ./cmd/memosatchel
```

Check for a **PASS** for TestDeviceHandoff, not a skip. This runs the system OpenSSH client on anonymous pipes to a test-only SSH peer with temporary keys. It uses two MCP sessions, a real encrypted vault, separate client rights, owner approval, update, grant withdrawal, fresh sharing and revocation. It also checks a mismatched host key. It does not exercise sshd, a physical network, external models or the Keychain.

## Before pairing

After independent security review, ask the host administrator to use a disposable account on an already approved private network. This procedure assumes a working, hardened OpenSSH service on port 22. No listener is installed or enabled. Do not open a public port, disable host verification or give an assistant general shell access. If the prerequisites are unavailable, use the offline test above.

- Use a dedicated non-administrator host account, a trusted login shell and startup files, no custom accepted environment variables or user environment overrides and no other login path for the device key. Verify that server policy enforces the per-key forced command and restrictions and that startup files produce no output. Review [OpenSSH authorized key options](https://man.openbsd.org/sshd.8#AUTHORIZED_KEYS_FILE_FORMAT).
- Generate one new Ed25519 identity for each device and assistant on its own client machine. Use a trusted private directory. The client profile uses noninteractive public-key authentication without an agent. A key needing an interactive passphrase will fail. Protect unattended identities as credentials. Do not reuse personal SSH identities or store them in this repository. Never give a private key to an assistant, another host or a chat.
- Exchange only the device public key and the host public key via trusted channels. Independently verify both fingerprints. Keep a dedicated known_hosts file with one exact host name and the verified host key. A scan by itself does not establish trust. Check [OpenSSH host verification](https://man.openbsd.org/ssh_config.5#StrictHostKeyChecking).
- Use literal absolute paths with simple ASCII names. Spaces are supported. No shell expansion is needed in the app. The device needs system OpenSSH at `/usr/bin/ssh`. Use separate local accounts or equivalent isolation if an assistant can read other identities on the same machine.

## On the host

1. Use the [saved Mac vault](DESKTOP.md#saved-vault-on-an-isolated-account). In **Connections**, create a dedicated connection per device or assistant in Inventory. Give Planner proposal access. Give Builder read access plus proposals only if it should suggest updates. Each new connection starts with no shared records.
2. Choose **Pair device**, enter the verified single-line public key starting with `ssh-ed25519` and preview the result. This makes no system changes. The line contains the host helper path, vault path, connection ID, credential fingerprint and device public key. Treat it as private configuration.
3. Have the administrator review and install the **entire generated line** in the test account’s authorized_keys. Keep the restriction prefix, command, quoting and key on one line. Never append a second unrestricted copy of the public key. A wrong path, moved bundle or replaced credential requires a new review. Never allow other users to replace the executable or its parent directories.

The CLI alternative uses a trusted absolute executable and an already running owner session. The example assumes a dedicated public key file. Review output privately.

```sh
bin/memosatchel device-pair "$HOME/.ms-demo" Builder "$HOME/pairing/Builder.pub"
```

## On the second device

1. On the Mac welcome screen choose **Use a remote vault**. Enter the verified host, test account, absolute identity file path and dedicated known_hosts path. No password or key contents go into the form. **Use this profile** prepares the settings locally. Search or submit to contact the host.
2. For a compatible assistant, use its own dedicated profile and expand **MCP configuration**. Review and add the generated entry to the trusted client’s local MCP settings. The generated JSON uses the common mcpServers format. Exact settings vary by client. Never paste it into chat. No external assistant has been certified.
3. Ask Planner to propose “Transfer stock in one transaction. Keep supplier pricing private.” In the host inbox refresh and approve privately. In Memories share “Transfer stock in one transaction” with Builder. In a fresh Builder session search for “transfer” and then “pricing”. Only the first should find the shared version.
4. Select **Propose an update** in the remote app or use memory_propose with target_id and expected_revision in a client with both permissions. On the host inspect the full existing private text and the proposed replacement before approving. Approval replaces the private record and removes prior grants. Share fresh wording explicitly. Repeat the search from a different session.
5. A timed-out proposal may already be pending. Inspect the inbox before resubmitting. Close the remote view when finished. Closing clears the view but cannot cancel delivery of an in-flight action.

The client-side CLI can generate the same settings without reading key files or opening a connection. Replace the example host and paths. The generated profile requires no MemoSatchel installation on a stdio-capable assistant device once configured.

```sh
bin/memosatchel device-client vault.example fixture "$HOME/pairing/Builder" "$HOME/pairing/known_hosts"
```

## Disconnect and test

Revoke the connection in MemoSatchel first. Check that an existing session loses access and a fresh one fails. Have the administrator remove the restricted line, close active SSH sessions and retire the dedicated key. Removing a key alone does not terminate an active connection. The host does not maintain a registry of installed SSH keys. Never share a connection across independently revocable clients.

Verify denial for an unknown host key, unrelated device key, unapproved memory, stale edit and locked or sleeping host. Check that no shell, terminal or forwarding is available to the restricted key. Confirm that the host and client log settings exclude memory content and credentials. Record only sanitized pass/fail evidence, client versions and limitations. Keep managed storage, unattended hosting, automated classification, multi-writer replicas and direct cloud HTTP connectors out of this release.
