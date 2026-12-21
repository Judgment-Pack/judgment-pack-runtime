# Evaluator-conformance claim

This file is the whole of this runtime's conformance claim. No other file, command, payload, or
sentence in this repository makes one, and no other form of claim is definable: Judgment Pack
Specification Core §3.4.1 permits exactly one, and forbids every other.

Every other surface is **reference-only**: the CLI help, the MCP tool descriptions and rendered
prompts, the `conformanceClaimReference` member of every evaluation payload, the draft-RFC prototype
note, the README, the architecture notes, the CHANGELOG entry for this change, and the decision record
itself. Each says where the claim is — this file — and states no part of it. That is deliberate rather
than terse: §3.4.1 fixes the entire form a claim may take, so a surface that named the class and the
version while omitting the corpus version, the results, and the every-row statement would be making the
partial claim §3.4.1 forbids. The rule is enforced rather than intended: a test walks those surfaces,
the maintained prose, and the rendered prompts, and fails on a denial, on a claiming sentence, or on any
statement that assembles the class, the exact version, and the corpus version or its results together
(`internal/cli/app_test.go`). Two dated records are outside that walk and say so on their face:
[ADR-0007](docs/adr/0007-experimental-evaluator.md) and
[ADR-0010](docs/adr/0010-evaluator-aligned-to-core-0.2.0-draft.md) recorded, accurately for the posture
each recorded, that nothing was claimed; released CHANGELOG sections are dated the same way. Neither is
a statement about this claim, and neither is edited to match it.

Decision record: [ADR-0011](docs/adr/0011-first-evaluator-conformance-claim.md).

## The claim

`jpack` claims **evaluator conformance** as JPS Core `0.2.0-draft` §3.4 defines that class,
against Core **`0.2.0-draft`** — the exact `specVersion` — and against the evaluation corpus published
for that version, whose `suiteVersion` is **`0.2.0-draft`**.

This runtime has run that corpus for that exact `specVersion`. The result obtained: **all twenty rows
passed** — every row's disposition matched the row's expectation compared as §8.3 defines the
comparison, byte for byte after RFC 8785 canonicalization of both sides. **Every row of `suiteVersion`
`0.2.0-draft` passed.** No row was excluded, and no project-issued erratum is cited because none
applies: the corpus's own `errata.md` records no erratum for this `suiteVersion`, so "every row" means
every row.

The claim is **effective as of the commit that merges this file to `main`**, and **builds from that
activating commit and its descendants carry it until it is withdrawn or replaced — here, in this
file.** Persistence is not unconditional inheritance: a descendant commit that edits this file
withdraws or replaces the claim for every build from that commit onward, so what any build carries is
what this file says at the commit it was built from. There is one activation point and no second one:
§3.4.1 attaches a claim to an implementation and an exact `specVersion`, and requires no tag, no
release, and no publication step, so the source that satisfies the class is the thing that claims — a
development build from this history makes the same claim its released artifacts do, which is why every
such build emits the same reference to this file. Anyone can reproduce its evidence offline:

```bash
jpack experimental evaluate-corpus --spec-version 0.2.0-draft --format json
```

The claim applies to **conforming Core-class inputs reaching this runtime's one shared evaluator**
for that contract through the twelve surfaces that reach it — `experimental evaluate`,
`experimental evaluate-corpus`,
`packs test`, `experimental graph evaluate`, `experimental graph test`, `experimental compare`,
`experimental revalidate`, the in-process Go API `sdk.Pack.Evaluate`, and the
`experimental_evaluate`, `experimental_test_packs`, `experimental_test_cases` and `experimental_test_graphs` MCP tools — and
**not to draft-RFC prototype
inputs**, which this class does
not define at all and which the last exclusion below states. One evaluator sits behind all twelve, so a
surface selects what reaches it rather than carrying a claim of its own: the project and graph
surfaces choose which packs and inputs reach the evaluator, and the dispositions they report as
evaluated — a row's actual disposition, a node's, a composite's echoed headline, either side of a
comparison — are that evaluator's; a row's expected disposition is the project's own authored expectation, which no
evaluator produced, and a revalidation's baseline is what the runtime that took it gave, which may be another
version of this runtime; only the results that revalidation compares it with are this evaluator's. Inputs covered by this claim declare `specVersion` `0.2.0-draft`. The runtime also
implements an explicitly selected Core `0.3.0` contract; implementation support
and the version scope of this claim are separate facts. The `experimental` namespace
names the **stability** of that surface — it may change or be removed without a compatibility promise —
and has never meant, and no longer says, that no claim is made. The limits the claim is made under are
the documented ones below; §10 leaves an implementation to define its own limits, so a caller that
configures a lower one has selected a documented limit of its own, and an input above either
implementation's limit is outside the portable claim in the first place.

## Evaluator-using advisory surfaces outside the claim's version scope

The two evaluator-using advisory surfaces outside that version claim are
`experimental analyze-pack` and `experimental_analyze_pack`. Both call the shared
finite-domain analyzer, which admits and evaluates only Core `0.3.0` base packs and
Core `0.5.0` base packs, the latter as their evaluation form (Core §8.5), the root the
evaluator's own admission makes. They therefore accept no input under the `0.2.0-draft` claim above and are separate
from its twelve-surface enumeration. They run the real evaluator for optional
Draft RFC 0027 authoring advice; they are not static-only comparability checks.
Their reports do not change the recorded claim or extend its version scope.

`internal/cli/conformance_enumeration_test.go` inventories these two constructor
sites separately, holds their direct analyzer wiring, explicit Core `0.3.0` and `0.5.0`
selection and the analyzer's single read of the admission's evaluation form, and continues to reject unaccounted evaluator constructors. Static
fact-advice constructor sites retain their independent admission/comparability
only guard. Moving or adding a surface, rewiring advice to another evaluation
path, or widening the analyzer's supported contract requires reviewing both this
inventory and those guards.

`registry check-pack` constructs the evaluator only to admit a pack and read its evaluation form,
which it checks against a facts contract (ADR-0095). It evaluates nothing and decides no outcome,
so it is neither one of the twelve surfaces nor an advisory surface, and its report does not
change the recorded claim. The same test holds its constructor chained to that admission and to
one read of the form, and refuses a deciding call in its file.

## The limits this class requires (§10)

§10 requires an implementation claiming this class to define and document at least its collection-size
and evaluation-work limits, and makes reaching one of them during an evaluation the
`resource-exhaustion` error of §8.4 rather than a disposition. Both are defined and enforced:

- **Evaluation-work limit: 20,971,520 work units per evaluation** (`DefaultCoreWorkLimit`,
  configurable per evaluation). A unit is one visited condition node, one §8 iteration over an
  authored evidence requirement, exception, or rule, one step of a pointer resolution, or one byte of
  a path, a member name, or a scalar token a comparison reads. Reaching it is `resource-exhaustion` in
  the `evaluation` phase, with no disposition and no partial state. The draft-RFC opt-in has its own,
  smaller budget of 100,000 units.

  The number is derived in code from the carrier's byte cap rather than chosen: it is exactly twice
  10 MiB, the per-document byte cap every admitted input passes, and `limits.go` computes it from that
  constant so the two cannot drift. That ratio is an **arithmetic fact about two numbers**, and nothing
  more: **it gives no guarantee about any whole evaluation**, and none is stated here. Two reasons, both
  structural: three documents may be admitted rather than two — the pack, the facts document, and an
  optional evidence-availability document — each under the same cap; and a work unit is charged per
  *use* rather than once per admitted byte, since the bytes of a pointer and of a selected value are
  charged again every time a condition reads them, with §8's fixed per-node and per-iteration charges
  on top. An earlier statement of this claim inferred from the ratio that "one full read of every
  admitted byte always fits", and that a single maximal cross-document comparison therefore sits
  exactly at the boundary; **both are withdrawn** — the premise bounds nothing under that charge model,
  and neither statement was exercised against an admitted input through the accounting path
  ([ADR-0011](docs/adr/0011-first-evaluator-conformance-claim.md) records the correction). What the
  limit refuses in practice is amplification — the same large selected value re-read once per candidate
  or once per condition — and this runtime does not claim that only amplification is refused. Reaching
  it is `resource-exhaustion` and §10 permits that: the limit is documented, it is not portable, and an
  input above it is outside the portable claim.
- **Collection-size limit: 250,000 members** — the carrier's parsed-node cap, which every input is
  admitted under, so no admitted document contains a larger collection and every collection this
  evaluator traverses comes from an admitted document. Because the bound is enforced while *admitting*
  an input, §10's own phase split makes reaching it `malformed-input` in the `preflight` phase: §2.1
  refuses such a document whole rather than processing part of it. That is stricter than an
  evaluation-phase check of the same bound, not weaker, and it is why this runtime states the
  determination instead of adding a second mechanism that could only report what the preflight has
  already refused.

Neither limit is portable, and §10 says so: two conforming implementations may define different
limits, and an input above either one is outside the portable claim. Both are stated in full in
[README.md](README.md#the-two-10-limits-of-the-claimed-class) and in `internal/evaluation/limits.go`.

## What this claim asserts

That this implementation satisfies **every** requirement of §§7–10 — the semantics of §§7–8, the §8.3
portable disposition, the §8.4 error classes and their fixed precedence, and the documented limits
above — for every input admitted under that exact contract, not merely for the inputs it happened to run
(§3.4, §3.5).

## What this claim does not assert

- **That the corpus run exhausts it.** Corpus results are required evidence for this claim and are
  **not exhaustive evidence** of it (§3.4.1). The corpus is a
  *seed* corpus: version-pinned, not exhaustive, and grown by RFC. Passing every row demonstrates
  nothing directly about an input no row contains. The corpus publishes its own gap list, and it is
  long: no error-class rows at all, three mandatory operators with no row, no `literal` and no `not`
  row, no composite-equality row, no fallback-selection row, and handoff coverage that rests on a
  single row.
- **Nothing about any pack, any facts, any evidence, or any consequence of acting on a disposition**
  (§3.5). This claim is not proof that a claim in a pack is true, that evidence is authentic or
  sufficient, that an author or reviewer had authority, that an outcome is legally or ethically
  permissible, or that use of a pack is safe. It asserts nothing about the accuracy, quality, or
  fitness of any policy a pack encodes.
- **No authorization.** Conformance is not authority (§10). This runtime authorizes nothing and
  executes nothing, and fetches nothing for evaluation or input acquisition; the sole exception is
  requested time-stamping, when it requests and receives a time-stamping authority's token.
- **Nothing about audit authentication.** This evaluator-conformance claim adds nothing to an audit
  report. An audit report's chain-link statement is limited to the committed prefix through the
  last chained record, excluding an uncovered suffix; its signed and stamped `through` values
  describe an uninterrupted prefix, separately from valid signatures and trusted stamps on
  individual records.
- **Nothing about a deployment or a particular run** in production, and nothing about the facts and
  evidence a caller supplied for it (§3.5).
- **Nothing under any other `specVersion`.** A claim attaches to one exact version and is not
  inherited, forward or backward (§3.4.1, §11). The existing claim above remains exactly
  `0.2.0-draft`. Core `0.3.0` implementation support does not extend it.

  `0.1.0-draft` remains validation-only. Re-declaring it to `0.2.0-draft` changes the
  `specVersion` string, as that version's §11 requires; Core `0.3.0` is a separately
  selected contract with its own profile and routed-handoff requirements.

- **Nothing about the draft-RFC prototypes.** With `--rfc0008-quantifiers` this runtime admits
  condition operators no published JPS version defines, so a pack using one is not a semantically
  conforming document and is not an input this class describes. With `--rfc0016-outcome-values` it
  admits a value declaration under a reserved extension name, so a pack carrying one is not a
  structurally conforming document, and it writes a disposition with a member §8.3 does not define.
  Neither is an exception to a requirement of the class; each is a surface whose inputs the class
  does not define, and no claim is made on either.

## Core 0.3.0 preparation evidence and outstanding review

The implementation bundles the published Spec tag `v0.3.0`, commit
`27cb29bf13e4a2d58d69fe19c7ebfeb762b014fc`, with per-file hashes and an immutable
provenance lock. Its bytes equal those of the earlier commit pin
`65c7cf5598a0f0fc532c80a9e2215090951104ce`; the bundle digest is unchanged.
The implemented Core `0.3.0` reader/evaluator supports only `base`; the optional
`extended` profile is refused as `profile-unsupported` before schema interpretation.

The unchanged document manifest has 156 entries: 151 normative document assertions
pass in normal and strict mode, and five optional `expectedAdvisories` assertions
match in both modes. Plain mode passes 156/156 rows. Strict mode passes 155/156:
the authored exact-overlap row is rejected by the recommended authoring gate,
while its normative `actualStatus` remains `valid`. This is not a normative
conformance failure. Optional coverage is reported separately in `advisories`
and `advisoryStatus`; advisory-only suites now perform supported assertions.
The frozen advisory rule-object pointers are adapted to Runtime `when` pointers
for comparison only; frozen artifacts are unchanged. See
[ADR-0066](docs/adr/0066-bounded-rule-overlap-advice.md).
The separately named evaluation corpus contains 20 rows; all 20 match under the
explicit Core `0.3.0` contract. Supplemental profile, route, precedence, decoder,
and downstream integration vectors are separate evidence and do not add corpus rows.
These results are implementation evidence, not an exhaustive check of the version's
requirements.

A new Core `0.3.0` evaluator-conformance claim is deferred until complete integration
and required review settle it. The shared Core URI grammar correction
([#297](https://github.com/Judgment-Pack/judgment-pack-runtime/issues/297),
[ADR-0064](docs/adr/0064-share-uri-component-grammar.md)) replaces the former
character allowlist/URL parser with complete ASCII RFC 3986 component grammar
for ordinary Core validation and evaluator admission. Authored URI fixtures,
repaired-reference agreement and entry-point tests are scoped implementation
evidence; fixing that defect alone does not establish the complete evaluator
claim. Historical prototype Policy compatibility remains explicitly scoped.
This section makes no partial or qualified conformance claim. The recorded
`0.2.0-draft` claim above remains as recorded.

## Core 0.6.0 preparation evidence

The implementation bundles the published Spec tag `v0.6.0`, commit
`5c2367280813763a8ca7731c57b3ca8b23b6f7d7`, with per-file hashes and an immutable provenance lock
(420 files). Core `0.6.0` carries `0.5.0`'s rules unchanged (release note of `v0.6.0`; Core §11), so
the implemented reader/evaluator reads it as it reads `0.5.0`, `base` only, and a `0.5.0` pack whose
selector alone changes keeps every verdict and disposition. Its two corpora (369 conformance cases and
5 advisory cases; 103 evaluation rows) run as `0.5.0`'s do. The graph commands and the policy check
refuse a `0.6.0` pack as they refuse a `0.5.0` one. The annotation vocabulary `1.0.0` is applied to
`0.5.0` packs alone. The claim recorded above is not extended to `0.6.0`. See
[ADR-0104](docs/adr/0104-admit-core-0-6-0.md).

## Core 0.5.0 preparation evidence

The implementation bundles the published Spec tag `v0.5.0`, commit
`171d4c21d4b13e03ee20e1adb6fc5cc6b182cfae`, with per-file hashes and an immutable provenance lock
(420 files). The implemented Core `0.5.0` reader/evaluator supports only `base`; the optional
`extended` profile is refused as `profile-unsupported` before schema interpretation. A `0.5.0` pack
is evaluated, and checked by every surface but the pack view, as its evaluation form (§8.5). The
document limits of §10 are measured on the pack as presented, which holds each value set once; the
evaluation form is not measured again, and it shares the sets' values rather than copying them.
Evaluation work is charged on the evaluation form, so a set is charged at each reference to it, as
an inline operand is. The
staged selector `0.4.0-draft` that runtime 0.43.0 admitted is retired: the specification released
its text as `0.5.0`, and a pack declaring `0.4.0-draft` or `0.4.0` is refused as an unsupported
version. See [ADR-0077](docs/adr/0077-admit-core-0-5-0-and-retire-the-staged-selector.md).

The document manifest has 374 entries. Plain mode checks 356 and passes all 356; the 18 others
are fixtures that declare the `extended` profile and are reported skipped, with the profile
refusal. The five optional `expectedAdvisories` assertions match in both modes. Strict mode passes
355 of the 356 checked rows: as in `0.3.0`, the authored exact-overlap row
(`advisory-rules-overlap-exact`) is rejected by the recommended authoring gate, while its normative
`actualStatus` remains `valid`. This is not a normative conformance failure. The one case that
lists `expectedDiagnostics` passes only when every listed (code, pointer) pair is reported; the
line-terminator refusals beside the version, local identifier, decimal operand and extension-name
patterns are reported once, under the code of the definition's own pattern. The corpus digest is
`sha256-length-prefixed-v1:9325ecefa7cef60dee81f4a00a24d225e6ee331265c4d818b8d8735443c9e812`.

The separately named evaluation corpus contains 103 rows, whose manifest states its status as draft
and seed; all 103 match under the explicit Core `0.5.0` contract, including the row for the
supported extension set. The corpus runner does not check the manifest's `pairs` and
`ownEvaluationForm` statements; each row is run on its own. Every graph command that reads node
packs, the policy check and the dialect check's retained-column draft contract refuse a `0.5.0`
pack, because the documents they implement are written against Core `0.3.0`; the dialect check itself reads one,
and pack-design analysis reads one as its evaluation form. These results are implementation evidence, not an exhaustive
check of the version's requirements.

What the graph commands and the policy check wait for, as stated on 2026-11-13. Both keep their
refusal of a `0.5.0` pack, with its code `JPS-SURFACE-SPEC-VERSION-UNSUPPORTED` and its exit, and
the refusal's message names what reads such a pack meanwhile
([ADR-0089](docs/adr/0089-analyze-core-0-5-0-packs-as-their-evaluation-form.md)).

- **Graphs.** The graph prototype is Draft RFC 0002, which names no Core version for a node pack;
  this runtime came to read `0.3.0` node packs by its own decision (ADR-0063), and no
  specification issue proposes reading `0.5.0` ones. Reading them waits for this runtime's decision
  on how a graph plan, test and report treat annotations and value sets, and is not in this
  release. Meanwhile `experimental evaluate` and `packs test` read a `0.5.0` node pack on its own,
  as its evaluation form.
- **The policy check.** Policy companion 1.0.0 §4 consumes one exact retained Core `0.2.0-draft`
  pack, and the prototype `0.0.2` reads its consumer under the bundled Core schemas, with rules,
  exceptions, applicability and fallback as its consumer elements and no value-set element. A
  `0.5.0` consumer waits for a companion format that admits one and says whether a value set is a
  coverage target. The next companion format is Spec issue #244, which does not yet say whether it
  admits a `0.5.0` consumer. Meanwhile `experimental policy validate` checks the adoption without
  reading its consumer, and `spec validate` checks the consumer pack.

This section makes no partial or qualified conformance claim. The recorded `0.2.0-draft` claim
above remains as recorded.

## Corroboration, which is not the claim's basis

§3.4.1 forbids claiming this class on the strength of agreement with another implementation in place
of corpus results. The basis of this claim is the corpus run above. Separately, and as corroboration
only: a clean-room Python evaluator, derived from the `0.2.0-draft` text alone, reproduces all twenty
rows, and a committed driver shows 20/20 byte-agreement between the two implementations
(`harness/CLASS-AGREEMENT.md` in the evaluator-experiments repository). Both implementations trace to
one maintainer's direction, so that agreement corroborates the specification's precision rather than
independently confirming it.

## If a row fails

A failing row blocks this claim, and this runtime does not get to decide that the row is wrong: §3.4
makes a divergence as likely to be a defect in the row as in the implementation, and only a
project-issued erratum can mark a row defective. Report the divergence to the specification project
and to this repository. Until an erratum exists, the correct outcome is a fixed implementation or a
withdrawn claim — edited here, in this file — and never a self-issued exclusion.

## Runtime-specific audit wire contract evidence

The following are experimental Runtime convention checks for issue #308 and
[ADR-0065](docs/adr/0065-read-audit-trails-over-mcp.md). They are outside JPS Core
and add no validator/evaluator conformance claim, signed format, cryptographic
coverage or independently authored interoperability assertion.

| Runtime contract row | Evidence | Scope |
| --- | --- | --- |
| Exact evaluations/signatures/stamps export | `internal/mcp/testdata/audit-wire-cases.json`, `TestAuditWireContractRowsDownloadAndHistoryFromToolsAlone` | All three downloads reconstruct byte for byte, including CR/whitespace, malformed UTF-8/JSON and incomplete tails |
| Advisory raw-listing members | Same contract rows; `TestAuditWirePreservesBytesAndCrossPageMembers` | Full parsed members for supported lines up to 64 KiB, exact raw-line bytes and SHA-256 excluding only LF across byte boundaries; larger/malformed-Unicode lines remain raw-downloadable and server-side history handles their Desk selection separately |
| Verification and held checkpoint parity | `TestAuditWireFullVerifyReportMatchesCLIExpectAndTrail` | Full CLI report with configured/supplied trails, held/multiple/mismatched expectations, required coverage, malformed bindings and incomplete tails; source labels and file-lock metadata remain explicit |
| Bounded, contained read authority | `TestAuditToolsStrictStandaloneAndTransportArguments`, `TestAuditToolsProjectAuthorityAndFileGuards`, `TestAuditWireSerializedResponseBudgetIncludesBothRepresentations` | Strict bounded inputs/results, configured project, containment, final-symlink/regular-file guards, finite nondisclosing refusals |
| Provisional export and cursor integrity | `TestAuditWireChangedFilesNeverComplete`, `TestAuditWireAppendExclusionAndCursorRetries`, `TestAuditWireCapacityExpiryLimitsAndConcurrentRetry` | Append exclusion, replacement/truncation/mutation refusal before completion, idempotent latest retry, bounded expiry/capacity and concurrent advancement |
| Independent stamps and refusal recovery | `TestAuditWireStampsWaitForIndependentWriterLock`, `TestAuditWireSerializedRefusalsInvalidateOnlyTheirExport` | Stamps wait for their cooperating writer with/without evaluations; trail-only lock flag remains honest; initial/continuation/final serialized refusals release only their export and allow smaller-page restart |
| Server-selected definition history | `internal/mcp/testdata/audit-history-cases.json`, `TestAuditHistoryToolsOnlyHandAuthoredRows`, `TestAuditHistoryExactDeskWindowAndUnicode`, `TestAuditHistoryFiftyNextAndWindowRefusals`, `TestAuditHistorySourceAddressRange`, `TestAuditHistorySparseSourceWindows` | Exact Desk-shaped result within a 9007199254740990-byte source address range/4 MiB windows, including newest 50, unread/next, boundary/repeated-next behavior, typed/case/duplicate/Unicode decoding and exact raw-line strings/digests; consumers decode one projected JSON document, never retained JSONL |
| Bounded history transport/state | `TestAuditHistoryProjectionEscapeAndMetadataBounds`, `TestAuditHistorySharedCapacityCursorKindsAndSnapshot`, `TestAuditHistoryLargeProjectionAppendAndBefore`, `TestAuditHistoryNoTrailAndRejectedResponseCleanup` | Escape-max 8 MiB plus 64 KiB projection, unchanged response cap, shared eight-slot/five-minute state, cross-kind cursor refusal, source/authority snapshot semantics and refusal cleanup |

The history-only source address increment in
[ADR-0069](docs/adr/0069-bound-history-reads-by-window.md) preserves the existing
window, transport, authority and snapshot budgets. Raw export and configured
verification retain their 64 MiB source limits; supplied verification inputs
remain bounded separately. This does not close unrestricted #308 parity or add
a Core conformance claim.
