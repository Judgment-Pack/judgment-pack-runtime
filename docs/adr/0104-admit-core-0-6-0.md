---
status: accepted
date: 2026-12-21
deciders: maintainer
---

# Admit Core 0.6.0, base profile, on Core 0.5.0's rules

## Context and problem statement

The Spec released Core `0.6.0` (tag `v0.6.0`, commit `5c2367280813763a8ca7731c57b3ca8b23b6f7d7`).
Its release note (`releases/v0.6.0.md`) says Core's rules are `0.5.0`'s: no carrier, structural,
semantic or evaluation rule differs, a `0.5.0` pack whose selector alone is changed keeps every
verdict and disposition (Core §11), and the selector moves because the companion texts changed (the
dialect formats `4.0.0` and `4.1.0`, and a workflow stage that names them). Readers refuse the
other's selector by exact match. Until this runtime reads `0.6.0`, a pack that declares it is refused
as an unsupported version.

Material-decision impact: public-surface.

## Decision drivers

- Read exactly what the release defines, and invent no support a companion does not give.
- No byte of the result for a `0.5.0`, `0.3.0`, `0.2.0-draft` or `0.1.0-draft` pack changes.
- State a Core version's rules once, in the predicates every surface asks.

## Considered options

- Treat `0.6.0` as a copy of the `0.5.0` code paths, each with its own version comparison.
- Bundle `0.6.0`, and let the one predicate that says a version carries `0.5.0`'s rules say so for
  `0.6.0`.

## Decision outcome

Chosen option: the second.

- **Bundle.** `internal/artifacts/jps/0.6.0` is vendored from the tag with its own lock (420 files),
  by `tools/sync-spec-artifacts`. The `0.5.0` bundle is untouched.
- **Rules.** `result.HasCore050Rules` (and `HasCore030Rules`, which it implies) answer true for
  `0.6.0`. Validation, `spec test-conformance`, evaluation and `evaluate-corpus`, `compare`,
  `packs test`, the project walk, fact advice, pack-design analysis, `registry check-pack`, the
  dialect check, the pack view, the filtered view and the diff, and the MCP tools that reach them
  read a `0.6.0` pack as they read a `0.5.0` one, as its evaluation form (§8.5). The contract a
  `0.6.0` pack selects is its own exact `0.6.0`, the one runtime discovery lists, and a mixed
  `0.5.0`/`0.6.0` comparison is refused as any mixed-contract comparison is.
- **Refused as for 0.5.0.** Every graph command that reads node packs and the policy check refuse a
  `0.6.0` pack with `JPS-SURFACE-SPEC-VERSION-UNSUPPORTED`, for the reason they refuse `0.5.0`: the
  companions are written against `0.3.0`, and the release changes nothing for them.
- **Annotation vocabulary.** The vocabulary `1.0.0` applies to Core `0.5.0` alone (the Spec's text;
  specification issue 344 asks whether it extends). `packs validate` and `sdk.Pack.CheckVocabulary`
  report a `0.6.0` pack not checked, for its specVersion, as they report `0.3.0`. Extending the check
  waits for the Spec.
- **Not read.** A selector that is not `0.6.0` is still refused with the existing diagnostic:
  `0.6.1` is the Spec's distribution tag of a patch release, not a selector, and `0.7.0` is not
  released.
- **Evidence.** The `0.6.0` corpora (369 conformance cases and 5 advisory cases; 103 evaluation
  rows) run as `0.5.0`'s do. No conformance claim is made for `0.6.0`.

### Consequences

- Good, because a pack moves to `0.6.0` by changing its selector, and the results stay as they were.
- Good, because a later Core version that changes a rule must say so in the predicates, not in a
  scatter of comparisons.
- Bad, because the graph and policy refusals now cover two versions until their companions move.
