# Architecture decision records

This directory records the cross-cutting implementation decisions behind `judgment-pack-runtime` —
the ones no single commit or pull request captures well, such as the repository layout or the
adapter strategy.

These are **ADRs**, not **RFCs**. The split follows the repository boundary:

- **This runtime → ADRs.** Implementation decisions for one nonnormative consumer of JPS, recorded
  after they are effectively made. Lightweight; no comment-before-commit process.
- **The specification → RFCs.** Normative, public, cross-implementation proposals open for comment
  before a decision, in `judgment-pack-spec` under `rfcs/` (see its `rfcs/0000-rfc-process`).

A runtime decision graduates into a spec RFC only if it ever needs agreement across independent
implementations (for example, a standard MCP surface every JPS validator should expose).

[architecture.md](../architecture.md) describes the system **as it is now**; ADRs record **why and
when** it became that way. architecture.md links out to the relevant ADR rather than restating it.

## Adding a record

1. Copy [template.md](template.md) to `NNNN-short-title.md` using the next free number.
2. Write it, set `status: proposed`, and open it in the pull request that makes the decision.
3. On merge, set `status: accepted`. ADRs are immutable once accepted: a later change is a **new**
   ADR that supersedes the old one (which is then marked `superseded by NNNN`), never an edit.

**Partial supersession.** A later ADR may supersede a **named determination** of an earlier record
without superseding the record: the earlier record keeps its own status and its text is not edited,
and the index row for it carries the annotation naming what was superseded and by which record.
Record-level `superseded by NNNN` is for a record no longer in force as a whole.

## Review of material decisions

A **material** decision in this runtime follows the interim review regime recorded in the
specification repository's
[`GOVERNANCE.md`](https://github.com/Judgment-Pack/judgment-pack-spec/blob/main/GOVERNANCE.md#interim-review-regime)
and designed in
[RFC 0009](https://github.com/Judgment-Pack/judgment-pack-spec/blob/main/rfcs/0009-interim-review-regime.md).
A decision is material when it changes a public surface, a documented claim, conformance-relevant
behavior, the security posture, or a dependency boundary. The trigger is the decision, not the
paperwork: a material decision made without an ADR is still material, and skipping the ADR does not
skip the review.

Such a decision requires a recorded adversarial review by a model from a **different vendor** than
any model that assisted the drafting, with a written maintainer disposition for each finding, on the
pull request that makes the decision. The record states the commit SHA that was reviewed. A material
change after the reviewed SHA requires a fresh review, with one exception mirrored from the regime:
a change that implements a dispositioned finding of a review already recorded on the same pull
request is covered by that finding's disposition. *Vendor* means the organization that controls the model's
weights and training — the developer, not the API host and not a reseller; hosted copies of the same
model share lineage and count as the same vendor. *Assisted the drafting* means generated or revised
text that survives in the merged artifact, or planning, analysis, structure, or design choices
supplied by a model and relied on to produce it; paraphrase does not launder assistance, so a model
that shaped the outline or settled a design question assisted the drafting even when none of its
sentences survive. Applying an accepted finding in one's own words does not make the reviewer a
drafter, and adopting reviewer-generated text verbatim under an accepted finding does not
retroactively invalidate the review that produced it — no further review is required on that
account — but the record says where each such adoption happened. ADRs are written
after the decision and are immutable once accepted, so the review attaches to the pull request, not
to the ADR text.

The review obligation applies to the pull request that introduces this section and every later
pull request that makes a material decision, including one that supersedes an existing ADR.
Beginning with the introducing pull request, every pull request — material or not — carries the
declaration below. "Later" is determined by commit ancestry from the commit introducing this
section, not by a calendar date. The specification repository's `GOVERNANCE.md` governs only that
repository; this section is what places this runtime under the obligation.

Every pull request in this repository states its impact in the description, on one line:

```
Material-decision impact: none
Material-decision impact: <category>[, <category>...]; review: <link to the review record on this PR>
```

Categories: `public-surface`, `documented-claim`, `conformance`, `security`, `dependency`. `none`
appears alone; otherwise list every category that applies, comma-separated, followed by `review:`
and a permanent link (or links) to review records covering every listed decision. A test-only or
behavior-preserving change is `none` unless it changes what conformance checking accepts, which is
`conformance`. A routine dependency version bump is `none`; a bump that fixes a vulnerability is
`security`; adding, removing, or replacing a dependency is `dependency`. An automated pull request
(dependency bots) gets its declaration added by the maintainer before merge. `none` is a claim, not
a formality: it is the author classifying their own change, and it is wrong whenever the change
turns out to be material.

Materiality is classified by the maintainer, who is also the author — the weak point of this
arrangement, stated rather than papered over. The declaration does not fix that; a checkbox its own
author ticks measures the author's care, not the change. What it does is make silence a policy
violation: when the rule is followed, the classification is explicit, dated, recorded on the pull
request with the reviewed SHA, and contestable there — and omitting the ADR and the review no
longer omits the classification with them. Model review
substitutes for review breadth while the project has a single maintainer; it is not decision
authority, and following it confers no conformance status on anything.

## Index

| #                                                        | Decision                                                                        | Status   |
| -------------------------------------------------------- | ------------------------------------------------------------------------------- | -------- |
| [0000](0000-record-decisions-with-madr.md)               | Record runtime decisions with MADR-format ADRs                                  | accepted |
| [0001](0001-idiomatic-go-single-module-layout.md)        | Idiomatic Go single-module layout; no `packages/` umbrella                      | accepted |
| [0002](0002-language-plurality-at-the-wire.md)           | Language plurality lives at the wire and in thin clients, not polyglot packages | accepted |
| [0003](0003-mcp-integration-and-testing-surface.md)      | MCP is the runtime's integration and testing surface                            | accepted |
| [0004](0004-decline-http-api.md)                         | Permanently decline an in-runtime HTTP API                                      | accepted |
| [0005](0005-single-jps-diagnostic-code-prefix.md)        | Use a single `JPS-` prefix for diagnostic codes                                 | accepted |
| [0006](0006-authoring-lifecycle-in-the-client.md)        | The authoring lifecycle lives in the client; the runtime is a stateless oracle  | accepted; no-store determination partially superseded by [0018](0018-opt-in-evaluation-audit-trail.md) |
| [0007](0007-experimental-evaluator.md)                   | Ship an experimental evaluator behind an explicit experimental surface          | accepted; claim posture superseded by [0011](0011-first-evaluator-conformance-claim.md) |
| [0008](0008-mcp-prompts-authoring-method.md)             | Serve authoring method as MCP prompts; the intelligence stays in the client     | accepted |
| [0009](0009-draft-rfc-quantifier-prototype.md)           | Prototype spec RFC 0008 quantifiers behind an opt-in experimental flag          | accepted |
| [0010](0010-evaluator-aligned-to-core-0.2.0-draft.md)    | Retarget the experimental evaluator at 0.2.0-draft's evaluator class; claim nothing | accepted; claim-scope determination superseded by 0011 |
| [0011](0011-first-evaluator-conformance-claim.md)        | Supply the §10 evaluation limits and make the first §3.4.1 evaluator-conformance claim | accepted |
| [0012](0012-jpack-project-convention.md)                 | Adopt a `jpack.json` project convention in the runtime, deliberately outside the spec (configVersion value list superseded by 0017) | accepted; nothing-writes determination partially superseded by [0018](0018-opt-in-evaluation-audit-trail.md) |
| [0013](0013-oci-image-and-mcp-registry-distribution.md)  | Distribute the released binary as an OCI image and publish it to the MCP registry | accepted |
| [0014](0014-matrix-coverage-report.md)                   | Report derived matrix coverage in `packs test`, and never gate on it            | accepted; two witness clauses narrowed and three derivation universals generalized by [0023](0023-boundary-probes-for-ordered-comparisons.md); never-gates determination partially superseded, for a run that asks for a coverage requirement, by [0080](0080-let-packs-test-require-coverage.md) |
| [0015](0015-experimental-graph-surface.md)               | Prototype pack composition as an experimental graph surface (jpack.json determination partially superseded by 0017) | accepted |
| [0016](0016-graph-rows-coverage-report.md)               | Report derived coverage in `experimental graph test`, and never gate on it      | accepted |
| [0017](0017-declare-graphs-in-the-project-configuration.md) | Declare graphs in the project configuration, and walk them like matrices     | accepted; configVersion value list and schema `$id` partially superseded by [0018](0018-opt-in-evaluation-audit-trail.md) |
| [0018](0018-opt-in-evaluation-audit-trail.md)            | Record evaluations into the project's own tree, and only when the project asks | accepted; record-every-completed-evaluation determination narrowed for declared rehearsals by [0028](0028-declare-an-evaluation-a-rehearsal.md), and for declared graph rehearsals by [0041](0041-declare-a-graph-evaluation-a-rehearsal.md); configVersion value list and schema `$id` extended by [0044](0044-say-and-require-the-reviewed-set.md) |
| [0019](0019-reviewed-set-lock.md)                        | Pin the reviewed set in a sibling lock, and refuse to decide under law that left it | accepted; deciding-surfaces-consult determination narrowed for declared rehearsals by [0028](0028-declare-an-evaluation-a-rehearsal.md), and for declared graph rehearsals by [0041](0041-declare-a-graph-evaluation-a-rehearsal.md); draft-never-refused determination narrowed for projects that set `requireReviewed` by [0044](0044-say-and-require-the-reviewed-set.md) |
| [0020](0020-report-consulted-fact-pointers.md)           | Report the fact pointers a pack's conditions read, on the inventory row        | accepted; its "a trace entry carries no pointer" determination superseded for unknown causes and cross-type comparisons by [0040](0040-say-what-left-a-result-unknown.md) |
| [0021](0021-run-the-declared-matrix-over-mcp.md)         | Run the declared matrix over MCP, and keep the rehearsal outside the record    | accepted |
| [0022](0022-producer-lint.md)                            | Lint every consulted pointer against a producer declaration                    | accepted |
| [0023](0023-boundary-probes-for-ordered-comparisons.md)  | Derive a boundary probe for every ordered comparison, witnessed by a row's facts | accepted; option C's refusal partially superseded, for a run that asks for `--require-boundaries`, by [0080](0080-let-packs-test-require-coverage.md) |
| [0024](0024-suggest-candidate-row-inputs.md)             | Derive candidate test-row inputs from a pack's own literals, and never their expectations | accepted |
| [0025](0025-assert-the-handoff-target-in-the-matrix.md)  | Let a matrix row assert the handoff target, because no disposition can carry it | accepted; graph-surface-untouched determination partially superseded, and its deferral discharged, by [0032](0032-let-a-graph-row-assert-the-handoff-target.md) |
| [0026](0026-run-the-declared-graph-matrix-over-mcp.md)  | Run the declared graph matrix over MCP, and stop a runaway matrix early | accepted |
| [0027](0027-pin-the-evaluation-trace-contract.md)        | Pin the evaluation trace: deterministic, complete, ordered, and still informative | accepted; §0's matrix-results-carry-no-traces determination partially superseded for graph matrix node comparisons by [0031](0031-report-node-traces-in-the-graph-matrix-on-request.md); entry shapes extended by two optional members in [0040](0040-say-what-left-a-result-unknown.md), clause 6 unchanged |
| [0028](0028-declare-an-evaluation-a-rehearsal.md)        | Declare an evaluation a rehearsal, so exploration never writes a decision record | accepted; its shape applied to graph evaluation by [0041](0041-declare-a-graph-evaluation-a-rehearsal.md), as its clause 5 anticipated |
| [0029](0029-serve-graphs-and-their-inventory.md)         | Serve the configured graphs and their inventory over the wire, read-only        | accepted |
| [0030](0030-bind-graph-matrix-runs-and-validations-to-the-loaded-document.md) | Bind graph matrix runs and validations to the loaded document                   | accepted |
| [0031](0031-report-node-traces-in-the-graph-matrix-on-request.md) | Report node traces in the graph matrix on request                               | accepted |
| [0032](0032-let-a-graph-row-assert-the-handoff-target.md) | Let a graph row assert the handoff target                                       | accepted |
| [0033](0033-a-record-cites-the-receipts-it-relied-on.md) | A decision record cites the receipts it relied on, as given                     | accepted; where-it-lands determination superseded for a project that keeps no trail by [0051](0051-refuse-citations-where-no-trail-is-kept.md) |
| [0034](0034-profile-a-matrix-against-its-history.md) | Profile a matrix against its history: agreement by origin, values at each threshold, rows that cite receipts; never gated | accepted |
| [0035](0035-validate-proposed-expectations-before-admission.md) | Validate proposed exact expectations before authoring admission | accepted; reachability-finding deferral discharged by [0037](0037-report-pack-independent-unreachable-expectations.md) |
| [0036](0036-admit-test-matrices-and-rehearse-snapshots.md) | Admit test matrices and rehearse exact pack snapshots through MCP | accepted |
| [0037](0037-report-pack-independent-unreachable-expectations.md) | Report an expectation no pack can reach under its own code, in the admission tool alone | accepted |
| [0038](0038-refuse-malformed-unicode-at-the-stdio-transport.md) | Refuse malformed Unicode at the stdio transport, for every string argument and everywhere else in the request line | accepted |
| [0039](0039-draft-rfc-outcome-values-prototype.md) | Prototype spec RFC 0016 outcome values behind an opt-in experimental flag | accepted |
| [0040](0040-say-what-left-a-result-unknown.md) | Say what left a result unknown: causes and cross-type comparisons in the trace, unmet evidence beside it | accepted; option D (a check of a facts document against a pack) taken up for projects that set `requireComparableFacts` by [0046](0046-record-type-notes-and-let-a-project-refuse-incomparable-facts.md) |
| [0041](0041-declare-a-graph-evaluation-a-rehearsal.md) | Declare a graph evaluation a rehearsal, on ADR-0028's terms | accepted |
| [0042](0042-let-packs-test-require-a-matrix.md) | Let a packs test run require every selected pack to have a matrix | accepted |
| [0043](0043-record-the-executable-digest.md) | Record the executable's digest on every audit record | accepted |
| [0044](0044-say-and-require-the-reviewed-set.md) | Say in the payload whether the reviewed set was applied, and let a project require it | accepted; configVersion value list and schema `$id` extended by [0046](0046-record-type-notes-and-let-a-project-refuse-incomparable-facts.md) |
| [0045](0045-compare-two-versions-of-a-pack.md) | Compare what two versions of a pack decide for the same inputs | accepted |
| [0046](0046-record-type-notes-and-let-a-project-refuse-incomparable-facts.md) | Keep the trace's type and unknown notes on the audit record, and let a project refuse a fact no comparison can match | accepted |
| [0047](0047-make-a-decision-record-defensible.md) | Make a decision record defensible to someone who does not trust its operator | accepted; Selection (T3) settled by [0048](0048-refusals-and-rehearsals-outside-the-trail.md); unsigned-records-never-fail-a-decision determination narrowed for projects that set `requireSigning`, and configVersion value list and schema `$id` extended, by [0071](0071-say-why-a-record-is-unsigned-and-let-a-project-require-signing.md) |
| [0048](0048-refusals-and-rehearsals-outside-the-trail.md) | Refusals and rehearsals stay outside the trail, and the trail says so | accepted |
| [0049](0049-bind-graph-evaluations-to-loaded-bytes.md) | Bind graph evaluations to the bytes actually loaded | accepted |
| [0050](0050-record-a-callers-binding-digest.md) | Record a caller's binding digest on the evaluation record, as given and never interpreted | accepted |
| [0051](0051-refuse-citations-where-no-trail-is-kept.md) | Refuse citations where no trail is kept, as a binding is refused | accepted |
| [0052](0052-offline-dialect-document-tools.md) | Offline dialect document tooling with explicit encoding-only scope | accepted |
| [0053](0053-validate-versioned-dialect-documents.md) | Validate version-2 dialect document forms and references offline | accepted |
| [0054](0054-dialect-authoring-resources-and-pack-coverage.md) | Serve pinned authoring resources and compare dialect targets with pack inventory | accepted |
| [0055](0055-artifact-version-arithmetic.md) | Share exact artifact version options through CLI and MCP | accepted |
| [0056](0056-version-3-dialect-authoring.md) | Check supported version-3 Dialect declarations through shared authoring tools | accepted |
| [0057](0057-named-dialect-artifact-identity.md) | Share offline tools for named Dialect artifacts | accepted |
| [0059](0059-experimental-offline-policy-tools.md) | Prototype Policy document and retained-reference checks offline | accepted |
| [0060](0060-explicit-policy-candidate-format.md) | Add an explicit Policy contract candidate without changing prototype clients | accepted; source/maturity for new explicit 1.0.0 operations superseded by [0061](0061-adopt-official-policy-draft-resources.md); candidate-only corrected URI scope superseded by [0064](0064-share-uri-component-grammar.md) |
| [0061](0061-adopt-official-policy-draft-resources.md) | Adopt immutable official Policy draft resources in the shared offline reader | accepted; effective upon required CI and introducing PR merge |
| [0062](0062-static-fact-type-advice.md) | Expose bounded static fact-type advice without authoring expectations | accepted |
| [0063](0063-explicit-core-030-contracts.md) | Add explicit base-only Core 0.3.0 contracts without changing legacy defaults | accepted; optional-advisory skipping superseded by [0066](0066-bounded-rule-overlap-advice.md) |
| [0064](0064-share-uri-component-grammar.md) | Share RFC 3986 URI grammar while preserving prototype Policy compatibility | accepted; partially supersedes [0060](0060-explicit-policy-candidate-format.md)'s candidate-only corrected URI scope |
| [0065](0065-read-audit-trails-over-mcp.md) | Read exact configured audit bytes and structured history with bounded MCP tools | accepted; history 64 MiB source-limit determination partially superseded by [0069](0069-bound-history-reads-by-window.md) |
| [0066](0066-bounded-rule-overlap-advice.md) | Report bounded rule-overlap advice without changing document conformance | accepted |
| [0067](0067-complete-outcome-contributors.md) | Retain every actual outcome contributor outside the disposition | accepted |
| [0068](0068-finite-domain-pack-design-advice.md) | Rehearse an explicit finite domain for optional pack-design advice | accepted |
| [0069](0069-bound-history-reads-by-window.md) | Bound history reads by window independently of source size | accepted |
| [0070](0070-publish-owner-taxonomy-and-method-skills.md) | Publish truthful owner taxonomy and digest-addressed method skills | accepted; effective upon required CI and introducing PR merge |
| [0071](0071-say-why-a-record-is-unsigned-and-let-a-project-require-signing.md) | Say at decision time why a record is unsigned, and let a project require signing | accepted |
| [0072](0072-lock-coverage-without-a-project.md) | Answer whether a reviewed-set lock covers a document's exact bytes, without opening a project | accepted |
| [0073](0073-in-process-go-evaluation-api.md) | Expose loading and evaluating a pack as an experimental in-process Go API | accepted |
| [0074](0074-describe-a-loaded-pack.md) | Describe a loaded pack, every member as written, through the Go API and jpack packs describe | accepted |
| [0075](0075-admit-the-staged-draft-selector-0-4-0-draft.md) | Admit the staged draft selector 0.4.0-draft experimentally: evaluate its evaluation form, and show and filter its annotations | superseded by [0077](0077-admit-core-0-5-0-and-retire-the-staged-selector.md) |
| [0076](0076-show-annotation-text-recoverably-on-every-surface.md) | Show every annotation character outside printable ASCII recoverably: exact in the JSON, in ASCII in the Markdown and the messages | accepted |
| [0077](0077-admit-core-0-5-0-and-retire-the-staged-selector.md) | Admit Core 0.5.0, base profile, and retire the staged selector 0.4.0-draft | accepted; its dialect-check refusal superseded by [0082](0082-let-the-dialect-check-read-core-0-5-0-packs.md), its pack-design analysis refusal by [0089](0089-analyze-core-0-5-0-packs-as-their-evaluation-form.md) |
| [0078](0078-keep-annotation-text-from-reordering-its-line.md) | Keep annotation text from reordering its line, and keep a run of spaces visible, in the Markdown views | accepted |
| [0079](0079-a-decision-record-for-an-evaluation.md) | Return a canonical decision record for one evaluation from the Go API, written nowhere | accepted |
| [0080](0080-let-packs-test-require-coverage.md) | Let a packs test run require a coverage level and witnessed boundaries | accepted |
| [0081](0081-carry-rule-overlap-advice-in-packs-validate.md) | Carry the rule-overlap advice of spec validate in packs validate | accepted |
| [0082](0082-let-the-dialect-check-read-core-0-5-0-packs.md) | Let the dialect check read Core 0.5.0 packs | accepted |
| [0083](0083-sign-a-pack-file-and-check-the-signature-before-use.md) | Sign a pack file's bytes, and check the signature against an expected key before the pack is used | accepted |
| [0084](0084-measure-test-strength-with-pack-variants.md) | Measure a matrix's test strength with variants of its pack | accepted |
| [0085](0085-evaluate-a-batch-of-fact-documents-in-one-run.md) | Evaluate a batch of fact documents in one run | accepted |
| [0086](0086-compare-two-pack-documents-member-by-member.md) | Compare two pack documents member by member, annotations included, and three-way | accepted |
| [0087](0087-a-caller-keyed-digest-on-the-decision-record.md) | Name the facts on a decision record by a digest the caller keys, in a second form, and publish the canonical text | accepted |
| [0088](0088-check-the-outcome-severity-vocabulary.md) | Check each outcome's severity against the Spec's annotation vocabulary in packs validate, and list it in the view | accepted |
| [0089](0089-analyze-core-0-5-0-packs-as-their-evaluation-form.md) | Analyse a Core 0.5.0 pack as its evaluation form | accepted |
| [0090](0090-check-published-identities-over-a-repositorys-tags.md) | Check, over a git repository's own tags, that a published pack or dialect identity keeps its bytes | accepted |
| [0091](0091-revalidate-matrix-results-before-moving-a-runtime-pin.md) | Revalidate a project's matrix results against a baseline file before moving a Runtime pin | accepted |
| [0092](0092-an-outcome-gate-on-evaluate.md) | Gate a run or a batch on an allowed set of outcomes, with an exit code a CI step can act on | accepted |
| [0093](0093-validate-and-resolve-a-registry-of-adopter-declared-kinds.md) | Validate and resolve a registry of adopter-declared kinds, as a top-level command | accepted |
| [0094](0094-import-the-yaml-authoring-subset-with-a-reader-of-its-own.md) | Import the registry's YAML authoring subset with a reader of its own, refusing everything outside it | accepted |
| [0095](0095-registry-entries-as-facts-and-generated-facts-contracts.md) | Write registry entries as facts for the outcome gate, generate a kind's facts contract, and check a pack against one | accepted |
| [0096](0096-a-start-up-module-that-reads-a-resolved-registry-and-delivered-secrets.md) | Read one environment's resolved registry and the secrets the platform delivered in a start-up module of its own, under a 1.0 promise, never contacting a store | accepted |
| [0097](0097-a-terraform-file-reader.md) | Read Terraform plan and state JSON for the `terraform-file` source, removing every value marked sensitive before selection | accepted |
| [0098](0098-the-emitter-host.md) | Run a registry emitter on a canonical request and write or check only the files its manifest owns, as `jpack emit` | accepted |
| [0099](0099-the-emitter-conformance-harness.md) | Check an emitter against its vectors through the host's own run and response steps, as `jpack emit conformance` | accepted |
| [0100](0100-a-go-typed-facts-builder-emitter.md) | Generate Go typed facts builders from facts contracts in a standalone emitter, refusing a position or a name it cannot render | accepted |
| [0101](0101-the-resolved-form-request-carries-the-read-kinds-declarations.md) | Carry the read kinds' declarations, as admitted and bound to their pins by digest, in a resolved-form emit request | accepted |
| [0102](0102-a-go-typed-loader-emitter.md) | Generate a Go typed loader from the read kinds' declarations in a standalone emitter, with secrets typed and read lazily, refusing a shape or a name it cannot render | accepted |
| [0103](0103-a-typescript-constants-emitter.md) | Generate TypeScript types and read-only constants for each environment from a resolved registry, leaving every secret position out of both | accepted |
| [0104](0104-admit-core-0-6-0.md) | Admit Core 0.6.0 on Core 0.5.0's rules, base profile, behind the one predicate that carries them; the annotation vocabulary and graphs stay as they are for it | accepted |
