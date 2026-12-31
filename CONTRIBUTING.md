# Contributing

Read [conduct](CODE_OF_CONDUCT.md) and [security reporting](SECURITY.md). Discuss changes to protocol, retention or trust boundaries in a short design proposal. Use a focused branch and one reviewable change per pull request. Suggested commits include `feat(vault): enforce revision grants` and `test(mcp): cover revoked access`.

Start from an acceptance case in [the plan](docs/PLAN.md). Add a failing test, implement, refactor and document the result. Use synthetic data exclusively. Follow the checks in [AGENTS.md](AGENTS.md), including the same quality gates for human and AI-authored patches. Document dependency origins, licensing and supported platforms. Include migration and rollback notes for persistent changes.

Run `python3 scripts/check_repo.py` from the repository root. Source `scripts/env.sh` on macOS and run the [Go checks](README.md#development-and-evidence). Include exact commands, outcomes and skipped checks in the PR. Submit only work you are authorized to contribute under the [project license](LICENSE). Disclose material generated contributions and verify them yourself.
