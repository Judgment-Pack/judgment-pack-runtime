# Versioning and release policy

judgment-pack releases use Semantic Versioning identifiers with a leading `v` on Git tags. Only a tag
and GitHub release published by the maintainers establish an immutable release; similarly named
files or version strings on the mutable `main` branch do not.

## CLI versions

The CLI version identifies a released build of the judgment-pack command-line interface. Release builds
derive their reported version from the Git tag and expose it through `jpack version` and
`jpack --version`. Untagged development builds report `0.0.0-dev`.

During the `0.x` research period, any minor release may change commands, flags, exit behavior, or
human-readable output incompatibly. Patch releases should contain compatible corrections and
security fixes. Release notes must identify user-visible changes and include migration guidance
when existing automation needs to change.

The `main` branch describes work in progress. It is not an immutable CLI release and must not be
used as a reproducibility anchor.

## Version increments

For a release version `MAJOR.MINOR.PATCH`:

- increment **PATCH** for backward-compatible bug fixes, security fixes, documentation corrections,
  and build or packaging corrections that do not intentionally change a public interface;
- increment **MINOR** for backward-compatible commands, flags, output fields, or support for an
  additional exact specification version; during `0.x`, a minor release may also contain a
  documented breaking change; and
- increment **MAJOR** after `1.0.0` for an incompatible change to a supported public interface.

When several changes ship together, the release uses the highest increment required by any one of
them. Removing support for a specification version or incompatibly changing commands, exit classes,
or machine output requires at least a minor increment during `0.x` and a major increment after
`1.0.0`.

## Prereleases

Prerelease identifiers follow Semantic Versioning, for example `v0.2.0-alpha.1`, `v0.2.0-beta.1`,
and `v0.2.0-rc.1`. Prereleases have lower precedence than the corresponding final release and do not
carry a compatibility or support guarantee. A new prerelease increments its trailing number; a
published prerelease tag is never moved or reused.

## Specification versions

The CLI version and Judgment Pack Specification `specVersion` are independent. A CLI release may
support one or more exact specification versions, and adding or removing support requires a new CLI
release. Consumers must inspect the supported specification versions reported by the CLI; they must
not infer support from the CLI version number.

Bundled specification artifacts are pinned to an immutable upstream tag or exact commit and are
verified byte-for-byte at runtime and during release checks. Updating those artifacts does not
rewrite an existing CLI release.

The staged draft selector `0.4.0-draft`, which runtime 0.43.0 admitted EXPERIMENTALLY (ADR-0075),
was released by the specification as Core `0.5.0` (RFC 0031) and is removed (ADR-0077): a pack,
suite or corpus run that names `0.4.0-draft` or `0.4.0` is refused as an unsupported version, and
the refusal says that the draft was released as `0.5.0`. A pack moves by changing its `specVersion`
to `"0.5.0"` (Core §11). Every bundle this runtime embeds is a released version; a lock that states
a `stage` is refused at load, and runtime discovery carries no `stage`.

Document support and evaluator support are reported separately. The additive
`evaluatorCapabilities` entries name exact Core contracts; `supportedProfiles` on
the `0.3.0`, `0.5.0` and `0.6.0` entries list only `base` and make no profile promise for other formats.
Legacy authoring defaults remain `0.2.0-draft`; explicit standalone `spec_version`
selects the new contract, while pack-aware operations use the exact associated pack.
Matrix carrier versions `1`–`3` are unchanged: the explicit contract selects the
portable disposition grammar, rather than adding a closed matrix member. Additive
skip metadata is omitted from old suite reports when no case is skipped.

The Core `0.3.0` bundle is imported from the published Spec tag `v0.3.0` at
commit `27cb29bf13e4a2d58d69fe19c7ebfeb762b014fc`; its bytes are those of the
earlier commit pin `65c7cf5598a0f0fc532c80a9e2215090951104ce`, unchanged.
This source provenance does not by itself establish a conformance claim; see
[CONFORMANCE.md](CONFORMANCE.md).

`jpack packs validate` and `sdk.Pack.CheckVocabulary` apply the Spec's annotation vocabulary
`1.0.0` (`spec/annotation-vocabulary.md`, ADR-0088) to Core `0.5.0` packs alone (a Core `0.6.0` pack is reported not checked, ADR-0104), with its levels written in
the code and its rows pinned to Spec release `v0.5.2`; each report states the vocabulary version it
applied. Applying another vocabulary version takes a new CLI release. The vocabulary is not Core:
`spec validate` does not apply it, and it adds no supported specification version.

Selected retained-column leaf support has a separate exact distribution/source/schema/corpus
identity. Core `specVersion: "0.3.0"` does not select or imply this support. The explicit CLI/MCP reader selects the installed official `v0.3.0`
leaf, source `27cb29bf13e4a2d58d69fe19c7ebfeb762b014fc`, with maturity `draft`
and document-validation role for Base/Extended. Compatibility flag names
`--draft-contract`/`draftContract` require the exact installed release selector;
historical Draft selectors and the `v0.3.0-rc.2` candidate selector refuse. Historical Draft test resources retain their
original labels. See [the selected reader](docs/dialect-retained-column.md).

## Compatibility dimensions

Release notes describe compatibility separately for:

- **command compatibility** — whether existing command names, flags, and exit classes retain their
  behavior;
- **machine-output compatibility** — whether versioned JSON output remains usable by existing
  consumers;
- **specification compatibility** — which exact Judgment Pack Specification versions are supported;
- **platform compatibility** — which operating systems and architectures receive tested release
  artifacts; and
- **Go API compatibility** — whether the exported identifiers of package `sdk` keep their meaning.

The JSON `outputVersion` is a protocol version, not the CLI release version. A change that breaks
machine-output compatibility must deliberately increment that protocol version.

Every versioned JSON artifact this runtime writes or reads carries its own such version, each
independent of the others and of the release version — but two kinds of artifact follow two
different rules, and conflating them has been a live source of error.

- **Output and record formats this runtime produces** — `outputVersion` for machine output,
  `recordVersion` for an audit record (ADR-0018). A consumer reads what it knows and ignores what it
  does not, so an added member is backward-compatible and does not move the version; a removed or
  renamed member is the break that does.
- **Closed input and declaration formats this runtime reads** — `configVersion` for a `jpack.json`
  (ADR-0012), `lockVersion` for a reviewed-set lock (ADR-0019), `formatVersion` for a graph document
  (ADR-0015). Their schemas are closed, so an older reader *rejects* a document carrying a member it
  does not know rather than ignoring it. Adding one therefore moves the version, whatever the
  addition is: `graphs` moved `configVersion` to `"2"`, `audit` moved it to `"3"`,
  `requireReviewed` moved it to `"4"`, `requireComparableFacts` moved it to `"5"`, and the audit
  member's `chain`, `signingKey` and `timestampAuthority` moved it to `"6"`, its `signingPublicKey`
  moved it to `"7"`, and its `requireSigning` moved it to `"8"`, for exactly this reason, and the version gate is what turns an
  unreadable-config refusal into an actionable "this runtime accepts" one. The audit record's chain
  members (ADR-0047) are the other kind of change: additive output, so `recordVersion` stays `"1"`.
  So is the discontinuity line a repair appends, a third `kind` beside `evaluation` and
  `graph-composite` with members of its own, as the composite has: a reader selects records by
  `kind` and passes over one it does not know. An audit checkpoint carries its own
  `checkpointVersion`, `"1"`, and is a closed input to `jpack audit verify --expect`. A line of the
  signature sidecar carries its own `sidecarVersion`, `"1"`, and its shape is exact: a reader
  counts a line of another version or shape as unreadable, signing nothing, so a later version is
  a new `sidecarVersion` beside the old one rather than a change to it. A line of the stamps file
  carries its own `stampVersion`, `"1"`, by the same rule. A revalidation baseline carries its own
  `baselineVersion`, `"1"`, and is a closed input to `jpack experimental revalidate --baseline`
  (ADR-0091), which also reads a `packs test` report of `outputVersion` `"2"` as a closed input:
  a member that report does not carry is refused there, although a consumer of the report ignores
  it, so a member added to the `packs test` report has to be added to that reader in the same
  change.

The registry commands (`jpack registry`, ADR-0093) are held to command compatibility like any
other top-level command. They read three closed formats, each with an exact selector: a kind
declaration (`kindFormatVersion`), a registry (`registryFormatVersion`) and, as output, a resolved
document (`resolvedFormatVersion`), all `"1.0.0"`. A resolved document is RFC 8785 canonical bytes,
so any change to its bytes for the same inputs moves `resolvedFormatVersion`. The validation report
carries `reportFormatVersion`, `"1.0.0"`. `jpack registry import` (ADR-0094) writes the canonical
JSON of a kind declaration or registry from RFC 0034 §7's YAML subset, under the selector the file
names. A refusal is reported in the same format. Its locations carry `line` and `column`, and their
`pointer` is always empty.

These selectors follow RFC 0034 §8, not the output-format rule above. Within 1.x nothing is removed
and nothing changes meaning: not a member, a code, a rule or a selector. An addition comes only
under a new minor selector (`1.1.0`), never under `1.0.0`, and a reader accepts the selectors it
declares. The RFCs define the `REF-*` codes and `REG-DOC-NUMBER`. The registry companion
(`spec/registry.md` §12, released on `registry-v1.0.0`) names every other `REG-*` code this runtime
reports, `REG-KIND-PATTERN-LIMIT` (a pattern past its size bound, ADR-0093's amendment of #432, its
size counted as written since the later amendment), `REG-BOUND-VALIDATION-WORK` (step 7's schema
checks past their work bound, the same amendment), `REG-REPORT-TRUNCATED` and the `REG-YAML-*` codes
among them. The location members are this runtime's own reading of the companion's rules. The codes
are those of the companion's first release, `registry-v1.0.0`, which publishes it as released and
not yet stable ([The registry line](#the-registry-line)); this runtime pins that release.

`jpack registry facts` and `jpack registry check-pack` (ADR-0095) follow the same rule. Their
formats, each with its selector, all `"1.0.0"`:

- a facts contract: `factsContractVersion`, RFC 0037's;
- the facts documents and batch lines `facts` writes: `resolvedFormatVersion`. They are RFC 8785
  canonical bytes mapped from a resolved registry, and RFC 0037 gives them no selector of their
  own, so any change to their bytes for the same inputs moves `resolvedFormatVersion`;
- the check report: `factsCheckFormatVersion`, this runtime's. It is not the validation report,
  and it does not carry `reportFormatVersion`.

RFC 0037 names the three `FACTS-*` advisories. The companion's §12 also names
`FACTS-DOCUMENT-LIMIT`, `FACTS-ID-LIMIT`, `FACTS-CONTRACT-LIMIT`, `FACTS-CONTRACT-FORM`,
`FACTS-CONTRACT-ORDER` and `FACTS-CHECK-LIMIT`, released there in the same way. `jpack terraform
facts` reports `FACTS-ID-LIMIT` for a resource id (its address, with a deposed object's key) that is not
1 to 256 bytes, the id `evaluate --batch` reads (ADR-0097's amendment) and the bound the
companion's §10.2 states for a batch line's id. It was this runtime's own code until the companion
took it under that name and severity.

The `terraform-file` reader (`internal/terraformfile`, ADR-0097) is reached through `jpack
terraform facts`, RFC 0038 §6's batch tool. RFC 0038 calls the batch a product format of the
reference runtime. Its lines are RFC 8785 canonical bytes with no selector of their own, so they
are promised as their bytes. The reading is the terraform-file companion's (`spec/terraform-file.md`,
reading `1.0.0`), released on the scoped tag `terraform-file-v1.0.0` and not yet stable. The
dialect companion's §4.5 (`spec/dialect.md`, proposed) makes `terraform-file` a proposed kind of
dialect version 3 and cites that reading. The reader's refusal codes are the companion's (§9):
`TF-SIZE`, `TF-JSON`, `TF-FORMAT`, `TF-DOCUMENT`, `TF-SENSITIVITY`, `TF-SELECT-BOUND`, `TF-NUMBER`
and `TF-VALUE-LIMIT`. Its first accepted `format_version` table (plan `1.0`, `1.1` and `1.2`; state
`1.0`) has the release `1.0.0`, which the acquisition record carries as `formatTable` (§4, §7).
The companion backs each accepted `format_version` with vectors written by hand to the shape that
version documents, with no Terraform run and no recorded output, released with the text; this
runtime's tests run them at the tag's commit (`internal/terraformfile/testdata`, by digest).
v0.52.0 names the reading part of the line in its release notes, so from v0.52.0 the command, its
batch lines, the codes and the table are promised as
[The terraform-file reading](#the-terraform-file-reading) says.

`jpack emit` (ADR-0098) follows the same rule. It reads and writes these formats:

- An emitter manifest, `emitterManifestVersion`, RFC 0036's.
- The request it writes, `emitRequestVersion`. Request `1.0.0` carries `resolvedFormatVersion`
  and `factsContractVersion` `1.0.0`. A request is RFC 8785 canonical bytes, so any change to its
  bytes for the same inputs moves `emitRequestVersion`.
- The response it accepts, `emitResponseVersion`. It accepts `1.0.0`.
- Its report, `emitReportVersion` `"1.0.0"`. This format is this runtime's own.

The registry companion names `EMIT-MANIFEST`, `EMIT-REQUEST-VERSION`, `EMIT-KIND-RANGE`,
`EMIT-REQUEST`, `EMIT-PROCESS`, `EMIT-RESPONSE` and `EMIT-DEPRECATED`, and ten more codes that were
this runtime's own until the companion took them under their names and severities (its §11.1,
§11.2 and §11.4): `EMIT-OWNS-OVERLAP`, `EMIT-KIND-ID`, `EMIT-OPTIONS`, `EMIT-LINK`,
`EMIT-PATH-UNREADABLE`, `EMIT-WRITE`, `EMIT-INTERRUPTED` (an interrupt or SIGTERM that stopped
`jpack emit` or `jpack emit conformance`), and the warnings `EMIT-ENV-UNSET`,
`EMIT-REPORT-TRUNCATED` and `EMIT-STAGING-LEFTOVER` (a staging file an earlier run left, unowned, in
a directory the host writes to). All of them are released there in the same way. The bounds are the
companion's: a response of 64 MiB, 10 000 files, 16 MiB per file, 512 bytes per path, 64 KiB of
standard error and a 120 s default limit. A tighter bound would be a breaking change.

`jpack emit conformance` (ADR-0099) writes the harness report, `harnessReportVersion` `"1.0.0"`,
RFC 0036's, and reads the harness level of `vectors/harness.json`; it applies level `"1.0"`, and a
level it does not know refuses the run. It reports the companion's `EMIT-STRAY-WRITE`, and three
more codes that were this runtime's own until the companion took them under their names and
severities (its §11.5), released there in the same way: `EMIT-VECTOR` (the vector layout),
`EMIT-HARNESS-BOUND` (a check that could not be completed: a harness bound, or a determinism
run's fresh `HOME` that could not be made; an interrupt is `EMIT-INTERRUPTED`, no longer
`EMIT-HARNESS-BOUND`), and the warning `EMIT-LINK-OMITTED` (a link that leads out of the
repository and that git does not track, left out of the copy). Its own bounds, a repository copy
of 256 MiB and 100 000 entries, a git index of 64 MiB and 1 048 576 entries, and a references scan
of 1 MiB of strings and 2^32 steps a vector, are this runtime's; a tighter bound would be a
breaking change.

## Go API

Package `sdk` is the one importable Go package of this module; every other package is `internal`
(ADR-0073). Its exported identifiers, which its package documentation lists, are experimental:
during `0.x` a minor release may change or remove any of them, and the release notes name the
change. The module version is the release tag, and `sdk.Describe` reports it from the importing
program's build information when that information records it. The bytes
`Evaluation.CanonicalDisposition` returns are the JPS §8.3 portable disposition, whose form the
specification fixes; the envelope `Evaluation.JSON` returns is CLI machine output and follows its
`outputVersion`.

The pack view (`sdk.Pack.View` and package `sdk/view`, and `jpack packs describe`, ADR-0074)
carries its own `viewVersion`,
`"2"`, in its JSON and in its Markdown. It moves when the bytes View gives for a pack an earlier view
version could describe would change, in either encoding: a member renamed, reordered or rendered
differently, a change to the escaping rule, a heading or label reworded. It does not move when the
view learns to describe packs it refused before, such as those of a newly admitted specification
version. This is stricter than the rule for `outputVersion`, because a reader of the view compares
its bytes. Which characters the Markdown writes as code points follows the Unicode tables of the Go
toolchain the runtime is built with, through `internal/display`; an update of those tables alone,
which can move a newly assigned format character into that set, does not move `viewVersion`. The `packs describe` JSON envelope follows `outputVersion`; the view's bytes ride in it
as a string and follow `viewVersion`. Describing the value sets and annotations of Core `0.5.0`
left `viewVersion` at `"1"`, because no pack an earlier release could describe holds them; the
same holds for ADR-0078, which writes annotation text that could reorder its line, or join the
syntax before it, only in ASCII. Listing each outcome's severity in the view of a Core `0.5.0` pack
(ADR-0088) changed the bytes view version `"1"` gave for such packs, so `viewVersion` moved to
`"2"`; a view of a pack under another `specVersion` changed in its version line alone.
Runtime 0.43.0 described packs under the staged selector `0.4.0-draft`; this runtime refuses them
rather than describing them with other bytes.

The filtered view (`sdk.Pack.FilteredView`, `view.FilteredView`, and `jpack packs describe
--filter`, ADR-0075) carries its own `filteredViewVersion`, `"1"`, in its JSON and in its
Markdown, and no `viewVersion`, so a reader of views never takes it for the pack. It moves by the
rule `viewVersion` moves by. Its bytes ride in the `packs describe --filter` JSON envelope's
`filteredView` member as a string. It is EXPERIMENTAL, and exists only for Core `0.5.0`, the one
version that defines annotations.

The structural comparison (`sdk.Diff`, `view.Diff`, and `jpack packs diff`, ADR-0086) carries its
own `diffVersion`, `"1"`, in its JSON and in its text, and the three-way form (`sdk.ThreeWayDiff`,
`view.ThreeWayDiff`, and `jpack packs diff --base`) carries `threeWayDiffVersion`, `"1"`, in their
place. Each moves by the rule `viewVersion` moves by: when the bytes it gives for packs an earlier
version could compare would change, and not when it learns to compare packs of a newly admitted
specification version. Their bytes ride in the `packs diff` JSON envelope's `diff` or
`threeWayDiff` member, and in the `experimental compare --structural` payload's `structural`
member, as a string. Both are EXPERIMENTAL.

The decision record (`sdk.Pack.EvaluateWithRecord`, `sdk.Pack.EvaluateWithKeyedRecord` and package
`sdk/record`, ADR-0079, ADR-0087) carries its own `recordVersion` in its JSON: `"1.0.0"` for the
plain form, which names the facts and evidence documents by their SHA-256, and `"2.0.0"` for the
keyed form, which names them by digests the caller keys and removes `factsDigest` and
`evidenceDigest`. It is not the audit trail record's `recordVersion`, `"1"`, and the two move
independently.

The major part of a record's version names its form, by a table: 1 is the plain form and 2 the
keyed form. Within a major, the minor part moves when a member is added that a reader of the
earlier bytes can pass over, and the patch part when the bytes change in any other way, every
member and its meaning kept. A change a reader of the earlier bytes would misread (a member removed
or renamed, a member's value taken over other bytes or written in another form, or a value such a
reader must refuse, such as a new keyed-digest algorithm label) takes the next major number not
yet in the table, never the next number of the form it changes, and the table gains a row naming
the form that number is; the keyed form took 2 so. The canonical text `record.CanonicalFacts` and
`record.CanonicalEvidence` return, which [docs/decision-records.md](docs/decision-records.md#versions)
states with the table, is part of both forms: a change to it changes the bytes every document
digest is taken over, so each form it reaches takes a new major number of its own. A reader
decides the form by the table and the members together and refuses a record where they disagree;
`record.Read` admits only the versions it knows, never reading one form as the other, and refuses
a record naming an evaluator contract it does not know. The version does not move when the runtime
learns to record evaluations it refused before, such as those of a newly admitted specification
version (a reader that does not know that contract refuses such a record), or when the runtime
version the record carries changes, which changes the record's bytes and digest by design. The
record is EXPERIMENTAL.

A pack signature document (`jpack packs sign`, `jpack packs verify-signature` and package
`sdk/packsig`, ADR-0083) carries its own `signatureVersion`, `"1.0.0"`, which names both the
document's form and the message its signature is over. It moves by the rule the decision record's
`recordVersion` moves by, and a reader admits only the version it knows: a document of another
`signatureVersion` is refused (`JPS-PACK-SIGNATURE-VERSION`), never read as the one it knows. A
change of the message's domain prefix is a major change. The document, the commands and the
package are EXPERIMENTAL; the pack, its digest and lock files do not change with them.

The report of `jpack experimental check-published` (ADR-0090) carries its own
`publishedCheckVersion`, `"1"`, beside `outputVersion`, and moves by the rule of an output format:
an added member does not move it, a removed or renamed one does. Its manifest carries
`manifestVersion`, `"1"`, and is a closed input: a reader refuses a member it does not know, so an
added member moves it, and a manifest of another `manifestVersion` is refused as unsupported
(`JPS-PUBLISHED-MANIFEST-VERSION`). The command, its report and its manifest are EXPERIMENTAL.

## The start-up module

The start-up module, `github.com/Judgment-Pack/judgment-pack-runtime/startup` (ADR-0096), is a Go
module of its own in `startup/`, with its own `go.mod`. It is versioned by its own tags,
`startup/vX.Y.Z`, independently of the CLI's `vX.Y.Z` tags and of the runtime module. A
`startup/v*` tag does not start the release workflow: the tag itself is the module's release. The
Go module proxy keeps a version's bytes once it is fetched, so a tag is never moved or reused.

The module is under the 1.0 promise, while `jpack` and the runtime module stay 0.x. From
`startup/v1.0.0`, within major version 1:
- no exported identifier is removed or changes meaning. That includes the sentinel each refusal
  matches under `errors.Is`, the printed and encoded form `[secret]`, the trailing-newline rule and
  every refusal;
- a minor version may add identifiers and readers. A secret-store reader comes as a sub-package
  of its own;
- a minor version may add a `resolvedFormatVersion` selector to `ResolvedFormatVersions`
  (RFC 0034 §8). None is removed before 2.0;
- no bound is lowered.

A change that breaks any of these is a new major version, under the path `.../startup/v2`. The
wording of error messages is not promised.

## The terraform-file reading

The terraform-file reading (`internal/terraformfile`, ADR-0097) reads the JSON `terraform show
-json` writes for a saved plan or for state, and is reached through `jpack terraform facts`. It
follows the terraform-file companion's first release, `terraform-file-v1.0.0`
(`spec/terraform-file.md`, reading `1.0.0`), which is published as released and not yet stable.
The companion itself makes no stability promise before its first stable release (its §10). This
promise is the runtime's, and it is to the companion release it names: what follows holds the
reading as `terraform-file-v1.0.0` states it, whatever a later companion release says. It joins
the registry line from the release that names it so in its release notes, and from then on, within
major version 1 of the line, these are part of it:

- the commands `jpack terraform` and `jpack terraform facts`, with the flags `--plan`, `--state`,
  `--type`, `--mode`, `--address`, `--actions`, `--max` and `--max-bytes`, their forms and
  defaults, and their exit codes: 0 when the batch was written, an empty one included; 2 when the
  file was refused, or the run with `FACTS-ID-LIMIT` or `FACTS-DOCUMENT-LIMIT`; 3 for an unusable
  command line; and 4 when the file could not be read or the batch written;
- the reading of the companion's §§2 to 9 at that release: its steps and their order, the removal
  of every value marked sensitive before anything is selected, selection, the acquired value, and
  the eight refusal codes `TF-SIZE`, `TF-JSON`, `TF-FORMAT`, `TF-DOCUMENT`, `TF-SENSITIVITY`,
  `TF-SELECT-BOUND`, `TF-NUMBER` and `TF-VALUE-LIMIT`, each an error;
- the accepted `format_version` table, release `1.0.0`: plan `1.0`, `1.1` and `1.2`; state `1.0`;
- the batch lines of the companion's §8, as their bytes: one RFC 8785 canonical line per selected
  resource, `{"facts":{"resource":…,"terraform":{"document","formatVersion","sha256"}},"id":…}`,
  in id order, each ending with one newline. The lines have no selector of their own, so a change
  to their bytes for the same file and the same flags is a breaking change;
- a refusal's diagnostic, as its bytes: one RFC 8785 canonical JSON object on standard error,
  ending with one newline, with the members `bytes`, `code`, `message` and `sha256`, or, for a
  standard input longer than `--max-bytes`, `code` and `message` only; and no line on standard
  output. `message` is the code's fixed text, the same for every file, and holds nothing read from
  the file. Its wording is part of the promised bytes; a consumer still branches on `code`;
- the bounds: `--max-bytes` from 1 to 268435456 (default 67108864), `--max` from 1 to 10000
  (default 1000), at most 64 types, an address pattern of at most 512 characters, nesting at most
  128 deep, a number's normal form of at most 64 characters, the value bound `L` (the lesser of
  268435456 bytes and sixteen times the file), a batch line's id of 1 to 256 bytes, and the
  facts-document limit `registry facts` holds its documents to.

Not part of it: the wording of other messages, such as the CLI's own diagnostics for exit 3 and 4;
the Go package and its acquisition record, which no command writes; the kind in a dialect document,
which waits on dialect version 3; Terraform's outputs, other tools that write the same JSON, and
`format_version` values `0.x`; and memory use and time.

**Later companion releases.** This runtime adopts a later companion release only in a release that
names it in its release notes. A companion release that only adds a table row is adopted in a minor
release, as the next paragraph says. One that changes a code, a bound, a step or rule of the
reading, or the bytes of a batch line or a diagnostic for a file already read, is a breaking change
here: this runtime adopts it only in major version 2 of the line, under new selectors, as the
line's removals wait. The companion becoming stable, when a second, independently written reader
agrees on every vector (its §12), changes nothing in this promise.

**A new table row.** The companion adds an accepted `format_version` as a patch release of the
table (its §4), and the table never shrinks. The companion's "patch" names the table's own release
number, not this runtime's. This runtime adopts a new row in a minor release, since a row reads
files that were refused before, which is an addition and not a fix. Its release notes name the
table release it implements: a file of that version, which was `TF-FORMAT`, is then read, and a
file of a version already accepted gives the same lines. No row is removed within major version 1.
A version the table does not list stays `TF-FORMAT`, a newer minor of a listed major included.

**An erratum release.** The companion may also bump the table's patch release with no new row, to
correct its text or a vector. Such a release needs no runtime release when it changes nothing this
runtime does: a later runtime release pins the vectors at it and names it in its release notes. One
that changes what this runtime does for a file it reads, a code, a bound, or the bytes of a batch
line or a diagnostic, is a breaking change here, as [Later companion
releases](#the-terraform-file-reading) says: it waits for major version 2 of the line.

The rules of [The registry line](#the-registry-line) apply to it: nothing is removed, no bound is
tightened, and a new refusal code, or a refusal of a file that was read before, is a breaking
change; its security and conformance fixes are the line's, a conformance fix citing the
terraform-file companion's section.

## The registry 1.1.0 reading

The registry 1.1.0 reading (`internal/federation`) is format `1.1.0` of the registry companion:
`spec/registry.md` together with `spec/registry-1.1.0.md`, two files of one companion, released on
the scoped tag `registry-v1.1.0` and not yet stable. It assembles one registry from several
sources, records which commit of each was read, holds a repository to bounds it may only tighten,
pins a registry in a lock, and verifies the signatures that vouch for a lock and for each
repository's part of it. Format `1.0.0` and every command that reads it are unchanged by it. This
promise is the runtime's, to the companion release it names: what follows holds the reading as
`registry-v1.1.0` states it, whatever a later companion release says. It joins the registry line
from the release that names it so in its release notes, and from then on, within major version 1
of the line, these are part of it:

- the commands `jpack registry assemble`, `jpack registry check-index`, `jpack registry lock
  write`, `jpack registry lock check`, `jpack registry lock coverage`, `jpack registry lock sign`,
  `jpack registry source sign` and `jpack registry lock verify`, with their flags, their forms and
  defaults, and their exit codes: 0 when the result is valid (for `lock verify`, when the lock is
  accepted and recorded), 1 when it is not, 3 for an unusable command line, and 4 when an input
  could not be read or an output written;
- the formats they read and write, each under its exact selector, all `"1.1.0"`: the federation
  manifest (`federationFormatVersion`), the bounds document (`boundsFormatVersion`), the assembled
  index (`indexFormatVersion`), the lock (`lockFormatVersion`), the lock signature
  (`lockSignatureVersion`), the source statement and the source signature
  (`sourceSignatureVersion`), and the report (`reportFormatVersion` `"1.1.0"`). The assembled
  registry is a format `1.0.0` registry, and a `1.0.0` reader validates and resolves it. A document
  the runtime writes is RFC 8785 canonical bytes with one final line feed, so a change to its bytes
  for the same inputs moves its selector;
- the reading of the 1.1.0 text's §§2 to 12 at that release: its steps and their order, and the
  53 codes of its §12, `FED-*` and `LOCK-*`, each an error, under their names and conditions;
- the signing and verification rules: Ed25519 as RFC 8032 states it, an S of the group order or
  more refused, every key held to the trust rule; the signed messages of the text's §10.3; the
  signature documents counted in the order given, the lock signature first, and none beyond the
  count read;
- the serial record: one record per registry id in the directory `--record-dir` names, its form
  (`{"digest","formatVersion":"1.0.0","registryId","serial"}`), the compare and set under a lock
  file, a lock file left behind never removed by the runtime, and a first contact that needs
  `--floor`;
- the bounds of the 1.1.0 text and of
  [`docs/registry-federation.md`](docs/registry-federation.md#bounds).

Not part of it: the wording of messages and of the CLI's own diagnostics for exit 3 and 4; the
location members beyond the text's §2.1; the readings
[`docs/registry-federation.md`](docs/registry-federation.md#readings) lists where the text leaves a
choice open and no row decides it, which a later companion release may settle; the Go package;
on Windows, the record's permissions, which are not checked, and its directory, which is not
synced; and memory use and time.

**Later companion releases.** This runtime adopts a later companion release only in a release that
names it in its release notes. One that adds under a new minor selector is adopted in a minor
release. One that changes a code, a bound, a step or rule of the reading, or the bytes of a
document the runtime writes for the same inputs, is a breaking change here: this runtime adopts it
only in major version 2 of the line, under new selectors. The companion becoming stable, when a
second, independently written reader agrees on every row of a class (its §15), changes nothing in
this promise.

The rules of [The registry line](#the-registry-line) apply to it: nothing is removed, no bound is
tightened, and a new refusal code, or a refusal of an input that was accepted before, is a
breaking change; its security and conformance fixes are the line's, a conformance fix citing the
1.1.0 text's section.

## Release artifacts

An immutable CLI release contains, at minimum:

- the tagged source commit;
- platform archives produced from that commit;
- SHA-256 checksums for the archives;
- build-provenance attestations for the published artifacts; and
- release notes describing compatibility, changes, and known limitations.

The release workflow verifies formatting, static analysis, tests, the bundled conformance suite,
the release tag, and immutable specification provenance before it creates a draft GitHub release.

Published tags must never be moved or reused. A correction to a published release requires a new
SemVer tag.

## Release process

Release changes are merged into the protected `main` branch through a pull request. Required CI
checks must pass, and user-visible changes must be recorded in `CHANGELOG.md`, before maintainers
create a release tag from the merged commit. The tag triggers the release workflow; maintainers
review its draft artifacts, checksums, attestations, and notes before publication.

The Git tag is the source of truth for a released CLI version. The repository intentionally does
not duplicate it in a `VERSION` data file.

## Deprecation and support

Pre-1.0 releases have no compatibility or security service-level guarantee. Maintainers may
deprecate or remove behavior in a later `0.x` release, but must record the change in release notes.
A stable release requires a separate support and deprecation policy before publication. The
registry line has one, below; the rest of `jpack` and the runtime module do not yet.

### The registry line

The registry line is the registry companion's surface in this repository:

- the commands `jpack registry` (all of its subcommands), `jpack emit` and `jpack emit
  conformance`, with their flags and exit codes;
- the formats they read and write, each under the selector named in
  [Compatibility dimensions](#compatibility-dimensions);
- their diagnostic codes and bounds;
- the reference emitters `jpack-emit-go-loader`, `jpack-emit-ts-constants` and
  `jpack-emit-go-facts` (`cmd/jpack-emit-*`), as far as the registry companion's §11.6 promises
  them: each one's manifest (its `emitter.json`), the kinds it reads and its options, not the bytes
  it writes;
- the start-up module (see [The start-up module](#the-start-up-module));
- the terraform-file reading's command, `jpack terraform facts` (see
  [The terraform-file reading](#the-terraform-file-reading)), from the release that names it so in
  its release notes;
- the registry 1.1.0 reading's commands, `jpack registry assemble`, `check-index`, `lock` and
  `source` (see [The registry 1.1.0 reading](#the-registry-110-reading)), from the release that
  names it so in its release notes.

An emitter's own `x-` diagnostic codes are not part of it: they belong to that emitter, are
neither provisional nor stable under this promise, follow the emitter's own version and release
notes, and a consumer must not branch on them for anything but display.

Of the reference emitters, nothing more is promised: not the code they generate, and not their
first-version scope. `jpack-emit-go-facts`' refusal of open objects, `anyOf` and objects that mix
named members with a `*` member is first-version scope and may be lifted in 1.x. Lifting it accepts
contracts it refused, and changes nothing it generates for a contract it accepts.

`jpack terraform facts` is part of it as [The terraform-file reading](#the-terraform-file-reading)
says, from the release that names it so in its release notes; before that release it is
provisional, and a release may change it, naming the change in its release notes. The same
holds for the registry 1.1.0 reading's commands, as
[The registry 1.1.0 reading](#the-registry-110-reading) says.
`FACTS-ID-LIMIT` and `FACTS-DOCUMENT-LIMIT`, which the command also reports, are the registry
companion's.

It is stable from the release that names it so in its release notes. That release first settles
everything the sections above call provisional for the line: the codes are those of the released
registry companion, and each paragraph says so instead. Released, not stable: the line follows the
companion's first release, `registry-v1.0.0`, which is published as released and not yet stable.
The companion becomes stable later, when a second, independently written reader agrees on its rows
(its §15), and that changes nothing in this promise. A format of the line with no selector of its
own is then promised as its bytes: a change to them for the same input is a breaking change. The
same release tags `startup/v1.0.0`, so the start-up module's 1.0 promise and this one start
together. From then on, while `jpack` and the runtime module are still 0.x, and within major
version 1 of the line:

- **Nothing is removed.** A command, flag, exit code, format member, selector, diagnostic code or
  start-up identifier stays. No bound is tightened. No code, member or rule changes meaning. The
  host keeps writing each request version it writes to an emitter that declares only that one.
- **Additions are versioned.** A format gains a member only under a new minor selector
  (`1.1.0`), and a reader keeps accepting every selector it accepted. A new command, flag or
  warning code may come in a minor release. A new bound, a new refusal code, or any refusal of
  input that was accepted before is not an addition: it is a breaking change.
- **Deprecation marks, it does not remove.** A deprecated part keeps working for the rest of
  major version 1. It is named in the release notes and in the command's help. An emitter that its
  manifest marks `deprecated` still runs, and the host reports `EMIT-DEPRECATED`. Removal waits
  for major version 2, which comes under new selectors (and, for the start-up module, under
  `.../startup/v2`).
- **Not promised:** the wording of messages, the order of diagnostics that share a location, and
  the timing of runs.
- **Security fixes.** A fix for a vulnerability may refuse input that was accepted before, in a
  patch release, when nothing narrower closes it. The release notes name it as a breaking exception,
  with the refusal code and the input it now refuses.
- **Conformance fixes.** A patch release may also refuse input that the released companion text
  forbids, when this runtime accepted it by mistake. The release notes name the refusal code, the
  input and the companion section.
- **The start-up module's Go floor.** Its `go.mod` `go` directive rises only in a minor release,
  named in the release notes, and only to a Go version the Go project still supports.
- **Support.** Fixes land in the latest minor release of `jpack` and the latest `startup/v1` tag.
  Security fixes are also backported to the previous minor release of `jpack`, and to the previous
  `startup/v1` minor, for three months after its successor is released. Other earlier releases get
  no fixes, and there is no service-level guarantee. Security issues are reported as `SECURITY.md`
  says.
