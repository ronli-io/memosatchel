# MemoSatchel

**Switch assistants. Keep your context.**

MemoSatchel is an open-source project for sharing selected memories across AI assistants through the Model Context Protocol (MCP). You decide which project, which assistant and which words can leave your vault.

> **Pre-alpha · Design and contributor kit.** There is no runnable server or hosted service in this revision. Use synthetic data during development. Provider support and latency targets are unverified.

## What a handoff should feel like

You agree with a planning assistant that a stock transfer must update both warehouses atomically. You approve that one sentence for a coding assistant. When the coding assistant requests transfer rules, it receives the decision. The original conversation and a private pricing note stay in the vault. Correct the rule and the old wording stops appearing on the next lookup.

| Planned capability | How we will verify it |
| --- | --- |
| Selective recall | Exercise two connections with different grants against one encrypted vault. |
| Fast local search | Publish repeatable latency results against 10,000 synthetic memories. |
| Portable history | Test export, recovery and import with permissions reset. |
| Transparent deployments | Link every official rollout and rollback to its source and artifact digest. |

## Start here

- **Users** can read the [product requirements](docs/PRD.md) for supported workflows, intended integrations and privacy limits.
- **Contributors** can follow [the contribution guide](CONTRIBUTING.md) and [delivery plan](docs/PLAN.md).
- **Coding agents** should start with [AGENTS.md](AGENTS.md) and the [first assignment](CODEX_START_HERE.md).
- **Security researchers** should use the [private disclosure process](SECURITY.md).

With Python 3.10+ installed, check this documentation checkout from the repository root.

```sh
python3 scripts/check_repo.py
```

This validates the project kit offline. Installation instructions and a tested local demo will accompany the first implementation.

## Trust boundaries

A cloud assistant can read everything it receives. Running an MCP adapter locally does not make a remote model private. A third-party assistant may skip tool calls. A reviewed brief is the manual fallback. Deleting a memory cannot retract an earlier disclosure.

The local build is designed to work without an account, telemetry or paid inference. An owner-hosted remote server and a managed service are separate future milestones. See the [security model](docs/THREAT_MODEL.md) and [release policy](docs/TRANSPARENCY.md).

## Community

See [governance](GOVERNANCE.md), [conduct](CODE_OF_CONDUCT.md) and the [changelog](CHANGELOG.md). Feedback on reproducible cross-assistant workflows is especially welcome. Use fictional examples in public discussions.

## License

[GNU Affero General Public License version 3 only](LICENSE) (AGPL-3.0-only).
