# Evidence needed before wider use

Keep the [local alpha](../README.md) on synthetic records. Record each decision against an exact build, date, environment and reviewer. Keep study records, infrastructure details, private contacts and secrets outside Git. A passing build grants no deployment or enrollment authority.

## First release

- [ ] Complete [desktop owner review and manual acceptance](DESKTOP.md#before-anyone-relies-on-this) for the exact candidate. Keep testing synthetic. No hosting or managed access is required for the first local release.

- [ ] Review the [device transport](adr/0017-device-stdio.md) and [two-device checklist](DEVICES.md) on a disposable host. Verify restricted keys, independently pinned host trust, account isolation, server policy, locked denial and real client behavior. No SSH listener is installed by MemoSatchel.

## Local validation

- [ ] Repeat the [mixed workload](BENCHMARK.md) on a documented four-core, 8 GB SSD machine. Record cold starts, raw percentiles, errors and workload deviations at one and eight workers.
- [ ] Rehearse [offline installation](OFFLINE.md) on a separate clean Mac. On an explicitly authorized isolated account, verify Keychain creation, restart, backup recovery and cleanup for the candidate build.
- [ ] Verify each proposed assistant version, plan and region using synthetic data. Check discovery, permissions, approved wording, lock and revocation. Record which content leaves the device and what the provider retains.
- [ ] Verify hard storage failures and power-loss behavior on disposable dedicated equipment. Preserve journals. Never fill an owner disk.
- [ ] Obtain independent human review for [Linux key custody](adr/0015-linux-keyring.md). Verify a disposable GNOME desktop login, a locked collection, cross-login persistence, recovery from independent physical storage and cleanup before broader Linux use.
- [ ] Before publication check the [governance controls](../GOVERNANCE.md), dependency notices, security contact, release identity and review evidence. A merged PR alone does not document independent approval.

## M3-06 owner-hosted beta

- [ ] Obtain independent human security review of the intended build and configuration. Require separate permission for deployment. Confirm owner-controlled TLS, consent, scope limits, disconnect, grant withdrawal and denial of all owner operations through real clients.
- [ ] Demonstrate always-on access without the owner's other devices, measure remote latency and verify outbound isolation on the target host. A local disconnected namespace cannot establish provider behavior or rule out attempted traffic.
- [ ] Execute [release acceptance](PRD.md#release-acceptance) in the approved environment. Verify public source, provenance, SBOM, immutable digests, signed history, independent inventory and mirrored checkpoints. Exercise refusal, failed and partial rollouts, cancellation, rollback, mismatch and stale status. Retain only sanitized evidence.

## M4-07 pilot

- [ ] Complete the private [pre-invitation checklist](PILOT.md#before-invitations) including human approval, incident handling, withdrawal, deletion and approved assistant routes.
- [ ] With consent run the two-week study with 12 volunteers. Apply the predefined measures, report limitations and complete deletion on schedule. Keep participant records out of CI.

## M5 managed evaluation

- [ ] Evaluate the [confidentiality requirements](PRD.md#11-managed-confidentiality-gate) on actual hardware. Verify the client path, measured software, key release, TLS termination, recovery and update authority. Cover changed workloads, stale evidence, debug mode and wrong recipients.
- [ ] Measure availability with owner devices asleep and actual operating cost. Document metadata exposure, hardware trust and unresolved risks. Keep the managed route experimental until evidenced and reviewed.
