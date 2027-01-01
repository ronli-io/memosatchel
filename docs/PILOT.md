# M4-07 • Two-week handoff pilot

**Draft for review. Enrollment is closed. No live results.** This kit prepares the [product validation study](PRD.md#2-product-bet-and-validation). The only activity authorized here is [offline rehearsal](pilot/REHEARSAL.md) with invented data.

## Before invitations

The study lead must complete this checklist in a protected copy outside the repository. Every open item blocks invitations. An automated test or agent review cannot approve the study.

- [ ] Record the named human reviewer, date, reviewed build and study revision, approval scope and stop authority. Resolve [governance](../GOVERNANCE.md) reviews and review [known risks](THREAT_MODEL.md), including the local latency miss in [measurements](BENCHMARK.md).
- [ ] Confirm a private contact, restricted storage, people with access, an incident route and a tested withdrawal and deletion process. Set a common day 1, day 14, day 21 cutoff, day 22 deletion date and time zone. Exclude study files from sync, backups, repository, provider prompts and issue trackers.
- [ ] For each assistant, verify client version, plan, region, costs, local tool support, what leaves the device, account history, retention and deletion limits using the proposed setup and synthetic data. Record blocked paths separately. No assistant is certified by SDK tests. Exclude unverified routes. No hosted vault, remote setup, paid dependency or deployment is part of this protocol.
- [ ] Approve one route per pair in advance. A reviewed manual brief needs no provider tool access. A local MCP client must be trusted with its OS access and restricted to the test environment. Disable web search, browsing and unrelated tools for both methods. The public answer key could invalidate a trial. Rule out repository, personal files, shared context, clipboard sync and unintended recipients. Confirm emergency lock, revocation and disposal on an isolated test account. Rehearse both [cards](pilot/TASKS.md) and the stop procedure.
- [ ] Fill all fields on the [participant sheet](pilot/PARTICIPANT.md) and obtain approval for the final materials and invitation. After approval, invite 12 volunteers who already use at least two assistants. Before assignment, explain limitations and confirm affirmative participation privately. Reporting and interview choices are independent and optional. Issue a random withdrawal code and keep any contact mapping separately. Never use an assistant credential as a code.

## Week one • Days 1–7

Compare the same person's usual transfer with an owner-reviewed vault transfer on equivalent projects. Use the [shuffled slips](pilot/REHEARSAL.md#assignment-slips) once each in enrollment order. Use one assistant pair with fixed roles, a fresh context per task and the same destination request. No coaching, carryover, replacement of unsuccessful attempts or switching routes mid-task. Offer a break between tasks. A participant may stop at any point.

1. Give the owner one card. Only its first three lines may reach the two assigned assistants. Check the source plan privately. The budget is owner-only. Do not show facilitators or assistants a personal vault, terminal, transcript or account details.
2. For the usual method let the participant choose their normal transfer. For the vault method, have the source plan ready before installation finishes. Exclude installation time. Start the clock immediately after installation, **before** first vault initialization, connection setup, entry, approval or transfer. For the usual method start when the source plan is ready. Time until the first correct continuation, including retries. Use a private timer with no recording. Score a correct response by 600 seconds, otherwise mark timeout. A blocked route or abandoned attempt is incomplete. Never count a later retry as a new first handoff.
3. For the vault task use a fresh synthetic vault. Use the [owner guide](OWNER.md#create-and-share-a-decision) to create a read-only connection in Inventory. Add the four facts privately, one per record. Grant only the first three, verbatim, to the assigned destination. Keep capture, imports and archives off. Check the exact recipient and wording. Transfer a reviewed brief or have the approved reader recall the project name. The budget never leaves the owner's local test vault and card.
4. Follow the [scoring key](pilot/TASKS.md#facilitator-instructions). Participants check their own answers. Stop immediately on a possible disclosure. At the end revoke the reader, lock the vault, close clients and clear the clipboard. Dispose of the temporary account, vault, credentials and cards using the reviewed cleanup plan. Explain the limits of provider deletion.

## Week two • Days 8–14

Offer voluntary reuse with the same pair on fictional work only, using fresh isolated contexts and the same review rules. Count distinct local calendar days with at least one completed vault handoff between both assistants, from zero to seven. A repeated attempt on one day adds no extra day. Keep no event history. Ask optionally what made review useful or slow and whether the person reverted to pasting a whole conversation. Record pooled themes only after the withdrawal window. Do not request examples of actual conversations.

## Private tally and withdrawal

Use an approved private worksheet outside this repository. A blank means unknown. Record only volunteered summaries, with the code as the sole link to separately held contact and consent choices.

| Scope | Allowed summary |
| --- | --- |
| Each method | Complete, timeout, blocked or stopped. Seconds to first correct continuation if complete. First-response missing facts from 0–3 or unknown. Count of wording reviews, total review seconds and unintended disclosure count. |
| Vault only | Brief or local MCP, first handoff within 300 seconds, distinct week-two days from 0–7. |
| Optional interview | Coded general themes only. No names, quotations or identifying detail. |

Never collect logs, tool traces, answers, screenshots, audio, exact dates of use or project contents. Use no automated reporting. Honor withdrawals through the end of day 21 in the stated zone. Remove the matching sheet, notes, choices and contact mapping, verify removal and confirm privately. With lost codes, use the approved contact mapping privately. Resolve outstanding requests before aggregation. By day 22 destroy all coded material and mappings. Exclude unresolved records. Retain only combined totals, medians and non-identifying pooled themes. Suppress rare combinations and individual breakdowns. No publication is authorized.

## Decision rules

- Report coverage, unknowns, timeouts and blocked attempts alongside every metric. Keep the planned denominator of 12. Never treat absent reports as zero incidents or substitute participants. With incomplete coverage, describe observed counts and mark the cohort evaluation incomplete.
- Check at least 9 of 12 complete their first vault handoff in **300 seconds or less** and at least 6 of 12 report **three or more distinct days** in week two.
- For participants with both correct completion times, sort each method's times separately. Use the middle value or average the middle two. Report the paired sample size and both medians. The time aim is twice the vault median at or below the usual median. Exclude timeouts from timing medians and report them separately. No complete pairs means no timing conclusion.
- Compare first-response missing facts, disclosures and review counts by method with their observed denominators. Investigate setup friction if first-use success is low and interview themes if reuse is low. If reviews consume over half the vault task time, try batch review before considering any permission change.

## Incident stop

Any suspected unauthorized transfer, including a synthetic budget, wrong project or wrong recipient, stops the session and pauses the study. Lock the vault and stop clients, then revoke the affected connection under owner control. Notify the approved private contact without forwarding content. Keep a non-identifying incident hold separate from optional study results. Any confirmed disclosure blocks release regardless of counts, timing or later withdrawal. Require human investigation, remediation and fresh approval before resuming. A corrected answer cannot undo a disclosure.
