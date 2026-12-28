# Building with packs

This is the builder's guide: how to put judgment packs into a real application, keep them under
review, and wire an agent to them. It is the companion to
[authoring-lifecycle.md](authoring-lifecycle.md), which covers writing one pack; this covers owning
several of them in a project over time.

Everything here rests on one file, `jpack.json`, and on
[ADR-0012](adr/0012-jpack-project-convention.md), which decides what it is and — at least as
importantly — what it is not. **It is a convention of this runtime, not part of the Judgment Pack
Specification.** No other implementation is obliged to understand it, nothing in it changes what a
pack means, and a project that never writes one loses no capability: every command still takes a
pack by path, and every MCP tool still takes one as text. It is also the only place this runtime can
be asked to *write a record of what it decided* — the audit trail of
[ADR-0018](adr/0018-opt-in-evaluation-audit-trail.md), described at the end of this guide — and a
configuration that does not ask leaves nothing recorded anywhere. (The runtime's only other write
is the `--write` flag on `spec schema`, `spec examples`, and `packs schema`, which copies bundled
bytes to a new file an operator names and has nothing to do with a project.)

What it buys is a name. Without it, "the expense approval decision" is a path in a shell script, a
different path in a CI job, and a blob of text a model was handed. With it, all three say
`expense-approval`.

## The shape of the file

```json
{
  "configVersion": "1",
  "packs": {
    "expense-approval": {
      "path": "packs/expense-approval-1.2.0.pack.json",
      "matrix": "packs/expense-approval.matrix.json",
      "description": "May this expense be reimbursed without a manager's sign-off?",
      "expectedVersion": "1.2.0",
      "facts": {
        "/expense/amountUsd": {
          "source": "Snowflake FINANCE.EXPENSES",
          "hint": "amount_usd, formatted as a decimal string — a JSON number compares as unknown"
        },
        "/employee/costCentre": {
          "source": "Databricks hr.dim_employee",
          "hint": "cost_centre for the requester's employee_id, as of the expense date"
        }
      },
      "evidence": {
        "itemised-receipt": {
          "source": "SharePoint /Finance/Receipts",
          "hint": "one PDF per expense id; absent is a real answer, do not substitute the summary"
        }
      }
    }
  }
}
```

`jpack packs schema` prints the schema this is held to, and it is **closed**: every member
it does not name is rejected, so a misspelled key is an error rather than an intention silently
dropped. `configVersion` is a single integer as a string — `"1"` is the shape without graphs, `"2"`
the shape with them (ADR-0017), `"3"` the shape that may also ask for an audit trail
(ADR-0018), `"4"` the shape that may also require the reviewed set (ADR-0044), `"5"` the shape
that may also require comparable facts (ADR-0046), `"6"` the shape whose audit member may also
say whether its trail is chained (ADR-0047), `"7"` the shape whose audit member may also name
the public key its signing key is expected to have, and `"8"` the shape whose audit member may also
require that a decision's record be signed (ADR-0071); this runtime reads all eight. There is no minor
or patch component, because there is nothing to negotiate: a program either knows the shape or does
not.

Three things the file deliberately does **not** have:

- **No templating.** A pack assembled from variables at load time was never the pack anyone
  reviewed, and the reviewed artifact is the whole point of encoding a decision as a document.
- **No targets and no environments.** One file per environment, by convention:
  `jpack.json`, `jpack.staging.json`, selected with `--config`. Target blocks buy per-environment
  variation at the cost of a second place a pack's identity is decided.
- **No selection.** The file lists what a project can decide. It does not choose a pack for a
  request. That is the application's, for the reason the next section gives.

## The three owners

A decision that reaches an outcome has passed through three parties, and each owns exactly one
thing. Most trouble in practice comes from one of them quietly doing another's job.

### 1. The application selects

The application decides *which decision is being asked*. Not the runtime, not the model, and not the
pack: a pack that could nominate itself would be deciding whether it is authorized to decide, and
applicability is not authorization. A pack's top-level `applicability` says whether the pack applies
to the facts it was handed; it says nothing about whether it was the right pack to hand them to.

So selection is a line of your code, or a route, or a configuration table — and `jpack.json` is
where the ids that line uses are written down.

### 2. The agent gathers, and never invents

Everything a pack reads arrives as one facts document plus a tri-state evidence-availability
document. Someone has to produce them. When that someone is an agent, the `facts` and `evidence`
hints are what tells it where to look.

The hints are **non-normative guidance in your own words**. This runtime carries them and never
acts on one: it holds no credential, opens no network connection, and does not know what Snowflake
is. No hint is read, followed, or recorded — not even in the audit trail described below, which
records what was evaluated and never where a value was said to live. Because nothing else ever resolves a hint key, `packs validate` checks it against the pack
document — an `evidence` key must be a declared evidence-requirement id, and a `facts` pointer must
be one some condition reads (or an ancestor of one). A misspelled key is a failed check rather than
an instruction an agent follows. Reading the source is the agent's job, with the agent's own access
([ADR-0004](adr/0004-decline-http-api.md), [ADR-0006](adr/0006-authoring-lifecycle-in-the-client.md)).

The rule that makes the whole arrangement safe is one sentence:

> **A fact the agent cannot source is reported unknown. It is never guessed, inferred, or defaulted.**

That is not a nicety. The resolution model is built to handle `unknown` well — a rule with
`onUnknown: escalate` stops the decision and requests a handoff to the pack's escalation target (nothing
delivers it), and a fallback outcome is blocked
by an escalating unknown. All of that machinery is worthless if the gathering step fills the hole
with a plausible value first. An invented fact turns an escalation into an outcome, and the trace
will show a clean decision that nobody made.

Say so in the prompt, in the words of the pack: *if the Snowflake query returns no row, omit the
pointer; do not use zero.*

The evidence document is the same discipline in tri-state form: `present`, `absent`, or `unknown`.
`absent` means you looked and it is not there. `unknown` means you could not tell. They are
different answers and the pack may treat them differently.

### 3. The pack judges

Given facts and evidence, the pack alone decides. That includes deciding it does not apply: a
`not-applicable` result is the misrouting net. If the application selected the wrong pack — an
expense pack handed a procurement request — a well-written `applicability` catches it and returns
`not-applicable` instead of an outcome computed from facts that mean something else. Treat
`not-applicable` in production as a selection bug to investigate, not as a decline.

## The lifecycle: packs as code

A pack is source. It belongs in the repository beside the code that calls it, and it moves through
the same gate everything else does.

### Author

Use the `author_pack` prompt (in Claude Code, `/mcp__jpack__author_pack`). It walks the
scoping, the resolution-model shapes that avoid conflicts, the decimal-string and `onUnknown` rules,
and the prepared-facts ledger. Validate to `valid`; the diagnostics are self-sufficient.

### Build the matrix

Use the `test_pack` prompt. It builds the instance matrix: one row per declared outcome, a conflict
probe, an unknown probe per escalating rule, a missing-evidence probe, a not-applicable probe, a
forced-outcome probe per exception, and an ordered-comparison probe. Write those rows to the
`matrix` file, and the matrix becomes the pack's regression suite.

A matrix document is a `cases` array of rows that **share, with the bundled evaluation corpus, the
fields the comparator reads**. That is deliberate: your rows run through the same comparator its
rows do, so you get the byte comparison §8.3 defines rather than a looser one written for projects.

It is not a claim that a row moves between the two untouched, and this document used to overstate
it. Corpus admission requires members a project matrix has no place for — `pack`, plus `origin`,
`supportedExtensions`, `focus`, and `specSection`, all required there and optional or absent here —
and its schema closes the case object, so `expectedHandoffTarget` (below) is refused outright.
Lifting one of your rows into a corpus means supplying those members and removing any target
assertion and any citations (`cites`, below, which the closed schema refuses too). What you never
rewrite is the expectation, which is the half the shared comparator judges.

```json
{
  "matrixVersion": "2",
  "cases": [
    {
      "id": "over-limit-needs-signoff",
      "facts": { "expense": { "amountUsd": "250.00" }, "employee": { "costCentre": "R&D" } },
      "evidenceAvailability": { "itemised-receipt": "present" },
      "expectedDisposition": {
        "kind": "outcome",
        "outcomeId": "requires-manager-signoff",
        "reasons": [],
        "handoff": { "state": "none" }
      }
    },
    {
      "id": "receipt-unknown-escalates",
      "facts": { "expense": { "amountUsd": "250.00" } },
      "expectedDisposition": {
        "kind": "unresolved",
        "reasons": ["unknown"],
        "handoff": { "state": "requested", "triggeredBy": ["unknown"] }
      },
      "expectedHandoffTarget": { "kind": "human-role", "name": "Finance approver" }
    },
    {
      "id": "undeclared-evidence-key-is-refused",
      "facts": { "expense": { "amountUsd": "10.00" } },
      "evidenceAvailability": { "not-a-requirement": "present" },
      "expectedErrorClass": "malformed-input",
      "expectedErrorPhase": "preflight"
    }
  ]
}
```

Per row: `id` (unique, named so a mismatch can be pointed at), `facts` (required), optional
`evidenceAvailability` and `supportedExtensions`, and **exactly one** of `expectedDisposition` and
`expectedErrorClass` — a disposition and an evaluation error are never both produced, so a row
expecting both is refused. `expectedErrorPhase` is optional beside a class, and
`expectedHandoffTarget` is optional beside a disposition (below). Three further members
are optional and none of them decides anything: `origin`, a free string saying where the row's
*input* came from (`jpack packs suggest` writes `"generated"`, and `packs test` reports a count per
origin — see below); `focus`, one line saying what the row is probing; and `specSection`, the
section of the specification the row is about, which is what the bundled evaluation corpus uses the
member for. `matrixVersion` is optional and, when present, must be `"1"`, `"2"` or `"3"`; an omitted
version is read as `"1"`. Unknown members are rejected: a misspelled `expectedDispositon` has to be
an error, not a row that silently expects nothing — and so is a member spelled in another case, so
`Facts` and `ExpectedHandoffTarget` are refused rather than read as the members they resemble.

A row with a disposition passes when the disposition produced canonicalizes, under RFC 8785, to the
same bytes as the row's. A row with a class passes when the evaluation is refused with that class,
and with that phase when the row names one.

**`expectedHandoffTarget` is the one further assertion a row can make**, and it exists because §8.3
keeps your pack's configured escalation target *outside* the disposition — it is reported beside it,
as the payload's own `handoffTarget`. A pack edit that changes only `escalation.target.name`
therefore leaves every disposition byte-identical, and a matrix that compares only dispositions
stays green while your requests route to the wrong desk (ADR-0025). Declare the member and the row
compares it too:

- an **object** with `kind` and `name` — both required, neither empty — asserts that exact target;
- the literal **`null`** asserts that the evaluation reports **no** target, which is what an outcome
  that requests no handoff produces;
- **absent** asserts nothing, which is what every row written before this member existed does.

**It needs `matrixVersion: "2"`.** A matrix is a closed input — an older reader *rejects* a document
carrying a member it does not know rather than ignoring it — so adding a member moves the version,
and a matrix that declares `"1"` or declares nothing is refused by name if a row asserts a target.
The refusal tells you which version to declare.

It rides beside `expectedDisposition` only — a refused evaluation reports no target to compare, so a
row declaring it beside `expectedErrorClass` is refused when the matrix loads. It is an
**assertion**, not a coverage line: a mismatch fails the row, the pack, the run, and the exit code,
exactly as a disposition mismatch does, and the report carries `expectedHandoffTarget` and
`actualHandoffTarget` side by side so you can see which destination each names. A third value can
appear on the actual side: **`unavailable`**, printed as `unavailable (evaluation refused)`, which
means the evaluation was refused and reported nothing at all. That is deliberately not `null` —
`null` would say an evaluation ran and reported no target. Very long targets are reported truncated
with a digest tail, so a report stays a size you can read while two different targets still compare
as two.

What it holds is the target your pack *configures*: nothing here observes that a handoff was
delivered, that the named role or queue exists, or that anyone acted on it. It is the value
downstream integrations read to route the request, and this is what pins it.

The **graph** matrix has it too (`experimental graph test`, ADR-0032, `graphMatrixVersion "2"`):
`expectedHandoffTarget` asserts the composite's reported target — the result node's own — and
`expectedNodeHandoffTargets` asserts named nodes', each such node also named in `expectedNodes`. The
same semantics apply: decoded-value comparison, capped renderings in the report, and the target the
run reported — configured exactly when the disposition requested a handoff, null otherwise.

Beside the rows, `packs test` reports **coverage**: the probe classes your pack's own declarations
derive, and which of them some row states. There are two families.

The **disposition** family is one probe per producible declared outcome (one a rule, exception, or
fallback names), then `not-applicable`, `missing-required-evidence`, `unknown`, `conflict`,
`exception-escalation`, and `no-match`, each only where the pack makes it reachable, each witnessed
by what a row *expects*. It follows reachable behavior, not the `test_pack` prompt's list — the
prompt's forced-outcome probe cannot be witnessed by an expectation and is not derived, the prompt's
ordered-comparison *type* probe (a JSON number where a decimal string belongs) is deliberately still
not derived either, and `exception-escalation` and `no-match` are derived though the prompt's list
does not name them. The type probe stays a prompt question because the schema already pins an
ordered comparison's operand to a decimal string, so that mistake lives in how your facts are
*produced*, upstream of the pack; it is a named follow-up rather than a refusal.

The **boundary** family is `boundary:<pointer>:<literal>`: one probe per distinct fact pointer and
decimal value your conditions compare with `greater-than`, `greater-than-or-equal`, `less-than`, or
`less-than-or-equal`, witnessed by a row whose own *facts* place that pointer's value exactly at the
literal. A rule saying "5000 or more requires review" and comparing `greater-than "5000"` is two
individually valid members that disagree at exactly one input, and a suite with rows at 4999 and
5001 is green while saying nothing about it. Sites sharing a pointer and a value are one probe
however many operators compare them and however the decimal is spelled (`70` and `70.0` are one
boundary), and the missing sentence names the sites still unwitnessed — one entry per owning
declaration and operator, the first six of them — so you can open the pack at the right member.

The row also has to be one that could have reached the comparison, which §8's order decides.
`applicability` runs first, so any row whose expectation decodes exercised it. Every exception's
`when` is evaluated next, and missing required evidence does not stop that — §8 records it and halts
only after every exception has been inspected — so only a row expecting `not-applicable` fails to
witness an exception's boundary. A normal rule's `when` runs last, so a row whose expected reasons
include `missing-required-evidence` or `exception-escalation` does not witness a rule's boundary:
both prove the evaluation stopped before the rules. One threshold compared in two of those places
needs a row for each, because the row that stopped early genuinely never compared the other copy.
What it does not catch: a threshold written at the wrong
*number*, or a comparison reading the wrong pointer — both are questions about what the policy says,
not about which input distinguishes two encodings.

By default coverage informs and never gates: a missing probe is a fact about what your rows state,
not a failed row. A gate that wants more asks for it on `packs test`: `--min-coverage N` fails a pack
whose rows witness fewer than N percent of its derived probes, and `--require-boundaries` fails one
with a boundary no row witnesses (ADR-0080). A covered matrix is one that probes every derivable behavior; whether the rows are *right* is
still yours to judge against the policy text (ADR-0014, ADR-0023).

### Test strength

Coverage says which behaviors some row states; it does not say whether the rows would notice the
pack being slightly wrong. `jpack packs test --strength` (EXPERIMENTAL) asks that directly. For each
tested pack all of whose rows matched, it derives **variants** in memory, each one small change to
the pack's own declarations, and runs the pack's own matrix against each:

| Kind | The change |
| --- | --- |
| `bound-moved` | an ordered comparison's literal moved one unit down and one unit up, at the finest precision the pack authors that value in at that pointer (at most 10^-6) |
| `operator-reversed` | an ordered operator to its strict or non-strict twin and to its complement; `equals` and `not-equals` to each other |
| `condition-dropped` | one member removed from an `all` or an `any` |
| `outcome-swapped` | a rule's outcome, a `force-outcome` exception's outcome or the `fallbackOutcome`, to each other declared outcome |
| `on-unknown-changed` | a rule's or exception's `onUnknown` to the other value |
| `value-set-entry-removed` | Core `0.5.0` only: one entry removed from a value set some condition references |

Each kind visits only its own sites: a moved bound needs an ordered comparison with a decimal
literal, a reversed operator an ordered, `equals` or `not-equals` comparison, and a dropped
condition a member of an `all` or `any`. So an `in` over a literal array, a `literal` condition and
an `evidence-present` condition are changed only by being dropped from an enclosing `all` or `any`,
and not at all where none encloses them.

A variant is **noticed** when some row's result differs from its expectation (`noticedBy` names
the first such row, in matrix order) and **survived** when every row still matches. A change whose
result is not a pack this runtime admits under the same `specVersion` — dropping the only member of
an `all`, removing the only entry of a set — is counted **not derivable** and is never reported as a
survivor. A change the evaluator provably cannot see is not derived at all: removing a member or a
value-set entry that another one of the same array repeats exactly. No other equivalence is
detected.

**A survivor is either a gap in the matrix or a variant that behaves exactly as the pack does, and
the command cannot tell which. The result proves nothing about the pack or the policy.** Moving
`greater-than-or-equal "5000"` to `"5001"` survives a matrix with rows at 4999 and 5001 and none at
5000. That is a gap if an amount from 5000 up to 5001 can reach the pack; if every amount it is given
is a whole multiple of 10000, no input tells the two bounds apart and the variant is equivalent.
Which of these holds, only the policy owner knows. The text output prints each survivor with the change in the pack's own words
and a hint of a row that may notice it — for a moved bound, the value at which the two bounds
disagree and, when that is the literal, its `boundary:` probe:

```text
  strength: 7 variants derived, 5 noticed, 2 survived; 0 changes not derivable
    survived rules/expense-threshold/when:bound-moved:5001 (rule "expense-threshold"): /expense/amount greater-than-or-equal "5000" → greater-than-or-equal "5001"
      hint: a row that places /expense/amount at 5000 and reaches this comparison may notice it (the boundary:/expense/amount:5000 probe)
```

Each id is built from where the change is and what it is (`<declaration>/<pointer>:<kind>[:<new
value>]`), the variants are sorted by id, and two runs over an unchanged project print the same
bytes. Authored text that has to be rendered differently in an id (a control character, say) is
followed by `#` and a short digest of the exact text, so two such values never share an id. Ids
survive edits elsewhere in the pack, with two exceptions: a condition's place in its `all` or `any`
is part of its id, so reordering members renames them, and a moved bound is stepped at the finest
precision the pack writes that value in at that fact path, so adding `"5000.00"` beside `"5000"`
turns `…:bound-moved:5001` into `…:bound-moved:5000.01`. The JSON payload lists every variant under each pack's `strength` member, with the counts
(`derived`, which is noticed plus survived, and `notDerivable`), and sums them under the run's
`strength` member. Both members appear only under `--strength`. Nothing is written beside the pack.

Variants run only for a pack whose matrix ran, has a row, all of whose rows matched, and which the
evaluator admits for some row's capability set; otherwise the pack's `strength` is `skipped` with the
reason. The work is one admission per change and at most one matrix run per variant, one variant at
a time. `--max-variants N` (default 1000) bounds the changes one pack may derive. Every selected
pack with a matrix is counted before any pack's rows run, and a pack that derives more refuses the
whole run before any variant of any pack runs (`JPS-RESOURCE-STRENGTH-VARIANTS`, exit `3`), so the
worst case is N admissions and N × rows row evaluations per pack. Outcome swaps grow as
declarations × outcomes, which is why the ceiling exists.

By default the run informs and moves no exit code. `--fail-on-survivor` makes a pack whose matrix
ran fail when a variant survives or none could run, named `fail-on-survivor` in
`unmetRequirements`, and the run exits `1`. A pack with no matrix is untouched;
`--require-matrix` is what fails one. `--fail-on-survivor` and `--max-variants` are refused without
`--strength` (ADR-0084). The option is on the CLI only.

### Let the pack suggest the inputs

Coverage names the gap; `jpack packs suggest` offers the inputs that would close it, derived from
the pack's own literals ([ADR-0024](adr/0024-suggest-candidate-row-inputs.md)):

```bash
jpack packs suggest --id expense --write candidates.json
```

What comes back is a `candidatesVersion`/`candidates` document, and every candidate carries an `id`,
`origin: "generated"`, a `facts` document, sometimes an `evidenceAvailability`, and a `rationale` —
a sentence saying what it places and why the pack implies it, closed by the sentence every candidate
ends with: no expectation is stated, write one from the policy text or delete this candidate.
**It carries no expectation, and that absence is
the whole point.** The expectation is the member that says what your pack *should* decide; deriving
one from the pack would only tell you what the pack already does. So the generator supplies the half
a machine can supply — the input — and leaves you the half only the policy text answers.

Refusals hold that line, and none of them is new code. Point a `jpack.json` `matrix` at a raw
candidate file and the matrix loader rejects the root members it does not know. Paste a candidate
into a `cases` array and you meet two more, in this order:

```
the matrix has a member this runtime does not know, or a member of the wrong type: ... unknown field "rationale"
row "suggest:expense:value:/expense/amount:5000" must declare exactly one of expectedDisposition and expectedErrorClass: ...
```

The first is what a **verbatim** paste hits: `rationale` is a member of no row, so the whole matrix
is refused before any row is examined — which is also the layer that keeps the generator's own prose
out of anything that could be scored. Delete the `rationale` and you meet the second, which is the
one that names the work still to do. Then you write the expectation. For an outcome disposition that
is `kind`, `outcomeId`, `reasons`, and `handoff`, authored from the policy text — those four are the
shape of *your* act, not a check the loader performs; what it enforces is the weaker "exactly one of
`expectedDisposition` and `expectedErrorClass`". And **deleting a candidate the policy does not
decide is a first-class outcome** — a candidate is an offer, not a demand.

Per pointer the values are: the compared literal itself; one unit either side of it *at the
precision the pack authored it in* (`"5000"` steps by 1 to 4999 and 5001, `"70.0"` steps by 0.1 to
69.9 and 70.1); the midpoints between adjacent literals, which are always themselves decimal strings
because 2 divides 10; and one unit outside the outermost literals. That is at most `4n+1` values for
a pointer compared against *n* distinct literals. One value spelled two ways is one literal (`70`
and `70.0` derive one lattice), and its step comes from the *finest* spelling your pack authored, so
reordering two rules changes neither the values you are offered nor the step between them. What it
can change is the *text*. The candidate at the literal is placed and named in the first-authored
spelling a reviewer can read — a spelling past the 128-byte budget is reported and skipped over for
this purpose, so which one is offered does not depend on declaration order either — and every
rationale sentence that quotes that authored literal — the at-literal
candidate's own, and each candidate stepped from it — follows the same spelling. Rationale
sentences also name the rules that own a comparison in *declaration* order, so reordering can
rewrite rationale text even where every spelling is identical. Both are strings only: no offered
value and no step moves
([ADR-0024](adr/0024-suggest-candidate-row-inputs.md) records that the group carries the
first-declared spelling, exactly as ADR-0023's probe does).

`--include-hugs` adds one more pair per literal, two decimal places finer than the authored
precision — 4999.99 and 5000.01 beside 4999 and 5001 — taking the bound to `6n+1`. It carries the
same `10^-6` floor the unit step does, so "two places finer" is exact only below five authored
digits: a literal authored at five digits is hugged one place finer instead of two, and one at six or
more has no finer pair to offer and gets none. Both narrowings are reported as skipped dimensions
(`clamped-hug`, `unavailable-hug`) and the clamped pair's rationale names the distance it actually
carries — a pair quietly delivered one place finer would read as the pair the flag names. It is
**off by default**, and the reason is evidence rather than taste: the corpus study behind
[ADR-0024](adr/0024-suggest-candidate-row-inputs.md) found authored test values already piled up on
the thresholds and within 0.01 of them, and almost nothing in the gap between. Authors already hug;
what authorship misses is the unit step at the precision the policy was written in. Pass the flag
when you want the hug mechanized anyway.

Each stated member of an `in`, `equals`, or `not-equals` operand gets a candidate too, and so does
the absence of a pointer, and the three tri-states of each declared evidence requirement.

**Composition is one factor or axis at a time.** A value or membership candidate varies exactly one
pointer and holds the rest at a base assignment; an evidence candidate varies no pointer at all and
moves the availability axis instead; and with no `--base`, the single absence candidate states no
facts at all, because there is nothing to hold the other pointers at. So the count grows with the
number of pointers and axes and never as their product. `--base <rowId>` makes that base an
already-reviewed row of your matrix, which is what makes a candidate read as "this reviewed row,
with one pointer moved to a value the pack's own literals imply". Candidates hold that row's
`evidenceAvailability` as well as its facts:

- a value, membership or absence candidate carries the row's document unchanged, or states none when
  the row states none;
- an evidence candidate is the row's document with the one requirement moved, or a document naming
  only that requirement when the row states none;
- a row whose document is not an object declines the evidence axis under `unmovable-base-evidence`,
  and the other candidates carry the document unchanged.

So a candidate no longer loses the evidence its row stated. Whether it then reaches the rule it was
derived to probe is up to the row: a row that marks a required requirement `absent` or `unknown`,
or a row the pack does not apply to, stops every candidate made from it where it stopped the row.
Without `--base`, the facts carry only the varied pointer. The generator never synthesizes a plausible-looking full record: that would be
it inventing a policy world.

Where your base row already *states* something at the pointer's path that the placement would have
to replace — a scalar to descend through, an explicit `null`, or an array position RFC 6901 does not
address — the candidate is declined and the reason is reported under `unplaceable-pointer`, never
forced: overwriting a stated answer would change the base beyond the one thing a candidate varies.

The report and the candidate document are two artifacts. `--format human|json` renders the *report*
about the run — the counts, the pack identity each candidate came from, and every skipped dimension
— while `--write` emits the document. `--write -` and `--format json` are **refused together**,
because one stream cannot carry two documents; and when `--write -` takes stdout for the document,
the report goes to **stderr**, so a piped stdout is exactly the document's bytes and the skipped
dimensions are still stated:

```bash
jpack packs suggest --id expense --write - > candidates.json   # report on stderr, document in the file
```

It decides nothing and gates nothing. It runs no evaluator, moves no exit code, and writes nothing
unless you pass `--write <file>` or `--write -`; a destination your configuration declares as a
pack, a matrix, a graph, or a `rows` document is refused by name — including when you reach it
through a symlinked spelling of your project directory, and including when your *configuration*
names that document through an alias of its own, because both ends are resolved before they are
compared. Past `--max` (500 by default) the run
refuses rather than truncating, because a truncated candidate set looks exactly like a complete one;
the cap is charged as candidates are composed, so a low `--max` stops the derivation there rather
than letting it run to the end and refusing after the fact. `--max 0` and a negative one are refused
outright rather than read as the default. There is a 16 MiB
bound on the emitted document as well, charged on the file as it would be *written*, which `--max`
cannot stand in for: every candidate carries a whole facts document, so a `--base` row that is wide
— or merely deeply nested, which the emitted document's indentation multiplies again — multiplies
by the candidate count, and crossing it refuses whole. The number that refusal names is a **bound**
rather than a measurement — each candidate is charged its written encoding plus a fixed envelope,
deliberately a little more than the framing costs — and the remedy that lets a run of this shape
finish is a narrower `--base` row. A pack using draft-RFC collection quantifiers has
that dimension reported as *skipped*, never silently left out. Two runs over an unchanged pack write
identical bytes.

**The honest limit.** A generator that makes coverage cheaper to reach, under unchanged review
discipline, makes cheaply-justified coverage. Nothing here stops someone running each candidate
through the evaluator and pasting the answer — that is ADR-0014's circular oracle, and it is exactly
as open as it always was. What this measures rather than prevents is how much of a suite the
machine supplied: `packs test` reports **origin counts** per pack, in both formats —

```
- expense [mismatch]: 13/14
  coverage: 5/5 derived probes are witnessed by a row
  origin generated: 12/14 row(s) declare it
```

— and a suite where 12 of 14 rows declare a generated origin is a suite worth a longer look. The
count never gates: `origin` is deletable in one edit, so a gate would teach the deletion and destroy
the only signal there is. If you find yourself writing an expectation for *every* candidate rather
than deleting some, that is the signature this design is watching for.

### Before you move a line, compare the versions

A revised rule changes answers, and `packs test` only finds the changes where a row with an
expectation already sits. To see every input the revision decides differently before you write any
new expectation, evaluate one set of inputs under both versions
([ADR-0045](adr/0045-compare-two-versions-of-a-pack.md)):

```bash
git show HEAD:packs/expense.json > expense-before.json
jpack experimental compare expense-before.json packs/expense.json --inputs candidates.json
```

The inputs are your matrix, whose expectations play no part in the comparison, or the candidates document
`packs suggest` wrote, which holds the inputs nearest each line the pack draws. The report lists the
inputs whose results differ, with both results and what changed, and counts the rest. A difference
says the two versions disagree; the policy text says which is right, and a difference is not an
expectation. The command opens no project, so it records nothing and consults no lock, and it exits
0 whenever it ran.

Beside those totals it counts the inputs that were `unresolved` under both versions
(`inputs.unresolvedUnderBoth` in the JSON payload), whether they differ or not: an input that
reaches no outcome under either version cannot show a change in which outcome it gets. When that is
every input, the human output says the comparison could not see a change in any outcome. Candidates
from plain `packs suggest` can do that to a pack that reads more than one fact: each states only the
pointer it varies, so a rule that reads another pointer is unknown, and where that rule escalates an
unknown every candidate is unresolved under both versions and a moved threshold reports `0 differ`.
Candidates written with `--base <rowId>` carry a reviewed row's other facts and its evidence, and
reach the rules the row reaches.

Two packs with different ids are compared too, since comparing two decisions may be what you meant,
but they are two decisions rather than two versions of one. When both ids were read and differ, the
human output says so on its first line, and the JSON payload carries `"differentDecisions": true`.
An id is read from an evaluation that succeeds, so when no input is evaluated (an empty candidates
document) or every evaluation under one pack is refused, there is neither the warning nor the
member, and their absence does not establish that the ids match.

Compare reports dispositions and handoff targets and nothing else. Annotations, and every other
member that never reaches a disposition, are outside what it compares: a revision that only changes
an outcome's annotations, or moves a threshold where no input falls between the old and new values,
reports `0 differ`. Compare's output does not say so, so that its bytes stay as they were; its help
and this guide do. To see those changes, add `--structural`. With that option the JSON payload gets
a `structural` member, a string holding the same bytes as the `diff` member `packs diff --format
json` writes for the same two packs (next section), and the human output appends that comparison's
text. Without the option, the output is
the same as before, byte for byte. With it, both packs must load, so a pack the loader refuses makes
the whole run refused, with the loader's code.

### Compare the documents, member by member

`jpack packs diff` compares two pack documents as written (EXPERIMENTAL;
[ADR-0086](adr/0086-compare-two-pack-documents-member-by-member.md)). It loads each pack the way
the Go API's `sdk.Load` does, evaluates nothing, needs no inputs and opens no project. Its bytes are
those of the `view.Diff` that `sdk.Diff` returns:

```bash
jpack packs diff expense-before.json packs/expense.json                  # short text
jpack packs diff expense-before.json packs/expense.json --format json    # the envelope; "diff" holds the JSON
jpack packs diff --base expense-base.json mine.json theirs.json          # three-way
```

A structural difference says what the documents say differently. It does not say that any input
is decided differently; compare shows that.

**What is compared.** The pack's own members (everything outside the keyed collections: `id`,
`version`, `title`, `decision`, `applicability`, `fallbackOutcome`, `escalation`, `metadata`, vendor
extensions and the rest) are compared by JSON Pointer from the document root. Each keyed collection
is compared by key: `evidenceRequirements`, `sources`, `outcomes`, `rules`, `exceptions` and
`valueSets` by `id`, and the entries of a value set by their value. When a set repeats a value
(Core §6.9), each entry holding it is keyed by its occurrence among them, in document order. A member
present in one version only is reported added or removed, whole, as the view writes it. A member
present in both is reported changed, with each member that differs under a pointer relative to it
and its old and new values. Numbers are compared as written, so `1.50` and `1.5` differ.

**Annotations.** Under Core 0.5.0, annotations are compared at the pack, on each outcome and rule,
and on each value-set entry. Each key is compared as one value, a string or a list, with no key
treated apart from any other. They appear in an `annotations` member beside `members`, never as
pointers into `extensions`. An extensions object that holds only annotations counts as the empty
object it is without them. Against `"extensions": {}` it is the same object. Against an absent one,
adding a member's first annotation, or removing its last, is reported once, as an annotation. An
empty object against an absent one is reported at `/extensions`. Beside a vendor member, an
extensions object that is absent in one version is not told apart from one that is empty: either
way each vendor member is reported by name, under `/extensions/<name>`. Under a specVersion without
annotations or value sets, the `annotations` and `valueSets` members are absent from the output,
not empty.

**Which orders count.**

| Array | Order |
| --- | --- |
| the members of each keyed collection, and the entries of each value set | reported apart from content, in an `order` member over the members present in both versions, or three-way in both first and second (Core §4 keeps collection order for display; it has no evaluation meaning) |
| `escalation.routes` | reported (Core §6.7 makes routes ordered) |
| the strings of an annotation list | reported (Core §5: part of the bytes) |
| every other array, the conditions of `all` and `any` among them | reported: Core does not make them sets, though reordering the conditions of `all` or `any` changes no result |
| `escalation.triggers` and a route's `triggers` | ignored (Core §6.7 makes them sets) |
| object members, an annotations object's keys among them | ignored |

Two arrays of one length are compared position by position. Two arrays of different lengths are
reported whole, and a set inside a value reported whole is still compared as a set.

Three-way, the order is read over the members both first and second hold, and each version lists
those of them it holds. A rule both descendants add, at different places, is an order `conflict`,
although the base never held it.

**Absent is not empty.** An optional collection that is absent and one that is an empty array hold
the same members, but they are different documents. When one version has the array and the other
does not, the collection carries `"present": {"old": …, "new": …}`.

**Different ids and specVersions.** Two packs whose ids differ are compared anyway. The id is
reported as a changed pack member, the JSON carries `"differentDecisions": true`, and the text says
`DIFFERENT DECISIONS` on its first line. Two packs of different specVersions are refused with
`JPS-DIFF-MIXED-SPEC-VERSION` (exit 2). Which members a document may hold depends on its version, so
a cross-version comparison would report value sets as added for a reason that is the version, not
the document.

**The JSON form** (`diffVersion` `"1"`) is canonical JSON. These are its members:

- `diffVersion`, `differs`, and `differentDecisions` (only when `true`);
- `old` and `new`: each pack's `id`, `version`, `specVersion`, `digest` and, when declared,
  `profile`;
- `pack`: `members` and, under 0.5.0, `annotations`;
- one member per collection, each `{"changes": […]}`, with `order` and `present` when they differ.

A changed member is `{"pointer", "change", "old", "new"}`, where `change` is `added`, `removed` or
`changed` and an absent side is left out. An annotation is the same object with `key` in place of
`pointer`. A collection change carries `id`, or `value` and `occurrence` (above 1) for an entry. It
is either whole (`change` with `old` or `new`), or `"change": "changed"` with `members`, and also
`annotations` on an outcome, rule or entry and `entries` on a value set. The same pack bytes give the
same output bytes.

**Three-way.** `--base <pack>` compares the two packs given, first and second, with their common
base (`sdk.ThreeWayDiff`). Its JSON carries `threeWayDiffVersion` `"1"` and a `conflicts` count in
place of `diffVersion`, and `base`, `first` and `second` in place of `old` and `new`. Each member,
annotation, order and presence that differs anywhere carries a `status` in place of `change`, with
its value in each version under `base`, `first` and `second`. A collection member present in all
three carries no status of its own; its `members`, `annotations` and `entries` carry them:

- `first`: only first changed it from the base;
- `second`: only second changed it;
- `both`: both changed it the same way;
- `conflict`: both changed it, differently.

The text ends with the count of conflicts. Nothing is merged. Every new version differs from its
base in `version`, so a three-way comparison of two releases of one base usually reports `/version`
as a conflict.

**The text** opens with a header line and one identity line per pack, then one section per part
that differs: `pack:`, `outcomes:` and so on. It writes every string taken from a pack (ids,
values, annotation keys, and any pointer holding a character other than a letter, a digit or one of
`._~-`) as JSON in printable ASCII, as the annotation surfaces do ([ADR-0076](adr/0076-show-annotation-text-recoverably-on-every-surface.md)).
When nothing differs, it ends with `no structural differences`.

```text
outcomes:
  "decline" changed:
    annotation "severity" changed: "medium" -> "high"
rules:
  "over-limit" changed:
    /when/value changed: "5000" -> "4000"
```

The command reads no `jpack.json`, takes each pack as a local file and never from standard input,
reports a pack the loader refuses with the loader's code, and exits 0 whenever the comparison ran.

### Review

**Approval is the pull request.** There is no approval state in the file, no `approved: true`, and
no workflow in this runtime. A pack merged to your default branch is the approved pack because your
branch protection says so — the review, the reviewers, and the audit trail are your version
control's, which already does this properly and is already what your auditor asks for. A boolean in
a JSON file that its own author flips is a decoration.

**Read the whole pack, as written.** `jpack packs describe` writes one pack for a reviewer to read
(EXPERIMENTAL; [ADR-0074](adr/0074-describe-a-loaded-pack.md)). It loads the pack the way the Go
API's `sdk.Load` does, evaluates nothing and opens no project; its bytes are those of the
`view.PackView` that `sdk.Pack.View` returns:

```bash
jpack packs describe packs/intake.json                 # Markdown, for a pull request or a review
jpack packs describe packs/intake.json --format json   # the envelope; its view member holds the canonical JSON
jpack packs describe packs/intake.json --format json | jq -j .view   # the canonical JSON bytes themselves
```

The view is faithful: every member of the document is carried and nothing is inferred, an absent
member is left out and a present empty one is shown as empty, rules, exceptions and every operand
keep document order, and numbers and decimal strings are shown exactly as written — `1.50` stays
`1.50`. It is deterministic: the same pack bytes give the same view bytes. It does not explain an
evaluation, cover a matrix or summarise across rules. A pack the loader refuses is refused with
its code, and nothing is described. Describing is not evaluating: a pack whose
`metadata.requiredExtensions` names an extension this runtime cannot evaluate is admitted and
described in full, and `experimental evaluate` refuses the same pack. An absent `profile` is shown
as absent, never as the schema's default; the evaluator applies that default whether or not the
view shows it.

The canonical JSON, view version `2`, is one object with three members and no trailing newline:
`digest` (`sha256:` and the hex SHA-256 of the exact bytes read), `pack` (the document, member for
member) and `viewVersion`; the view of a Core `0.5.0` pack has a fourth, `severity`, after `pack`
(below). Object members are ordered by the UTF-16 code units of their names and
strings carry the RFC 8785 escapes; a number is written as the literal token the document holds,
not in RFC 8785's number form, which would rewrite `1.50` as `1.5`.

The Markdown, view version `2`, is a title heading and a list of the pack's id, version, spec
version, profile when the pack states one, digest, view version and description, then one section
per member in the order a reviewer reads a pack: Decision, Applicability, Outcomes (a table of id,
label and description, with a Severity column for a Core `0.5.0` pack, then each outcome's
extensions), Rules (one heading per rule, numbered in
document order, with its condition as a nested list), Exceptions, Fallback outcome, Escalation,
Evidence requirements, Sources, Metadata and Extensions. A section the pack has no member for is
left out; a member that is present and empty reads `*empty*`. A condition is a list item — `literal
true`, `all of:`, `any of:`, `not:`, `fact <path> <operator> <value>` with the path and the value as
canonical JSON, or `evidence present <id>` — with its operands nested two spaces deeper. An
extensions member is listed by name, each value as canonical JSON.

Every string taken from the pack is escaped by one rule, so that no Markdown syntax in pack text
can add a heading, a list item, a table cell, a link, an image, emphasis, a code span, raw HTML or
an entity to the rendered document:

- every ASCII punctuation character is written with a backslash before it, which CommonMark
  renders as the character itself;
- each run of characters that `internal/display` replaces in terminal output — control
  characters, format characters including the bidirectional overrides and isolates, and the line
  and paragraph separators — is written as one code span naming each code point, such as
  `` `U+202E` `` or `` `U+000D U+000A` ``, so a newline cannot start a line and a bidirectional
  control cannot reorder what a reviewer sees;
- a space at either end of the string is written as `&#32;`, so it is neither trimmed nor read as
  a line break;
- every other character is written as itself.

A string in a position the evaluator matches on — a fact's path, every string and member name
inside a fact's value, an extension's name, and every string and member name inside an extension's
value — is also written in ASCII when it holds any code point outside U+0020 to U+007E. Beside the
escaped text, in a code span, comes its canonical JSON with each such code point written as a JSON
`\uXXXX` escape (two, a surrogate pair, beyond U+FFFF) and a backtick as `\u0060`, for example
`` (ASCII `"/amount\u3164"`) ``. The span then holds only printable ASCII and no backtick, so
nothing in it can end it. Two matched strings that render alike — a Hangul or Braille blank, an
invisible combining mark or variation selector, a space other than U+0020, a decomposed letter
beside a precomposed one, a letter of another script that looks like a Latin one — differ in their
ASCII forms; a pure-ASCII string has none and renders as before. The marking stops there: free text
— the title, descriptions, labels, a rationale, a citation, an id — is not marked, so a look-alike or
an NFC/NFD difference in it is not detected. The canonical JSON is unchanged and writes such
characters as themselves, as RFC 8785 does; a tool that compares matched strings should compare
the JSON, not the Markdown.

No line of the rendering begins with pack text: each follows a heading marker, a list marker and
label, or a table pipe. The escaping makes the source harder to read than the rendering.

Escaping does not stop every link. A GitHub-flavoured renderer links an email address it finds in
text even when every punctuation character of it is escaped, so a pack string `ops@example.com`,
written `ops\@example\.com`, can still render as a `mailto:` link. A forge that shows the Markdown,
in a pull request or a code-review comment, also links `@` mentions, `#` and cross-repository
references and commit ids it finds in the rendered text, and a mention notifies its owner. A caller
that posts the view on a forge should attach the Markdown as a file, or put it inside a fenced code
block whose fence is longer than any run of backticks in the Markdown; inside it nothing is
rendered or linked.

**Annotations and value sets (EXPERIMENTAL).** A Core `0.5.0` pack (RFC 0031,
[ADR-0075](adr/0075-admit-the-staged-draft-selector-0-4-0-draft.md),
[ADR-0077](adr/0077-admit-core-0-5-0-and-retire-the-staged-selector.md)) can label its root, its outcomes, its rules and its
value-set entries with annotations under `org.judgmentpack.annotations`, and can declare root
`valueSets` that a fact `in` condition names with `valueSet` instead of an inline list. The view
shows the document as written, never its evaluation form: in the canonical JSON both are members
like any other, and in the Markdown a condition with a reference reads `fact <path> in value set
<id>`, never expanded, and a `Value sets` section after Exceptions lists each set with its entries
in document order, each entry's value as canonical JSON (written in ASCII beside, like a fact's
value), its description and its extensions. An annotations member is written in its place among
the extensions it belongs to, by name, then one item per key: `key: value` for a string, and the
key with one nested item per value for a list, so a one-element list never reads as a string. An
annotation's key and text are escaped like every pack string and written in ASCII beside when they
hold a code point outside printable ASCII or two adjacent spaces, because a filter matches on them;
in that form each space of a run is written `\u0020`, so the run survives a renderer that collapses
it. Text that holds a right-to-left letter, an Arabic letter or an Arabic digit (bidirectional
class R, AL or AN) is written only in ASCII, as `` (ASCII only `"\u05d0"`) ``, so it cannot reorder
the text of its line, and so is text that begins with a mark (general category M, such as a
combining accent), which would otherwise join the syntax written before it
([ADR-0078](adr/0078-keep-annotation-text-from-reordering-its-line.md)).
Other display data, such as a description, is not isolated this way. Under any other
`specVersion` neither member is admitted: a root `valueSets` member is refused as a member the Core
object does not name (`JPS-STRUCTURE-UNKNOWN-MEMBER`), and an `org.judgmentpack.annotations`
extension is refused as a reserved extension name (`JPS-STRUCTURE-EXTENSION-NAME`), so such a pack
is never described. Describing these members left the view version at `1`.

**Outcome severity (EXPERIMENTAL).** The view of a Core `0.5.0` pack lists each outcome's severity
under the Spec's annotation vocabulary `1.0.0` (`spec/annotation-vocabulary.md`,
[ADR-0088](adr/0088-check-the-outcome-severity-vocabulary.md)). An outcome's level is the value of
its `severity` annotation when that is exactly `low`, `medium`, `high` or `critical`; an outcome
that states no severity, or a value that is not a level — `"High"`, `["high"]`, a look-alike
letter — has none, and none is supplied. The value as written is still listed among the outcome's
extensions. The JSON's `severity` member holds `outcomes` (each outcome's `id`, and its `severity`
when it has a level, in document order), `mostSevereFirst` (the ids of the outcomes with a level,
`critical` first, those of one level in document order), `unranked` (the others, in document order)
and `vocabularyVersion` (`"1.0.0"`). It sits beside `pack`, so `pack` stays the document. In the
Markdown, the outcomes table reads `| Id | Label | Severity | Description |`, the Severity cell
holding the level or nothing, and two lines follow it: `- By severity, most severe first, as the
author states it (annotation vocabulary 1.0.0):` and `- With no severity level, none stated or a
value that is not a level, in document order:`, each with the ids, or `*none*`. The level is the
author's statement: the view writes no number for it, and derives no severity for a rule, the pack
or a disposition. A view of a pack under another `specVersion` has no `severity` member and the
three-column table. Listing it moved the view version to `2`, for every view; a view of a Core
`0.3.0` or `0.2.0-draft` pack changed in its version line alone. The filtered view and `packs diff`
are unchanged, and `packs diff` reports a severity change as it reports any annotation change.

**Filter by annotation (EXPERIMENTAL).** `--filter key=value`, which repeats, shows only the outcomes
and rules whose annotations match every criterion; `sdk.Pack.FilteredView` returns the same
`view.FilteredView`:

```bash
jpack packs describe packs/expense.json --filter category=threshold
jpack packs describe packs/expense.json --filter category=threshold --filter review-cycle=monthly
jpack packs describe packs/expense.json --filter category=threshold --format json | jq -j .filteredView
```

A criterion matches an annotation with its key whose string is the value, or whose list holds it.
Every criterion must match (all, never any): to see what any of several values match, run the
filter once per value. Keys and values compare by exact code point, with no case folding, Unicode
normalization or trimming, so `Café` written precomposed and written decomposed are two values. A
filtered view is not the pack, and both encodings say so: the canonical JSON is one object with the
members `digest`, `filter` (the criteria, ordered by key and value, and `match`, `"all"`),
`filteredViewVersion` (`"1"`), `id`, `outcomes` and `rules` (each with `count`, the number in the
pack, and `matched`, each match with its JSON Pointer in the pack and the member as the view
writes it, in document order), `profile` when the pack states one, `specVersion`, `title` and
`version`, and no `pack` or `viewVersion` member. The Markdown opens with a heading `Filtered
view:` and the title, a sentence saying it is not the pack, the identity, the filter, and
`Outcomes matched: N of M` and `Rules matched: N of M`; each match follows under a heading that
gives its position, such as `Rule 3 of 5`, written as the view writes it. A criterion that no
annotation could hold — a key outside the schema's pattern, an empty value, a value longer than 256
characters, holding a character an annotation string may not hold (a control, a line or paragraph
separator, a bidirectional format character or an invisible one) or beginning or ending with white
space, a repeated criterion — is refused, and so is a pack under any other `specVersion`, rather
than shown with nothing matched, because it cannot carry annotations; the CLI reports both as
`JPS-INVOCATION-FILTER` and describes nothing.

**Annotation text can be read back (EXPERIMENTAL).** Core `0.5.0` §9.2 requires that wherever a consumer
lists annotation keys or values, or states a filter, every character outside printable ASCII can be
recovered from what it shows ([ADR-0076](adr/0076-show-annotation-text-recoverably-on-every-surface.md)).
In the Markdown, annotation text and each criterion of a filter are written in ASCII beside, or
only in ASCII when they could reorder their line, as above, so a criterion reads as the annotation
it was picked from. A refused criterion's message
names a refused character by its `U+` number and quotes a refused key in ASCII, and so does the
validator's message for a refused annotation key. The canonical JSON writes each key and string as
its exact code points, as data: a tool that displays annotations from it is bound by the display
rules of §9.2 itself.

The view is held by hand. The Markdown and canonical JSON under `sdk/view/testdata/expected`, for
one every-member pack of each admitted specification version, for the adversarial-strings fixture,
for the outcome-severity fixture and for the annotated example of Core `0.5.0`, are written from the format above and the fixture, never recorded from
a run. The filtered view's expectations are written by hand in its tests. Over every
bundled conformance case, evaluation-corpus pack and purpose-built fixture the loader admits, a
check derived from the input document finds every string and number of the document in its
section of the Markdown, in document order, and the schema walk holds the canonical JSON to every
member of the document.

### Declare the reviewed set

One command, run whenever the law changes on purpose:

```bash
jpack packs lock
```

It writes `jpack.lock.json` beside your configuration: the digest of the configuration's exact bytes
and of every pack and graph it declares ([ADR-0019](adr/0019-reviewed-set-lock.md)). Matrices and
`rows` documents are not pinned — they are read by `packs validate`, `packs test`, and `graph test`,
none of which records or decides, so a fixture edit is not an amendment. Commit it with
the change it pins. Running it *is* the amendment — it is how the project says, in a file a reviewer
diffs, that this is the law now — and it approves nothing, exactly as the paragraph above says. The
file is generated and deterministic, so re-running it over an unchanged tree leaves no diff to read.

`jpack packs verify` is the other half, and it belongs in the CI line below: it names every
difference between the tree and the reviewed set — `config-drift`, `document-drift`,
`document-missing`, `lock-entry-missing` for a pack the configuration declares and the lock does
not, `locked-but-undeclared` for one the lock names and the configuration dropped, and
`path-mismatch` for an entry recorded at a path the configuration does not declare — and exits `1`
on any of them. It reports what changed and never whether the change was right: a runtime cannot tell
an amendment from tampering, and only the people reading the diff can.

The file's *presence* is the whole of the opt-in. No `configVersion` moves, nothing in `jpack.json`
points at it — a configuration that named its own lock could rename it — and a project without one
behaves exactly as it did before this existed.

A host that runs a pack outside the project, from a copy it took earlier, asks the lock about that
copy instead of the tree ([ADR-0072](adr/0072-lock-coverage-without-a-project.md)):

```bash
jpack packs covers --lock jpack.lock.json --id intake --pack frozen-intake.json
```

It opens no project. It reads the lock with the same decoder and byte limit as every other reader
of it, hashes the file's exact bytes, and exits `0` when the lock's entry for `intake` pins them and
`1` with `document-drift` or `lock-entry-missing` when it does not. With `--config jpack.json` it
also names `config-drift`, `path-mismatch` and `locked-but-undeclared` for that one id, as
`packs verify` would. `--graph-id` with `--graph` asks the same of a graph. A file it cannot read,
or a lock that is not the shape `packs lock` writes, is a refusal with `status: "error"`, never a
"not covered".

### Gate it in CI

```bash
jpack packs validate && jpack packs lint && jpack packs test && jpack packs verify
```

`packs validate` checks the configuration and, per pack, seven named steps: the declared path
resolves inside the configuration's directory; the document validates through the semantic layer;
an `expectedVersion` pin equals the document's `version`; the filename, when it follows the
convention, agrees with both; every hint key names something the document has; a declared matrix
loads as rows; and, for a Core `0.5.0` pack, each outcome's severity is a level of the Spec's
annotation vocabulary (`annotation-vocabulary`).

The last step applies annotation vocabulary `1.0.0`, the one this binary carries
([ADR-0088](adr/0088-check-the-outcome-severity-vocabulary.md)). It reads only
`/outcomes/<i>/extensions/org.judgmentpack.annotations/severity`, never the key on a rule, the root
or a value-set entry, and matches `low`, `medium`, `high` and `critical` by exact code point; a
list is refused, a one-element list included. Each outcome whose value is not a level is one
`JPS-VOCABULARY-SEVERITY-VALUE` error at its pointer, naming the outcome and the value, and the
check fails, so the pack fails and the run exits `1`, though Core admits the pack. It runs after
Core: for a pack under another `specVersion` (`spec-version`), a pack Core refuses (`core-refused`,
where the document check carries Core's diagnostic and the vocabulary adds none) and a profile this
runtime does not read (`profile-unsupported`), the check is `skipped` and says why. A pack whose
only Core finding is a required extension this runtime does not support is checked. The JSON entry's
`vocabulary` member states the vocabulary, its `version`, the `result` (`pass`, `refused` or
`not-checked`), the `reason` and Core's layer when not checked, and the `findings` and
`advisories`; the human output prints each finding as an `annotation-vocabulary 1.0.0:` line. The
vocabulary's advice, `JPS-VOCABULARY-SEVERITY-IDENTIFIER`, is a warning at `/outcomes/<i>/id` for
an outcome whose severity is a level while the last hyphen-separated segment of its id (the whole
id, without a hyphen) is another level, such as `refer-high` at `low`; it is printed as an
`advice:` line and moves no exit code unless `--fail-on-advisory` is given. `spec validate` does
not apply the vocabulary, and its output is unchanged. Under `internal/vocabulary/testdata`, the
Spec's rows for this vocabulary run as tests: 31 of the 32, each with the result its row states, and
the inertness pair, whose packs decide alike; `profile-extended` is not run, because this runtime
reads the base profile only. This runtime is the companion's second reader, written by the same
maintainer as the Spec, so it is not an independent implementation of it.

Beside a pack whose document validates, `packs validate` also carries, as the entry's
`advisories`, the advice `spec validate` reports for the same bytes — the non-normative
`JPS-RULES-OVERLAP` warnings for two rules that can both match with different outcomes, under Core
`0.3.0`, `0.5.0` and `0.6.0` — and prints each as an `advice:` line; advice is not a check and moves no exit
code (ADR-0081). A gate that wants advice to fail the run adds `--fail-on-advisory`: each pack's
checks then end with an `advisories` check, failed for a pack that draws any advice, the
vocabulary's included, a `not-excluded` advisory included (unlike `spec test-conformance --strict`, which fails only an exact
overlap). For rules meant to be disjoint, rewrite the conditions so the exclusion is exact, or gate
that pack in a separate `--id` run without the option. `packs test` then runs every row. Both exit `1` on any failure. Every check is
reported with its status — `passed`, `failed`, or `skipped` — so you can tell a check that passed
from one the configuration never asked for.

By default a pack that declares no matrix is reported **skipped**, never passed — and a run in which no
row ran at all is reported `skipped` and exits `1` unless a mismatch was found, so a project with no
matrices anywhere cannot get a green gate for a suite that tested nothing. A run where other packs' rows passed still exits `0` beside a
pack with no matrix. To make the gate fail on such a pack, run `packs test --require-matrix`
(`require_matrix: true` over MCP): the pack is then reported `mismatch` and the run exits `1`
(ADR-0042). By default the coverage report never moves the exit code: a green gate
with missing probes is a passing suite that has not probed everything, and the report says which.
`packs test --min-coverage N` makes a pack whose rows witness fewer than N percent of its derived
probes fail the run, and `--require-boundaries` one with a derived boundary probe no row witnesses;
a pack for which no coverage was derived meets neither. The failing entry is `mismatch`, names the
requirement in `unmetRequirements` and says why in its `detail`, and the payload carries
`minCoverage` and `requireBoundaries` as asked. Neither option touches a pack with no matrix
(ADR-0080). A level near 100 can ask for a row no facts can produce — two rules that exclude each
other on purpose still derive a `conflict` probe — so choose it against the pack, not as a default.

`packs verify` is there so a pull request that changes a pack and forgets `packs lock` fails the
gate rather than merging an undeclared amendment. Drop it from the line if the project keeps no
lock; with no lock file it refuses with "there is nothing to verify against" rather than passing
silently, which is the honest answer and a red CI step either way.


To reach one decision from a shell without a path, name it:

```bash
jpack experimental evaluate --pack-id expense-approval --facts facts.json
```

`--pack-id` resolves through the same `jpack.json` (honoring `--config` and `JPACK_CONFIG`) and is
mutually exclusive with the pack argument — one pack, one source.

In a project that keeps a lock, that command is a **decision** and it is held to the reviewed set:
the configuration's bytes and the named pack's are checked before anything is evaluated, and a
mismatch refuses the run (exit `1`, `JPS-LOCK-VERIFY`) with the two honest ways forward — declare
the amendment, or restore the reviewed bytes. Naming a pack **by path** instead is a **draft**:
evaluated, never refused for being unlocked, because writing a pack and trying it is the whole of
authoring. The payload's `reviewed` member says which of the two a run was (ADR-0044). A project
that wants drafts refused on its deciding surfaces sets `"requireReviewed": true` under
configVersion `"4"`: every run that applies a draft, and every run while no lock exists, is then
refused (`JPS-LOCK-REVIEW-REQUIRED`), and the author's loop moves to `--rehearsal`, which records
nothing and consults no lock. It binds a caller that neither chooses the configuration a run reads
nor can edit it or its lock, not whoever chooses it; `SECURITY.md` states the boundary. `packs
test`, `experimental graph test`, and `experimental evaluate-corpus` consult the lock never — the
author's loop is free and only decisions are classified, which is the same split the audit trail
draws.

### Ship

Nothing to deploy: the packs are files in your repository and your application reads them. When you
change one, bump its `version`, and read the next two sections.

### Rows that cite receipts, and the history profile

A row transcribed from a past decision can say where it came from and what it rests on
(ADR-0034). `origin` names the history — a system, a table, a period — and `cites` names the
gateway receipts the row's facts were transcribed under, in the gateway's own citation shape:

```json
{"id": "case-2026-0117", "origin": "warehouse", "cites": [{"sessionId": "s-2026-09-a", "callIndex": 17, "signature": "<128 hex>"}], "facts": {"...": "..."}, "expectedDisposition": {"...": "..."}}
```

**`cites` needs `matrixVersion: "3"`**, by the same closed-input rule. It is held to the grammar a
decision record's citations are held to (ADR-0033) when the matrix loads — an array of objects with
exactly `sessionId`, `callIndex` and `signature`, each once — and carried on the row's entry in the
`packs test` report as the values you declared, in that shape; an empty array cites nothing and
carries no member. The runtime verifies nothing about a citation; the gateway's `verify` is what
resolves one.

When any row declares an `origin`, the pack's `packs test` entry carries a `profile`: `agreement`
(rows, passed, mismatched, per origin), `coverage` (how many derived probes that origin's rows
witness, out of the probes there are), and `thresholds` — for each comparison boundary the pack
draws, where each origin's rows place the compared fact (below, at, above the literal, by the
evaluator's own comparison), how many of those disagree, and the nearest value on each side with
the nearest disagreeing one, spelled as the row wrote it. The profile reads the run already made
and moves no status: a disagreement is a pack defect, a past inconsistency or a policy change,
and only the policy owner can say which. The `replay_history` MCP prompt states the method.

## `expectedVersion`: a reference, never a truth

A pack's identity is stated in exactly one place — the `id` and `version` members of the pack
document. Everything else that names a version is a **validated reference** to that statement:

| Where | What it is |
| --- | --- |
| `expectedVersion` in `jpack.json` | a pin the project asserts; `packs validate` compares it and reports a difference as an error |
| `<decision-id>-<semver>.pack.json` | an optional filename; cross-checked when followed |
| `packId` / `packVersion` in an evaluation payload | an echo read off the document that was actually evaluated |

None of the three is ever preferred over the document, and none is a place you can change a
version. That is the whole discipline: a fact stated twice is a fact that can disagree with itself,
so the second statement is not allowed to be a statement at all — it is a check.

Use the pin when a change to a pack should be a deliberate, reviewed edit in two places:

1. Someone edits the pack and bumps `version` to `1.3.0`.
2. `packs validate` fails: the configuration still pins `1.2.0`.
3. The same pull request updates the pin, and the diff now shows both halves.

Leave `expectedVersion` out when you want the pack to move freely — a pack still under active
authoring, say. An entry with no pin reports that check as `skipped`, not as passed.

## The filename convention: optional, and binding when followed

If a pack file is named `<decision-id>-<semver>.pack.json`, `packs validate` holds it to that name:
the id must equal the configuration key, and the semver must equal the document's `version`. If it
is named anything else — `expense.json`, `packs/current.json` — the check is **skipped** and nothing
is wrong.

This exists for one failure: a version bump that edits the document and leaves the file called
`expense-approval-1.2.0.pack.json`, or a pack copied to start a new decision and never renamed. Both
leave a filename that quietly contradicts the document it holds, and a filename is what people read
in a diff.

Follow it or don't. Following it half-way is what the check catches.

## Wiring an agent

Launch the MCP server in the project root, or point `JPACK_CONFIG` at the configuration:

```json
{
  "mcpServers": {
    "jpack": {
      "type": "stdio",
      "command": "jpack",
      "args": ["mcp"],
      "env": { "JPACK_CONFIG": "/abs/path/to/jpack.json" }
    }
  }
}
```

Three tools then matter for packs (and where a project configures graphs, the same pair exists
one surface over: `experimental_list_graphs` for the inventory and `experimental_get_graph` for
one document, ADR-0029):

- **`list_packs`** — the resolved inventory: decision id, the document's own id and version, the
  description, the evidence-requirement ids, the fact pointers the pack's conditions read
  (`consultedFactPaths`), whether a matrix exists, and the hints. It is
  token-cheap on purpose; a model can learn what a project can decide without fetching a single
  document. `consultedFactPaths` is the list to intersect when an unresolved disposition should
  name the candidate pointers it may be waiting on, or when a build wants to check that every
  consulted pointer has a producer — the check `jpack packs lint` now performs against the
  configuration's own hints, or against an explicit `--producers` manifest when an application
  produces more than it hints (ADR-0022). The list reports what the document carries, not a
  verdict on it, and it over-approximates by design, so its values are untrusted document content
  rather than proof of a read. With no configuration it answers **empty, with an explanation of where the runtime
  looked** — not an error, because a project that does not use the convention is an ordinary
  project.
- **`get_pack { pack_id }`** — the full document as text, read-only: exactly the bytes on disk
  when they are valid UTF-8, and a refusal naming the configured path when they are not, because
  a text result carries nothing else losslessly.
- **`experimental_evaluate { pack_id, facts, evidence }`** — evaluation by id instead of by pasted
  text. `pack` and `pack_id` are mutually exclusive: supplying both is refused rather than given a
  precedence rule nobody asked for. It is the one tool that can write: in a project whose
  `jpack.json` declares an `audit` directory it appends one record per completed call, and in a
  project that declares none it writes nothing. A call declaring `"rehearsal": true` (the CLI's
  `--rehearsal`) writes nothing even there and consults no reviewed set — a rehearsal is not a
  decision, the standing a matrix row already has (ADR-0021, extended by ADR-0028) — and its
  payload carries `"rehearsal": true`, stating in band that this was not a decision — a
  consumer that reads the member cannot mistake a rehearsal for one. Use it for what-if exploration: edit the facts, re-evaluate, compare — and leave the
  trail exactly as you found it.

A workable agent loop: `list_packs` → the application (not the model) names the decision id →
gather each hinted fact, reporting `unknown` for anything you could not source → `experimental_evaluate`
→ read the disposition, and hand a `requested` handoff to a human. When authoring rather than
deciding, `experimental_test_packs` closes the loop the `test_pack` prompt teaches: it runs the
declared matrix through the same comparison `jpack packs test` uses and reports the derived
coverage beside the rows, so re-running the suite after any change happens where the method is
served.

Every file the server reads goes through a reader bound to a handle held open on the configuration's
own directory. A configured path that leaves that directory is refused, and by two checks that catch
two different escapes: a lexical one at configuration time, and resolution against the held directory
at read time, which is what catches an escape through a symlinked component. Because the second is a
handle rather than a pathname, containment holds through the open itself — there is no moment between
"this path is inside the project" and "open it" for the directory structure to be rearranged
underneath the answer. The server stays keyless and offline, and it reads only — with the single
exception a project asks for in writing: when `jpack.json` declares an `audit` directory, each
completed non-rehearsal `experimental_evaluate` call (ADR-0028) appends one record to it, inside
the project's own tree and through that same handle.

## When the data isn't good enough: another pack

A recurring question is where "do we have enough information to decide this?" lives. It is tempting
to put it in the gathering step as a threshold, or in the pack as a rule about its own inputs.

Both are worse than the obvious answer: **it is another decision, so it is another pack.** A
data-sufficiency pack takes facts about the gathering — which sources answered, how stale each one
is, whether the requester's own attestation is the only evidence — and returns an outcome:
`sufficient`, `insufficient-escalate`, `insufficient-refuse`. Its facts are the metadata of your
gathering step, which your agent already has.

Your application then runs it first and only calls the substantive pack when it says `sufficient`.
That is composition by the application, which is where composition lives today; the specification's
own graph work (RFC 0002) is where composition may eventually be described. Two sequential calls
from your code are perfectly adequate — and when you want the wiring itself declared, reviewed,
and versioned instead of coded, `jpack experimental graph evaluate` (ADR-0015) runs both decisions
from a graph document: nodes reference your configured decision ids, and an edge feeds the
sufficiency decision's outcome into the substantive pack's inputs, where that pack's own rules and
`onUnknown` declarations decide what an insufficient or unresolved gathering means. Note what the
graph deliberately does not do: every node always evaluates, so it declares dataflow, not
conditional execution — skipping the substantive call remains your application's choice. The whole
surface is an experimental, non-normative prototype of that proposal, which may change or be
removed without compatibility promise.

The gain is that "enough to decide" becomes a reviewed, versioned, testable artifact with its own
matrix, instead of a threshold in a prompt. The wiring is testable the same way: `jpack
experimental graph test` runs a graph matrix and reports the same kind of derived coverage `packs
test` does — over each node's probes and each edge's resolved and unresolved branches — and, like
all coverage here, it informs and never gates. A project can declare the wiring's harness too:
under `configVersion "2"`, `jpack.json` may declare its graphs and their rows (ADR-0017), and the
same two verbs with no argument then walk every declared graph exactly as `packs test` walks every
declared matrix — one CI step, no hardcoded paths.

## Keeping a record of what you decided

Every payload this runtime writes goes to a stream and is gone. If you want to be able to answer
"what did this pack decide, on what, in which version" a month later, ask for it in the file that
already says what the project owns:

```json
{
  "configVersion": "3",
  "audit": { "dir": "audit" },
  "packs": {
    "expense-approval": { "path": "packs/expense-approval-1.2.0.pack.json" }
  }
}
```

That is the whole of the opt-in ([ADR-0018](adr/0018-opt-in-evaluation-audit-trail.md)). With it,
each completed non-rehearsal evaluation (ADR-0028) of `experimental evaluate`, `experimental graph
evaluate`, and the MCP `experimental_evaluate` tool appends one JSON line to `audit/evaluations.jsonl`, relative to the
configuration: a run id and a timestamp, which surface ran, which build of this runtime ran it and
against which bundled specification artifacts, the pack's id, version, `specVersion` and the SHA-256
of its exact bytes, the facts and evidence documents as evaluated, and the disposition in the same
RFC 8785 canonical form two implementations compare byte for byte. A graph run writes one line per
node — the facts there are the assembled document, after the upstream outcomes were injected,
because that is what the node was evaluated against, and each line names the graph's `formatVersion`
and the digest of its exact bytes — plus one for the composite headline. An evaluation run under
`--rfc0008-quantifiers` carries the same draft-RFC label its payload carries, because a disposition
produced by operators no published JPS version defines is not an ordinary one. One run under
`--rfc0016-outcome-values` carries its label for the same reason, and its disposition is recorded
whole, with the `value` member where the outcome declared values (ADR-0039).

The documents are recorded as JSON *values*: the encoder compacts them, so `{ "x": 1 }` is written
as `{"x":1}` and the line is the source compacted rather than the source itself. Replaying a record
gives the evaluation that ran, because evaluation is a function of the value; keeping the caller's
exact bytes, if you need those, is the caller's job.

Five things it deliberately does not do. It does not record a declared rehearsal: `--rehearsal`
and the tool's `rehearsal` argument say this run decides nothing, and the payload's own label is
what that run leaves behind (ADR-0028). It does not record test runs: `packs test`, `experimental
graph test`, and `experimental evaluate-corpus` run the same evaluator over the same project and
write nothing, because a matrix row is a check on a pack and not a decision anyone took. It does
not record refusals: an evaluation the preflight refused has no disposition at all, and a trail
whose lines were sometimes results and sometimes failures would not be a trail of what you decided
— a graph run refused at its third node records nothing for the first two either, because a run's
records are held until the run has a composite and written in one go. It does not carry on when it
cannot write: a record that fails to append refuses the run with exit 4 rather than handing you a
disposition nothing kept. And it does not rotate, compact, or expire anything — the file is in your
tree, under your version control and your retention policy, exactly like your packs.

`packs validate` reports the directory's containment as a named check on the configuration itself,
`audit-dir-inside-root`, so a path that leaves the project is a CI failure rather than an
unexplained refusal at the first decision — a symlinked directory pointing outside included, since
that is what everything written beneath it would resolve through. A directory that is not there yet
passes it: the first record creates it. On unix the trail file is kept owner-only; on Windows a file
mode sets only the read-only attribute and does not restrict the ACL, so put the directory somewhere
whose ACL is already what you want. A directory you created yourself keeps the mode you gave it.

Where the project also keeps a lock, each line carries `reviewed`: `true` when every document the
evaluation applied was one the lock declares and the exact bytes it applied matched the reviewed set
— the check is on those bytes, not on a re-read of the file they came from — `false` when any of
them was a draft. A reviewed line also carries `reviewedSet`: the lock's own digest, its `lockVersion`,
and the configuration digest compared, so a reader holding the record and a lock file can tell
whether that lock is the one the decision was judged under. It is absent — not `false` — in a project with no lock, because "does not use the
convention" is not the same fact as "ran on unreviewed law". There is no "declared but drifted"
value: a deciding surface refuses such a run before it evaluates, so `reviewed: true` is a claim
about what actually ran rather than a label.

When rules or forcing exceptions supplied the final outcome, the evaluation JSON and its
audit line carry the complete `contributors` list
([ADR-0067](adr/0067-complete-outcome-contributors.md)). Each member is exactly
`{"kind":"rule","id":"local-id"}` or `{"kind":"forcing-exception","id":"local-id"}`.
IDs are copied exactly from the pack, without truncation or normalization. Members sort by
kind then Unicode code-point ID; agreeing rules all count, and compatible forcing exceptions
all count. The list has one kind because a forced outcome skips normal rules. False, unknown,
suppressed, skipped and escalating entries do not receive credit. Neither do candidates
discarded by a conflict, missing evidence, or a draft outcome value that cannot resolve.
Fallback, not-applicable and unresolved results omit the member; failed evaluations produce
no evaluation record. The list length is its contributor count, with no representative chosen.

This metadata stays outside the closed Core disposition and leaves its canonical bytes and
the document-ordered trace unchanged. Each graph node and node audit record carries its own
pack's list. Graph headlines, composite audit records, matrix/corpus summaries and pack
comparison reports do not aggregate or assert complete contributor evidence. CLI human output
continues to show the trace; CLI JSON and both MCP serializations retain the list. Existing
Core `0.3.0` graph report byte limits count the added node metadata, so a report near that
limit may now be refused; no list is truncated. Existing admission, work and audit-line limits
also remain in force. The [unreleased workflow attribution proposal](https://github.com/Judgment-Pack/judgment-pack-spec/blob/84c5b5db8a2eb0f38e000a66375bebbb6f3d6157/rfcs/0028-complete-workflow-contributors.md)
gives downstream model-2 envelopes their own 4096-member and
65536-byte ceilings and must refuse oversized output; this Runtime metadata does not assert
that every evaluation fits those envelopes or implement workflow execution version 3.

Old audit bytes are retained exactly. An older record without this member does not establish
complete attribution: do not treat an absent list or a historical singular representative as
a complete set. Replaying retained pack and input evidence is a separate operation. The new
member is covered by the audit chain and record signature like the rest of the line; those
commitments do not independently prove that a condition was true or the list complete.

Where the evaluation's trace noted something about the inputs, the line says so too (ADR-0046).
`typeMismatches` lists each `equals`, `not-equals` or `in` comparison the walk evaluated whose fact
had a JSON type no operand had. `unknownCauses` lists each cause of an unknown: an absent pointer, a
value an ordered comparison could not compare, an evidence requirement of unknown presence. Each
note appears once, in the order the trace first names it, in the trace's own shape (pointers, types
and causes, never values). A graph run's node lines carry their own node's notes, and the composite
carries none. A line with nothing to note is byte for byte what it was before. The notes cover what
the walk compared, so a fact of the wrong type behind a branch the walk short-circuited is not among
them.

A project that would rather refuse such an input than record it sets `"requireComparableFacts":
true` under configVersion `"5"`. There is no coercion between JSON types, so a detector written as
`equals true` with `onUnknown: escalate` answers its fallback when the flag arrives as `"true"`, `1`
or `null`: the comparison is false, not unknown. With the member set, `experimental evaluate`, the
MCP `experimental_evaluate` tool, and `experimental graph evaluate` for each node refuse an
evaluation, after its inputs are admitted and before anything is evaluated, when a fact that some
comparison anywhere in the pack reads is present and of a type that comparison can never match: a
type no `equals`, `not-equals` or `in` operand has, or, for an ordered comparison, anything but a
decimal string, so a string outside the decimal grammar is refused as well as a JSON number. The
refusal is `JPS-FACTS-COMPARABLE-REQUIRED`, exit `1`, with no disposition and no record. It is the
project's refusal and not an evaluation error, so it carries no §8.4 class. It names each pointer,
the fact's type and what the comparison can match, never a value. The check is static: a comparison
evaluation would not reach is checked all the same, so the same facts are refused whatever the other
facts are. Its work is bounded by the evaluation's work limit, and a check that would pass that limit
refuses under the same code, whatever the pack compares, because it cannot then say the facts are
matchable. An absent fact is not refused, because it is unknown and
the pack's `onUnknown` governs it. A rehearsal is refused too, because its answer is read as well.
`packs test`, `experimental graph test`, `experimental evaluate-corpus`, `experimental compare` and
the MCP test tools are not, so a matrix row can still probe a wrong type on purpose. A pack that
compares one pointer with operands of different types in different rules cannot satisfy the
requirement for that pointer. Write one `in` whose operand carries both types instead.

A caller can commit material of its own on the record. `experimental evaluate --binding <file>`,
and the MCP tool's `binding` argument, take exactly `{"kind": "<scheme>", "digest":
"sha256:<64 lowercase hex>"}`, `kind` being 1 to 128 characters of `a-z`, `0-9`, `.`, `_`, `/` and
`-` (ADR-0050). Runner's planned use (Judgment-Pack/judgment-pack-runner#55) is the digest of the
preparation it makes before a mapping-v2 run, which the runtime never sees. The line carries it as given, as `binding` beside `cites`,
compact and `kind` first, so the chain and the record signature cover it like any other member; a
line written without one is byte for byte what it was. The runtime records the binding and never
interprets it: it does not verify or recompute the digest, and the evaluation and the disposition
do not depend on it. Whether the digest is the digest of the caller's material is for the caller's
own verifier to check, against that material. A document of any other shape, one over 1 KiB, or a
binding given with `--rehearsal` or in a project whose configuration declares no audit directory,
either of which would record nothing, is refused before anything is evaluated,
`JPS-INVOCATION-BINDING` (exit 3), with a sentence that repeats nothing of the document, and nothing
is written. `audit verify` holds a recorded binding to its shape and no further: a malformed one is
`binding-malformed` (below), and a well-formed one is not mentioned. Citations (`--cites` on either
evaluate verb, or the tool's `cites`) given in a project whose configuration declares no audit
directory are refused for the binding's reason, `JPS-INVOCATION-CITES` (exit 3, ADR-0051), unless
the run is a rehearsal.

Each line carries a `run` id: one value per invocation, on every record that invocation writes. For
a graph run that is what marks the run finished — the `graph-composite` line carries the same id as
its nodes' lines, so node lines whose id has no composite belong to a run that did not complete, and
a trailing line that is not whole JSON is a write that did not complete. A line whose `kind` is
`discontinuity` records a repair, not a decision, and the line before it is the damage it names.
Read a trail by that rule rather than by assuming every line is a decision. A batch of
`experimental evaluate --batch` (ADR-0085) is one invocation: its records share one `run` id, each
one complete decision of the kind a single run writes, and other writers' records can fall between
its chunks of up to 256. The batch names that id on every output line and, before its first
record, on standard error. Its output is a lower bound: after it exits 4 or is interrupted, the
trail may hold up to one chunk of its records that the output did not report as recorded, whole or
ending in an incomplete line. Before running such items again, repair the trail if `audit verify`
reports an incomplete last line, then take the records carrying the batch's `run` id in sequence
order. They are the batch's items that produced an evaluation, in input order, each with the
item's facts and evidence in its `inputs`. Match the ones beyond the items reported with exit 0 to
the items after those, in order, and run again only the items no record matches.

### The chain

The trail is chained (ADR-0047 §1). Each line this runtime appends also carries three members, right
after `recordVersion`:

- `trail`: the trail's identity, 128 random bits in hex, minted when the trail is first chained and
  carried by every chained line after it;
- `sequence`: the line's number in the file, counted from 1;
- `previous`: the SHA-256 of the exact bytes of the line before it, without its newline, as
  `sha256:<hex>`.

The digest is over the bytes in the file, never over a decoded and re-encoded copy: a copy can spell
`&` as `\u0026` or `1.0` as `1` and is then other bytes with another digest. So keep a trail, and any
line you copy out of it, byte for byte. A line is otherwise exactly what it was before the chain
existed, and `recordVersion` stays `"1"`.

A trail you already have is never rewritten. The first chained line after lines that are not chained
(lines written before this release, while chaining was off, or by a runtime that does not chain)
commits to all of them at once: its `previous` is the SHA-256 of the whole file before it, which is
what `sha256sum` prints for the file as it stood, and its `sequence` continues the line count. A new
trail's first line has the SHA-256 of the empty string. A chain started again after unchained lines
keeps the identity it had.

The writer holds an exclusive, cooperative lock on the trail while it reads the last line, numbers
every line it is writing (a graph run's node lines and its composite, the composite last), writes,
and syncs the file and then its directory, so two runtimes writing one trail at once never give two
lines one predecessor, and a record reported written is on disk with the file's entry. The lock
binds only writers that take it. A line is recognised as chained by its JSON members, however it is
spelled, the same way whether the chain is being continued or started again ("Record signatures,
exactly" below gives their forms). What follows:

- **A torn last line stops the trail.** If the trail's last line has no newline, which is what a
  write cut short leaves, no line is chained after it: every recording run is refused with
  `JPS-AUDIT-WRITE`, exit 4, and a message that says so, and the trail is left as it was.
  `jpack audit repair` starts a new segment after it (below).
- **A line too long to read stops the trail too.** A line longer than 128 MiB that the writer must
  read to continue the chain is refused rather than taken for unchained, with the same code and a
  message that says so. The writer never writes a line that long: a record that would be one, which
  only a pack built for it can produce, is refused instead.
- **A lock that cannot be taken now refuses the run.** If the lock exists but cannot be taken, for
  example because the system has run out of lock records, the run is refused rather than recorded
  without it.
- **Where no lock exists, nothing is chained.** On a platform or file system that offers no
  exclusive lock at all, records are written as before, without the three members, and unsigned: a
  deciding run whose project names a key says so, and one whose project sets `requireSigning` is
  refused (ADR-0071).
- **A failed sync is a failed write.** If the file or its directory cannot be synced, the run is
  refused. The record's bytes are in the file by then and stay, as for any write that fails after it
  started.

A project that does not want the chain says so under configVersion `"6"`:

```json
{
  "configVersion": "6",
  "audit": { "dir": "audit", "chain": false },
  "packs": {}
}
```

With `"chain": false` the trail is written exactly as before this release: no members, no lock, and
nothing read. A trail written that way stays readable, and it is unchained.

What the chain lets someone show, and what it does not:

- Recomputing each `previous` checks the committed prefix through the last chained record.
  Unchained lines after it are uncovered and outside that prefix; a file with no chained record
  has no chained history. Within the prefix, editing, inserting, deleting or moving a line before
  a later chained record breaks a link.
- That is consistency, not authenticated history. The last line can be edited without breaking any
  link, and a trail cut short, or rewritten from any line on with its links recomputed, is as
  consistent as the real one. Telling them apart takes a checkpoint covering those lines (the trail's
  identity, a sequence and that line's digest) held by someone other than the operator.
- A record's `at` is still the operator's clock, and the chain says nothing about decisions that were
  never written to the trail.

### Checking a trail, and handing over a checkpoint

```sh
jpack audit verify                                   # this project's trail
jpack audit verify --trail evaluations.jsonl         # a trail file, such as a copy you were given
jpack audit checkpoint > checkpoint.json             # the last chained record, for someone to keep
jpack audit verify --expect checkpoint.json          # later: is the trail still the one checkpointed?
```

`audit verify` checks every `trail`, `sequence` and `previous` from the first chained record on, over
the bytes in the file, by the writer's own rules: the legacy prefix as one block, a chain started
again after unchained lines keeping its identity, chained lines recognised by their JSON members,
and a line over 128 MiB refused rather than guessed at. It exits 1 when any check fails, each a
named finding (`previous-mismatch`, `sequence-mismatch`, `trail-mismatch`, `incomplete-last-line`,
`line-too-long`, `binding-malformed`, and the discontinuity and checkpoint findings below), and 0
otherwise, with the
report in `--format json` under `outputVersion` `"2"`. The trail and each requested companion
(the signature sidecar and stamps file) are opened and identity-checked under the writer's shared
trail lock, and their sizes are captured there, so the snapshot falls between two writes. The bytes
before those sizes are read without the lock: writers only append, so a verification neither delays
a decision nor sees half of one.

The report gives the coverage: lines before the first chained line, committed as one block;
chained lines; unchained lines a later chained line commits to; lines nothing commits to (after
the last chained line); and lines a repair names as damaged. With `--public-key` it checks the
signatures too, and reports how far they reach (Signing the trail, below); without it, it says no
signature was checked. It also says, in fixed sentences, what the result establishes and what it
does not:

- **Without `--expect`, the committed prefix of one supplied chain.** The chain-link checks cover
  the committed prefix through the last chained record; unchained lines after it are uncovered.
  It does not show that the trail is complete, or that its last chained line, or lines rewritten
  from some point on with their links recomputed, are the ones first written: you were handed one
  chain, and a different consistent chain would verify as well.
- **With `--expect`, checkpoints held independently.** `audit checkpoint` prints one: a single
  line, `{"checkpointVersion":"1","recordDigest":"sha256:…","sequence":N,"trail":"…"}`, in its
  RFC 8785 canonical form. Its `recordDigest` is the SHA-256 of the record's exact line bytes, the
  digest the next record's `previous` holds and the one a gateway action receipt's
  `decision.recordDigest` names for the same record. Given to someone you do not control, the
  counterparty or an auditor, it later fails a trail that is shorter than its sequence, has another
  identity, or has another record there, and the report counts lines 1 to N as checkpointed. Lines
  after N are as unauthenticated as before. A checkpoint you keep yourself proves nothing to anyone
  who does not trust you. `audit checkpoint` refuses a trail that fails a check, and a note says
  how many lines after the checkpointed record are not chained.
- **In every report, what the trail is silent about.** Whatever was supplied, `--expect`,
  `--public-key`, `--tsa-roots` or `--witness-key`, and whatever was found, the last thing the
  report says it does not establish is the same sentence: "Whether any evaluation was refused at
  the gate, rehearsed, or failed before a disposition: the trail records decisions, not attempts,
  so its silence is not evidence that none were (ADR-0048)." A checkpoint, a key, a stamp or a
  witness's statement covers the lines a trail holds, and no line is written for an attempt.

A trail records decisions, not attempts: a rehearsal, a test run and an evaluation refused before it
had a disposition write no line, so a chained, signed and checkpointed trail establishes nothing
about how many evaluations were refused or rehearsed, and a caller that needs that count keeps it
itself, as Runner keeps each Job's failed runs in its own store (ADR-0048).

### Handing every new checkpoint to a holder

A holder, the counterparty, an auditor, or a store you do not control, keeps the checkpoints it is
handed. Something has to hand them over: Desk, a scheduled job, a hook after each decision. The
runtime gives that deliverer every new checkpoint and keeps nothing itself:

```sh
jpack audit checkpoint --since 0                     # every chained record's checkpoint, one per line
jpack audit checkpoint --since 41 --limit 1000       # the ones after the last sequence handed over
```

- **The deliverer polls; nothing waits for it.** `--since <sequence>` prints the checkpoint of every
  chained record after that sequence, in order, at most `--limit` of them (1000 by default; a note on
  standard error, or `"more": true` in `--format json`, says more follow). The deliverer remembers
  the last sequence it handed over and asks again after it. Recording a decision never writes,
  waits for, or depends on a hand-over, so a decision is recorded when nothing delivers: its record
  is pending, reported as unwitnessed until a holder has a checkpoint covering it.
- **Retries are idempotent.** A checkpoint is a function of its record's exact bytes, so the same
  record always gives the same line, and the SHA-256 of that line is the key a deliverer or holder
  dedupes by. Handing the same checkpoint twice hands over the same bytes.
- **The holder's copy is what counts.** The runtime keeps no record of what was handed over: a
  record the operator keeps is one the operator can rewrite. Nothing stops an operator from rewriting
  the trail and handing out new checkpoints; what it cannot do is change the copies a holder already
  has. Any rewrite of a record a held checkpoint covers fails `audit verify --expect` against the
  holder's file, and a holder given two different checkpoints for one trail and one sequence holds
  proof that the trail was rewritten.

The holder keeps the lines in one file, appended as they arrive, and later holds the trail to all of
them:

```sh
jpack audit verify --trail evaluations.jsonl --expect held.jsonl --require-checkpoint-through 120
```

`--expect` takes a file of checkpoints, one per line, and may be given more than once. Every held
checkpoint must match: the line at its sequence must be a chained record of its trail with its
digest. The records up to the highest one that matched, with no failed check at or before it, are
**witnessed**; the chained records after it are **unwitnessed**, and the report counts both.
`--require-checkpoint-through <sequence>` fails the verification (`checkpoint-coverage-missing`,
exit 1) while any record up to that sequence is unwitnessed.

What a held checkpoint establishes, against an operator who does not hold the holder's copy: the
records up to it are the ones that existed when it was handed over. What it does not:

- anything about the records after the last checkpoint the holder kept, which are unwitnessed;
- that the holder kept every checkpoint it was handed: the coverage reaches only the checkpoints
  supplied to `verify`;
- when any checkpoint was made, or handed over. A time-stamping authority's stamp gives an upper
  bound instead (below): the checkpoint existed by the stamp's time.

### Stamping checkpoints with a time-stamping authority

A held checkpoint shows that records existed when it was handed over, but not by what time. An
RFC 3161 time-stamping authority (TSA) gives an upper bound: it signs a checkpoint's digest together
with the time it states, so the checkpoint existed by then (ADR-0047 §2a, C2). That bounds
existence only: it says nothing of when the checkpoint, or any record in it, was made, nor when it
was handed to anyone. It is a configured option:

```json
{
  "configVersion": "6",
  "audit": { "dir": "audit", "timestampAuthority": "https://tsa.example/stamp" },
  "packs": {}
}
```

```sh
jpack audit stamp                                    # stamp the current checkpoint, run by a scheduler, Desk or you
jpack audit verify --tsa-roots tsa-roots.pem         # check every stamp against the authorities you trust
```

- **No network on the decision path.** A decision is appended first. Stamping is a separate act,
  `jpack audit stamp`, run by whatever schedules it, at whatever interval or after whatever records
  that caller chooses: the runtime keeps no schedule of its own, because it runs no resident process
  and a decision must never wait on an authority. A record not stamped yet is pending, never failed.
  An authority that cannot be reached, that refuses, or that answers with a token for anything but
  the request leaves the trail and every decision in it as they were, and writes nothing.
- **What is sent.** `audit stamp` reads and verifies the trail first, and refuses a trail that fails
  a check. It then sends the authority the SHA-256 of the current checkpoint's canonical form
  (the `audit checkpoint` line, without its newline), a random nonce, and a request for the
  authority's certificate, and nothing else of the trail. The digest commits to the checkpoint's
  trail, sequence and record, and through the chain to every line before it. `--tsa <address>`
  replaces the configured authority; `--timeout` bounds the wait (30 seconds by default).
- **What is kept.** The reply must grant the request, stamp exactly that digest, return the nonce,
  and carry a token whose signature holds under the certificate it carries. The token is then kept
  in `stamps.jsonl` beside the trail, one line per stamp:
  `{"checkpoint":{…},"stampVersion":"1","token":"<base64 of the token's DER>"}`. The stamps file is
  written under its own lock, never the trail's.
- **Idempotent by the checkpoint's digest.** A checkpoint already stamped is not asked for again, and
  a token for it from a concurrent stamp is not kept twice. A lost reply is recovered by running
  `audit stamp` again, while the stamps file has room: it stamps the checkpoint at the trail's head
  then, which is the same checkpoint if no records were added and a newer one otherwise.

The whole stamps file is bounded at 64 MiB (67,108,864 bytes), and one line at 2 MiB. Verification
does not read a file over the whole-file bound: the trail is `invalid` with
`stamp-file-too-large`, with no stamp coverage credited. `audit stamp` refuses before contacting
the authority when a maximum-size line would no longer fit, under
`JPS-AUDIT-STAMPS-TOO-LARGE`. Move a full `stamps.jsonl` aside and keep it unchanged, then run
`audit stamp` again to create a new file; the archived file remains evidence and can be kept with
the corresponding trail copy. Releases before this bound could already have written a file larger
than 64 MiB. On upgrade such a file makes the trail invalid even though the earlier release accepted
it; the remedy is likewise to move it aside and retain it, not truncate or rewrite its evidence,
then stamp the current checkpoint into a new file.

`audit verify --tsa-roots <file>`, the PEM roots of the authorities you trust, checks every line of
the stamps file beside the trail, or of `--stamps <file>`. Which authorities are trusted is the
verifier's choice, never the project's configuration. Each token must:

- stamp, with SHA-256, the digest of the checkpoint kept with it (`stamp-imprint-mismatch`);
- be within the subset read: a SignedData of version 3 whose digest algorithms name the signer's;
  one SignerInfo, of version 1 naming its certificate by issuer and serial or version 3 by subject
  key identifier; a TSTInfo of version 1 with no critical extension and an accuracy a time span
  holds (`stamp-malformed`). What is read is held to DER: each structure decoded must be what its
  own DER encoding gives back byte for byte, which refuses an element after the last field, a
  non-minimal length, a default written out, and a SET out of order. What verification does not need
  is refused rather than carried: unsigned attributes, revocation data embedded in the token, signed
  attributes other than those read (the content type, the message digest, the ESS binding, a signing
  time and an RFC 6211 algorithm protection, each decoded and held to what it states), algorithm
  parameters other than absent or NULL (`05 00`) where NULL is allowed and absent on ECDSA, an ESS
  binding of more than one certificate or with policies, and a reply envelope with anything beside
  its status (with its text and failure bits) and its token. An algorithm named twice, in the
  SignerInfo and in the algorithm protection, is the same identifier when its parameters are, absent
  and NULL being one for the SHA-2 digests and RSA. Three things are carried and not held to DER
  here, and nothing is concluded from their contents: the certificates, as `crypto/x509` parses
  them, which accepts some forms DER does not (an explicit default such as critical FALSE, a name's
  attributes out of order); the issuer names of the SignerInfo and of an ESS issuerSerial, compared
  byte for byte with the signing certificate's own encoding of its issuer; and the TSTInfo's `tsa`
  name and the values of its non-critical extensions, which are never read;
- have a signature, signed attributes and signing-certificate binding that hold, every binding
  present (ESS `signingCertificate`, `signingCertificateV2`) naming the certificate that signed
  (`stamp-signature-invalid`);
- come from a certificate whose extended key usage is time-stamping alone, marked critical, as RFC
  3161 requires (`stamp-usage-invalid`);
- chain to a root supplied, through the certificates the token carries, with every certificate
  valid at the time the token states, not now (`stamp-untrusted`; a certificate expired or not yet
  valid at the stamp's time among them);
- be under one of the policies `--tsa-policy <oid>` names, when any is given
  (`stamp-policy-mismatch`).

**Revocation is checked only where it can be.** `--tsa-crls <file>` supplies certificate revocation
lists, PEM or DER. A certificate of the chain is checked only against a list from its issuer,
signed by it, issued at or after the stamp's time and while the certificate was still valid, so a
revocation would still be listed, and complete: not a delta list, not one an issuing distribution
point scopes, not an indirect one, with no critical extension of its own, and with no critical
entry extension but the reason code, the one an entry extension is decoded and applied. Such a list that shows it revoked at or before the stamp's time,
or for a compromised key at any time, is `stamp-revoked`. A stamp no such list speaks for is
reported with its status **not checked**, never as good, and the report says how many there are. The
runtime fetches nothing to find out.

A trusted stamp's checkpoint must then match the trail. A mismatch is `stamp-checkpoint-mismatch`:
the authority attests that checkpoint existed, so the trail was rewritten since. That includes a
last line edited, which the chain alone cannot see, and a trail cut short. Such a mismatch is a
failed check of the trail, and it voids the coverage after it.

The coverage's `stamped` is `through` the highest sequence a trusted, matching stamp covers, with no
failed check of the trail at or before it. A stamp lends its time only to the records the chain
links to its checkpoint: a stamp after a failed check of the trail, though it still matches, lends
its time to no record, and neither the time reported nor the lag reaches past the failure. The report then gives the time those records existed by
(the time the authority states, plus the accuracy it states) and the **lag** between each covered
record's `at` and the first trusted stamp covering it: how many records, the longest lag and the
shortest, each with its record's sequence, and whether some record's `at` is later than the stamp
that covers it. `--require-stamped-through <sequence>` fails (`stamp-coverage-missing`, exit 1)
while the records up to that sequence are not all stamped, as the other requirements do.

What a stamp establishes is that the checkpoint, and every line before it, existed by the time the
authority states, as that authority attests. What it does not:

- anything before that time: when the records were made, or how long before the stamp. A record's
  `at` stays the operator's word, and the lag is reported for the reader to judge, not judged;
- anything against an authority that is not independent of the operator: one that colludes can
  stamp what it is asked, when it is asked, and a root is trusted because the verifier chose it;
- a certificate's revocation status as of the stamp's time, where no supplied list speaks for it;
- anything about records after the last checkpoint stamped.

A stamp also discloses the checkpoint's digest to the authority. The digest covers a whole record,
including a random `run` id, so it is not trivially guessable, but it is not confidential either
(ADR-0047, "Privacy").

### Reading a witness's statements

A holder's file is evidence only as far as the channel it came by, and a stamp shows that a
checkpoint existed by a time but serves nothing back: an operator who rewrites a trail can present
an older copy with the stamps that still match it. A **witness** is the party a verifier can ask,
without the operator, how far a trail was witnessed. It is a gateway run by someone other than the
trail's operator that signs each checkpoint handed to it, chains its statements per trail, and
serves them to anyone who names the trail. Its statement and how a chain of them is read are
specified in the gateway's
[SPEC.md §8](https://github.com/Judgment-Pack/judgment-pack-gateway/blob/c916ee933dff0b72ebf7741c1ce8022487bfb807/SPEC.md#8-the-checkpoint-witness),
and why in its
[ADR-0013](https://github.com/Judgment-Pack/judgment-pack-gateway/blob/c916ee933dff0b72ebf7741c1ce8022487bfb807/docs/adr/0013-checkpoint-witness.md).
A gateway configured as a witness serves them from gateway v0.11.0 on, as the gateway's
[SPEC.md §8](https://github.com/Judgment-Pack/judgment-pack-gateway/blob/v0.24.0/SPEC.md#8-the-checkpoint-witness)
specifies; the specification takes the statement up in
[RFC 0017](https://github.com/Judgment-Pack/judgment-pack-spec/blob/v0.4.0/rfcs/0017-checkpoint-witness-statement.md),
accepted at draft maturity. The runtime fetches nothing. You fetch the trail's statements and its head from the witness
(Desk, a script, `curl`), bring the witness's public key, obtained out of band, and hand them over:

```sh
jpack audit verify --trail evaluations.jsonl --witness-key witness.pub \
  --witness statements.jsonl --witness-head head.jsonl \
  --witness-save continuation.json --require-countersigned-through 120
```

- **The key.** `--witness-key <file>`, 64 hexadecimal characters, may be given up to 16 times. Each
  is held to the rule "Record signatures, exactly" states, before anything is read, and a key it
  refuses is `JPS-AUDIT-WITNESS-KEY-INVALID` with its reason (`key-not-canonical`,
  `key-small-order`, `key-not-on-curve`). Which witnesses you trust is your choice, as roots are for
  stamps: nothing in a statement shows that the witness is independent of the operator.
- **The statement.** One JSON object per line, of exactly eight members, `witnessVersion` (`"1"`),
  `kind`, `checkpoint`, `index`, `prevSignature`, `witnessedAt`, `keyId` and `signature`:
  `checkpoint` is the checkpoint as `audit checkpoint` prints it; `kind` is `checkpoint`,
  `conflict` (another record offered for a sequence the witness held) or `retirement` (the chain's
  end); `index` is its place in the witness's chain for the trail, and `prevSignature` the signature
  of the statement before it, `null` at index 0. The signature is Ed25519 over
  `judgment-pack-gateway/witness/1:` and the statement's canonical form without its `signature`,
  checked by the equation the record signatures are, under the key its `keyId` names among those
  supplied. A statement is read by its JSON value, held to its forms on the values decoded, and
  `witnessedAt` to its form alone: it is compared with no clock.
- **The chain.** The statements of every `--witness` file and the head are one set, whatever files
  they came in. Each is checked once: its form (`witness-malformed`), its signature
  (`witness-signature-invalid`), and its trail, which must be the identity the trail's chained
  records carry (`witness-trail-mismatch`). Two that verify at one index and differ are
  `witness-equivocation`, proof that the witness signed two chains. Read from index 0, every index
  must be there, each statement naming the signature before it; checkpoint sequences must
  increase; a conflict must be at or below the latest checkpoint; and a retirement must repeat it
  and be last (`witness-chain-broken`). A chain that begins late is never read from where it begins:
  whoever presents it could have left out the early statement a rewrite fails against.
- **The head.** `--witness-head <file>` holds the head you fetched, one statement. A head more than
  one index past the statements supplied is `witness-head-unreached`; one index past joins the
  chain; and the chain may run past it, with statements the witness signed after your fetch. With
  a head the reading is **current**, as of your fetch; without one it is **historical**, ending at
  the highest statement supplied, and says nothing of any after it.
- **What is credited.** The checkpoint of every checkpoint statement that verifies is held to the
  trail as `--expect`'s are, with the same four findings, so a rewrite always shows. A chain with
  any `witness-*` finding is credited nothing. A credited checkpoint joins the held ones, so
  `witnessed` and `--require-checkpoint-through` keep their meaning, and the coverage's
  **`countersigned`** says how far a witness's signature reaches: `not-checked` without
  `--witness-key`, `failed` on a witness finding, otherwise `through` the highest credited
  checkpoint that matched with no failed check at or before it, or `none`.
  `--require-countersigned-through <sequence>` fails (`countersigned-coverage-missing`, exit 1)
  while the records up to that sequence are not all countersigned. Conflict and retirement
  statements are never credited; a conflict fails nothing, and is reported.
- **Reading in steps.** `--witness-save <file>` saves a **continuation** when the verification has
  no finding at all: `{"continuationVersion":"1","last":…,"latestCheckpoint":…}`, the last
  statement read and the latest checkpoint statement at or before it, as signed, written beside
  the file and renamed into place. `--witness-resume <file>` goes on from one: its two statements
  are checked again with the others, the chain must continue at the index after its last, and its
  checkpoint is held against the trail again, so a copy rewritten since still fails. Give it only
  what the witness signed after that index: a statement at or below it is refused, and a head below
  it is `witness-head-behind`, an older head than one you already read. A step that fails saves
  nothing, so the next starts again from the continuation you had. Only your own successful reading
  should become a continuation; the runtime cannot tell one from a file someone else wrote, so the
  report says the reading continued, from which index, and a fixed sentence says whose word that is.
- **What a save may replace.** Before anything is written, the file `--witness-save` names is held
  to every file the verification reads, the trail, the files beside it, the configuration, every key
  and every statements, head, checkpoint, roots and revocation file, by the identity of the file
  read: another spelling of its path, a symbolic link or a hard link to one of them is refused. The
  continuation `--witness-resume` read is the one it may name, so `--witness-resume
  continuation.json --witness-save continuation.json` advances it. A file already there is replaced
  only when it holds a continuation; anything else, and anything that is not a regular file, a
  symbolic link included, is refused and left as it is. The verification runs either way: when it
  has a finding, the report is what it would be without `--witness-save`, exit 1, with a note that
  the destination was refused and why; when it has none, the refusal is the answer
  (`JPS-INVOCATION-AUDIT-WITNESS-SAVE`, exit 3), saying the verification found nothing. The
  directory is opened once, before anything is read, a symbolic link among the directories of its
  path followed, and the continuation is written into it through a temporary file renamed into
  place. Two things are not guarded. The destination's last check and the rename are two steps, so
  another process changing that one name in the instant between them is not detected: a file put
  there then is replaced, and a symbolic link put there is replaced itself, the file it names
  untouched. And a build with Go 1.25 or later renames through the directory opened, whatever its
  path names by then, while a build with Go 1.24 renames by the directory's path after checking
  that it still names the directory opened. Release binaries are built with a later Go.
- **Bounds.** At most 16 keys, 64 MiB of `--witness`, `--witness-head` and `--witness-resume` files
  together, and 110,000 statements, the continuation's two counted, a statement being every line
  that is not blank. Over any of them the reading is refused before any statement is checked, never
  truncated (`JPS-AUDIT-WITNESS-REFUSED`, with `keys-over-bound`, `bytes-over-bound` or
  `statements-over-bound`; `statement-before-continuation` for the refusal above). A longer chain
  is read in steps.

The report's `witness` section gives the statement lines read and the statements checked, the keys
supplied, where the reading began (`index-0`, or `continued` after an index) and how it ended
(`current` at the head's index, or `historical` at the highest), the latest checkpoint statement's
index, sequence and `witnessedAt`, the conflict statements' sequences, and whether the chain is
retired. What a credited checkpoint statement establishes, in the report's words: "Lines 1 to N are
the lines that existed when a witness under a key supplied signed its statement for checkpoint N,
which it states it did at T, if that witness is independent of the trail's operator." What it does
not:

- anything about lines after N, which no statement of a witness under a key supplied covers;
- for a current reading, that the witness's head is still the one you fetched: a signature does not
  say when it was fetched; for a historical one, that the witness held no statement after the last
  one supplied;
- for a continued reading, anything about the statements before the continuation, which it did not
  read: it is as complete as the reading that saved the continuation was;
- anything against a witness that is not independent of the operator: one that colludes can sign
  what it is asked, at any time it states, and a second history for another audience;
- who submitted any checkpoint: a statement does not name its submitter, and the witness cannot
  tell the operator from a holder of the operator's credential;
- when any record was made: `witnessedAt` is the witness's clock, for when it held the checkpoint;
- which record is the trail's at a sequence a conflict statement names: it records that another
  record was offered there, by a submitter the witness allowed.

A witness learns of a trail its identity, the sequences submitted, the record digests at them and
when, never a record's contents. Its reads are open to anyone who names the trail, so anyone who
holds one of the trail's checkpoints can follow its activity there for as long as the witness serves
it (ADR-0047, "Privacy").

### Signing the trail

A checkpoint protects what it covers only as well as its holder keeps it. A signature answers a
narrower question with nothing held anywhere else: was this record signed by whoever holds the
project's key? It is opt-in (ADR-0047 §2b):

```sh
jpack audit key generate /var/lib/jpack/decisions.seed > decisions.pub   # a new key; prints its public key
```

```json
{
  "configVersion": "6",
  "audit": { "dir": "audit", "signingKey": "/var/lib/jpack/decisions.seed" },
  "packs": {}
}
```

- **The key.** An Ed25519 seed, 64 hexadecimal characters, the form the gateway's `keygen` writes.
  `audit.signingKey` names it by absolute path, under configVersion `"6"` and only for a chained
  trail; the `JPACK_SIGNING_KEY` environment variable, when set, names it instead, so the path need
  not be in the project's file at all.
- **The environment variable is process-wide.** `JPACK_SIGNING_KEY` is read for every project this
  runtime records for, whatever configVersion the project declares and whether or not it ever named
  a key: set in a shell, a service unit or a CI job, and inherited by everything started from there,
  it turns signing on for every project those processes record for that keeps a chained trail,
  projects under `"3"` to `"5"` included. Set it only where that is what you want.
- **The expected key.** `audit.signingPublicKey` names the public key the seed is expected to have,
  64 lowercase hexadecimal characters as `jpack audit key generate` and `public` print it, under
  configVersion `"7"` and only for a chained trail; the `JPACK_SIGNING_PUBLIC_KEY` environment
  variable, when set and not empty, names it instead, exactly as set (nothing is trimmed, so
  whitespace, alone or around a key, is a malformed key rather than none), and is process-wide in
  the same way. Once for
  every run that records, before its records are signed (an evaluation, a graph run, or a batch of
  evaluations, which reads it once for all its records), the seed at
  the path is read and its public key compared with the expected one: a seed whose public key is
  another is refused and signs nothing, so a seed put at the path in the key's place, between two
  evaluations or before a fresh trail's first record, signs no record. An expected key that is not
  of that form, or is not a public key a verifier may trust, is refused before any seed is read. The
  configuration's schema holds the member to being a string and nothing more, so a malformed value
  is refused here, as a key, never as a configuration, and no diagnostic repeats it. A
  seed that cannot be read keeps its own refusal. Either way the record is unsigned and the decision
  recorded, and `packs validate` says why, naming which input named the expected key but neither the
  path nor either key. After `jpack audit key rotate`, name the next key's public key as the expected
  key too, or the next key signs nothing.
- **What the key must be.** It is read only as it is opened, so what is checked is what is read. Its
  path must be absolute and have no symbolic link anywhere in it, so name it by its real path (on
  macOS, `/private/var/…` rather than `/var/…`): the runtime walks the path from the filesystem's
  root a directory at a time, holding each one open, refuses a link at any component, and refuses a
  component that changed between its look and its open. No directory it walks may be the project's
  own directory, compared by device and inode rather than by name. Every directory on its path, from
  the root to the key's own, must be owned by root or by the user the runtime runs as and writable
  by nobody else unless its sticky bit is set, so nobody else can remove or replace the key; a key
  in a directory its group or others can write, or under one, or in or under a directory another
  user owns, is refused, and the refusal names the directory. Each has its own fix: `chmod go-w` on
  a directory others can write, which the refusal names; for a directory another user owns, giving
  it to root or to the runtime's user, which `chmod` does not do, or moving the key. Since every
  directory from the root is held, moving the key into a private directory beneath a refused one
  does not help; move it where every directory on its path passes. The sticky bit excuses a
  directory, the key's own included: nobody else can then remove or rename a key they do not own,
  and a file someone else puts at the key's name is refused as not owned. So a key in a private
  directory under `/tmp` is accepted. Group membership is not read: a directory its group can write
  is refused whoever is in the group. The owners and modes are read each time the key is opened; an
  access-control list the permission bits do not show (POSIX ACLs show in the group bits, macOS ACLs
  do not) is not seen. `jpack audit key generate` holds those directories before it writes, writes
  the seed in the directory it held, and removes the seed again if it is then not read back as a key
  by its path. The key must be one regular file with one name (no hard link elsewhere), owned by the
  user the runtime runs as, and neither readable nor writable by its group or by others. A key that
  is not is refused and signs nothing. `packs validate` reports why, as the `audit-signing-key`
  check, naming the key by its `keyId` and never by anything read from its file; nothing this
  runtime prints or logs carries key material. `jpack audit key public <seed>` prints a key's public
  half for whoever will verify.
- **A mount is not seen.** The location check refuses a key reached through any link, and a key
  whose path passes through the project's directory. It cannot see a bind mount, or any other mount,
  that shows a directory or file from inside the project at a path outside it: a bind of the
  project's `keys` directory, or of the seed file itself, at an outside path is accepted, while a
  bind of the whole project is refused, since the walk then passes through the project's directory.
  Making such a mount takes control of the mounts the runtime sees, so the check guards against a
  key put in the wrong place, not against whoever controls the machine's mounts.
- **No key signs on Windows.** Who may read a file there is whatever its ACL allows, and this
  runtime does not read ACLs, so it cannot show that a key is its owner's alone. Every key is refused
  there, as on any platform without unix ownership and modes: records are unsigned, and `packs
  validate` fails the `audit-signing-key` check and says why. `jpack audit key generate` and
  `public` still work there, since they sign nothing, and `audit verify` checks signatures made
  elsewhere.
- **The sidecar.** After each chained record is written and synced, and still under the trail's
  lock, one line signing it is appended to `signatures.jsonl` beside the trail: the record's `trail`,
  its `sequence`, and the SHA-256 of its exact line bytes, signed. The record line itself is not
  changed. A graph run's lines are signed in their order, and a repair's discontinuity record is
  signed like any chained record.
- **Pending, not failed.** A signature that cannot be written leaves its record unsigned and the
  decision recorded, and so does a key that is refused or is not the key in force: signing fails no
  run unless the project sets `requireSigning` (below), and even then a record already written
  stays. `audit verify` counts such a record unsigned, and a later signed record still covers it
  through the chain. A sidecar line a failed write left without its newline was never written, as a
  verifier reads it, and the writer reads it the same way: it decides nothing about the key in
  force, and before the next line the writer ends it with `~` and a newline, so it stays a line of
  its own that can never be read as a sidecar line, and the next line stays whole.
- **Told when it decides.** `experimental evaluate`, `experimental graph evaluate` and the MCP
  `experimental_evaluate` tool read the key before the run evaluates, by the rules `packs validate`
  applies (ADR-0071). Where the key named is refused, is not the key in force, or cannot be shown to
  be because the sidecar cannot be read, the run is still decided and recorded, unsigned, and
  reports one warning, `JPS-AUDIT-UNSIGNED`, whose message is the `audit-signing-key` check's
  detail, byte for byte: in the payload's `diagnostics` member under `--format json` and over MCP,
  and as a `warning:` line on standard error otherwise. A graph run reports it once, for all its
  records. The disposition, every other member of the payload, the record and the exit code are what
  they would have been. A rehearsal records nothing and reports nothing, and so does a run in a
  project that names no key or keeps a trail that is not chained. The warning is said of what was
  written: where the write finds what that read did not, a rotation another process wrote since, a
  signature that cannot be written to the sidecar, or a trail no lock can be taken on, whose records
  are then written unchained, the record is still written, unsigned, and the warning gives that
  reason instead; a record the write signed reports nothing. A reason that names the key's path
  names at most its first 512 bytes, followed by `…`.
- **Refused on request.** Under configVersion `"8"`, `"requireSigning": true` in the audit member,
  which needs a chained trail, has those surfaces refuse a run instead, before anything is evaluated
  and with nothing recorded, for any node or the composite: a run whose named key would not sign,
  for the warning's reason, and every run while no key is named, by `signingKey` or
  `JPACK_SIGNING_KEY` (`JPS-AUDIT-SIGNING-REQUIRED`, exit `1`, no disposition). A declared rehearsal
  is not refused. It binds as `requireReviewed` does: a caller that neither chooses the
  configuration a run reads nor can edit it. Whoever can edit `jpack.json` can turn it off, which in
  a project with a reviewed-set lock is an amendment the lock refuses until the project locks again,
  and whoever can write the sidecar can make every decision refused, as a forged rotation stops the
  named key signing. At the write, under the trail's lock, a run whose key is no longer the key in
  force, whose sidecar cannot be read to tell, or whose trail no lock can be taken on fails before
  anything is appended, and a run whose signature then cannot be written fails with its records
  written, unsigned, its message saying so (`JPS-AUDIT-WRITE`, exit `4`, no disposition). Such a
  record is not withdrawn, and on a file system without locks a refused first run leaves the trail's
  file created and empty. `audit verify --require-signed-through` is the reader's check that records
  were signed.
- **Rotation.** `jpack audit key rotate --next <seed>` appends a `key-rotation` line, made with the
  key the project names and naming the next key's public key and the trail's last line: the records
  up to that line are signed with the old key, and the records after it with the next. A writer signs
  only with the key in force, the one the sidecar's last readable line names or signed with, so the
  old key signs nothing from the moment the rotation is written, and the next key signs once the
  project names it; records written in between are unsigned. A key put in place without a rotation is
  not the key in force and signs nothing, and `packs validate` says so. Only the key in force can
  rotate: a lost key cannot be rotated away from, and then the trail and its sidecar are moved aside
  together, so the next record starts a new trail with a new sidecar.
- **The writer does not check a rotation's signature.** To choose the key in force, the writer
  follows the sidecar's last readable rotation line as it stands; it does not verify that line's
  signature or its next key. A well-formed rotation line someone forged therefore stops the
  configured key from signing, and records are written unsigned, while `audit verify` reports the
  line as `rotation-invalid` and keeps the old key. It cannot make any record count as signed. It
  means whoever can write the sidecar can stop signing, as they could by deleting the sidecar;
  `--require-signed-through` is what turns records left unsigned that way into a failure.
- **Revocation is the verifier's.** A rotation stops the old key signing here; it cannot stop a copy
  of that key signing elsewhere. Whoever verifies says which keys they trust, from the outside:
  `--public-key` once per key, in the order the trail used them, and `--revoked <file>` for a key
  not to trust from a sequence on. A key under which anyone could sign, one of small order or not
  canonically encoded, is refused in either (below).

```sh
jpack audit verify --public-key decisions.pub                            # every signature, under the first key
jpack audit verify --public-key first.pub --public-key next.pub \
  --revoked revoked.jsonl --require-signed-through 120                   # pinned keys, a revocation, a requirement
```

With `--public-key`, `audit verify` reads the sidecar beside the trail, or `--signatures <file>`, in
step with the trail, and checks every line by the rule below. A record signature must be for the
record at its sequence, by its exact bytes, and verify under the key in force there; a rotation must
be signed by the key in force, and hands the records after its line to the key it names. Each failed
check is a named finding: `signature-invalid` (a bad signature, or another key's),
`signature-record-mismatch` (a signature for another record than the one at its sequence),
`signature-no-record` (a line naming a sequence the trail does not have, or no chained record of its
trail), `rotation-invalid` (a rotation not signed by the key in force, of another trail, to a key a
verifier refuses, or to a key other than the next one pinned), `signature-key-revoked` (a line made
with a key revoked at its sequence), `sidecar-out-of-order`, and `signature-missing` (below). A
sidecar line of no shape the rule reads, a torn last line among them, is counted unreadable and is
not a failure.

The report gives `signed` as `through` the highest sequence whose own record carries a valid
signature with no failed check of the chain at or before it, which then covers every line up to it,
and counts `signedRecords` (chained records with a valid signature of their own) and
`unsignedRecords`. A record with no signature is unsigned, never a failure by itself, because a
signature that could not be written leaves its decision recorded. `--require-signed-through
<sequence>` turns that into a pass or a fail: `signature-missing`, exit 1, while the signed coverage
does not reach that sequence. It mirrors `--require-checkpoint-through`, and it is what a reader that
needs a record signed, a gateway acting on it or an auditor, asks for.

What a signature establishes, against someone who can edit the trail and its sidecar but holds none
of the keys: the lines up to the signed coverage are as they stood when the record there was signed.
Such a person can edit, insert, delete or reorder lines, the last signed one included, only by
failing a check or by pulling the signed coverage back before them, which
`--require-signed-through` finds. What it does not:

- **anything against the operator,** who holds the key. A record the operator altered and signed
  again, or a trail the operator rewrote from some point on and signed, verifies like the one first
  written; only a checkpoint held by someone else shows the difference.
- **anything after a key is copied or stolen.** Whoever holds it can sign altered records, or a
  rotation to a key of their own, and only the verifier's own trust configuration refuses what they
  sign.
- that the trail is complete: a trail and its sidecar cut short together verify, and only a held
  checkpoint past the cut, or `--require-signed-through`, finds it; nor when any record was written.

An attacker holding a key the trail has rotated away from can, until the verifier is told
otherwise, fork the key history at any line where that key was in force: keep signing with it as if
no rotation had happened, or forge a rotation from it to a key of their own, and with the trail
rewritten from that line on, the forgery verifies against the first public key alone. Revoking the
key from the line after its rotation (`--revoked`) refuses everything it signs from there on, record
or rotation; pinning the keys in order (`--public-key` once per key) refuses a rotation it forges to
a key of its own before that line. With both, it can re-sign records only up to its rotation, and
only by also leaving every record after it unsigned or cutting it off, which
`--require-signed-through` past the rotation, or a held checkpoint past it, finds. It can never
forge a later key's signature, and never alter a record a held checkpoint covers without that being
found.

#### Record signatures, exactly

For another implementation, such as a gateway that requires a signed record or Runner's verifier,
this is the whole rule; nothing in it depends on reading this runtime's code.

**Keys.** Ed25519 (RFC 8032), verified by the one equation **Signatures** states below. A public key
is its 32 bytes as 64 lowercase hexadecimal characters; a key file given to `--public-key` may also
be in upper case, with whitespace around it, while a sidecar's `next` and a revocation's `publicKey`
are in lower case alone. Its `keyId` is the first 32 lowercase hexadecimal characters of the SHA-256
of those 32 bytes, the gateway's `keyId`.

A verifier refuses a public key unless its 32 bytes are the canonical encoding (RFC 8032 §5.1.2) of
a point of the curve whose order does not divide 8, and refuses it before it reads anything signed
with it. The encoding is read as written, before anything reduces it: y is its low 255 bits,
little-endian, and its top bit is the sign of x. A key is refused when:

- **it is not canonical:** y is p = 2^255 − 19 or more (`edff…ff7f` is y = p), or x is 0 (y is 1 or
  p − 1) and the sign bit is set. A lenient reader, Go's `crypto/ed25519` among them, takes such an
  encoding for another: y = p for y = 0, the all-zero key;
- **it is of small order:** it is one of the eight points whose order divides 8, listed below. Under
  such a key `crypto/ed25519` accepts, for most messages, a signature anyone can make without a
  private key: R a point of small order and s zero. The all-zero key, a likely placeholder, is one;
- **it is no point:** (y² − 1) / (d·y² + 1) has no square root modulo p, so nothing verifies under
  it.

The eight points of small order, by their canonical encodings; every other encoding of them is not
canonical:

```text
0100000000000000000000000000000000000000000000000000000000000000
ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f
0000000000000000000000000000000000000000000000000000000000000000
0000000000000000000000000000000000000000000000000000000000000080
26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05
26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc85
c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a
c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac03fa
```

This runtime refuses such a key wherever it reads one: as `--public-key`
(`JPS-AUDIT-PUBLIC-KEY-INVALID`), in `--revoked` (`JPS-AUDIT-REVOKED-INVALID`), and as a rotation's
`next` (step 3 below). No key a seed derives is refused.

**The sidecar.** `signatures.jsonl`, in the trail's directory. Every line this runtime writes ends
with a newline and is the RFC 8785 canonical form of one of two objects, seven members each:

| member | `record-signature` | `key-rotation` |
|---|---|---|
| `kind` | `"record-signature"` | `"key-rotation"` |
| `sidecarVersion` | `"1"` | `"1"` |
| `keyId` | the signing key's `keyId` | the key in force, which makes the rotation |
| `trail` | the record's `trail`, 32 lowercase hex | the trail's identity |
| `sequence` / `at` | `sequence`: the record's sequence, its line number | `at`: the trail's last line when the rotation was made |
| `record` / `next` | `record`: `sha256:` and the SHA-256 of the record's exact line bytes, without the newline, 64 lowercase hex | `next`: the next key's public key |
| `signature` | 128 lowercase hex | 128 lowercase hex |

`sequence` and `at` are integers from 1 to 2^53−2, spelled as JSON integers: digits, with no
fraction, exponent, sign or leading zero, so `3.0`, `3e0` and `03` are not integers. A reader reads
a line as one JSON object with exactly those seven members, each once and of those forms, whatever
its whitespace and its escapes. A member's name and a string are what JSON decodes them to: an
escape is the character it spells, so `\u0061` is `a`; a name given twice, however spelled, makes
the line unreadable; and the forms are held, and the signed bytes built, on the decoded values. Any
other line, a line with no newline after it, and a line longer than 4096 bytes, its newline not
counted, are unreadable: they sign nothing and are not a failure. A writer ends a line it finds
without its newline with `~` and a newline before it appends, so that line stays unreadable.

**The signed bytes.** A record signature signs the ASCII bytes
`judgment-pack-runtime/record-signature/1:` followed by the RFC 8785 canonical form of
`{"record":R,"sequence":S,"trail":T}`, which, for these values, is
`{"record":"sha256:<64 hex>","sequence":<S in decimal>,"trail":"<32 hex>"}` exactly. A rotation
signs `judgment-pack-runtime/key-rotation/1:` followed by `{"at":<A in decimal>,"next":"<64
hex>","trail":"<32 hex>"}`.

**Signatures.** A signature is 64 bytes: `sigR`, the first 32, and `sigS`, the last 32 read as a
little-endian integer. It verifies under a public key's 32 bytes `A` over the signed bytes `M`
exactly when `sigS` is below L = 2^252 + 27742317777372353535851937790883648493, and the canonical
encoding of [`sigS`]B − [h]A is `sigR` byte for byte, B being the base point and h the SHA-512 of
`sigR` ‖ `A` ‖ `M` read as a little-endian integer and reduced modulo L. That is RFC 8032's check
without the cofactor and with a canonical scalar, as Go's `crypto/ed25519` verifies. RFC 8032 §5.1.7
also allows the cofactored check, [8][`sigS`]B = [8]`sigR` + [8][h]A, which accepts more: a `sigR`
with a part of small order, or a key of mixed order with a signature that holds only up to that
part. A verifier must not use it; the test vector below has a signature only the cofactored check
accepts, and it is `signature-invalid` here. `sigR` is not otherwise decoded, so an encoding of it
that is not canonical never verifies.

**The trail's lines.** A trail line is the bytes before a newline. Bytes after the last newline, if
there are any, are not a line: they are an incomplete last line, `incomplete-last-line`, whatever
they hold, and are classified neither as chained nor as too long. A line longer than 128 MiB, its
newline not counted, is not read at all, and is the failed check `line-too-long`; a line of exactly
134,217,728 bytes and its newline is read.

Any other line is a **chained record** when it is one JSON object, with no member given twice, whose
`trail` is 32 lowercase hexadecimal characters, whose `sequence` is an integer from 1 to 2^53−2
written as one (digits, with no fraction, exponent, sign or leading zero), and whose `previous` is
`sha256:` and 64 lowercase hexadecimal characters. Member names and strings are read by their
decoded values, as a sidecar line's are, and the line's other members are not read for this.
Otherwise it is **unchained**, a line with one of those members missing or of another form among
them. An unchained line is no failed check: the next chained line links over it to the whole file
before it, as below, and an unchained last line is one nothing commits to.

Each chained line L is held to what a record in its place would follow. Its trail must be that of
the last chained line before it, if there is one. Its `previous` must be the SHA-256 of the exact
bytes of the line before it when that line is chained, or of the whole file before it when it is
not: a legacy prefix, or a chain started again after unchained lines. A **discontinuity record**, a
chained record whose `kind` is `discontinuity`, is **well formed** when its `discontinuity` member
is one JSON object of exactly four members, none given twice: `reason`, the string
`incomplete-last-line`; `line`, an integer from 1 to 2^53−2 that is L−1; `bytes`, an integer from 0
to 134,217,728; and `digest`, `sha256:` and 64 lowercase hexadecimal characters, its integers
written as a `sequence` is; and when line L−1 is itself no longer than 128 MiB and is not itself a
discontinuity: one JSON object, with no member given twice, whose `kind` is the string
`discontinuity`, whether it is chained or not. A line of another shape, a JSON object with a member
given twice among them, can be named whatever its `kind`. A well-formed discontinuity record is held
to what line L−1 would have followed, instead of to the line before it. These are **the chain's
checks**, each a finding at line L:

- `sequence-mismatch`: its `sequence` is not L;
- `previous-mismatch`: its `previous` is not that digest;
- `trail-mismatch`: its `trail` is not that trail;
- `discontinuity-malformed`: a discontinuity record that is not well formed. It excuses nothing, and
  is held to the line before it as any chained line is;
- `discontinuity-mismatch`: a well-formed discontinuity record whose line L−1 is not of the `bytes`
  and `digest` it states;
- `line-too-long`: line L is longer than 128 MiB; the line after it is held to no `previous` and no
  `trail`, since what it would follow cannot be read.

The line a well-formed discontinuity record names is excused: its own findings are not reported,
even when the discontinuity then fails its length or digest comparison, which is the discontinuity's
own failed check, and the damage itself is no failed check. Nor is anything else a check of the
chain: a finding about the sidecar, a held checkpoint (`checkpoint-…`), a stamp (`stamp-…`), an
incomplete last line, which comes after every complete line, or `binding-malformed` (ADR-0050): a
line L, chained or not and not excused, that is one JSON object with no member given twice whose
`binding` member is there and is not one JSON object of exactly two members, none given twice,
`kind`, a string of 1 to 128 characters of `a-z`, `0-9`, `.`, `_`, `/` and `-`, and `digest`,
`sha256:` and 64 lowercase hexadecimal characters. It fails the verification and moves no coverage.

**Verification.** The inputs are the trail, the sidecar, the public keys K₁…Kₙ (n ≥ 1) in the order
the trail used them, and any revocations, each a public key and the sequence `from` which it is not
trusted. Start with K₁ in force and the last place 0. A record signature's place is 2·S, and a
rotation's 2·A+1. Read the sidecar's lines in order; pass over each unreadable one, and for each
readable one:

1. If its place is below the last place, or it is a record signature and its place equals the last
   place, it is `sidecar-out-of-order`; go to the next line. Otherwise its place becomes the last
   place.
2. A record signature for sequence S: the trail's line S must exist, be a chained record (above)
   that no discontinuity names as damaged, and carry trail T, or it is `signature-no-record`. The
   SHA-256 of that line's exact bytes must be R, or it is `signature-record-mismatch`. Its `keyId`
   must be the key in force's and its signature must verify under that key over the signed bytes, or
   it is `signature-invalid`. If a revocation of the key in force has `from` ≤ S, it is
   `signature-key-revoked`. Otherwise record S is signed.
3. A rotation at A: the trail's line A must exist, or it is `signature-no-record`. T must be the
   trail of the last chained line at or before A that no discontinuity names as damaged (with none,
   the rotation fails), its `keyId` the key in force's, and its signature valid under that key over
   the signed bytes, or it is `rotation-invalid`. If a revocation of the key in force has `from` ≤
   A, it is `signature-key-revoked`. `next` must be a key a verifier accepts (Keys), and with n > 1
   the next key not yet rotated to in K₁…Kₙ, or it is `rotation-invalid`. Otherwise `next` is the
   key in force.

The lines are taken in the sidecar's order, so a rotation is before a record signature when it is
earlier in the file, and step 1 then holds it to an A below that signature's S: a record signature
for S read after a rotation at A ≥ S is out of order. A line that fails a check changes nothing but
the last place: a rotation that fails hands nothing on, and the key in force stays the one before
it. The writer, which does not check a rotation, follows one that is the sidecar's last readable
line all the same, and stops signing (above).

Each finding about the sidecar but one is placed at the trail line it is about: a record signature's
at its S, a rotation's at its A, and `sidecar-out-of-order` at the S or A of the line out of order;
and its detail names the sidecar line, counted from 1 over all of the sidecar's lines, unreadable
ones included. The one is `signature-missing`, which is about a requirement, not a line of the
sidecar: it is placed at the sequence required, and its detail names that sequence and no sidecar
line.

The signed coverage is through the highest S whose record is signed with none of the chain's checks
failed at a line at or before S; a requirement through R fails, `signature-missing`, unless that
coverage reaches R.

**One record, without the trail.** A reader that holds a record and not its trail, such as a gateway
acting on a decision, takes T and S from the record's own `trail` and `sequence`, read by the
chain's rule (a record without a chained `trail`, `sequence` and `previous` has no signature), and R
as the SHA-256 of the record's exact bytes without a newline; handed a digest, such as a gateway
receipt's `decision.recordDigest`, it holds R to it. It reads the sidecar's lines in order as above,
leaving out every check of the trail's lines:

- every readable line is held to step 1;
- a rotation is held to step 3 with T as the trail it must name and none of the trail's lines
  checked; when it holds, its `next` is the key in force;
- a record signature for another sequence is passed over once step 1 has placed it;
- the first record signature for S that step 1 admits decides: its `trail` must be T, its `record` R
  and its `keyId` the key in force's, its signature must verify under that key over the signed
  bytes, and that key must not be revoked at S, or the record is not signed. A later line for S is
  out of order and signs nothing, however valid, and the lines after the deciding one change
  nothing.

This establishes only that a key in force by the sidecar's own order, K₁ as handed on by the
rotations before the record's line that hold without the trail, signed these exact bytes as record S
of trail T. It establishes nothing the trail shows: not that line S holds this record, not that it
or any other line is undamaged, not the trail's status, and not that each rotation it followed is
anchored where `audit verify` holds a rotation, on an undamaged chained line of T at or before its
A.

Its answer and `audit verify`'s for record S can therefore differ, either way. A record a
discontinuity names as damaged, or one after a rotation that no undamaged chained line of T anchors,
which step 3 refuses, can be signed here and not there; and once the two have followed different
rotations, a record can be signed there and not here. They agree when the trail holds the record at
line S undamaged and, for each rotation that step 1 admits before the record's line, the last
undamaged chained line at or before its A is of trail T. Only the trail shows that, so only `audit
verify` gives the trail's answer.

A reader that trusts a set of keys by its own configuration instead of following the trail's key
history, as a gateway's policy can, follows no rotation and has no key in force to order lines by:
any readable record signature for T, S and R under a key it trusts, not revoked at S, signs the
record. That establishes only that a key it trusts signed these exact bytes as record S of trail T,
and nothing the trail shows.

**A copied record.** A signature is never in the record: it is a line of the sidecar of the trail
the record was written to, and nothing is added to the record line. A record copied out of its trail
is checked with its sidecar's lines up to and including its own signature line, copied as they are
and in their order, and kept beside the copy under the same name, `signatures.jsonl`; with them, the
check of one record gives the answer it gives with the whole sidecar. The record is copied as its
exact bytes: re-encoded, however equal as JSON, it has another digest and is not the record signed.

**A test vector.** The keys are the seeds of RFC 8032's first two test vectors:

- first seed `9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60`, public key
  `d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a`, `keyId`
  `21fe31dfa154a261626bf854046fd227`;
- second seed `4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb`, public key
  `3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c`, `keyId`
  `39f713d0a644253f04529421b9f51b9b`.

The trail, two lines:

```text
{"recordVersion":"1","trail":"00112233445566778899aabbccddeeff","sequence":1,"previous":"sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","kind":"evaluation"}
{"recordVersion":"1","trail":"00112233445566778899aabbccddeeff","sequence":2,"previous":"sha256:9305565078dd0531a50e67ee2d227d4fd0cd0d504541b92801660236a0f0eaed","kind":"evaluation"}
```

The first line's digest is `sha256:9305565078dd0531a50e67ee2d227d4fd0cd0d504541b92801660236a0f0eaed`,
and the bytes its signature signs are:

```text
judgment-pack-runtime/record-signature/1:{"record":"sha256:9305565078dd0531a50e67ee2d227d4fd0cd0d504541b92801660236a0f0eaed","sequence":1,"trail":"00112233445566778899aabbccddeeff"}
```

The sidecar, three lines: the first record signed with the first key, a rotation to the second key
after line 1, and the second record signed with the second key:

```text
{"keyId":"21fe31dfa154a261626bf854046fd227","kind":"record-signature","record":"sha256:9305565078dd0531a50e67ee2d227d4fd0cd0d504541b92801660236a0f0eaed","sequence":1,"sidecarVersion":"1","signature":"be509a591ce3d1ecc67a3bd2c35c914e001d2737a62ff8759e5be775448e5d5531370372971fdee8ac5b3c7c63fe16c9f83fed9243e114b8e6c02a2156ffbb0b","trail":"00112233445566778899aabbccddeeff"}
{"at":1,"keyId":"21fe31dfa154a261626bf854046fd227","kind":"key-rotation","next":"3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c","sidecarVersion":"1","signature":"d6cf4da642a0f84dbaaf03a88b7afe0d7eded03897301ac80ab26f7248631502ebc482063a0dc37a2234fff2c62f8bff35ae825261e9d0b6d7908495a7f21201","trail":"00112233445566778899aabbccddeeff"}
{"keyId":"39f713d0a644253f04529421b9f51b9b","kind":"record-signature","record":"sha256:d927c7b963914116f0f47219b0564b40741ae2b56de1c38ccaf27fd0f0630702","sequence":2,"sidecarVersion":"1","signature":"b28b5765844abecd9ca69b642ae1685597045babda87635b8760da9d747a6dc1c244cbbbb0b2c2d73766855665bad9487f61a373209244f7c41af0bb406d8400","trail":"00112233445566778899aabbccddeeff"}
```

Verified with the first public key alone, every line holds: both records are signed, one rotation is
followed, the second key is in force at the end, and the signed coverage is through sequence 2.
Verified with the second public key alone, the first line is `signature-invalid` and the rotation
`rotation-invalid`, both at line 1, and the second record is signed. Ed25519 signatures are
deterministic, so an implementation that signs these lines with these seeds writes these bytes.
Checked one record at a time with the first public key and these three lines, both records are
signed, record 2 under the second key, which the rotation before it put in force; with record 2's
own line alone it is not, since no rotation then puts the second key in force.

A signature only the cofactored check accepts, which a verifier must refuse: the first sidecar line
with its `signature` replaced by

```text
2faf65a6e31c2e133985c42d3ca36eb1ffe2d8c859d0078a61a4188abb71a2aa310568784fb6c286895b994aba5032fd65558742dcdce63ea7f0c71fb8428904
```

Made with the first key's secret and a point of order 2 added to its `sigR`, it holds under
[8][`sigS`]B = [8]`sigR` + [8][h]A and not under the check above. Verified with the first public
key, that line is `signature-invalid` at line 1, the rotation after it still holds, and record 2 is
signed.

### Repairing a torn trail

```sh
jpack audit repair
```

After a write that did not complete, `audit repair` starts a new segment. It removes and rewrites
nothing: under the writer's lock it ends the damaged bytes with a newline, so they are kept in
place as a line of their own, and appends a discontinuity record:

```json
{"recordVersion":"1","trail":"…","sequence":5,"previous":"sha256:…","run":"…","at":"…","kind":"discontinuity","surface":"audit repair","tool":{…},"discontinuity":{"reason":"incomplete-last-line","line":4,"bytes":29,"digest":"sha256:…"}}
```

It names the damaged line, its length and the digest of its bytes, and its `previous` links over the
damaged line to what a record in its place would have followed. The writer then chains after it as
after any record. `audit verify` holds the damaged line to the record's length and digest, reports
the trail as segments, `"status": "segmented"` and exit 0, and never as intact across the break; a
checkpoint made before the damage still verifies the segment it covers. A discontinuity line is not
a decision: it has no pack, inputs or disposition, and a reader that selects records by `kind`
passes over it.

A repair is refused when the last line is complete, so it never runs on a trail with nothing damaged
at its end; a broken link elsewhere is for `audit verify` to report, not for a repair to paper over.
It is refused too when the project's audit member says `"chain": false`, where no lock can be
taken, and when the damaged bytes are longer than any line a chained trail holds. And a repair does
not repair a repair: when the incomplete last line is itself a discontinuity record whose write did
not complete, it is refused (`JPS-AUDIT-REPAIR-DISCONTINUITY`). A discontinuity decides which line
is not held to the chain, so one that could itself be named damaged would leave the line it excused,
and everything that line binds, checked by nothing; `audit verify` reports a discontinuity naming
another discontinuity, or naming a line over the bound, as malformed and excuses nothing. Move such a
trail aside and keep it, and the next record starts a new one. A repair works on the trail the
project's `jpack.json` declares, never on a file named by path. Since anyone who can run it can run
it at will, a discontinuity says a break was acknowledged, not why.

A program that offers the repair behind someone's confirmation binds it to the damaged bytes it
showed them:

```sh
jpack audit repair --damaged-bytes 29 --damaged-digest sha256:…
```

`--damaged-bytes` is how many bytes follow the trail's last newline, and `--damaged-digest` the
SHA-256 of exactly those bytes, written `sha256:` and 64 lowercase hexadecimal characters, the form
the discontinuity record names them by; the two are given together. Hash the raw bytes from just
after the trail file's last newline byte (0x0A) to the end of the file, as they are, any `\r` or
invalid UTF-8 among them, with no newline added. `audit verify` gives both, for an incomplete last line, in
its JSON report's `incompleteLastLine` member, `{"line": 3, "bytes": 29, "digest": "sha256:…"}`
(computed over exactly those bytes, and absent when the last line is complete; the human report names
the same count and digest), read under the same shared lock, so a caller takes the count and digest
from that report and does not hash the bytes itself. The `incomplete-last-line` finding's `detail`
prose is unchanged.

Under the writer's lock, immediately before the write, the repair holds the bytes it is about to set
aside to both. Where they are not exactly those bytes (another writer appended to them after the
caller's check or finished the line, or they are fewer, or others, or the trail was emptied or moved
aside), it is refused (`JPS-AUDIT-REPAIR-TAIL-CHANGED`), nothing is written or created, and the
refusal names the length and digest it found, `0` bytes and the digest of no bytes where nothing is
damaged any more, so the caller can show a fresh report. A repair confirmed on eight bytes never
ends nine. One refusal comes first: damage that grew past the longest line a chained trail holds is
refused as too long (`JPS-AUDIT-REPAIR-TOO-LONG`) before the bytes are compared, and after a bound
request that refusal, too, means the damaged end changed, and the caller shows a fresh report. The
caller takes no lock on the trail, and needs none for this: the binding is checked under the
writer's. One flag without the other, a count that is not a whole number from 1, or a digest of
another form is refused before anything is read (`JPS-INVOCATION-AUDIT-DAMAGED`). Without the flags
the repair is as above, and with or without them it never creates the trail.

A report lists the first hundred discontinuities and segments, as it lists the first hundred
findings, and counts them all (`discontinuitiesTotal`, `segmentsTotal`), so a trail of many repairs
costs a verification no more memory than a trail of few. Line endings are bytes too: a trail whose
newlines were converted to CRLF, as a checkout can convert them, is a different trail and does not
verify; keep trails out of any line-ending conversion.

None of the `audit` commands is offered as an MCP tool: a verification an agent runs on the trail of
the server it is using shows nothing to someone who does not trust that server's operator, which is
who a verification is for, and repair, stamp and the key commands write.

The records hold your input documents. That is what they are for, and it is why the directory is
one you name rather than one this runtime picks: the human-readable diagnostics stay sanitized and
value-free, because they go to whoever is watching a terminal, while a record goes where you sent
it.

## What this runtime still never does

- No store you did not ask for: your packs are yours, on your disk, in your version control, and
  the two files this runtime writes are ones you asked for — the audit trail your own `jpack.json`
  declared, and the reviewed-set lock `packs lock` generates. Ask for neither and nothing is written
  at all.
- No wall around your own tree: the lock makes an amendment explicit and recorded, and anything that
  can edit a pack can also re-run `packs lock`. Keeping the deciding party out of the law's write
  domain is a property of where the decision runs, not of what this runtime checks.
- No credential and no network: hints are text; the runtime never reads a source.
- No selection: naming a pack is the application's.
- No approval workflow: your pull request is the approval.

## See also

- [ADR-0012 — the jpack.json project convention](adr/0012-jpack-project-convention.md)
- [ADR-0015 — the experimental graph surface](adr/0015-experimental-graph-surface.md) — declaring composition instead of coding it
- [ADR-0018 — the opt-in evaluation audit trail](adr/0018-opt-in-evaluation-audit-trail.md) — recording what was decided
- [ADR-0019 — the reviewed-set lock](adr/0019-reviewed-set-lock.md) — declaring which law counts, and refusing to decide under law that left it
- [authoring-lifecycle.md](authoring-lifecycle.md) — writing and repairing one pack
- [agent-testing.md](agent-testing.md) — the agent-driven testing protocol
- [mcp-clients.md](mcp-clients.md) — per-client setup
- [`CONFORMANCE.md`](../CONFORMANCE.md) — where the evaluator's conformance claim is stated, in full
  and only; nothing in this guide states any part of it

## Replaying a decision: pin the tuple, not the pack

A pack hash alone does not make a decision replayable. The evaluator applies a specification
contract that moves with releases, and JPS §11 makes a pack's declared `specVersion` exact — so a
byte-frozen pack that evaluated cleanly under one release can be *correctly refused* by a later one
(`JPS-EVALUATION-PACK-SPEC-VERSION`, in preflight, before any evaluation) while `spec validate`
still passes it. That is working as designed, and it means any pack pinned for longer than the
release cadence will eventually meet an evaluator that no longer evaluates it. Issue
[#93](https://github.com/Judgment-Pack/judgment-pack-runtime/issues/93) records the first time this
happened in the field, mid-study.

The unit of replay is therefore a tuple of three facts, recorded **together**, at the moment the
decision — or the freeze, for a study — happens:

| | what to record | where it comes from |
| --- | --- | --- |
| the pack | SHA-256 of the exact bytes evaluated | your repository, lock, or audit record |
| the evaluator release | the version that ran | the JSON envelope's `tool.version`, or `jpack version` |
| the executable | SHA-256 of the binary that ran | the audit record's `tool.digest`, or hash the file you staged |

Side by side, in one place. A pack hash in one file and a binary version in another is the
fact-stated-twice problem from `expectedVersion` in a different costume: nothing checks that the
pair you eventually replay is the pair that ran. The opt-in audit trail (ADR-0018) writes all three
on every evaluation record: the pack's digest, the `tool` that produced the record with its version
and `evaluatorSpecVersion`, and, from 0.24.0, `tool.digest`, the SHA-256 of the
executable that wrote it (ADR-0043). A graph run's composite record names no pack; its node records
do, so a graph replay reads both. The runtime reads the digest from its own executable, so it is the
running program's account of itself: evidence of which build ran rather than proof. On Linux it
names the running file even if its path was replaced; elsewhere it names what was at the
executable's path when the first record was composed, and a file rewritten while it was read can
go unnoticed there. It is absent where the executable could not be read, or was seen to change
while it was read. A project that needs the digest from a source the binary does not control keeps its
own, from wherever the binary is staged and verified, beside the record.

The discipline at replay time:

1. Fetch the recorded release by its tag. Published tags are never moved or reused, and old
   releases stay published, precisely so this step works years later
   ([VERSIONING.md](../VERSIONING.md)).
2. Verify the archive against its `checksums.txt` and the extracted binary against your recorded
   digest, before executing anything.
3. Evaluate the recorded pack bytes with that binary — never with a current one. A current binary
   refusing your old pack is not the replay failing; it is the specification's exactness doing its
   job. Re-declaring the pack to satisfy a newer evaluator is an edit to the artifact you were
   trying to replay, and belongs to a new version of the decision, not to the replay of the old
   one.

Projects that already stage binaries through a verified lock — a file of name, version, and digest
that a boot step checks before executing — have all the mechanics. The habit that tends to be
missing is the pairing: writing the evaluator's identity down next to the hash of the pack it
judged, in the same record.
