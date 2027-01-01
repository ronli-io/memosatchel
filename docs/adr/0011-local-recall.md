# ADR 0011 • Local question expansion

2027-01-01 • Proposed for human review

The existing Inventory evaluation missed seven of 100 questions. Some use familiar alternatives to approved wording, such as moving inventory instead of transferring stock. Test a deterministic combination of keyword search and English concept matching before adding a model, embeddings or a second index.

Keep the literal query first. On zero authorized non-pin matches for a recognized question, try one additional FTS5 query with a fixed [vocabulary](../../internal/domain/concepts.go). Require all remaining terms, allowing alternatives within each group. Cap expansion at eight terms with three alternatives each. Quote every term. Unknown words stay required. Avoid mixing weaker hits into an existing result set. The first pass still prioritizes exact approved labels. Rank fallback matches by FTS relevance, pin and ID.

Both passes run under the same vault lock, authorization, transaction, recipient index and grant checks. Resume pins are selected separately. Recheck expiry before bounding the response. Neither the vocabulary nor the search plan persists vault content. No client flag, model service, telemetry, dependency or migration is needed. Rolling back the code restores literal behavior on schema 7.

This trades limited paraphrase coverage and occasional ambiguous matches for predictable local cost. A literal hit can still hide a relevant alternative. The vocabulary was informed by the fixture, so the gain does not predict pilot performance. Review accuracy and timing on independent fixtures before considering wider expansion.
