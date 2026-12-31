# Offline transparency rehearsal

M3-04 and M3-05 exercise the [deployment policy](TRANSPARENCY.md) using fixed synthetic inputs. No GitHub credentials, production signing keys, remote systems or network requests are needed. The exercise never rolls out software.

## Run and inspect

After [building the CLI](../README.md), run from the repository root.

```sh
root=$(mktemp -d)
bin/memosatchel rehearse "$root/ledger"
bin/memosatchel verify "$root/ledger"
```

A zero exit code indicates success. Choose a new destination each time. An existing directory is never reused. Treat any directory left after an error as incomplete. Verify before opening `index.html` locally. Keep the generated directory unmodified. Even an extra file causes verification to fail. The historical source anchors link to GitHub when clicked. All timeline, evidence and manifest links are local.

Use the environment lists to jump to individual attempts. In the simulated production timeline, an initial deployment succeeds, a canary leaves mixed versions and an emergency rollback returns the inventory to v1. The rollback start links back to the partial canary. A failed staging attempt, a cancelled preview and two rejected staging promotions remain visible. The simulated observations run at five-minute intervals. At 09:10 UTC an unknown digest causes a mismatch. The final check at 09:15 agrees with the intended release. The snapshot marks this observation stale at 09:25. This fixed clock does not monitor infrastructure.

## Evidence and checks

- `v1` and `v2` reference real historical repository revisions. The tiny artifacts, component inventories and provenance documents are synthetic. The workflow reference is an expected fixture value. It does not assert that a workflow built these files.
- Each signed manifest binds a repository, workflow, ref, full source commit, version and SHA-256 digests of the artifact, inventory and provenance. Verification uses the expected fixture identities from the application. A missing signature or substituted artifact blocks simulated promotion and emits a fixed failure category. The attempted bytes stay private.
- Ordinary attempts require a successfully written signed start before execution. The emergency fixture simulates a publication outage. It first saves the signed start in `queue.json` and then reconciles it into the timeline after simulated recovery. The queue copy remains for inspection.
- Each `eNN.json` file records a signed, allowlisted event. `checkpoint.json` signs a map of filenames to SHA-256 digests for every other expected file. The verifier recomputes the fixed sequence and dashboard and compares exact serialized bytes, rejecting changed, reordered, omitted or unexpected fields. Use the same build to verify its rehearsal.
- A fresh Ed25519 key signs the exercise. Only the public key is written. The included key proves internal consistency only. An attacker could replace the entire bundle and key with another valid rehearsal. The local checkpoint and queue share the same trust boundary as the timeline.

## Remaining operational gates

An official rollout still needs independent human review, protected source and environments, real immutable build outputs and attestations, independent signing and deployment identities, public publication and monitoring, a separately controlled emergency queue and checkpoint mirror, verified recovery deadlines and a logged-out verification exercise. See [PRD section 10](PRD.md#10-open-source-and-deployment-transparency). The legacy `history` command remains a separate M1 fixture.
