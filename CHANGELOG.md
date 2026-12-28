# Changelog

All notable changes to tagged releases are documented here.

## 0.55.0 - 2026-12-28

- **Help, tool and message text names Core 0.6.0 wherever it reads as 0.5.0** (runtime issue
  498). Each text that listed the Core versions a command reads now lists `0.6.0` beside `0.5.0`:
  the evaluator's scope, `packs validate` advice, the pack-design analysis refusal, `packs
  describe --filter` and its severity listing, `spec examples --spec-version`, the graph commands'
  refusal, `packs diff` and `packs test --strength`, and the MCP guide's
  `experimental_analyze_pack`, which names the pack's own `specVersion` as `targetSpecVersion`.
  Text only: no command reads, refuses or reports anything else. The conformance claim in
  CONFORMANCE.md is unchanged.
- **Visible: a federation manifest refused on its own bytes has no source file read** (runtime
  issue 493). For a manifest whose form has a fault (`FED-MANIFEST`), or that names a repository
  identity not of its form (`FED-REPOSITORY`; for `registry source sign`, only the signed
  source's), `registry assemble`, `check-index`, `lock write` and `source sign` only look each
  path up, under the same containment rules, and read none of its bytes. Step 1 still reports
  each path that is absent as `FED-SOURCE-MISSING` beside the manifest's fault, as registry
  format `1.1.0` §4 requires. Exit code: a source directory that does not exist now holds none of
  its paths, so such a manifest exits 1 with that report where v0.54.0 exited 4
  (`JPS-INPUT-READ`); every other exit code is unchanged.
- **Visible: a file the runtime replaces is flushed before its rename** (runtime issue 493). The
  `--gate-summary` file, `registry import --output`, `registry lock write --out`, `registry
  assemble --registry-out` and `--index-out`, and `registry facts --contract` are written to a
  temporary file whose bytes are synced before it is renamed into place. The directory is then
  synced, except on Windows, which offers no directory sync. The directory is opened for that
  before anything is written. A directory that cannot be opened for it (one its owner may write
  and search but not read) is written without the directory sync, as v0.54.0 wrote it, and a
  directory sync that fails after the rename is not reported: the file is in place, so the
  command succeeds, and a gate summary on disk agrees with the exit code. A file sync that fails
  before the rename leaves the old file and fails the command as any write failure does. A
  review found that an earlier form of this change reported a file it had written as not
  written.
- **`jpack emit` adds `EMIT-INTERRUPTED` to a response the interrupt's kill cut** (ADR-0098's
  amendment of 2026-12-28; runtime issue 478). When the run's own kill, sent for the caller's
  interrupt after the emitter exited 0, cuts what the rest of its process group was writing, a
  response that does not parse is reported `EMIT-RESPONSE` and `EMIT-INTERRUPTED`, on the last
  environment as on every other. The exit code is unchanged.
- **On Windows, the serial record's lock waits on a lock file being held or removed** (runtime
  issue 503). Creating the lock file waits, within its existing five-second bound, on
  `ERROR_ACCESS_DENIED` (a delete pending) and `ERROR_SHARING_VIOLATION` as on a file that
  exists. A contention other than an existing file that lasts past the wait is reported as a lock
  file that could not be created (`LOCK-SERIAL-STATE`). Other platforms are unchanged.
- **Release review fixes** for the four entries above: the replaced file's directory handling and
  the refused manifest's `FED-SOURCE-MISSING` as stated there, the help text listed in the first
  entry, and a test of a contention that lasts past the lock's wait.

## 0.54.0 - 2026-12-25

- **Core 0.6.0 is read** (ADR-0104; runtime issue 495). `jpack` admits a pack declaring
  `specVersion` `0.6.0`, vendored from the Spec tag `v0.6.0`, under the `base` profile. Core `0.6.0`'s
  rules are `0.5.0`'s (release note of `v0.6.0`), so validation, `spec test-conformance`, evaluation,
  `evaluate-corpus`, `compare`, `packs test`, pack-design and fact advice, `registry check-pack`, the
  dialect check, the pack view and the MCP tools read it as they read `0.5.0`, and the graph commands
  and the policy check refuse it as they refuse `0.5.0`. A pack of `0.5.0`, `0.3.0`,
  `0.2.0-draft` or `0.1.0-draft` gets what it got, byte for byte. The annotation vocabulary `1.0.0` is
  applied to `0.5.0` alone, so `packs validate` reports a `0.6.0` pack not checked for it. A selector
  that is not an exact bundled version (`0.6.1`, `0.7.0`) is refused as before. Runtime discovery lists
  `0.6.0` among `supportedSpecVersions` and `evaluatorCapabilities`. The conformance claim in
  CONFORMANCE.md is unchanged.

## 0.53.0 - 2026-11-18

- **The registry 1.1.0 reading joins the registry line** (VERSIONING.md, "The registry 1.1.0
  reading"). Registry format `1.1.0` (`spec/registry.md` with `spec/registry-1.1.0.md`, released on
  the spec tag `registry-v1.1.0` and not yet stable) is built in full: `jpack registry assemble`
  and `check-index` (the assembler and the index checker, with bounds), `jpack registry lock write`,
  `check` and `coverage` (the lock writer and the lock checker), and `jpack registry lock sign`,
  `jpack registry source sign` and `jpack registry lock verify` (signing, the lock signature
  verifier and the serial record). The 53 `FED-*` and `LOCK-*` codes are the companion's. The
  pinned rows run in `internal/federation` and through the commands, every class and every row
  (162), with the result the companion's second reader gives; that reader is by the same vendor, so
  this is not a cross-vendor claim. A signing seed is read from a file only, held to the rules a
  trail's signing key is held to, and never printed; output names a key by its identifier. The
  serial record is written by compare and set under a lock file the runtime never removes once
  another verifier left it. On Windows the record's permissions are not checked and its directory
  is not synced (docs/registry-federation.md). Format `1.0.0` and every command that reads it are
  unchanged. The rows are pinned to the commit the `registry-v1.1.0` tag names.
  The conformance claim in CONFORMANCE.md is unchanged.

## 0.52.0 - 2026-11-18

- **The terraform-file reading joins the registry line** (VERSIONING.md, "The terraform-file
  reading"; ADR-0097's amendment of 2026-11-18). The terraform-file companion's first release, the
  spec tag `terraform-file-v1.0.0`, publishes reading `1.0.0`, its code list, the format table
  release `1.0.0` and the 206 vectors as released and not yet stable, and this release names the
  reading part of the line in its notes. From v0.52.0, `jpack terraform facts`, its flags and exit
  codes, its batch lines as their bytes, the eight `TF-*` codes, the table and the bounds are under
  the line's promise. The vendored vectors are pinned to the tag's commit, with `release`
  `terraform-file-v1.0.0` (Spec commit `5d7feab2`); `codes.json`, `formats.json` and `manifest.json`
  are re-vendored from it, and every other file is byte-identical. The help of `jpack terraform`,
  the codes' comments, SECURITY.md and the mutation table's provisional column (now `no` for every
  `TF-*` row) follow. No code the command reports changes, and the only bytes it writes that change
  are `TF-DOCUMENT`'s message, which said a state's `values` must hold a `root_module`; both are
  optional, and the message now says so. The conformance claim in CONFORMANCE.md is unchanged.
- **The `terraform-file` reader's format table is release `1.0.0`, and the companion's vectors run
  in the tests** (ADR-0097's amendment of 2026-11-17). The reading now has a companion of its own,
  `spec/terraform-file.md` (reading `1.0.0`, released on `terraform-file-v1.0.0`), which gives the
  first table, with the same rows (plan `1.0`, `1.1` and `1.2`; state `1.0`), the release `1.0.0`.
  The acquisition record's `formatTable` is now `1.0.0`; it was `proposed-1`, this runtime's
  provisional name. No command writes the record, and `jpack terraform facts` writes the same lines
  and refuses the same files with the same codes. The companion's 206 hand-written vectors are
  vendored unmodified under `internal/terraformfile/testdata`, pinned by Spec revision and each
  file's SHA-256: the 159 read rows run through the reader, the 10 batch rows through `jpack
  terraform facts`, and 21 of the 37 malformed declarations through its flags, each an unusable
  command line (exit 3); the other 16 have no command-line form and are not run. Every row run gives
  its one expected result, the same result the companion's second reader gives. That reader is by
  the same vendor, so this is not a cross-vendor claim; the stable bar stays an independently
  written reader (VERSIONING.md). The help of `jpack terraform` and VERSIONING.md now name the
  companion. The conformance claim in CONFORMANCE.md is unchanged.
- **The fuzz workflow takes a fuzzing time on demand** (`.github/workflows/fuzz.yml`). A manual
  run accepts `fuzztime` (default `30s`; a whole number with `s`, `m` or `h`, at most `340m`), and
  each target's job limit follows it: the time plus ten minutes, at most 350 minutes. A value of
  another form, or one over the cap, fails the run before any target starts. The scheduled run
  still fuzzes each target for 30 seconds, now under an 11-minute job limit (it was 15).
  The conformance claim in CONFORMANCE.md is unchanged.
- **The start-up module's refusals and limits are in the mutation table**
  (docs/registry-mutation-table.md). The module reports no codes, so its rows are named by its
  exported error values (`ErrLimit`, `ErrWorldReadable`, `ErrDocument` and the others) and its
  exported limits (`MaxSecretBytes`, `MaxResolvedBytes`, `MaxResolvedDepth`): one row for each
  function that uses one, 24 in all, each with the test that kills its recorded mutant.
  `scripts/check-mutation-table.py` derives them from `startup/`'s source and fails on a
  function with no row, and the `mutation-table` check now runs when `startup/` changes.
  `TestReadFileRefusals` gains two files holding a value at the bound, a newline and one more
  byte, which `ReadFile` would admit if it read one or two bytes fewer. No exported identifier,
  message or behaviour of the module changes. The conformance claim in CONFORMANCE.md is
  unchanged.

## 0.51.0 - 2026-11-17

- **`jpack emit conformance` no longer reads an index with an offset table** (ADR-0099). The
  harness passed over the index's `IEOT` and `EOIE` extensions and read the entries in order, but
  git with several index threads reads them in blocks at the offset table's offsets. A hand-made
  index whose table disagrees with its entries was then read differently by git and by the
  harness, which could leave out of the repository copy a link git tracks, with
  `EMIT-LINK-OMITTED`. An index holding either extension is now not read, as an index git wrote
  without its checksum is not, so every link that leads out of the repository is refused there
  with `EMIT-HARNESS-BOUND`, as before v0.50.0. Git finds `EOIE` not in the list of extensions but
  at a fixed place, the 32 bytes before the checksum, and from it the offset table, a split index
  or a sparse index, so an index whose bytes there read `EOIE` is not read either, even when they
  lie inside another extension's data. Git writes both only when `index.threads` is set to other
  than 1, or `index.recordOffsetTable` or `index.recordEndOfIndexEntries` is on. The conformance
  claim in CONFORMANCE.md is unchanged.
- **`jpack emit --check` reports an interrupt that comes after the last emitter** (ADR-0098). An
  interrupt or SIGTERM that came once the last environment's emitter had ended, during the scan of
  the owned paths or the comparison, was not read: the check exited 0 or 1 as if it had not come.
  It now refuses the run with `EMIT-INTERRUPTED` at `/command`, as `jpack emit` does before its
  write. ADR-0098 now also states that an interrupt once the write has begun leaves the outcome
  `written`, exit 0. The conformance claim in CONFORMANCE.md is unchanged.
- **Who owns each registry-line code, as the companions now say** (VERSIONING.md). The registry
  companion's code list names every `REG-*` code this runtime reports, the `REG-YAML-*` codes,
  `REG-REPORT-TRUNCATED`, `REG-KIND-PATTERN-LIMIT` and `REG-BOUND-VALIDATION-WORK` among them, the
  `FACTS-*` limit, form and order codes, `FACTS-ID-LIMIT` and `EMIT-MANIFEST`, and the thirteen
  host and harness codes this runtime reported as its own, under their names and severities:
  `EMIT-OWNS-OVERLAP`, `EMIT-KIND-ID`, `EMIT-OPTIONS`, `EMIT-LINK`, `EMIT-PATH-UNREADABLE`,
  `EMIT-WRITE`, `EMIT-INTERRUPTED`, `EMIT-VECTOR`, `EMIT-HARNESS-BOUND` and the warnings
  `EMIT-ENV-UNSET`, `EMIT-REPORT-TRUNCATED`, `EMIT-STAGING-LEFTOVER` and `EMIT-LINK-OMITTED`. The
  dialect companion names `TF-VALUE-LIMIT` with the other `TF-*` codes, makes `terraform-file` a
  proposed kind of dialect version 3, takes the table this runtime names `proposed-1` as its first,
  and has each of its rows backed by vectors written by hand. VERSIONING.md called these codes this
  runtime's own; it now pins the registry companion's first release, `registry-v1.0.0`, published
  as released and not yet stable, whose code list names them. The `TF-*` codes stay provisional
  until a spec release carries dialect §4.5. No code, severity, message or behaviour changes; the
  thirteen and `FACTS-ID-LIMIT` are no longer marked provisional in the source and the mutation
  table: for the `EMIT-*` codes and `FACTS-ID-LIMIT`, that marking now says who named a
  code, the companion or this runtime, and not whether its companion is released. VERSIONING.md
  also states that `jpack-emit-go-facts`' refusal of open objects, `anyOf` and mixed `*` objects is
  first-version scope and may be lifted in 1.x, and SECURITY.md points to the registry line's
  support window. `jpack terraform facts` and the `terraform-file` reader leave the registry
  line: no spec release carries dialect §4.5 yet, so the command, its batch lines, the `TF-*`
  codes and the `proposed-1` table stay provisional and outside the line's 1.0 promise. The
  conformance claim in CONFORMANCE.md is unchanged.
- **Two statements the registry line had made untrue, corrected, and one list completed**
  (SECURITY.md, VERSIONING.md).
  - SECURITY.md said the runtime invokes no subprocess. Validating, testing and evaluating still
    start none; it now names the two places that do, `jpack emit` and `jpack emit conformance`,
    which run the emitter a manifest names, and `jpack experimental check-published`, which runs
    `git`.
  - SECURITY.md said the runtime writes in exactly three ways. It now names the five places it
    writes: a file the operator names on the command line, the project's audit directory, beside
    the configuration (`packs lock`), what the registry line generates (the paths an emitter
    manifest owns, and each vector's `expected/` under `jpack emit conformance --update`), and the
    system's temporary directory (an emitter's fresh `HOME` and the harness's repository copy).
  - VERSIONING.md's list of what the registry line is now names the reference emitters
    `jpack-emit-go-loader`, `jpack-emit-ts-constants` and `jpack-emit-go-facts`, as far as the
    registry companion's §11.6 promises them: each one's manifest, the kinds it reads and its
    options, not the bytes it writes.
  - The help of `jpack registry`, `registry import`, `emit` and `emit conformance` no longer says
    the registry companion's text and vectors are not released: it names `registry-v1.0.0`. The
    mutation table no longer marks the released companion's `REG-*` and `FACTS-*` codes
    provisional, and its check refuses a row that does.

  No code, message or behaviour changes. The conformance claim in CONFORMANCE.md is unchanged.

## 0.50.0 - 2026-11-17

- **The registry line's support window** (VERSIONING.md, "The registry line"). Fixes land in the
  latest `jpack` minor and the latest `startup/v1` tag, as before. Security fixes will also be
  backported, from the release that names the line stable, to the previous `jpack` minor and the
  previous `startup/v1` minor for three months after its successor is released. There is still no
  service-level guarantee. The conformance claim in CONFORMANCE.md is unchanged.
- **An interrupted emitter run has a code of its own** (ADR-0098). `jpack emit` sent an interrupt
  or SIGTERM before its write, or while its emitter runs, is now refused with the new provisional
  code `EMIT-INTERRUPTED`, once, at `/command`, where it gave `EMIT-PROCESS` even when every
  emitter exited 0; no later environment's emitter is started. What ended the emitter decides,
  read from its wait status and from what first ended the run, not from whether a kill was sent:
  one that exited non-zero or ran out of time is still `EMIT-PROCESS`, and one that exited 0
  before the interrupt keeps its response. `jpack emit conformance` interrupted now reports
  `EMIT-INTERRUPTED`, where v0.49.0 reported `EMIT-HARNESS-BOUND`, so one code names an interrupt
  in both commands; the two codes' fixed messages no longer mention an interrupt. The conformance
  claim in CONFORMANCE.md is unchanged.
- **`jpack emit conformance --update` gates its write as `jpack emit` does** (ADR-0099). An
  interrupt or SIGTERM after a vector's clean run, before its `expected/` is replaced, now refuses
  the run at that vector (`EMIT-INTERRUPTED`) and leaves `expected/` untouched; before,
  `expected/` was rewritten and the report dropped its "updated" row. Once the replacement has
  begun, a second signal waits until it ends, so `expected/` is never left missing between its two
  renames; the run is then refused as interrupted, and the vector's check 1 row still says
  `expected/` was written. A signal after the replacement ends `jpack` again. The conformance
  claim in CONFORMANCE.md is unchanged.
- **An emitter inherits no descriptor where `/dev/fd` lists only 0-2.** Before the first emitter
  starts, `jpack` marks every descriptor above standard error close-on-exec. Where `/dev/fd` lists
  nothing above 2, as on a system without a full descriptor file system, it now also marks every
  number from 3 below the descriptor limit (at most 65536), as it already did where the listing
  could not be read. Both scans now go up to the hard limit, not the soft one, which a descriptor
  opened before the soft limit was lowered can sit above. A descriptor above the scan's top is
  still missed: one opened before the hard limit was lowered below it, or one above 65536 where the
  hard limit is higher, as on macOS, where it can be unlimited. No release target is affected. The
  conformance claim in CONFORMANCE.md is unchanged.
- **The mutation table's check is stricter.** `scripts/check-mutation-table.py` now also fails
  when a row's mutant is not `every A becomes B` with `A` the row's own code (quoted, or a
  constant of the site's package that holds it), found in the body of the row's mutant site
  outside its comments and as a whole token, and `B` neither blank nor `A`; and when a row's
  provisional column differs from what the source marks: the section heading of each code in
  `internal/emit/codes.go`, and the comment of a constant that holds a code.
  `scripts/check-mutation-table-probe.py` probes both rules in memory. The conformance claim in
  CONFORMANCE.md is unchanged.
- **`jpack emit conformance` leaves out an untracked link that leads out of the repository**
  (ADR-0099). A symbolic link, or a Windows junction, that leads out of `--root` refused the whole
  run with `EMIT-HARNESS-BOUND`, even in a place the run never touches, such as a Python virtual
  environment inside the repository. Such a link is now left out of the repository copy the emitter
  runs in, and the new provisional warning `EMIT-LINK-OMITTED` names it, when all three hold: git
  does not track it (neither its path nor a path below it is in the repository's index), no owns
  glob matches its path or may match a path below it, and the vectors directory is not reached
  through it and does not lie at, above or below it. Names are compared in any case and
  normalization, and as Windows reads them, with a trailing dot or space dropped; a link whose path
  holds a name made only of dots and spaces counts as tracked. Each comparison errs toward
  refusing. The harness reads `--root/.git/index` itself, versions 2 to 4, and never runs git.
  Every other link that leads out is refused as before, and so is every such link when `--root` has
  no `.git` directory (a linked worktree's `.git` file included), or git may read another index or
  working tree for it (`GIT_INDEX_FILE`, `GIT_DIR` or `GIT_WORK_TREE` is set, or `.git/config`
  mentions `worktree` or `include` anywhere, or `.git/config.worktree` exists), or the index cannot
  be read, fails its checksum, is past 64 MiB or 1 048 576 entries, or holds a version, entry or
  required extension the reader does not read (a split or sparse index among them) or a path twice
  at one stage. A write the emitter makes at a left-out link's path is a stray write of the copy.
  The listing names at most 100 links; past them, one more diagnostic gives the count of the rest
  in its message. The conformance claim in CONFORMANCE.md is unchanged.
- **Reading and canonicalizing a document costs less, with the same bytes** (#464, #468). The
  shared JSON decoder reads a document that is valid JSON straight from its bytes, and builds a
  refusal's location only when it reports one; a document that is not valid JSON is read through
  the standard decoder as before. Object members are ordered by UTF-16 code units in place, and a
  bounded canonical form is built in one pass when its longest reading fits the bound. Measured
  at 1 MiB: decoding allocates 2.3 to 3.8 times less (an array of small numbers 50.7 times its
  size, not 126.7; an object of members 11.8, not 26.7) and takes 3.6 to 6.1 times less time;
  admitting a MiB of `1e20`s allocates 29 times its size, not 59; encoding an object of 62335
  members allocates 7.0 times its form, not 38.6, in a quarter of the time; a bounded form of
  200000 subnormal numbers takes as long as an unbounded one, not twice as long. Every decoded
  value, canonical form, digest, diagnostic code, location and message is unchanged: the old
  decoder and member order are kept in the tests and compared with the new over every JSON
  document in the repository, random and damaged documents, and a fuzz target. The tests'
  allocation budgets are tightened to match. The conformance claim in CONFORMANCE.md is unchanged.
- **The walk of a vector's `expected/` is bounded by what it has read** (#464, ADR-0099). Every
  entry of a record holds a file, and every directory lies at most 255 deep above one, so a
  directory is listed only while its entries, the entries still to walk and the entries walked that
  are not directories (links included) are at most one past the 10000-file bound, and the
  directories walked are at most 255 for each file read and 256 more. A tree of empty directories
  is refused after the directories of one path rather than at about 2.55 million entries (3280 of
  them, 3 to each, after 257 listings: 17.8 ms to 1.4 ms; 30000 at the root after one listing: 205
  ms to 2.3 ms). A record within the bounds is read as before, and the `~empty` marker works as
  before. Three refusals move: a listing more than one past the file bound is now `EMIT-VECTOR` at
  `expected/`, its listing unread, where v0.49.0 refused it at the path of file 10001; `--update`
  now refuses, rather than replaces, an `expected/` of more than 256 directories that holds no
  file; and because empty directories count toward the listing bound, a record of 9999 or 10000
  files that also holds empty directories, or one that lists about 257 empty directories before its
  first file, is now `EMIT-VECTOR` at `expected/`, where v0.49.0 read it. The conformance claim in
  CONFORMANCE.md is unchanged.

## 0.49.0 - 2026-11-17

- **`TF-VALUE-LIMIT`'s message names both bounds.** It named only the 268435456-byte cap, even
  when the bound that applied was sixteen times the file; it now names the lesser of the two, and
  that a plan resource's `afterUnknown` pointers are held to it as they are collected. The message
  is still fixed text, with no value from the file. The conformance claim in CONFORMANCE.md is
  unchanged.
- **A deposed Terraform object is identified by its key** (dialect §4.5 step 4, ADR-0097
  reading 4). An object an apply replaced but has not yet destroyed shares its resource's
  address; the reader now reads its deposed key, `deposed` in a plan and `deposed_key` in a
  state, which must be a non-empty string. A resource's id is its address, or its address,
  ` deposed ` and the key. The acquired object carries the key as an optional `deposed` member,
  and the acquired value is sorted by id: a current object first, then its deposed objects by
  key, where before they kept the file's order. A key of another type, an empty key, or two
  resources of the read section with one id, selected or not, is `TF-DOCUMENT`, and its fixed
  message says so. `jpack terraform facts` writes the resource's id as each line's id, and holds
  the id, not the address, to the 256-byte batch id bound (`FACTS-ID-LIMIT`). For a file with a
  deposed object, the batch's bytes change: a current object and its deposed objects wrote lines
  of one id, and each now has its own id and, when deposed, its `deposed` member. The conformance claim in CONFORMANCE.md is unchanged.
- **`jpack emit` reports the staging files a stopped run left** (ADR-0098). The host writes
  each file to a `.jpack-emit-*` staging file beside it and renames it into place. A run that was
  killed during its write can leave one behind. Such a file in a directory the host writes to,
  which no owns glob matches, is now reported in both modes by the new provisional warning
  `EMIT-STAGING-LEFTOVER` at its path, and is never deleted: the host deletes only what the
  manifest owns. One that an owns glob matches is a stale owned file, which write mode deletes,
  as before. The listing names at most 100 paths; past them, one more diagnostic gives the count
  of the rest in its message. The conformance claim in CONFORMANCE.md is unchanged.
- **A vector's `expected/` bounds its files and its directories apart** (#450). The bound on its
  entries counted directories with files, so a valid record of 7000 files at `gen/<n>/x/f`, 21001
  entries, was refused. Files are now bounded as a response's are, at 10000, and directories by
  what the 512-byte path bound allows above them; an entry whose path is past that bound is
  refused, as no response could name it. The conformance claim in CONFORMANCE.md is unchanged.
- **A support and deprecation policy for the registry line** (VERSIONING.md). It covers
  `jpack registry`, `jpack emit`, `jpack emit conformance`, `jpack terraform facts`, their formats,
  codes and bounds, and the start-up module. Within major version 1 of the line, nothing is
  removed, no bound is tightened, additions come under new minor selectors, and a deprecated part
  keeps working. It takes effect from the release that names the line stable, which settles every
  provisional code first and tags `startup/v1.0.0`. `jpack` and the
  runtime module stay 0.x. The conformance claim in CONFORMANCE.md is unchanged.
- **A Windows junction is refused wherever a final symbolic link is.** The checks that open,
  append to or replace a file without following a final link now also refuse a Windows junction,
  or another reparse point that is a directory, and their messages say "link or junction". A file
  reparse point, such as a synced folder's placeholder, is read as before. Symbolic links are
  refused as before. The conformance claim in CONFORMANCE.md is unchanged.
- **Fuzzing of the registry's reference readers, run once a day.** New fuzz targets, each with
  a seed corpus drawn from the unit tests: entry references and secret references are accepted
  exactly when they match the registry companion's grammars (§6.2, §6.3), with each refused secret
  reference given the one code §6.3's precedence gives it; a kind's `references` patterns are valid
  exactly when §3.5's grammar and the kind-name rules hold; and the start-up module's `Bindings`
  read a reference only when it is the bound one byte for byte, trimming exactly one trailing line
  feed from its value. A fifth target holds the start-up module's `ReadResolved` to refusing only
  with its exported errors, refusing any document over the byte bound as over the bound, and
  accepting only a `1.0.0` document for the environment named. Each target also reads one input the
  same way twice, and an accepted reference or pattern written back reads back the same. A new
  scheduled workflow, also started by hand and not a pull-request check, runs these and the existing
  YAML-import, Terraform-reader and dialect targets for 30 seconds each, and uploads the crasher of a failing
  run; the pull request that fixes it checks the crasher in as a seed. `go test -cover` now passes
  for `internal/emit`: a coverage-built test binary run as the emitter no longer writes a warning to
  standard error at exit, which the tests' standard-error bounds counted. The package is held to a
  90% coverage floor. `jpack` and its output are unchanged. The conformance claim in CONFORMANCE.md
  is unchanged.
- **Interrupts, bounds and start-up file checks** (ADR-0096, ADR-0103). `jpack emit conformance`
  sent an interrupt or SIGTERM is refused with `EMIT-HARNESS-BOUND` and drops the interrupted
  vector's rows, which would report failures the emitter did not cause. `jpack emit` interrupted
  before its write refuses the run with `EMIT-PROCESS` and writes nothing; a write once begun
  finishes. A second signal ends `jpack` at once, except during that write. `jpack emit` no longer starts the emitter with SIGPIPE ignored. A given `request.json`
  is bounded by its canonical size, not only its size as written. A vector's directory and its
  `expected/` are listed under a bound on their entries, directories included. The TypeScript
  constants emitter counts its depth bound of 34 in containers only. In the start-up module,
  `ReadFile` refuses a world-writable file under every rule, and `ReadResolvedFile` refuses a
  file that is not regular without blocking on it. `ErrNotRegular`'s text is now "startup: the
  file is not a regular file", where it said "the secret file"; match it with `errors.Is`, not
  its text. The conformance claim in CONFORMANCE.md is unchanged.
- **Coverage floors for the registry and emitter packages.** A `coverage-floors` check in
  `dev.json` runs the tests of `internal/registry`, `internal/emit/conformance`,
  `internal/terraformfile`, `internal/jcs`, `cmd/jpack-emit-go-facts`, `cmd/jpack-emit-go-loader`
  and `cmd/jpack-emit-ts-constants` with coverage. It prints each package's statement coverage and
  fails when any is below 90%. `jpdev.json` maps each package's paths to it. New tests bring
  `internal/registry`, `internal/emit/conformance` and `cmd/jpack-emit-ts-constants` above 91%.
  They cover the registry's and kind declaration's form refusals, schema keyword forms, patches
  that add a member the schema declares, the conformance harness's vector reading and request
  envelope refusals, and the TypeScript emitter's schema and request refusals. Each asserts the
  diagnostic code and location, the error, or the output bytes. No program's behaviour changes.
  The conformance claim in CONFORMANCE.md is unchanged.
- **An emitter's options schema may use `$defs` at its root** (#459). An options schema is a
  schema in the kind subset, which admits `$defs` at the schema's root, but `jpack emit` and `jpack
  emit conformance` refused a root `$defs` in a manifest's `options` with `EMIT-MANIFEST`. It is now
  read, and `$ref` into it is followed. A `$defs` below the root is refused with `EMIT-MANIFEST`
  at its pointer, such as `/options/items/$defs`. That includes one a single level below the root,
  under `items`, `not` or `additionalProperties` for example, which v0.48.0 admitted by mistake;
  the kind subset does not. The conformance claim in CONFORMANCE.md is unchanged.
- **A mutation table for the registry line's codes** (docs/registry-mutation-table.md). Each
  `REG-*`, `REF-*`, `FACTS-*`, `EMIT-*` and `TF-*` code, and each code of the `jpack-emit-*`
  emitters, has one row: its severity, the test that asserts it, a recorded mutant that test
  kills, and whether the code is provisional. The new `mutation-table` check reads the codes from
  their source tables and fails when a code has no row, a row's code no longer exists, a row's
  severity or mutant site does not match the source, a row's test is not one `go test -list`
  lists, no string in that test names a row's subtest, or the test (for a subtest, its
  case) does not name the row's code. VERSIONING.md now says that an
  emitter's own `x-` codes belong to that emitter and are outside the registry line's promise.
  No product behaviour changes. The conformance claim in CONFORMANCE.md is unchanged.
- **The emitter's environment, descriptors and root on Windows and Unix** (ADR-0098). On
  Windows, `jpack emit` gives the emitter `TEMP` and `TMP` under its fresh home, and
  `USERPROFILE`, `APPDATA` and `LOCALAPPDATA` at it; none of the parent's values is passed, and a
  name the manifest's `env` lists wins. On Unix every descriptor above 2 is marked close-on-exec
  before the first emitter starts, so nothing `jpack` inherited reaches it. A `--root` whose path
  passes through a junction or other reparse point is refused with its own message, not resolved.
  The checks that refused only a final symbolic link (the gate summary, a saved continuation, a
  published manifest, a conformance suite root and each component of a fixture path) now refuse
  a junction too, through the same check as the file opens. On Windows a conformance suite or
  fixture path that passes through a directory reparse point, such as a synced folder's
  placeholder directory, is now refused as well. The conformance claim in CONFORMANCE.md is
  unchanged.
- **A document whose canonical form is longer than its text no longer costs many times its
  bound** (#458). Admission checks a number against RFC 0034 §1 by comparing its digits with its
  double's shortest decimal, with no big arithmetic, and does not copy a literal it keeps as
  written: a MiB of `1e20`s took 223 MiB of allocation to admit, and now takes 58 MiB,
  close to what the shared JSON decoder takes for any document of that size. Where a canonical form is held to a bound, its
  length is measured first and the form is built only within the bound: a given `request.json`
  in `jpack emit conformance`, a request `jpack emit` forms, a file `jpack registry import` reads,
  a generated facts contract, and the registry check 4 forms. A given request of 1 MiB of `1e20`s,
  whose form is more than four times a 1 MiB bound, took 276 times the bound in allocation before
  it was refused, and now takes 75 times; at the 64 MiB bound, such a file was measured before
  this change at 16.7 GB and about 40 seconds. Every refusal keeps its code and location, and a document within its bound is
  written in the same bytes. The conformance claim in CONFORMANCE.md is unchanged.

## 0.48.0 - 2026-11-17

- **A start-up module: `github.com/Judgment-Pack/judgment-pack-runtime/startup`** (ADR-0096; spec
  RFCs 0034 §8 and 0035). A Go module of its own in `startup/`, tagged `startup/vX.Y.Z` and under a
  1.0 compatibility promise, with no dependency outside the standard library. A service runs it at
  start. `ReadResolved` and `ReadResolvedFile` read one environment's resolved registry. They
  refuse a `resolvedFormatVersion` other than exactly `1.0.0`, a document resolved for another
  environment, one over RFC 0034 §1's bounds, a duplicate member name anywhere, and members missing,
  unknown or out of canonical order. `Bindings` maps each secret reference to the environment
  variable or mounted file the platform delivered it as, and reads it through `ReadEnv` or
  `ReadFile`. Both trim exactly one trailing `\n` or `\r\n`. `ReadFile` refuses a file that is not
  regular or that others may read, and every file outside Unix. A value is held in `Secret`, which
  prints `[secret]` under every fmt verb, `%#v` included, and through encoding/json,
  encoding.TextMarshaler and log/slog. Its bytes come only from `Reveal`. Nothing contacts a secret
  store. CI runs the module's own format check, vet and tests, with a 90% coverage floor. `jpack`
  and its output are unchanged. Tagged `startup/v0.1.0` on 8712ec3f, separately from the
  runtime.

- **A reader for Terraform plan and state JSON** (ADR-0097, proposed). Package
  `internal/terraformfile` is part 1 of spec RFC 0038's `terraform-file` source. It reads the
  output of `terraform show -json` in the RFC's order: sha256 and size, strict JSON, a closed
  `format_version` table, the document's shape, a sensitivity mirror on every resource, and the
  removal of every value marked sensitive before selection. A refusal carries only its code, the
  file's sha256, its size and a fixed message. No command calls the reader yet, and existing
  commands and their output are unchanged.

- **`jpack terraform facts`: a plan's or a state's resources as a facts batch** (ADR-0097
  amendment). It is spec RFC 0038 §6's batch tool. `jpack terraform facts (--plan FILE | --state
  FILE) --type T[,T...]` reads the output of `terraform show -json` through the
  `internal/terraformfile` reader, with every value marked sensitive removed before selection. It
  writes one line per selected resource, sorted by address:
  `{"facts":{"resource":<the §5 object>,"terraform":{"document","formatVersion","sha256"}},"id":"<address>"}`,
  RFC 8785 canonical, the line `registry facts` writes. `--mode`, `--address`, `--actions` (plan
  only), `--max` and `--max-bytes` are the source's `select` and `maxBytes` members. A refused file
  writes no line, and writes only its code, sha256, size and fixed message to standard error, then
  exits 2. So does a selected resource whose address, its line's id, is over the id limit
  `evaluate --batch` reads (`FACTS-ID-LIMIT`, new and provisional, 256 bytes), and one whose
  facts document is over `registry facts`' facts-document limit (`FACTS-DOCUMENT-LIMIT`). The
  whole run is refused, no line is skipped, and the diagnostic never carries the address. An
  unusable command line exits 3, and an unreadable file exits 4. `jpack dialect validate` does not
  admit the `terraform-file` kind yet. Existing commands and their output are
  unchanged, and the conformance claim in CONFORMANCE.md is unchanged.
- **`FACTS-DOCUMENT-LIMIT`'s message no longer names an entry.** It now begins "A facts
  document", so that it reads right for a Terraform resource as well as a registry entry. The code
  and the limit are unchanged.
- **The Terraform reader writes numbers without building them first** (ADR-0097). Each number's
  normal form was built as a string three times: when the selection was checked, when the value
  was counted, and when it was written. It is now measured, and then written straight into the
  value. The bytes are unchanged. A new test reads a file of `1e63` values, which grow about 13.4
  times in the normal form, so the value's bound of 16 times its file cannot be lowered past them
  unnoticed.

- **The registry emitter host: `jpack emit`** (ADR-0098, proposed; spec RFC 0036 §§1–4). It reads
  an emitter manifest. From a registry and its kinds (or facts contracts) and an options document it
  forms the request: only the kinds the manifest reads, each pin checked against its range, as
  RFC 8785 canonical JSON. It runs the emitter on that request from the repository root, with an
  environment of only `PATH`, a fresh `HOME`, `LANG=C.UTF-8` and the declared `env` names, under a
  120 s limit that kills the emitter's process group. It validates every response whole before
  anything is written: owned, safe, case-fold-unique paths; at most 10 000 files of 16 MiB and
  64 MiB in all. It then writes each file through a temporary file and a rename and deletes stale
  owned files; a symbolic link at or above an owned path refuses the run. `--check` compares bytes
  and modes and writes nothing. Exit 0 written or identical, 1 different, 2 not done, 3 for an
  unusable command line. The report (`emitReportVersion` `1.0.0`) holds paths, codes and digests,
  never contents or an env value. The `EMIT-*` codes the registry companion does not yet name are
  provisional. The conformance harness and the reference emitters are not in this change.

- **Registry diagnostics follow the registry companion's text** (registry companion §3.1, §3.3,
  §3.4, §6.2 and §7.3).
  - Every step-2 diagnostic of a kind declaration whose `kind` member is a kind name now carries
    `kind` in its location (§7.3). Before, an unknown or missing member, and a bad `id` or
    `version`, were reported without it.
  - A schema's cycle check covers every `$ref` that names a definition, whatever else the schema
    fails (§3.3). Before, a `$ref` that named no definition, or any other schema error, hid a
    cycle among the definitions.
  - An entry reference's `#pointer` is held to 512 code points as written (§6.2), not 512 bytes,
    so a pointer of 300 two-byte code points is read. A pointer pattern (§3.5) is still at most
    512 bytes.
  - An `id` is read as an RFC 3986 `absolute-URI` (§3.1), by the runtime's one RFC 3986 reader
    (ADR-0064), not by `net/url`: in ASCII, with a `%` followed by two hex digits, and `[` and `]`
    only around an IP-literal host. `url.Parse` admitted non-ASCII and characters outside RFC 3986
    such as `<`, `>`, `\`, `"`, `{`, `^`, `` ` `` and `|`. The rule holds a kind's and a registry's
    `id`, a pin's `id`, and a facts contract's `id` and `source.kind.id`, as before.
  - A pattern's size is counted on the pattern as written (§3.4, "Program size"; ADR-0093
    amendment), not on RE2's parse, so every reader refuses the same patterns. `(ab|ac){1000}` is
    5000 and is now `REG-KIND-PATTERN-LIMIT`; RE2's parse factored it to `a[bc]`, 2000, and
    admitted it. The kind's total of 65,536 counts the same sizes, a pattern outside the subset
    is still `REG-KIND-PATTERN` alone, and the code's message now says size, not instructions.
  - The conformance claim in CONFORMANCE.md is unchanged.

- **The emitter conformance harness: `jpack emit conformance`** (ADR-0099, proposed; spec RFC 0036
  §5). It runs an emitter on each of its author's vectors through the host's own request, run and
  response steps. A vector is `request.json`, or `registry.json` with `kinds/` and an optional
  `options.json`, with `expected/` or `expected-failure.json`. The harness applies the checks of
  the level `vectors/harness.json` names (`1.0` when there is none). Level `1.0` has six checks:
  golden equality; determinism over a changed `HOME`, `TZ`, `LANG` and `SOURCE_DATE_EPOCH`; path
  safety, with 29 hostile responses the host must refuse, each a row of its own; kind filtering;
  references, where a run of 32 or more characters of a secret reference fails unless a whole
  secret reference in the file holds it; and no stray writes. Kind filtering adds a synthetic
  undeclared kind, restores the registry digest, and requires the same request bytes and the same
  response. Stray writes are checked in a fresh copy of the repository, without `.git`, of at most
  256 MiB and 100 000 entries (`EMIT-STRAY-WRITE`). `--update` rewrites `expected/` and never
  touches an expected-failure vector. A run that gives no files is recorded as the marker
  `expected/~empty` alone, a zero-byte file that git can track. A symbolic link in the repository
  whose target lies inside it is pointed into the copy, and one that leads out of it refuses the
  run (`EMIT-HARNESS-BOUND`) before any emitter runs. The report (`harnessReportVersion` `1.0.0`)
  is canonical JSON with one row per vector and check. It exits 0, 1 or 2, as §5 says. `EMIT-VECTOR` and
  `EMIT-HARNESS-BOUND` are new codes, provisional. The evaluator's claim in CONFORMANCE.md is
  unchanged.
- **A Go typed facts builder emitter: `cmd/jpack-emit-go-facts`** (ADR-0100, proposed). This is
  the reference emitter of spec RFC 0037 §6 for Go, run under the RFC 0036 emitter contract with
  `"input": "factsContracts"`. Its manifest is `cmd/jpack-emit-go-facts/emitter.json`. For each
  facts contract it writes one Go file, and it adds a shared `facts_support.go`. The generated code
  holds a struct per object position, a constructor whose arguments are the members the contract
  always holds, and typed constants for string values. It has a `Decimal` that is never a
  `float64`, and a `Build` that returns the facts document as RFC 8785 canonical JSON. `Build`
  refuses a nil required value, a value outside the contract's values, or a string that is not
  valid UTF-8. The generated code depends on the Go standard library only. The emitter refuses a
  contract with a position it does not generate (an `anyOf` or an open object, among others), and
  one whose generated Go names cannot be formed or would collide: it exits 1 with a fixed line on
  standard error. Its vectors are in RFC 0036 §5's layout, and the output of one vector is compiled
  and tested as a package. No `jpack` command changes. The conformance claim in CONFORMANCE.md is
  unchanged.
- **A resolved-form emit request carries the read kinds' declarations** (ADR-0101, proposed;
  registry companion §11.2, spec #352). `jpack emit` now writes
  `{"emitRequestVersion", "emitter", "options", "declarations", "resolved"}` in the resolved form.
  `declarations` holds the declaration of each kind the manifest reads, exactly as validation
  admitted it, in RFC 8785 form and sorted by `kind`, once per request with `"all"` as with
  `"each"`. The SHA-256 of each one is its pin's `digest`. A kind the manifest does not read is not
  among them. The host refuses a run whose pins and declarations do not match one to one
  (`EMIT-REQUEST`) before any emitter starts. The facts-contracts form is unchanged. This is part
  of request `1.0.0`, which no tagged release has held yet, so `emitRequestVersion` stays `1.0.0`.
  `jpack emit conformance` holds a given resolved-form `request.json` to these five members, and
  check 4 requires `declarations` to be byte-identical with the synthetic kind added. The golden
  vectors were written again with `--update`. A request is at most 64 MiB of RFC 8785 bytes, and
  the host refuses a larger one, any request of `"each"` or the one of `"all"`, with `EMIT-REQUEST`
  before any emitter starts. The conformance claim in CONFORMANCE.md is unchanged.
- **Review follow-ups before the release** (the LOW findings of the reviews of this release's
  changes).
  - The Terraform reader orders member names without decoding the bytes two names share. A state
    of many long keys with a common prefix sorted at about 150 ns a byte; the order is unchanged.
  - `jpack emit` refuses the device names `CONIN$` and `CONOUT$`, and `COM` and `LPT` followed by
    a superscript `¹`, `²` or `³`, in a response path or an owns glob, as it refuses `CON` and
    `COM1`: these are the names `filepath.IsLocal` refuses on Windows.
  - An emitter diagnostic's location that names an entry must be in document `value` (registry
    companion §7.3). Before, `{"document":"registry"}` with an entry was resolved into the entry's
    value.
  - A symbolic link that both the walk of the owned paths and the check of a response path meet
    is reported once, not twice.
  - The emitter's `HOME` is removed even when the emitter took the owner's bits from a directory
    in it.
  - `jpack terraform facts --help` and ADR-0097 no longer say that nothing is written unless every
    line can be. That holds for a refusal. A write that fails partway exits 4 and may leave the
    lines before it, so the example now runs `evaluate` only after `&&`.
  - The start-up module's `ReadFile` opens a file without blocking on Unix, so a named pipe put in
    the file's place between its first check and the open is refused rather than waited on. Its
    exported API is unchanged.
  - `jpack terraform facts` reads standard input (`-`) only to one byte past `--max-bytes`. Before,
    it hashed the whole stream to its end before refusing it, so a stream that never ends never
    returned. A longer standard input is still `TF-SIZE`, exit 2, but its refusal is
    `{"code","message"}` alone: neither `sha256` nor `bytes`, since the stream's whole length is
    not read, and a fixed message that says the input was standard input (ADR-0097 reading 18). A
    file's `TF-SIZE` is unchanged, with the whole file's sha256 and size.
  - `jpack emit conformance` refuses a Windows reparse point in `--root` that is neither a
    symbolic link nor a regular file, a junction for one, with `EMIT-HARNESS-BOUND` naming it,
    before any emitter runs. Go reads a junction as irregular, not as a link, so the link check
    could not follow it, and where the system refuses links the emitter ran in the repository
    with a junction out of it while check 6 skipped.
  - `jpack emit conformance` checks again, as it reads a vector, that the vector directory and
    every directory between it and the file are directories and not links. A directory swapped
    for a link after the layout was read through; it is now `EMIT-PATH-UNREADABLE` at the file.
    `--update` likewise refuses to write through a vector directory swapped for a link.
  - Check 6 of `jpack emit conformance` compares the copy's root too: a change to its permission
    bits is a stray write at `.`. The copy's 256 MiB bound counts the bytes copied rather than the
    sizes read before the copy, so a file that grows while it is copied cannot pass it.
  - When the repository copy cannot be made again after a vector's stray writes, `jpack emit
    conformance` keeps that vector's failing check 6 row in the report. The run still stops, not
    run, with exit 2; before, the row was dropped.
  - `jpack emit conformance --update` writes a vector's new `expected/` whole in a temporary
    directory beside it and renames it into place, so a write that fails partway leaves
    `expected/` as it was. Before, it removed `expected/` first and could leave it partial. When
    the new one cannot be renamed in and the old one cannot be put back, the temporary directory
    holding the old one is kept and named in the error.
  - `jpack emit conformance` lists the vectors directory and each vector's `kinds/` by batches
    and stops once past the bound (1000 vectors, 1024 kind files), rather than listing either
    whole before the bound was checked. The bounds and their codes are unchanged.
  - On Windows, check 2 of `jpack emit conformance` also sets `USERPROFILE`, `APPDATA` and
    `LOCALAPPDATA` to each determinism run's `HOME`, unless the manifest's `env` names one, since
    a program there finds its home by them and not by `HOME`. Go ignores `TZ` on Windows, which
    ADR-0099 now lists as a known limit.
  - `jpack-emit-go-facts` refuses a request of 10 000 contracts or more before reading them, and a
    file's source over 16 MiB, or sources over 64 MiB in all, before formatting them. Before, the
    bounds were held only after formatting, and a 59 MB request reached about 5.8 GB.
  - The conformance claim in CONFORMANCE.md is unchanged.
- **A Go typed loader emitter: `cmd/jpack-emit-go-loader`** (ADR-0102, proposed). This is the
  reference emitter of spec RFC 0036 §6, item 1 (registry companion §11.6), run under the emitter
  contract with `"input": "resolved"` and `"environments": "all"`. Its manifest is
  `cmd/jpack-emit-go-loader/emitter.json`. Before it reads a schema, it checks every pin of every
  environment against the request's declarations: each declaration's RFC 8785 SHA-256 must be its
  pin's digest, one to one by kind, id and version. A missing or mismatched declaration, or one
  with no pin, exits 1 with a fixed line. For each kind it writes a Go file with a type generated
  from the kind's schema, in which each member at a secret position is a `startup.Secret`, and it
  adds a shared `loader.go`. `Load` and `LoadFile` read one environment's resolved document through
  the start-up module, require each kind's pin at its id and major version, and decode every entry
  of those kinds without reading a secret. `(*Registry).<Kind>(ctx, id)` decodes one entry and reads
  its secrets through a `startup.Reader`. The generated decoder matches member names exactly,
  ignores members the type does not have, reads any JSON number of integer value as an `int64`,
  refuses an absent required member or a value outside an enumeration, and never applies
  `default`. Its errors name the kind, the entry and the pointer, never a value. The generated
  code imports the Go standard library and the start-up module only. A declaration with a shape
  the emitter does not generate (an open object, `anyOf`, `allOf`, `not`, a type array, among
  others), a secret pattern at a position that is not a string, or names that cannot be formed or
  would collide, is a response of one error diagnostic at its kind (`x-go-loader-schema`,
  `x-go-loader-secret`, `x-go-loader-name`, `x-go-loader-collide`) and no file. Every text from a
  declaration reaches the source only through `strconv.QuoteToASCII`. The vectors, the expected
  files and a golden package with a decode test live in the nested module
  `cmd/jpack-emit-go-loader/golden/`, which requires the start-up module through a local
  `replace`; CI vets and tests it on every platform. The root `go.mod` is unchanged, no `jpack`
  command changes, and the conformance claim in CONFORMANCE.md is unchanged.
- **`jpack emit` removes the emitter's `HOME` only once its process group is gone** (ADR-0098).
  The group was killed and `HOME` removed straight after, while a killed member could still write
  into it, and so make it again. The run now waits, up to 2 s, for the group to be gone; past it,
  `HOME` is removed anyway and the report is unchanged. A process that leaves the group, such as
  the Go toolchain's telemetry process under `go run`, can still leave a stray temporary
  directory. The conformance claim in CONFORMANCE.md is unchanged.
- **A TypeScript constants emitter: `cmd/jpack-emit-ts-constants`** (ADR-0103, proposed). This is
  the reference emitter of spec RFC 0036 §6 item 2, run under the emitter contract with `"input":
  "resolved"` and `"environments": "each"`. Its manifest is
  `cmd/jpack-emit-ts-constants/emitter.json`. For each environment it writes
  `generated/constants/<environment>.ts`. For each kind read, the file holds a type made from the
  kind's schema and a read-only constant of its resolved entries, written `as const` with a
  `Readonly` alias. Every member at a secret position is left out of both the type and the value,
  its name included. The emitter checks every declaration against its pin: the SHA-256 of its RFC
  8785 form must be the pin's digest, and its id and version the pin's. It refuses a missing,
  mismatched or unpinned declaration. It also refuses a schema it does not generate (`not` among
  them), a secret position at an array item, a secret position whose type would hold an `enum` or
  `const` literal (an undeclared member typed by an index signature among them), a member or entry
  id `__proto__`, a schema property named after another member of `Object.prototype`
  (`constructor`, `toString` and the rest), and a kind whose names are reserved or collide; it
  never renames one. Each refusal is a response of no files and an `x-ts-*` error diagnostic.
  Strings are written in ASCII with U+2028, U+2029 and `<` escaped, and numbers as the request
  gives them. Its 12 vectors are in RFC 0036 §5's layout. A test type-checks their output and a
  consumer of it with `tsc --strict` when `JPACK_TEST_TSC` holds the absolute path of a `tsc`, and
  is skipped otherwise. No `jpack` command changes. The conformance claim in CONFORMANCE.md is
  unchanged.
- **CI runs `jpack emit conformance` over the reference emitters' vectors** (ADR-0099). The new
  `emitter-conformance` check runs `tools/emit-conformance`, which calls the harness in-process
  over the vectors of each reference emitter in this repository and fails when a check fails or
  when an emitter of the resolved form has no vector on which checks 4 and 5 both pass. It gives
  the harness a temporary copy of the files git tracks, as the working tree holds them, so an
  ignored directory such as CI's Python venv is not seen. No
  `jpack` command changes, and the conformance claim in CONFORMANCE.md is unchanged.
- **An interrupt or SIGTERM to `jpack emit` or `jpack emit conformance` ends the emitter first**
  (ADR-0098). The emitter runs in a process group of its own, which a terminal's interrupt does
  not reach, so jpack used to exit and leave it running, with its `HOME` (and the harness's
  repository copy) left behind. The signal now cancels the run as the time limit does: the group
  is killed and the temporary directories are removed before jpack exits.
- **A repository root that is a Windows junction is no longer scanned as empty** (ADR-0098). Go
  reads a junction as irregular, not as a link, and a walk from one never goes below it, so
  `--check` could miss stale owned files and pass. `emit.RealRoot` now refuses a root that does not
  read as a directory itself, and both the owned-path walk and the check above each response path
  treat a junction as a link (`EMIT-LINK`).
- **The Go typed loader emitter reads a resolved document at the registry's depth bound**
  (ADR-0102). It counted a scalar as a level, so a resolved document 32 containers deep, which
  the registry and the start-up module accept, was refused. The bound of 34 now counts containers
  only. The conformance claim in CONFORMANCE.md is unchanged.

## 0.47.0 - 2026-11-16

- **A registry reader: `jpack registry validate|resolve`** (ADR-0093). It reads
  a registry of entries of adopter-declared kinds, as accepted in spec RFCs 0034 and 0035: each
  kind has a closed JSON Schema subset, and environments are overlaid. `validate REGISTRY --kind K...`
  runs the RFC's eight steps in order. It writes a report of codes, fixed messages and locations,
  never a value from the documents, and exits 0 when the registry is valid, 1 when it is not.
  `resolve ... --environment E` writes one environment's resolved document as RFC 8785 canonical
  JSON. Nothing is fetched: a secret reference is checked for form, version pin and the
  environment's project scope and left as written. A number is held to RFC 0034 §1 by a scan
  before any big arithmetic, and is then kept as a literal of at most 25 bytes, so no later step
  reads a long literal at its written length (#432). Existing commands and their output are
  unchanged.

- **A bounded `validate`/`resolve` report** (#427, ADR-0093 amendment). The report lists at most
  the first 1000 diagnostics in its own order (location, then code, then message). When validation
  found more, the report ends with one `REG-REPORT-TRUNCATED`, a warning that carries no value. A
  capped report is exactly the first 1000 of the uncapped one, and it does not depend on the order
  the kinds are supplied in. Every check still runs, and validity and the exit code are judged on
  every diagnostic found: a registry with more than 1000 warnings and no error is valid and
  resolves. `REG-REPORT-TRUNCATED` is provisional, like the other `REG-*` codes, until the registry
  companion is released (VERSIONING.md). Ties in the report's order are now also broken by message.
  Each code has one fixed message, so no existing report changes.

- **A resolved document is held to the depth bound** (ADR-0093 amendment). An overlay can set a
  value at a deep pointer, so a registry within its depth bound could resolve to a document that
  nests deeper than 32, which an RFC 0034 §1 reader refuses. Step 8 now reports such an environment
  as `REG-DOC-DEPTH`, and `resolve` exits 1 with the report, as for a resolved document over its
  size bound.

- **Registry bounds from the v0.47.0 release review** (#432; ADR-0093, ADR-0094 and ADR-0095
  amendments). Each was an input within the size bounds whose cost grew far past its size.
  - A kind's schema is held to 4096 subschemas expanded, each `$ref` counted as the definition it
    names, as well as written: a 3 KB schema of definitions that name each other sixteen times
    expanded to 16^8. Past it the kind is `REG-KIND-SCHEMA-LIMIT`.
  - A pattern is held to 4096 compiled instructions, and a kind's patterns to 65,536 together,
    counted before anything is compiled: `(a…a){1000}` is within RFC 0034 §2.2 and compiled to a
    quarter of a million. Past either bound the kind is the new `REG-KIND-PATTERN-LIMIT`,
    provisional like the other `REG-*` codes (VERSIONING.md).
  - Every list that must hold distinct items is checked in one pass, `uniqueItems` by each item's
    RFC 8785 form, and an overlay's pointers for a prefix through a tree of their tokens. 100,000
    owners took 16 s and 10,000 `uniqueItems` numbers 54 s per environment; each now takes well
    under a second.
  - A facts contract's report is capped at 1000 diagnostics with `REG-REPORT-TRUNCATED`, as
    `validate`'s is, so `check-pack` on a contract of millions of `-0`s reports 1001 lines.
  - A facts contract's generation charges its reading of the schema, its closed-list checks and
    its value merges to its work bound, past which the kind is `FACTS-CONTRACT-LIMIT`.
  - A number that cannot be compared with a range is `REG-VALUE-RANGE`, never let through; before,
    `1.` and a million zeros passed any `maximum`.
  - Two byte-different documents of one kind give the same report whatever the order of `--kind`.
  - Checking resolved values against their schemas shares one work bound over the registry, 2^26
    node visits, past which the entry is the new `REG-BOUND-VALIDATION-WORK`, provisional
    (VERSIONING.md). A value of a kind is checked once however many environments hold it. A 3 KB
    kind over four million items in 32 environments took 43 minutes; it is now refused in about
    a second.
  - Resolution no longer costs the registry times its environments (#434). An environment no
    overlay changes shares the entry's own value, measured once; an overlay copies only the
    containers on its pointers' paths; and step 8 measures each environment's document from its
    values' measures instead of encoding it and decoding it again. An 8 MB entry in 32
    environments took 102 s and 4.7 GB; it now costs what one environment does.
  - `import` refuses U+0085, U+2028 and U+2029, which YAML 1.1 and go-yaml read as line breaks
    and YAML 1.2 as content, as `REG-YAML-ENCODING`. The escapes `\N`, `\L` and `\P` are read.

- **`jpack registry import`: the registry's YAML authoring subset** (ADR-0094). It converts one
  YAML file in RFC 0034 §7's subset to the canonical JSON of the registry or kind declaration it
  holds. That JSON is admitted as `validate` admits JSON, and a registry's kinds and entries are
  written in canonical order. Everything outside the subset is refused, never coerced: a directive,
  tag, anchor, alias, merge key, second document, BOM, empty node, complex, multi-line or
  non-string key, duplicate key, or a plain scalar that YAML 1.1, the 1.2 core schema or go-yaml
  v3 would read as another value (`yes`, `on`, `~`, `0x1F`, `0X1F`, `1_0e5`, `1e3`, `007`, a date
  such as `2001-1-2`). The value-free report lists each refusal by line and column, up to 1000,
  then one `REG-YAML-TRUNCATED`. On a refusal nothing is written, `--output` is left as it was,
  and the exit code is 1. The new `REG-YAML-*` codes, `REG-YAML-TRUNCATED` among them, are
  provisional like the other `REG-*` codes until the registry companion is released
  (VERSIONING.md). `line` and `column` appear only in import's locations, so `validate` output is
  unchanged. No dependency is added.

- **Registry entries as facts: `jpack registry facts` and `jpack registry check-pack`** (ADR-0095;
  spec RFC 0037 §1 to §5). `facts --registry R --kinds DIR --kind K --environment E` writes one
  batch line per entry of the kind, `{"facts": ..., "id": "K/<entry-id>"}`, which
  `experimental evaluate --batch ... --require-outcome` reads unchanged. In a facts document
  numbers are decimal strings in one normal form, a secret reference is only its store and scope,
  and each entry reference carries its target's kind, id and value, one level deep.
  `--all-environments` writes every environment's lines. `--contract FILE` also writes the kind's
  generated facts contract. An invalid registry, or an entry over the facts-document limit, writes
  nothing and exits 2. `check-pack PACK --contract C` reports, without evaluating, a pointer the
  contract does not list, an ordered comparison on one that is not decimal, and an operand a
  pointer can never hold; a pointer below an open position of the kind is listed. Its report has
  its own selector, `factsCheckFormatVersion`. The typed builders of RFC 0037 §6 are not built.
  A contract pointer deeper than 35 tokens, which no facts document holds, is refused as
  `FACTS-CONTRACT-LIMIT`, and a pack's fact pointer deeper than 128 is reported as
  `FACTS-CHECK-LIMIT`. Both are counted by a scan before the pointer is split into tokens, so a
  long pointer costs its bytes, not its tokens (#428).
  Existing commands and their output are unchanged.

- **An outcome gate on `experimental evaluate`** (#422, ADR-0092; EXPERIMENTAL). With
  `--require-outcome a,b`, a single run or a batch exits 0 when every item produced a disposition
  and every disposition is an outcome the list names, 1 when one is an outcome outside it or
  not-applicable (a finding), and 2 when the gate could not judge: an item unresolved or refused,
  an input unreadable, a record or a result unwritten, the gate's own arguments refused, or a batch
  with no item unless `--allow-empty`. Each id must be an outcome the pack declares, checked before
  anything is evaluated; an outcome whose id is `refused` is an ordinary outcome. A command line
  that cannot be parsed exits 3, as before. Standard output is unchanged; the verdict goes to
  standard error and, with `--gate-summary FILE`, to a JSON document (`gateSummaryVersion` `"1"`)
  with the verdict, the allowed outcomes, the sha256 of each input and what it covers, and the
  items that did not pass by line, id and outcome id only, never a fact value. Without
  `--require-outcome` every exit code and byte of output is what it was, and the conformance claim
  in CONFORMANCE.md is unchanged.
- **`experimental check-published`: findings of the v0.46.0 release review** (#418). The work for
  an identity found again no longer grows with the digests it already has: each identity keeps a
  set of its digests, and the output is the same bytes. A document whose `id` or `version` is
  longer than 4096 bytes, the bound a path has, is reported as unreadable, so the decoder's string
  limit no longer sets the run's memory. A manifest that declares another `manifestVersion` gets the
  version refusal (exit 2) before its members are compared, as a baseline does; before, one that
  also added a member got the general manifest refusal (exit 1). No grafts file and no commit-graph
  file is read, so neither can change which tag is named as the one that published first. The git
  output read whole (the git directory and the partial-clone settings) is bounded to 64 KiB, a
  process that writes more is a failure, and the 4096-byte bound on a git process's standard error
  now applies (it never did). No record byte, decision or unchanged pack's verdict changes, and
  the conformance claim in CONFORMANCE.md is unchanged.
- **`experimental check-published`: an escaped name beside one that is not UTF-8 in JSON**
  (#418). `--format json` writes a path or tag ref that is not UTF-8 with each such byte replaced
  by U+FFFD, as before, and now adds one optional member beside it, `pathEscaped`, `refEscaped` or
  `firstTagEscaped`, with the name as the human output writes it (each such byte as `\x` and two
  hexadecimal digits), so two names that differ only in such bytes are told apart. For UTF-8 names
  the output is the same bytes, and `publishedCheckVersion` stays `"1"`: an added member does not
  move it. The manifest file is unchanged, and the conformance claim in CONFORMANCE.md is
  unchanged.
- **Keyed digests** (#418): `docs/decision-records.md` says that one key gives both keyed digests,
  what two equal digests show, and to keep that key for these digests alone.

## 0.46.0 - 2026-11-14

- **Revalidate a project's matrix results before moving a Runtime pin** (#403, ADR-0091;
  EXPERIMENTAL). `jpack experimental revalidate --write FILE` runs every declared pack that has a
  matrix, each on its own and by the code `packs test` runs, and writes a baseline
  (`baselineVersion` `"1"`): per pack its `packId`, `packVersion`, the `specVersion` it selected
  and the `sha256:` digests of the exact pack and matrix bytes, and per row its status and actual
  disposition, error class and phase, and handoff target. `--baseline FILE`, under another runtime
  version, runs the same matrices and compares by pack id and row id: a row is the same exactly
  when the RFC 8785 canonical form of `{id, status, disposition, errorClass, errorPhase,
  handoffTarget}` is the same bytes. Each difference is a finding, and the command exits 0 with
  none and 1 with any. `--baseline` also reads a `packs test --format json` report, which v0.45.0
  already writes, comparing its rows and reporting its bytes as not recorded; reports taken one
  pack at a time with `--id` may be given together. A baseline is a closed input, refused whole
  before any row runs. The procedure, exit codes and a CI recipe are in
  `docs/revalidating-a-runtime-pin.md`, and the README points there. The command runs the
  evaluator, so CONFORMANCE.md now enumerates twelve surfaces; its claim is unchanged, and a
  baseline is what the runtime that took it gave. No record is written, and no existing output
  changes.
- **Pack-design analysis reads a Core `0.5.0` pack as its evaluation form** (#401, ADR-0089;
  EXPERIMENTAL). `jpack experimental analyze-pack` and `experimental_analyze_pack` analyse a
  base-profile `0.5.0` pack as Core §8.5's evaluation form, the one root evaluation reads: a
  value-set reference is analysed as its inline array, and annotations and set descriptions take no
  part. The report keeps Draft RFC 0027 format 1; `targetSpecVersion` is the pack's own
  `0.5.0`, `packDigest` binds its exact bytes and the findings are those of the pack's inline
  `0.3.0` twin. A `0.5.0` pack evaluation refuses is still refused with `pack-unsupported`, and
  the message now names the Core class, evaluation's code and Core's first diagnostic code, except
  for bytes the carrier refuses, from which no selector is read. A value set no condition
  references, or a value repeated in a set, is not reported, as format 1 has no finding for it. A
  `0.3.0` pack's report and refusals are byte-identical to before. Analysis is outside the version
  scope that CONFORMANCE.md records, which does not change.
- **The graph commands and the policy check name what reads a Core `0.5.0` pack meanwhile**
  (#401, ADR-0089). They still refuse one with `JPS-SURFACE-SPEC-VERSION-UNSUPPORTED` and the same
  exit; the message gains one sentence: `experimental evaluate` and `packs test` for a node pack,
  `experimental policy validate` and `spec validate` for a policy consumer. CONFORMANCE.md states,
  dated, what each waits for. The dialect check's message is unchanged.
- **`jpack experimental check-published` checks, over a git repository's own tags, that no
  published pack or dialect document changed its bytes under the same id and version** (#404,
  ADR-0090; EXPERIMENTAL). It reads every tag selected by `--tags` (default every tag, annotated
  and lightweight) and HEAD, in the order of the commit graph, takes each document's identity
  (kind, `id`, `version`) from the document and not its path, and reports each identity whose
  bytes at a later tag or at HEAD are not the bytes the first tag holding it published, with both
  SHA-256 digests, refs and paths; two documents under one identity in that tag are a finding too.
  A document that does not read at a tag, or a submodule the selection reaches, is reported as
  unreadable, never skipped, and the run is then incomplete; a tree entry is read as git reads its
  mode, and a mode spelled as git never writes it is reported besides. `--manifest` checks against a manifest pinning each identity by digest and
  first tag (`manifestVersion` `"1"`, a closed input), and `--write-manifest` writes one, in
  deterministic bytes, by rename, replacing only a manifest; it keeps every given entry as it is,
  and writes no new entry for an identity whose bytes have a finding, which it reports as
  withheld. A shallow clone is refused without a
  manifest and stated as shallow with one; a partial clone is refused. It exits 0 when valid, 1
  with a finding, with something unread, when no tag was read and no manifest pin given, or when
  tags were read and no document was read at any of them or at HEAD, 3 for
  a usage error and 4 when the repository cannot be read, or when its trees name more than one run
  reads, 1,000,000 directories or 1 GiB of tree objects (`JPS-RESOURCE-TREE-WALK-LIMIT`).
  It runs `git` from `PATH` with hooks, pagers, fsmonitor, replace refs, credential helpers and
  every transport turned off, and writes nothing into the repository. It evaluates nothing, so the
  conformance claim in CONFORMANCE.md is unchanged. `docs/published-identities.md` describes it.
- **A decision record whose facts and evidence are named by digests the caller keys** (#400,
  ADR-0087; EXPERIMENTAL). `sdk.Pack.EvaluateWithKeyedRecord` takes a `record.KeyedDigests`: the
  label `hmac-sha256`, the one algorithm a record names, a key identifier of 1 to 128 characters
  from `A`–`Z`, `a`–`z`, `0`–`9`, `.`, `_`, `-`, `:` and `/`, and the caller's two 32-byte
  digests, which it computes with its own key; this runtime never receives the key. The record's
  keyed form has `keyedDigests` (`algorithm`, `evidence`, `facts`, `keyId`) and no `factsDigest` or
  `evidenceDigest`, at `recordVersion` `"2.0.0"`, so a reader without the key cannot test candidate
  documents against the record's document digests; the disposition still says what the pack
  decided, and anyone holding the pack can test a candidate against it. Malformed keyed digests are
  refused before anything is evaluated (`record.ErrKeyedDigests`). After it, a keyed or binding
  digest that is the plain SHA-256 of either document or the digest of the plain record of the same
  evaluation, and a key identifier that holds one, are refused; none is a `*Refusal`. Those
  refusals catch one plausible mistake and are not a defence. `EvaluateWithRecord` writes the plain
  form, `"1.0.0"`, with the bytes it wrote before. The major part of `recordVersion` names the form
  by a table (1 plain, 2 keyed), and a change a reader would misread takes the next unused major
  number.
- **`record.CanonicalFacts` and `record.CanonicalEvidence`** return the canonical text a record's
  document digests are taken over. `docs/decision-records.md` states that form (member order,
  escapes, numbers written as their tokens, the refusals, and where it is and is not RFC 8785), with
  vectors a test reads from the page, and lists every member of each form that follows from the
  facts.
- **`record.Read` and `DecisionRecord.CheckDocuments`** read a record of either form from its exact
  bytes, refusing any other member set or version, a disposition that is not a §8.3 disposition of
  the evaluator contract the record names, a contract the reader does not know, and a pack id,
  version or specVersion outside its grammar (`record.ErrRecord`), and compare documents with
  it: `match`, `mismatch`, or, for a keyed record checked without the caller's
  `record.KeyedDigestFunc`, `not-checkable-without-key`. The keyed form evaluates through
  `Pack.Evaluate` as the plain one does, so the conformance claim in CONFORMANCE.md is unchanged.
  The CLI and MCP do not build records and are unchanged.
- **`jpack packs diff` compares two pack documents member by member, annotations included, or
  two with their common base** (#402, ADR-0086; EXPERIMENTAL). It loads each pack as `sdk.Load`
  admits it and evaluates nothing. It reports the pack's own members and the evidence requirements,
  sources, outcomes, rules, exceptions, value sets and their entries, each added, removed or
  changed, keyed by id (an entry by its value, and by its occurrence when a set repeats it), with
  old and new values for every member that changed. A threshold that moved is reported whether or
  not any input falls between the two values. Under Core 0.5.0, annotations are compared by key at
  the pack, on each outcome and rule and on each value-set entry, with no key treated apart from any
  other. Under a specVersion without them, the `annotations` and `valueSets` members are absent, not
  empty. The order of a collection's members is reported apart from their content. Escalation
  routes, annotation lists and every other array keep their order; `escalation.triggers` and route
  `triggers`, which Core §6.7 makes sets, and object member order are never a difference.
  `docs/building-with-packs.md` lists which orders are reported. An absent collection and an empty
  one are told apart by `present`. Packs of two specVersions are refused
  (`JPS-DIFF-MIXED-SPEC-VERSION`, exit 2). Packs whose ids differ are compared, the payload carries
  `"differentDecisions": true`, and the text says so on its first line. `--base <pack>` makes it
  three-way: each member, annotation and order that differs anywhere carries a status, `first`,
  `second`, `both` or `conflict`, and nothing is merged. `--format json` writes the standard
  envelope, whose `diff` (or `threeWayDiff`) member is a string holding the comparison's canonical
  JSON, `diffVersion` (or `threeWayDiffVersion`) `"1"`. `--format human` writes a short text in which
  every pack string is JSON in printable ASCII. Each pack is a local file, never standard input. A
  pack the loader refuses is reported with the loader's code, and one over the hard byte limit with
  `JPS-RESOURCE-INPUT-BYTE-LIMIT` (exit 4).
- **The Go API's `sdk.Diff` and `sdk.ThreeWayDiff`** return the same comparison as `view.Diff` and
  `view.ThreeWayDiff`, with `view.DiffVersion`, `view.ThreeWayDiffVersion` and
  `view.ErrDiffSpecVersion` (EXPERIMENTAL). Only package `sdk` builds them, from views built afresh
  from the admitted documents.
- **`experimental compare --structural`** adds that two-way comparison to compare's output: the
  JSON payload's new `structural` member is a string holding its bytes, and the human output
  appends its text. Without the option, compare's output is unchanged byte for byte. Compare's help
  and `docs/building-with-packs.md` now say that annotations, and every member that never reaches a
  disposition, are outside what it compares. `packs diff` evaluates nothing and compare evaluates
  as before, so the conformance claim in CONFORMANCE.md is unchanged. MCP exposes neither, as
  ADR-0045 §6 leaves compare without a tool.
- **`jpack packs validate` holds each outcome's severity to the Spec's annotation vocabulary
  `1.0.0`** (#405, ADR-0088). A seventh named check, `annotation-vocabulary`, reads the `severity`
  annotation of each outcome of a Core `0.5.0` pack and matches it to `low`, `medium`, `high` or
  `critical` by exact code point. Every list is refused, a one-element list included, and the key on
  a rule or on the root is not read. Each refused outcome is one `JPS-VOCABULARY-SEVERITY-VALUE`
  error naming the outcome and the value, and it fails the pack (exit `1`) though Core admits it, so
  a pack that passed `packs validate` before can fail it now. The check runs after Core: a pack
  under another `specVersion`, a pack Core refuses (which keeps Core's diagnostic and no other) and
  a pack of the extended profile are reported `skipped`, with the reason (`spec-version`,
  `core-refused`, `profile-unsupported`). The entry's new `vocabulary` member states the vocabulary,
  the version applied, the result, the reason, the findings and the advisories; it is additive, so
  `outputVersion` is unchanged. The `JPS-VOCABULARY-SEVERITY-IDENTIFIER` advice, for an outcome such
  as `refer-high` whose severity is `low`, is printed as an `advice:` line and fails a pack only
  under `--fail-on-advisory`. `spec validate` does not apply the vocabulary, and its output is
  unchanged byte for byte.
- **`sdk.Pack.CheckVocabulary`** returns the same check as an `sdk.VocabularyReport`, with
  `sdk.VocabularyVersion` (`"1.0.0"`) and the codes as constants (EXPERIMENTAL).
- **The view lists each outcome's severity** (EXPERIMENTAL). For a Core `0.5.0` pack,
  `view.Outcome.Severity` and `view.PackView.SeverityOrder`, a `severity` member beside `pack` in the
  JSON, and a Severity column and two lines after the outcomes table in the Markdown give each
  outcome's level and the outcomes most severe first, one level in document order, with those
  without a level apart, in document order. An outcome whose severity is not exactly a level shows
  none, and none is supplied. `viewVersion` moves to `"2"` for every view; a view of a Core `0.3.0`
  or `0.2.0-draft` pack changes in its version line alone. A consumer that accepts only
  `viewVersion` `"1"` therefore refuses every view, those of packs under other selectors included,
  though their only change is that line. The filtered view and `packs diff` are unchanged, and keep
  their versions.
- The Spec's rows for the vocabulary, vendored from Spec release `v0.5.2` with their digests, run
  as tests: 31 of the 32 give the result their row states, `profile-extended` is not run because
  this runtime reads the base profile only, and the packs of the inertness pair decide alike. This
  runtime is the companion's second reader, written by the same maintainer as the Spec, and not an
  independent implementation of it. Evaluation is unchanged, so the conformance claim in
  CONFORMANCE.md is unchanged. MCP is unchanged: no MCP tool applies the vocabulary or returns the
  view.

## 0.45.0 - 2026-11-13

- **`experimental evaluate --batch` evaluates many facts documents against one pack in one run**
  (#357, ADR-0085; EXPERIMENTAL). The batch is JSON Lines, a file or `-`, each line one object
  `{"facts": …}` with an optional `"id"` string echoed back and an optional `"evidence"` document.
  The project, the pack, the reviewed set and the signing requirement are read and applied once,
  the pack is admitted once, and each item is answered by one line `{"line", "id", "run",
  "exitCode", "result"}` in input order, whose `result` is exactly what a single `--format json` run
  writes for that item and whose `exitCode` is the code it exits with. An item refused does not
  stop the others. The `facts` and `evidence` values are located without being decoded and reach
  the engine as their exact bytes, so each document's refusals, the byte and depth limits and a
  value that is not JSON included, are a single run's for the same bytes; a line whose object
  cannot be delimited, a member name written with escapes, or an `id` with an escaped lone
  surrogate is `JPS-INVOCATION-BATCH-ITEM` (exit 3). Records are one per decision, exactly as a
  single run writes them, sharing one `run` id, appended 256 items (or 32 MiB of input) at a time
  under one hold of the trail's lock, with the trail, its directory and the signature sidecar
  synced before any of that chunk's results is written. The output is a lower bound: every
  evaluation it reports with exit 0 is recorded, but a chunk whose append fails may have been
  written in whole or in part, so each of its evaluations is reported as `JPS-AUDIT-WRITE` with a
  message saying its record is not confirmed, and the batch stops; and a batch ended by a kill may
  leave the next chunk's records in the trail, whole or ending in an incomplete line. After exit 4
  or an interruption the trail may therefore hold up to one chunk of records the output did not
  report as recorded. Every line of a batch that records carries its `run` id, and standard error
  names it before the first record is appended, so before running items again a caller repairs the
  trail if needed, lists the records of that run, and matches them in order, by the facts and
  evidence each carries, to the items after the last reported one (ADR-0085 §8). The batch exits 0
  when every item produced a disposition, 1 when the input was read to its end and an item was
  refused, and 4 when it stopped: `--max-items N` (default 100000) exceeded
  (`JPS-RESOURCE-BATCH-ITEMS`), an unreadable input (`JPS-INPUT-READ`), an append that failed, or
  output that could not be written. A line over 20 MiB and 64 KiB, not counting its newline, is
  refused for its own line (`JPS-RESOURCE-BATCH-LINE-BYTE-LIMIT`, exit 4) without stopping the
  batch. The signing key is read once for a batch, as for a single run, and the configuration
  schema's `signingPublicKey` text now says once per run.
  `--batch` is refused with `--facts`, `--evidence`, `--cites`, `--binding`, `--pretty` or a
  format other than `json` (`JPS-INVOCATION-BATCH`, exit 3), and `--max-items` without `--batch`
  or below 1 (`JPS-INVOCATION-MAX-ITEMS`, exit 3). Measured on one machine against a signed chained
  trail, about 5000 decisions a second in one batch, with the change below, against about 13 a
  second at one process per decision. A single run's output, exit codes and records are unchanged. No MCP tool or SDK method
  is added. It is an option on `experimental evaluate` rather than a new command so that the
  evaluator is reached through a surface already named: the conformance claim in CONFORMANCE.md is
  unchanged.
- **A project load no longer compiles the configuration schema, and an evaluation no longer
  re-hashes the bundled artifacts, every time** (#357, ADR-0085). Both are embedded in the binary,
  so each is now compiled or verified once per process, a refusal included, and every later load
  or evaluation uses that outcome. Measured on one machine, a resident MCP server's
  `experimental_evaluate` rehearsal fell from about 3.7 ms to about 1.2 ms, and a batch decision
  from about 0.58 ms to about 0.19 ms. No output, record or exit code changes; the conformance claim
  in CONFORMANCE.md is unchanged. Re-admitting the pack on every MCP call and reading the signing
  key for an MCP rehearsal remain, as stated in ADR-0085.
- **`packs test --strength` reports the variants of a pack its matrix does not notice** (#392,
  ADR-0084; EXPERIMENTAL). For each tested pack all of whose rows matched, the run derives variants
  in memory, each one small change to the pack's own declarations (`bound-moved`,
  `operator-reversed`, `condition-dropped`, `outcome-swapped`, `on-unknown-changed`, and on Core
  `0.5.0` `value-set-entry-removed`), runs the pack's own matrix against each, and reports each as
  `noticed` (with the first row that noticed it), `survived`, or `not-derivable` when the change
  leaves no pack this runtime admits. A survivor is either a gap in the matrix or a variant that
  behaves exactly as the pack does; the command cannot tell which, and the result proves nothing
  about the pack. Ids are built from the location and the change, variants are sorted by id, and
  the output is the same bytes on every run; the text output prints each survivor with a hint of a
  row that may notice it. Nothing is written beside the pack. `--max-variants N` (default 1000)
  bounds the changes per pack: every selected pack is counted first, and a pack that derives more
  refuses the whole run before any variant of any pack runs (`JPS-RESOURCE-STRENGTH-VARIANTS`,
  exit 3), and a value below 1 is refused
  (`JPS-INVOCATION-MAX-VARIANTS`, exit 3). By default the run informs and moves no exit code;
  `--fail-on-survivor` fails a pack whose matrix ran when a variant survives or none could run,
  named `fail-on-survivor` in `unmetRequirements`, and the run exits 1. Both options are refused
  without `--strength` (`JPS-INVOCATION-STRENGTH-OPTION`, exit 3). The payload carries a `strength`
  member per pack and for the run only under `--strength`; without it the output and the exit code
  are unchanged. It is an option on `packs test` rather than a new command so that the evaluator is
  reached through a surface already named: the conformance claim in CONFORMANCE.md is unchanged.
- **A pack file can be signed, and its signature checked against the key a reader expects before
  the pack is used** (#391, ADR-0083; EXPERIMENTAL). `jpack packs sign <pack-file> --key
  <seed-file>` writes `<pack-file>.sig.json`, a detached signature over the file's exact bytes,
  the bytes its `sha256:` digest is over: one JSON object of `signatureVersion` `"1.0.0"`,
  `algorithm` `"ed25519"`, the full `publicKey`, the `packDigest` and the `signature`, in lowercase
  hexadecimal. What the key signs is a domain-separated message naming the document's version and
  the pack's digest, which no audit-trail record, key rotation or witness signature can stand in
  for, and the reverse. The seed is held exactly as a trail's signing key is (`audit.LoadSigner`:
  the same file checks, and `--public-key` as the expected-key guard); only a file `spec validate`
  reports valid, of any bundled spec version, is signed; an existing document is never replaced,
  and `--output -` is refused.
  `jpack packs verify-signature <pack-file> --public-key <file>` requires the expected key, and
  without one refuses to run and says why; there is no mode that trusts the key the document
  carries. It reads the pack once, checks the signature before parsing it and then validates the
  same bytes, reporting both results. The document is read strictly, with one code per refusal
  (`JPS-PACK-SIGNATURE-*`: too large, malformed, a duplicate, unknown or missing member, version,
  algorithm, public key, digest or signature form, an unexpected key, a digest mismatch, an
  invalid signature, a missing document, an unreadable or symbolically linked one). Package
  `sdk/packsig` (`Verify`, `Load`) applies the same check in Go and loads the bytes it checked. A
  valid signature establishes only that these bytes were signed by the holder of that key: not
  that the pack is correct, tested, current or approved, nor when it was signed; key distribution
  and revocation are the reader's ([docs/pack-signatures.md](docs/pack-signatures.md)). The
  public-key checks move, unchanged, from `internal/audit` to `internal/edkey`. The pack format,
  the pack digest, lock files, the audit trail and the conformance claim in CONFORMANCE.md are
  unchanged. No MCP tool is added.
- **The Go API returns a decision record for one evaluation** (#387, ADR-0079; EXPERIMENTAL).
  `sdk.Pack.EvaluateWithRecord` evaluates exactly as `Pack.Evaluate` does and returns, beside the
  evaluation, a `record.DecisionRecord` of the new package `sdk/record`: the pack's id, version,
  specVersion and digest; the `sha256:` digest of the facts document and of the evidence document
  as evaluated, over their canonical JSON text in the form of the pack view's JSON, so white space,
  member order and string escapes do not move it and a number's literal does (an omitted evidence
  document is digested as `{}`, as §8.2 evaluates it); the §8.3 disposition as
  `CanonicalDisposition` returns it; the runtime version and the evaluator contract applied; the
  caller's optional binding, at most 16 names of the audit binding's kind grammar, each mapped to
  a `sha256:` digest and carried as given; and `recordVersion` `"1.0.0"`. The record is one
  canonical JSON text (`JSON()`) with its own digest (`Digest()`), and holds no time and no random
  value, so the same inputs under the same runtime version give the same bytes. It is written
  nowhere: it is not an audit-trail entry, it is unsigned, its binding is the caller's assertion,
  and it names the facts and evidence by digest only. A binding not of its shape is refused, before
  anything is evaluated, with an error wrapping `record.ErrBinding`, which is not a `*sdk.Refusal`.
- `sdk.Evaluation.OutcomeAnnotations` returns the annotations of the outcome a disposition chose,
  as `Pack.View` carries them on that outcome (Core `0.5.0`; EXPERIMENTAL), so a caller acting on
  the outcome need not read the view. The disposition, the record and `Evaluation.JSON` do not
  carry them; #355 covers that.
- The pack view's canonical JSON writer moves, unchanged, to an internal package the record shares;
  the view's bytes and `viewVersion` are unchanged.
- The documentation of `sdk.Load` now names every specVersion it evaluates: `0.2.0-draft`, and
  `0.3.0` or `0.5.0` with the base profile. It did not name `0.5.0`, which `Load` has accepted
  since 0.44.0.
- The decision record changes no evaluation, no CLI or MCP output and no audit-trail record.
- **`packs test` can require a coverage level and witnessed boundaries** (#388, ADR-0080;
  EXPERIMENTAL SURFACE). `--min-coverage N` (a whole percentage from 0 to 100) fails a pack whose
  matrix ran unless at least N percent of its derived probes are witnessed by a row, over the same
  count the coverage report prints; a pack for which no coverage was derived meets no level.
  `--require-boundaries` fails a pack whose matrix ran when a derived boundary probe is witnessed by
  no row. A failing pack is reported `mismatch`, its entry names the requirement in the new member
  `unmetRequirements` (`min-coverage`, `require-boundaries`) and its `detail` says why, and the run
  exits 1. The payload carries `minCoverage` and `requireBoundaries` exactly when asked, and the
  human output a `required:` line per option. Neither option touches a pack with no matrix. A
  level outside 0 to 100 is refused with `JPS-INVOCATION-MIN-COVERAGE`, exit 3. Without the options
  the output and the exit code are unchanged.
- **`packs validate` reports the rule-overlap advice `spec validate` reports** (#389, ADR-0081). A
  pack entry whose document check passed carries, as the new member `advisories`, the diagnostics
  `spec validate` reports beside a valid verdict for the same bytes (the `JPS-RULES-OVERLAP`
  warnings of Core `0.3.0` and `0.5.0`, member for member), and `advisoriesTruncated` when they
  stopped at the output limit; the human output prints each as an `advice:` line under its pack.
  Advice moves no status and no exit code. A pack that draws none carries no member.
- **`packs validate --fail-on-advisory`** (#389, ADR-0081). With the option, every selected pack's
  checks end with a seventh check, `advisories`: `failed` for a pack that draws any advice, so the
  entry is `invalid` and the run exits 1; `passed` for one that draws none; `skipped` when no advice
  was computed (the document check did not pass, or the pack declares a Core version before
  `0.3.0`). The payload then carries `failOnAdvisory: true`. A `not-excluded` advisory (`certainty: "not-excluded"`), which says the analysis could not rule an overlap out within its budget rather than that one exists, also fails the run, unlike `spec test-conformance --strict`, which fails only an exact overlap (ADR-0066). For a
  `not-excluded` advisory on rules meant to be disjoint, rewrite the conditions so the exclusion is
  exact (for example, one shared comparison with complementary bounds), or gate that pack in a
  separate `--id` run without the option. Without the option the output and the exit code are unchanged.
- **`dialect check` reads Core `0.5.0` packs** (#390, ADR-0082). The CLI command and the MCP
  `dialect_check` tool now report coverage for a valid pack declaring `specVersion` `0.5.0`, where
  they refused it with `JPS-SURFACE-SPEC-VERSION-UNSUPPORTED`. A fact condition that names a value
  set is read like any other; annotations add no pointer. The check still names the Core versions
  it reads, so a version validation admits later stays refused until it is added, and a pack
  declaring an unknown version is refused by validation as before (`JPS-DIALECT-PACK-INVALID`,
  exit 2). The retained-column draft contract (`--draft-contract`) is unchanged and still refuses a
  `0.5.0` pack, as do the policy check, the graph commands and pack-design analysis.
- Documentation: the `RuntimeVersion` docs of `sdk.Description` and `record.Evaluator` now say it
  is whatever version the build records, which may be a pseudo-version or carry `+dirty`, and is
  empty only when the build records none; the `sdk/record` package doc now says a struct literal
  has a nil `JSON` and an empty `Digest`. No behavior changes.
- The member-name ordering behind the pack view's and the decision record's canonical JSON no
  longer allocates per comparison. The order, and so every byte written, is unchanged.
- The conformance claim is unchanged. One descriptive sentence in CONFORMANCE.md, which listed the
  dialect check among the surfaces that refuse a `0.5.0` pack, was corrected to say the dialect
  check reads one and its retained-column draft contract still refuses it.

## 0.44.0 - 2026-11-12

- **Core `0.5.0` is admitted, with the `base` profile only** (#382, ADR-0077), from the published
  Spec tag `v0.5.0`, commit `171d4c21d4b13e03ee20e1adb6fc5cc6b182cfae`. Validation,
  `spec test-conformance`, the evaluator and `evaluate-corpus`, `compare`, the project walk and
  coverage, fact advice and matrix validation, examples, the pack view and the filtered view, and
  the MCP tools that reach them, read a `0.5.0` pack; every one but the view checks or evaluates it
  as its evaluation form (§8.5). The released rules are taken up: a line terminator in a pack
  version, local identifier, decimal operand or extension name is refused once, under the code of
  that definition's pattern; a case's `expectedDiagnostics` must all be reported, as (code, pointer)
  pairs; `readerProfiles` decides which cases a `base` reader skips; and the evaluation row for the
  supported extension set, which the staged rows held, runs. The `extended` profile stays
  unsupported. The display rules of §9.2 hold as ADR-0076 recorded them for the staged draft. The
  evaluation manifest's `pairs` and `ownEvaluationForm` statements are not checked. No default
  selector moves. The run's results are recorded in CONFORMANCE.md, "Core 0.5.0 preparation
  evidence".
- **The staged selector `0.4.0-draft` is retired**, because the specification released its text
  as `0.5.0` (ADR-0077). Its bundle is removed, and runtime discovery no longer lists it. A pack,
  suite or corpus run naming `0.4.0-draft` or `0.4.0` is refused as an unsupported version
  (`JPS-CAPABILITY-SPEC-VERSION`, exit 2), and so is a request for that version's schema or
  examples (`spec schema`, `spec examples --spec-version`, and the MCP `get_schema`,
  `list_examples` and `get_example` tools); each refusal adds a note that the draft was released
  as `0.5.0` and that a pack moves by changing its `specVersion`. On the evaluate surfaces such a
  pack is refused as `JPS-EVALUATION-PACK-NOT-CONFORMANT` (exit 2), whose first diagnostic is
  `JPS-CAPABILITY-SPEC-VERSION` with the same note. A local suite naming the staged selector, which
  0.43.0 refused with `JPS-SUITE-STAGED` (exit 3), is refused as any version this runtime does not
  bundle, and that code is removed. A specification lock that states a `stage` is refused at load.
  The EXPERIMENTAL members and labels that only the staged selector used are removed:
  `sdk.Evaluator.Stage` and the `stage` member of the runtime description's evaluator entries;
  the `suiteStatus` member, the summary's `held` count and the `held` case status of a conformance
  or corpus run; and, in human output, the `suite staged` label and the `held:` lines.
  `tools/sync-spec-artifacts --staged` stays as a generic import (docs/releasing.md).
- The refusal code `JPS-STAGED-DRAFT-UNSUPPORTED` is renamed `JPS-SURFACE-SPEC-VERSION-UNSUPPORTED`.
  Every graph command that reads node packs (`experimental graph validate`, `explain`, `test` and
  `evaluate`, and the MCP `experimental_test_graphs` tool) refuses a graph with a `0.5.0` node with
  it, whole and before anything else it reads (exit 2), where runtime 0.43.0 refused a graph with a
  node under the staged selector only on `graph evaluate` and ran `graph test` rows for it under
  the `0.2.0-draft` header; `graph list`
  and the MCP graph inventory and get-graph tools read no node pack and list the graph. The dialect
  check and the policy check refuse a `0.5.0` pack with it, and name every version they read.
  Pack-design analysis keeps its `pack-unsupported` refusal: the documents they implement are
  written against Core `0.3.0`. The MCP standalone contract's `spec_version` admits `0.5.0` beside
  `0.2.0-draft` and `0.3.0`.
- **Annotation text can no longer reorder its line in the Markdown views** (#380, ADR-0078). An
  annotation key or string, or a filter criterion, that holds a right-to-left or Arabic-number
  character (bidirectional class R, AL or AN), or that begins with a mark (general category M),
  which would join the syntax before it, is written only in its ASCII form,
  `` (ASCII only `"..."`) ``; one that holds two adjacent spaces gets its ASCII form, with each space of
  the run written `\u0020`, so an HTML renderer cannot collapse it. The classes come from
  `golang.org/x/text/unicode/bidi`, part of the `golang.org/x/text` module the schema validator
  already brings in; `go.mod` now lists that module as a direct requirement, and no module is added.
  The JSON is unchanged, and `viewVersion` and `filteredViewVersion` stay `"1"`: only a `0.5.0` pack
  carries annotations, and no earlier release described one.
- `0.1.0-draft`, `0.2.0-draft` and `0.3.0` behaviour and outputs are unchanged, with three
  exceptions. Two are in `packs describe --filter`. A criterion is checked before the pack's
  selector, so a criterion the display rules refuse is refused as a criterion on a pack under any
  selector, where 0.43.0 refused it for the selector. The selector refusal (`ErrFilterSelector`)
  now says that only Core `0.5.0` defines annotations, where it named the staged selector. The
  third is the `label` of an `experimental evaluate-corpus` run, and the first line of its human
  report: under any `specVersion` but `0.2.0-draft`, the version the claim in CONFORMANCE.md
  attaches to, it reads "corpus results under a specVersion outside the version scope of the
  claim in CONFORMANCE.md", where every run was labeled "corpus results, the required evidence for
  the claim in CONFORMANCE.md". A `0.3.0` or `0.5.0` run's results are not evidence for that
  claim. `packs describe --help` and the MCP tool descriptions name `0.5.0` in place of the staged
  selector.

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.43.0 - 2026-11-12

- The staged draft selector `0.4.0-draft` is admitted EXPERIMENTALLY, with the `base` profile
  only (#376, ADR-0075). It is the selector a specification commit stages for Draft RFC
  0031: annotations under the reserved extension `org.judgmentpack.annotations`, and root
  `valueSets` that a fact `in` condition names with `valueSet`. The bundle is vendored from
  specification commit `4cae6a34058883955cf3b00a4c9672e2c8ad7975`, and its lock says
  `stage: staged-unreleased`; no specification release carries it, and the specification may rename
  or change the selector. Validation, `spec test-conformance` and the evaluator admit it, and so
  does every surface that reaches the evaluator except graph evaluation: `evaluate-corpus`, the
  project walk, fact advice, matrix validation, coverage, the examples and the view. Graph
  evaluation, the dialect check and the policy check refuse it with
  `JPS-STAGED-DRAFT-UNSUPPORTED`; pack-design analysis keeps its `pack-unsupported` refusal, and an
  MCP tool's standalone `spec_version` keeps refusing it. A pack is evaluated as its evaluation
  form (annotations removed, each reference replaced by the named set's values, `valueSets`
  dropped), made once at admission; an unknown set id is `JPS-SEMANTIC-UNRESOLVED-VALUE-SET`.
  `JPS-RULES-OVERLAP` advice reads the same form, but offers no exclusive rewrite for a pair where
  either condition names a value set, since the rewrite would drop the reference. Identity and
  digest stay over the exact bytes. Runs of the staged cases and rows report `staged` and no suite version,
  and one row is reported as held, with the specification's reason. Runtime discovery lists the
  selector, and its evaluator entry carries `stage: "staged-unreleased"`. `0.2.0-draft` and `0.3.0`
  behaviour and outputs are unchanged.
- `tools/sync-spec-artifacts --staged <selector>` imports a staged selector from a full commit
  digest of a clean checkout, refusing a git-ignored file under a directory it reads, and
  `--replace` refreshes only a staged bundle of the same selector (docs/releasing.md, "Refresh a
  staged draft selector").
- The pack view (`sdk.Pack.View`, `jpack packs describe`) shows a `0.4.0-draft` pack's value sets
  and annotations as typed fields, in both encodings; a reference is shown as the set's id and
  never expanded, and a one-element annotation list stays a list (EXPERIMENTAL). `viewVersion`
  stays `"1"`: no pack an earlier release could describe is shown differently.
- `sdk.Pack.FilteredView` and `jpack packs describe --filter key=value` (repeatable) show only the
  outcomes and rules of a `0.4.0-draft` pack whose annotations match every criterion, compared by
  exact code point (EXPERIMENTAL). The filtered view carries `filteredViewVersion` `"1"` and no
  `pack` member, and states the filter, the matched and total counts, each match's position and
  the pack's full identity. A criterion no annotation could hold, and a pack under any other
  `specVersion`, are refused (`JPS-INVOCATION-FILTER` in the CLI). `--format json` puts the bytes
  in the envelope's `filteredView` member with `status` `"filtered"`.

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.42.0 - 2026-11-12

- [docs/mcp-clients.md](docs/mcp-clients.md) says that the audit history listing's selection
  is not the read verification makes of a line: a line with a duplicate or case-variant member
  can be selected by the listing while verification does not read it as a record (#367). No
  behaviour changes.
- `sdk.Pack.View` returns the whole of an admitted pack as a `view.PackView` of the new package
  `sdk/view`, with its canonical JSON and its Markdown rendering, and `sdk.Pack.Identity` returns
  the pack's id, version, specVersion, stated profile and the sha256 digest of the bytes loaded
  (#372, ADR-0074; EXPERIMENTAL). The view carries every member as written, an absent member
  absent and numbers exactly as written; it never evaluates. Both encodings carry `viewVersion`
  `"1"` (VERSIONING.md). The Markdown escapes every pack string, and writes a string the
  evaluator matches on in ASCII beside it when it holds a character outside printable ASCII.
  `jpack packs describe <pack-or-> [--format markdown|json]` writes the same bytes for one local
  pack or standard input, reads no project configuration and evaluates nothing; a pack the loader
  refuses is reported with the loader's code. docs/building-with-packs.md "Review" states the
  format, the escaping and what escaping does not stop.
- See the [release notes](docs/releases/v0.42.0.md) for what a host upgrading from `v0.41.0`
  needs to know.

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.41.0 - 2026-11-11

- Package `sdk` is an experimental in-process Go API over the shared evaluator (#368,
  ADR-0073). `sdk.Load` validates a pack from bytes and admits it once, under the contract the
  pack declares and the caller's supported extensions; `Pack.Evaluate` takes a facts document
  and an optional evidence document and returns the §8.3 disposition as typed values and as its
  canonical bytes. A refusal is a `*sdk.Refusal` with the §8.4 class and phase and the CLI's code
  and message, plus the `spec validate` diagnostics for a pack that failed validation; a fault of
  the runtime wraps `sdk.ErrInternal`. A loaded pack is immutable, safe for concurrent use and
  never validated again. `Evaluation.JSON` returns the `experimental evaluate --format json`
  envelope with `command` set to `sdk evaluate`. `sdk.Describe` reports the bundled versions,
  the evaluator contracts and the bundled evaluation corpus's `suiteVersion` for each. The package
  reads no project, file, environment variable or network, and a started evaluation is not
  interrupted by its context. CONFORMANCE.md and README.md name `sdk.Pack.Evaluate` among the
  surfaces that reach the evaluator, which are now eleven.

- `jpack packs covers --lock FILE --id ID --pack FILE` answers whether a reviewed-set
  lock covers a pack's exact bytes without opening a project (#364, ADR-0072):
  `--graph-id` and `--graph` ask the same of a graph. It reads the lock with the
  decoder and 1 MiB bound every reader of the file applies (`lock.Decode`, which
  `lock.Open` now calls), compares the SHA-256 of the file's bytes with the lock's
  entry, and exits 0 when they agree and 1 with `document-drift` or
  `lock-entry-missing` when they do not. With `--config` it also names `config-drift`,
  `path-mismatch` and `locked-but-undeclared` for that id, in `packs verify`'s words.
  It evaluates, writes and records nothing, and never reads standard input. A lock,
  document or configuration it cannot read, or one past its limit, is refused with
  exit 4 and never reported as not covered; a lock that is not the shape `packs lock`
  writes is refused as `packs verify` refuses it.
- The reviewed-set lock reader refuses a member it does not know, including case and
  Unicode-fold variants of the known names (`JPS-LOCK-SHAPE`, exit 1), at the root, in
  the configuration entry and in every pack and graph entry. It applies wherever the lock
  is read: `packs verify`, `packs covers`, and the deciding surfaces' check. The known
  names are the ones `packs lock` has always written, so every lock it wrote still reads.
- A deciding run whose project names a signing key that will not sign its record now
  says why (#354, ADR-0071). `experimental evaluate`, `experimental graph evaluate` and
  the MCP `experimental_evaluate` tool still decide and record, unsigned, and report one
  `JPS-AUDIT-UNSIGNED` warning whose message is the `packs validate`
  `audit-signing-key` detail: in a new `diagnostics` member of the payload under
  `--format json` and over MCP, and as a `warning:` line on standard error otherwise.
  The disposition, the record and the exit code are unchanged, and a rehearsal reports
  nothing. What the write itself finds is reported the same way, with its own reason: a
  rotation written after the key was read, a signature that cannot be written to the
  sidecar, and a trail no lock can be taken on. A reason names at most the first 512
  bytes of the key's path, followed by `…`.
- configVersion `"8"` adds the audit member's `requireSigning`. When true, those surfaces
  refuse, before evaluating and with nothing recorded, a run whose named key would not
  sign and every run while no key is named (`JPS-AUDIT-SIGNING-REQUIRED`, exit 1). At the
  write, under the trail's lock, a run whose key is no longer the key in force or whose
  trail no lock can be taken on fails with nothing appended, and a run whose signature
  cannot be written fails with its record written, unsigned, and a message saying so
  (`JPS-AUDIT-WRITE`, exit 4). A declared rehearsal is not refused. Configurations under
  `"1"` to `"7"` read as before.
- See the [release notes](docs/releases/v0.41.0.md) for what a host upgrading from
  `v0.40.0` must know.

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.40.0 - 2026-11-10

- Write the persisted evaluation disposition from `result.CanonicalDispositionShape`,
  the type the `audit-formats` check fingerprints, so a disposition member cannot be
  written without moving the record line's digest (#342, #350). The declared encoder
  takes a map only as the top-level `value` member and refuses a map member anywhere
  else, empty or not. The check also ties the released change-record pin in
  `internal/auditformat/status.json` to `released`: the pin must cover each file's
  first change record of its `released` format and may hold no record of a later
  format. Persisted audit lines, dispositions and their digests are unchanged.
- The README and [docs/building-with-packs.md](docs/building-with-packs.md) now say
  that a gateway configured as a witness serves statements from gateway v0.11.0 on
  (gateway SPEC §8; Spec RFC 0017). They had said no gateway release served them.
- Record in this file that 0.35.0 was never published (#344).
- CI and release workflow actions move to actions/setup-python 7.1.0 and
  docker/login-action 4.7.0 (#345, #346). See the
  [release notes](docs/releases/v0.40.0.md).

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.39.0 - 2026-10-29

- Move the retained-column/1 leaf and the bundled Core `0.3.0` artifacts from the
  `v0.3.0-rc.2` candidate to the published Spec `v0.3.0` (source `27cb29bf`). The
  selector is now `retained-column/1@27cb29bf13e4a2d58d69fe19c7ebfeb762b014fc`, and
  the candidate selector refuses. CLI and MCP text no longer names "RC2". The reader
  page is [docs/dialect-retained-column.md](docs/dialect-retained-column.md). Schema and
  corpus digests are unchanged, and maturity remains `draft`.
- Add the `audit-formats` check (#327). It fingerprints every persisted audit line
  shape, including the declared evaluation disposition, against a format-status
  record whose released entries are append-only. Persisted lines are unchanged.
- Complete the milestone begun in `0.39.0-alpha.1` (MCP owner taxonomy and method
  skills, #329) and `0.39.0-alpha.2` (selected retained-column document validation).
  See the [release notes](docs/releases/v0.39.0.md) for the host-facing changes from
  alpha.2.

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.39.0-alpha.2 - 2026-10-27

- Install and select the official retained-column/1 leaf from Spec `v0.3.0-rc.2`
  with independently pinned provenance and admission-time inventory verification.
  The explicit CLI/MCP adapter selects the exact RC2 tuple, reports maturity `draft`
  and supports document validation/declared inventory coverage for Base/Extended.
  Generated retained values now admit up to 524288 UTF-8 bytes; asserted values
  remain bounded at 16000 in both profiles. Historical Draft fixtures remain pinned.
  See the [RC2 reader](https://github.com/Judgment-Pack/judgment-pack-runtime/blob/v0.39.0-alpha.2/docs/dialect-retained-column-rc2.md) and
  [release notes](docs/releases/v0.39.0-alpha.2.md).

Runtime's conformance claim is stated, in full and only, in
[CONFORMANCE.md](CONFORMANCE.md).

## 0.39.0-alpha.1 - 2026-10-25

This scoped prerelease publishes the Runtime metadata needed for Agent v0.11.0
integration (#329/#330). It does not complete the final v0.39.0 milestone.
Release preparation, review and artifact evidence are tracked in #331.

- Publish owner `operation` and `effect`, with applicable `checkKind` and
  `experimental` metadata, on every served MCP tool. Missing or invalid owner
  declarations refuse tool discovery. Standard MCP annotations derive from the
  actual effect; tool names, handlers, schemas and existing prompt text remain
  unchanged.
- Classify `experimental_evaluate` as `evaluate`/`act` because its capability can
  append audit records. A rehearsal or currently disabled audit does not weaken
  that declaration. Metadata grants no approval or execution authority; consumers
  must use their own exact approved call and continuation path.
- Expose six method skills through MCP resources: `author_pack`, `fix_pack`,
  `test_pack`, `present_pack`, `explain_disposition` and `author_graph`. Definitions
  use bounded, digest-addressed URIs and bind instruction bytes plus tool dependency
  taxonomy. Their profiles derive from the complete dependency set. Only exact
  currently served URIs resolve; old identities are not redirected after upgrades.
  Importers must verify the content and handle unresolved external prerequisites,
  rather than treating method text as tool authority.
- Preserve existing audit formats, project behavior, specification pins and
  conformance claims. Larger raw audit downloads/verification and staged inputs
  (#308), persisted-format fingerprints (#327), and release-CI reuse (#328) remain
  separate final-milestone work. Core 0.3.0 implementation support remains distinct
  from final Spec publication and any evaluator-conformance claim.

Pin this exact prerelease when testing the new integration. Its interfaces may
change before the final release. Existing release gates still verify signed tag
identity, immutable specification provenance, native archives, checksums,
attestations and distribution artifacts. GitHub and OCI `latest` are not moved
for a prerelease. The existing MCP registry publication does include prereleases;
registry clients should pin a version because its newest-version ordering does
not distinguish prerelease maturity. See [releasing](docs/releasing.md) and
[ADR-0070](docs/adr/0070-publish-owner-taxonomy-and-method-skills.md).

## 0.38.0 - 2026-10-23

This Runtime minor release collects the changes since `v0.37.0`. Runtime
`0.38.0`, Spec Core `0.3.0`, and the unreleased Draft RFC 0027/0028 proposals are
separate versions and contracts. Runtime's conformance claim and its exact scope
remain stated, in full and only, in [CONFORMANCE.md](CONFORMANCE.md). Explicit
Core `0.3.0` implementation support adds no evaluator-conformance claim for it.

- Add explicit Core `0.3.0` base-profile validation and evaluation from immutable
  Spec commit `65c7cf5598a0f0fc532c80a9e2215090951104ce` (#311, ADR-0063).
  That pin is not a published Core release tag. Discovery separates document
  versions from exact evaluator contracts and scopes `supportedProfiles` to
  Core `0.3.0`; `extended` is refused as `profile-unsupported`.
  Pack-aware operations select the exact pack contract; standalone authoring
  accepts explicit `spec_version` and retains the `0.2.0-draft` default.
  Routed handoffs preserve route presence, declaration order, duplicate targets
  and exact names. Matrix carriers stay at versions `1`–`3`; mixed-version
  project walks, compositions and comparisons refuse. Singular target assertions
  do not select a first route from routed results. New-contract matrix and graph
  reports have bounded whole-report refusal rather than truncated dispositions.
- Resolve conformance-manifest references only against registered pinned offline
  resources. Check optional advisory assertions separately from normative rows;
  unsupported or empty-check suites cannot silently succeed without a check.
- Correct ordinary Core `format: "uri"` across supported document versions,
  CLI/MCP and evaluator admission (#297/#312, ADR-0064). Raw brackets in paths,
  queries and fragments are refused; percent-encoded reg-names and IPvFuture
  (`v` or `V`) are accepted under complete ASCII RFC 3986 component grammar.
  Generic port syntax and exact source bytes are preserved. Official Policy
  shares the corrected parser; prototype Policy `0.0.2` and retained consumers
  preserve their historical assertion. Revalidate original bytes when updating
  Runtime pins: this deliberately changes acceptance. No artifact identity,
  historical record, canonical identity or Job is migrated.
- Add recommended Core `0.3.0` `JPS-RULES-OVERLAP` advice to semantic CLI/MCP
  validation (#304/#315, ADR-0066), with bounded exact regions or witnesses, rule
  identities and exclusive rewrites. Plain validation remains valid; strict
  conformance runs reject exact overlap while preserving normative document
  status. Cross-path uncertainty stays a warning. Optional frozen advisory
  expectations have explicit coverage and bounded complete-diagnostic output.
  Witnesses and full-pack replacements obey carrier limits;
  `rewriteUnavailable` identifies replacements that cannot be supplied within
  those limits, and unsupported witnesses do not establish exactness.
- Add `experimental_check_fact_types` and optional exact `pack` text to
  `experimental_validate_test_matrix` (#310, ADR-0062). Bounded static comparison
  advice identifies pointers, operators and JSON types without copying fact
  values, evaluating outcomes or requiring expectations. Matrix-only calls retain
  their existing shape; unavailable checks are explicit and do not reject rows.
- Add CLI `experimental analyze-pack PACK --domain DOMAIN` and MCP
  `experimental_analyze_pack` (#314/#318, ADR-0068). These read-only rehearsals
  evaluate actual Core `0.3.0` base inputs for optional Draft RFC 0027 agreement,
  redundancy, coverage, reachability, exception and unknown-blocking advice.
  Exact pack/domain digests bind the supplied bytes; universal findings cover
  only the declared finite domain. Domains contain 1–64 complete facts/evidence
  inputs; domain and report each have a 1 MiB ceiling. Analyzer limits include
  256 rules, 256 exceptions, 256-character source IDs, 100000 work units and 256
  finding slots; evaluator work has a separate limit. Incomplete reports say
  `complete:false` and exit 0; unavailable analysis returns no report and exits 1.
  JSON stays compact even with `--pretty`. Reports authorize no rule deletion,
  write no audit record and introduce no strict-validation or publication gate.
  The Draft report contract is not adoption of RFC 0027 or a later Core version.
- Retain every actual contributing rule or compatible forcing exception in
  optional `contributors: [{kind, id}]` metadata on evaluation JSON, graph nodes
  and audit evaluation records (#305/#316, ADR-0067), aligned with the unreleased
  Draft RFC 0028 proposal. Sort exact typed IDs canonically; omit the member for
  fallback and non-outcome results. Dispositions, resolution and trace order
  retain their contracts. Historical audit bytes are unchanged; absence on an
  older record means unavailable attribution. Graph headlines and composite
  records supply no aggregate attribution. Added bytes count toward existing
  report limits, so near-limit graph reports can refuse earlier. Workflow
  consumers must enforce their own envelope limits; this does not implement
  workflow execution version 3 or adopt RFC 0028.
- Add experimental MCP `experimental_list_audit`,
  `experimental_list_audit_history` and `experimental_verify_audit` (#308/#313,
  ADR-0065). Raw exports preserve exact evaluations/signatures/stamps bytes and
  structured history lines across pages. Intermediate pages are provisional;
  fixed-prefix completion excludes appends and refuses replacement, truncation
  or mutation. Server-selected definition history provides newest-first 50-record
  selection with typed Unicode and unread/next semantics, transporting a bounded
  JSON projection without client JSONL parsing. Verification uses the CLI verifier
  and checkpoint parser, with supplied `expect`, `require_checkpoint_through` and
  exact `trail_base64`. Configured-project authority remains required; no caller
  host paths, repair, writes, keys or network verification inputs are exposed.
  CLI commands and audit formats remain unchanged.
- Allow configured definition history above 64 MiB, up to the exact JSON integer
  source/address ceiling of 9007199254740990 bytes (#324, ADR-0069). Keep the 4 MiB
  backward read/recheck window, bounded projection, transport and shared session
  budgets. Completion transports that captured projection, not all source records;
  window rechecks do not promise an atomic snapshot against arbitrary writers.
  Raw export and configured verification retain 64 MiB source limits; supplied
  verification trails and expectations remain capped at 8 MiB and 1 MiB.
  Larger export/verification and staged-input contracts remain separate #308 work.
- Add a reproducible synthetic bulk-evaluation benchmark (#317), with handwritten
  outcome oracles, exact fixture hashes and machine/toolchain metadata. This is
  developer measurement, with no bulk Runtime API or performance guarantee.
  Expand authored regression coverage for URI refusal/escape handling, corpus
  path/provenance refusals, Unicode sanitization, decimal grammar/comparison
  boundaries and configured MCP admission (#319–#323).

Compatibility: additive evaluation metadata keeps machine-output and audit record
versions unchanged; consumers must tolerate unknown output members. Legacy
bundles/defaults and historical audit bytes remain. Core `0.3.0` clients must
select its contract deliberately and handle routed handoffs and bounded report
refusals. The URI acceptance correction requires deliberate Runtime pin updates
and revalidation. Go 1.24 remains the source floor; the existing Linux/macOS/Windows
amd64/arm64 release targets are unchanged.

Release preparation: final merged-source CI, required reviews, release provenance
checks, tagged platform archives, checksums, attestations, native smoke and
publication checks remain release gates. This entry does not assert that those
gates have completed or that an immutable release has been published.

## 0.37.0 - 2026-10-19

- Adopt the immutable official Policy draft `policy-v1.0.0-draft.1`, Spec commit
  `0799b37b74e35c4a86bfbf70f7bee80bdb7bbe94`, for existing explicit `1.0.0`
  CLI/MCP operations (#293, ADR-0061). Retain and verify the complete published
  archive, HTTPS schema identities, per-file provenance and all 124 corpus rows.
  The shared Go reader compares exact official results; the unchanged reference
  reader runs against the retained archive. The release gate verifies its
  independent manifest pin and inventory. Core pins, schema, numeric/URI behavior
  and all historical prototype/candidate vendor bytes remain unchanged.
- **Explicit 1.0.0 report migration:** maturity becomes `draft`; source revision,
  specification URL, capability exclusions and validation/check scope strings now
  identify the official draft. Existing `candidateCapabilities` and
  `candidateResult` names remain. The complete full-check valid result is
  `{"status":"valid","formatVersion":"1.0.0","maturity":"draft"}`; finite
  refusal objects and narrower-operation scopes remain. Strict consumers must
  update their immutable Runtime/Spec pins and exact metadata expectations.
  Derived editing schemas get release-specific Runtime URNs and a `sourceId`
  identifying the official HTTPS schema. Default discovery and prototype reports
  remain byte compatible. Historical candidate reports retain their old pin and
  proposed maturity; no artifact bytes, approval, Job or live authority migrate.

This requires a minor release under the 0.x policy. Existing command/tool names,
output/contract versions, exit classes, private 24 MiB material JSON and 16 MiB MCP
ceilings remain. The host surface stays experimental with false full-document-
conformance and authority capabilities. Draft support establishes no stable
maturity or independently authored interoperability; Runtime's conformance claim
remains solely in `CONFORMANCE.md`. No full Core semantics, evaluation, acquisition,
publication or governing-authority determination is added.
The existing Linux/macOS/Windows amd64/arm64 platform targets are unchanged.

Release preparation: required repository CI, the final merged source pin, tagged
platform archives, checksums, attestations, native smoke and publication checks
remain release gates. This prepared entry does not assert that those gates have
completed. The held `v0.35.0` tag/draft remains unchanged.

## 0.36.0 - 2026-10-19

This release is cumulative from the last published Runtime, `v0.34.0`. It includes
the offline Policy additions recorded under `0.35.0` below and the later explicit
contract candidate (#296, ADR-0060). The `v0.35.0` draft at
`515724946fe83e7db800b4281e74d5daf06524fa` remains held and unpublished; its tag
is not moved or reused for this release.

- Add experimental offline Policy prototype `0.0.2` tools for `policy` and
  `governing-adoption`: CLI `experimental policy
  contract|init|schema|canonicalize|digest|validate|check` and seven experimental
  MCP equivalents. They check supplied document forms, exact retained-material
  closure, raw/canonical identity, section anchors and structural Pack references,
  with bounded inputs and pinned provenance (ADR-0059). Starter templates retain
  missing-material warnings. No acquisition, implicit project reads, evaluation,
  publication, approval or current governing-authority determination is performed;
  full Core semantic validation is outside these checks.
- Add the separately pinned, **unadopted, proposed-draft** Policy contract
  candidate `formatVersion: "1.0.0"`. Explicit `contract --all-formats` discovers
  both formats; `--format-version 1.0.0` selects the candidate contract, templates
  and schemas. Supplied documents dispatch by their exact selector. The default
  contract and prototype reports retain their existing shape; no document is
  silently migrated. Artifact `version` is separate from `formatVersion`.
- Candidate reports identify their own provenance and capabilities. A full
  candidate `check` alone supplies the portable `candidateResult` valid/refused
  object; encoding and document-only checks do not claim retained-material
  validity. Candidate checks preserve original Pack and retained-material bytes,
  ordered refusal phases and candidate-specific URI assertions. The shared Go
  harness agrees with all 124 pinned portable result objects; this is same-vendor
  evidence, not independently authored interoperability evidence. Existing 24 MiB
  material-transport and 16 MiB MCP request-line ceilings still apply.
- Refuse duplicate MCP argument names without echoing arbitrary rejected names,
  across the shared transport guard. Known names remain actionable and spelling
  remains exact. Prototype Policy schema findings return a stable sorted unique
  first 100, mark partial reports with `diagnosticsTruncated`, and bound material
  length literals before schema numeric conversion.

RFC 0023 remains **Review and unadopted**. Neither the prototype nor the candidate
is a stable Policy format or normative conformance class. Runtime's complete
conformance claim remains solely in `CONFORMANCE.md`. These offline tools confer
no execution permission. Runner's separate experimental
`local-admin-manual-pack/1` host profile requires explicit enrollment and fresh
anchored authority admission; published Desk still pins Runtime `v0.34.0` and
Runner `v0.23.0`, so coordinated companion adoption remains pending.

Source validation: Runtime main CI
[39165392059](https://github.com/Judgment-Pack/judgment-pack-runtime/actions/runs/39165392059)
passed at `0554c43d2bea08e06b9a1e7be39834494ee29d5e`, whose tree equals the
`55a23b884f0ce67fe6a9141b04e081a518fd5d61` source used in the combined manual
acceptance. Tagged archives, checksums, attestations, native archive smoke and
publication checks for `v0.36.0` remain release gates; this documentation-only
preparation does not establish them.

## 0.35.0 - 2026-10-18

Never published. Its draft release was retired on 2026-10-30, and the tag `v0.35.0` is kept as history.
Everything below first shipped in 0.36.0 and is in every later release.

- Add experimental offline Policy prototype `0.0.2` tooling for `policy` and
  `governing-adoption`: CLI `experimental policy contract|init|schema|canonicalize|digest|validate|check`
  and seven explicitly experimental MCP tools share exact document and supplied
  retained-material checks, canonical/raw identity, limits and pinned provenance
  (ADR-0059). Starter templates retain missing-material warnings; checks perform
  no full Core semantic validation, evaluation, acquisition, publication, approval
  or governing-adoption authority determination. RFC 0023 remains Draft and
  nonnormative; no Policy standard-conformance claim is made.
  The runtime's conformance claim is stated, in full and only, in `CONFORMANCE.md`.

- Refuse duplicate MCP argument names without echoing arbitrary rejected names;
  known names remain actionable and case checks still require exact spelling.
  This applies at the shared transport guard for every tool, with the existing
  16 MiB request-line bound unchanged. Policy schema findings select a stable
  sorted unique first 100 and mark partial reports with `diagnosticsTruncated`;
  material length literals are bounded before schema numeric conversion.

## 0.34.0 - 2026-10-17

- Named Dialect artifact formats (`formatVersion` `"2.0.0"` or `"3.0.0"`, an opaque `id`
  and an artifact `version`, per the specification's RFC 0021) are read and written by the
  offline dialect tools, the schemas, the inventory checks, the CLI and the MCP tools, with
  format, identity and artifact version kept distinct; integer documents and their canonical
  identities are unchanged; nothing is bound or executed (#288, ADR-0057).

- Version-3 research sources are validated offline through the shared authoring tools:
  requested field types, question parameters, capability and profile declarations and
  reconciliation reads; acquisition, binding verification and preparation stay the Runner's
  and the Gateway's (#289, ADR-0058).

- A citation's `sessionId` is read as any JSON string, the empty string included, of at most
  1024 bytes in UTF-8, as the dialect companion's §5.2 reads a receipt's, instead of the
  gateway's flat token of 1 to 128 characters; one longer than the bound, or not a string,
  or not well-formed Unicode, is refused by name (`JPS-INVOCATION-CITES`). It is recorded
  exactly as given, and the record of a citation that was admitted before is byte for byte
  what it was (runtime #290, ADR-0033). The runtime's conformance claim remains stated only
  in `CONFORMANCE.md`.

## 0.33.0 - 2026-10-16

- The release workflow publishes the draft by id after comparing its assets by the
  digests the releases API reports, and re-reads the published digests after
  publication, telling an observed mismatch from a read that could not complete by
  name (#280, closes #277). This release is the first run of that step.

- Share the exact artifact version options a client needs through the CLI and MCP,
  computed once from the same arithmetic (#281, ADR-0055).

- Validate supported version-3 dialect declarations through the shared authoring
  tools (#285, ADR-0056).

- Add offline dialect `schema`, `reference` and `check --pack` operations with
  equivalent MCP tools (#275, ADR-0054). Serve a pinned reference and a labelled
  Runtime-derived version-2 editing schema; compare declared mapping targets with
  the existing pack inventory, reporting partial and acknowledged coverage.
  This does not check actual types, source execution or preparations. The
  runtime’s conformance claim remains stated only in `CONFORMANCE.md`.

- Add `dialect validate` and `dialect_validate` for version-2 document forms,
  internal references and limits (#275, ADR-0053). Reports distinguish a document
  check from profile/pack compatibility and preparation verification; version 3
  remains encoding-only. The runtime’s conformance claim is stated only in
  `CONFORMANCE.md`.

- Add offline `dialect contract`, `init`, `canonicalize` and `digest` commands,
  with matching MCP tools, pinned draft provenance and explicit encoding-only
  scope (#275, ADR-0052). These encoding operations do not validate a document
  or verify a preparation.
  Existing commands, documents and evaluation behavior remain unchanged.
  The runtime’s conformance claim is stated only in `CONFORMANCE.md`.

## 0.32.0 - 2026-10-12

- **Citations are refused where no trail is kept, as a binding is** (#266, ADR-0051).
  `experimental evaluate --cites`, `experimental graph evaluate --cites` and the MCP
  `experimental_evaluate` tool's `cites` argument, given in a project whose configuration declares
  no audit directory, were held to their shape, accepted and recorded nowhere, with exit 0 and
  nothing in the payload to say so. They are now refused once the configuration is read and before
  the facts, the evidence, a graph's inputs or a node's pack are read or anything is evaluated,
  where a binding is refused in that case (a pack named by id is resolved first, and the graph verb
  reads its graph document first, as before; without a configuration, a pack given by path or
  inline is refused the same way, and a pack named by id or a graph is refused for the missing
  configuration, as before):
  `JPS-INVOCATION-CITES` (exit 3, or a tool error), with a sentence that repeats nothing of the
  citations, and nothing is written. An empty array cites nothing and is not refused, and a
  rehearsal with citations still runs and records nothing. A project that keeps a trail is
  unchanged, and its records are byte for byte what they were. ADR-0051 supersedes ADR-0033's
  "where it lands" determination in that one respect. A Runner that passes citations for a
  prepared run of a release whose configuration keeps no trail is refused from this version on
  (runner #68 decides the Runner's rule before its pin moves). What this runtime conforms to is
  stated in `CONFORMANCE.md`, unchanged.

## 0.31.0 - 2026-10-12

- **`audit verify` reports the incomplete last line's bytes and digest as a member** (#260). When
  the trail ends in bytes after its last newline, the JSON report carries `incompleteLastLine:
  {line, bytes, digest}`, computed over exactly the bytes verify already hashed, and the human
  report names the same count and digest, so a caller passes them straight to `audit repair
  --damaged-bytes` and `--damaged-digest` instead of parsing the finding's prose and hashing the
  bytes itself. The member is absent when the last line is complete, the finding's `detail` is
  unchanged, and an added output member does not move `outputVersion` (VERSIONING.md).

- **Release process: the tag workflow now enforces GitHub Release Immutability** (#254). Before
  drafting it requires the latest published release to report `immutable: true` (the setting itself
  is not readable to the workflow token), failing closed on an error or a missing field, and the
  publish job fails if the new release does not report `immutable: true`. No runtime behaviour
  change and no change to the claim stated in CONFORMANCE.md.

- **A caller's binding digest on the evaluation record** (#263, ADR-0050, for
  Judgment-Pack/judgment-pack-runner#55). `experimental evaluate --binding <file>`, and the MCP
  `experimental_evaluate` tool's optional `binding` argument, take exactly `{"kind": "<scheme>",
  "digest": "sha256:<64 lowercase hex>"}`, `kind` being 1 to 128 characters of `a-z`, `0-9`, `.`,
  `_`, `/` and `-`: a companion's commitment to material of its own that the runtime never sees. The
  record carries it as given, as `binding` beside `cites`, compact with `kind` first, so the chain
  and the record signature cover it like any other member. The runtime records it and does not
  interpret it: it never verifies or recomputes the digest, and the evaluation and the disposition
  do not depend on it; the companion's own verifier checks its value. A document of another shape,
  one over 1 KiB, or a binding given with `--rehearsal` (or `"rehearsal": true`) or in a project
  whose configuration declares no audit directory, either of which would record nothing, is
  refused before anything is evaluated, `JPS-INVOCATION-BINDING` (exit 3, or a tool
  error), with a sentence that repeats nothing of the document, and nothing is written. A record
  written without a binding is byte for byte what it was, and `recordVersion` stays `"1"`, since an
  added member does not move it (VERSIONING.md). `audit verify` reports a recorded binding not of
  that shape as `binding-malformed` at its line, in both formats: it fails the verification (exit 1)
  and, not being a check of the chain, moves no coverage. A well-formed binding is not mentioned.
  `experimental graph evaluate` takes no binding. What this runtime conforms to is stated in
  `CONFORMANCE.md`, unchanged.

## 0.30.0 - 2026-10-11

- **`spec test-conformance --strict` fails a case that reports a diagnostic its manifest entry does not
  expect** (#229). The failure names each stray diagnostic by code and instance path, in human and JSON
  output (`strayDiagnostics`, present only under `--strict`), and counts as a mismatch like any other.
  The default mode is unchanged; the corpus's single-defect rule is only checked under `--strict`.

- **A signing seed replaced at its path signs nothing when the expected public key is named** (#255,
  from Judgment-Pack/judgment-pack-runner#54). `JPACK_SIGNING_PUBLIC_KEY`, or the audit member's new
  `signingPublicKey` under configVersion `"7"` (the environment variable, read exactly as set,
  taking precedence as `JPACK_SIGNING_KEY` does over `signingKey`), names the public key the seed
  must have, as 64 lowercase hexadecimal characters. Each time records are about to be signed, a
  seed whose public key is another is refused, and an expected key of any other form, in either
  place, is refused as a key before any seed is read, its value never printed. The decision is still
  recorded, unsigned, and `audit verify` counts it unsigned; `packs validate` gives the reason
  without naming the path or either key. Configurations under `"1"` to `"6"` read as before, and the
  sidecar's format and `audit verify`'s report are unchanged. What this runtime conforms to is stated in
  `CONFORMANCE.md`, unchanged.

- **`audit stamp` refuses redirects** (#231). A 3xx answer from the time-stamping authority is
  refused under JPS-AUDIT-STAMP-REDIRECT, naming the status and never the `Location`; nothing is
  stamped or written, so the checkpoint's digest goes only to the authority the configuration
  names. A proxy from the environment still carries the request, which is the operator's choice.

- **`audit repair` can be bound to the damaged bytes its caller showed** (#230).
  `--damaged-bytes <n>` and `--damaged-digest sha256:<hex>`, given together, name the bytes after the
  trail's last newline by their length and SHA-256. Under the writer's lock, immediately before the
  write, damaged bytes that are not exactly those (another writer appended to them after the
  caller's check or finished the line, or they are fewer or others, or the trail was emptied or
  moved aside) are refused with `JPS-AUDIT-REPAIR-TAIL-CHANGED`, exit 1: nothing is written or
  created, and the message names the length and digest found. Damage grown past the line bound is
  still refused as too long first, which after a bound request also means the end changed. One
  flag without the other, a count that is not a whole number from 1, or a digest not of the
  `sha256:` and 64 lowercase hexadecimal form is `JPS-INVOCATION-AUDIT-DAMAGED`, exit 3, before
  anything is opened. A repair, bound or not, no longer creates an empty trail when the trail is
  moved aside or removed while it waits for the lock: it refuses, `JPS-AUDIT-TRAIL-READ` when
  unbound. Otherwise, without the flags the repair is unchanged. The conformance claim in
  CONFORMANCE.md is unchanged.

- **`audit stamp` refuses a trail moved while its checkpoint is being stamped** (#242).
  Whether a checkpoint is stamped already is read without opening the stamps file for writing, so a
  re-run on a read-only stamps file still answers `already-stamped`. When the authority is to be
  asked, the stamps handle is retained across the request, and just before the append, under the
  stamps lock, the trail at the path must be the file that was read, no shorter than it was, and
  still hold the checkpoint's record at its sequence; otherwise `JPS-AUDIT-STAMP-TRAIL-MOVED`
  discards the token without writing, a trail truncated in place and written again among them. A
  trail that could not be checked is `JPS-AUDIT-STAMP-TRAIL-UNCHECKED`. A stamps file moved,
  removed, linked elsewhere or truncated during the request is `JPS-AUDIT-STAMPS-MOVED`, and the
  token is discarded without writing. The stamps lock and 64 MiB bound are unchanged; opening an
  absent stamps file to ask the authority now creates an empty file even if the authority fails.
  The conformance claim in CONFORMANCE.md is unchanged.

## 0.29.0 - 2026-10-10

- **Graph evaluations identify the exact loaded revisions** (#251). Experimental graph
  answers include `graphSha256`, `configSha256`, and `nodes[].packSha256`, computed
  from the bytes already loaded for evaluation. Repeated uses of one pack identify
  each read separately. Clients can distinguish a retained result from changed
  project files. These digests establish neither an atomic snapshot nor reviewed
  status, correct policy or facts, authorization, or graph conformance. Rehearsals
  remain outside the decision audit trail.

- **An audit stamp write failure describes its retry accurately** (#237). The trail and its
  decisions remain unchanged, and asking again stamps the checkpoint at the trail's head at that
  time, which may be newer if another evaluation appended a record after the failed write. The
  conformance claim in CONFORMANCE.md is unchanged.

- **Scope the runtime's no-fetch limit to evaluation and input acquisition** (#238). CONFORMANCE.md
  and the README name requested time-stamping, when the runtime requests and receives a
  time-stamping authority's token, as the sole exception. No runtime behavior changes.

- Add regression coverage for audit snapshot acquisition, stamp-file truncation, direct evidence
  beyond a chain break, byte-preserving rotation and repair hand-overs, refusal and rehearsal
  immutability, and caller-owned custody recovery after a trail is moved (#236). No evaluation
  changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.

## 0.28.0 - 2026-10-09

- **The audit report says what it establishes after an uncovered suffix or a chain break** (#240,
  closes #234 and #235, from the cross-vendor audit #239). The consistency sentence stops at the last
  chained record and names an uncovered suffix as outside it; a file with no chained line says so
  instead of implying a chain; after a chain break the signature and stamp sentences distinguish a
  record whose own signature or stamp was checked from an uninterrupted prefix, and the caveat names
  the last chained line. The human headline and the JSON `scope` follow the same rule. No
  verification result, count or exit code changes; `audit verify --help`, the README, the user guide,
  the configuration schema's `audit.chain` description and CONFORMANCE.md use the same words.

- **Audit snapshots and stamp bounds fail closed with actionable diagnostics.** `audit verify`,
  `audit checkpoint` and `audit stamp` open the trail and requested signature and stamp companions
  under one shared trail lock, identity-check their names there, and read the sizes captured by that
  acquisition. Missing and non-regular inputs again name their paths, and a new project's absent
  trail again says that no record has been written.
  - A stamps file over 64 MiB makes verification fail with `stamp-file-too-large`; it is not read.
    `audit stamp` uses `JPS-AUDIT-STAMPS-TOO-LARGE` for an oversized file and refuses before asking
    the authority whenever fewer than 2 MiB remain, because a maximum-size stamp line would not fit.
    Move a full file aside and keep it, then run `audit stamp` again to start a new one.
  - An earlier release could write a stamps file past 64 MiB. On upgrade that makes the trail
    invalid until the oversized stamps file is moved aside; keep it as evidence rather than
    truncating or rewriting it. A lost authority reply is recovered by running `audit stamp` again
    only while the stamps file still has room.

- **`audit verify` reads a checkpoint witness's statements** (gateway ADR-0013, PR 4 of 6;
  Judgment-Pack/judgment-pack-gateway#199). A witness is a gateway run by a party other than the
  trail's operator that signs the checkpoints handed to it, chains its statements per trail and
  serves them by trail identity (the gateway's SPEC.md §8). No gateway release serves them yet, and
  the runtime fetches nothing: the reader brings the statements, the head and the keys.
  - New flags: `--witness-key <file>`, a witness's public key obtained out of band, repeatable, at
    most 16, each held to the public-key rule before anything is read; `--witness <file>`,
    statements one per line as the witness serves them, repeatable; `--witness-head <file>`, the
    head the reader fetched; `--witness-resume <file>` and `--witness-save <file>`, below; and
    `--require-countersigned-through <sequence>`. Every other witness flag needs `--witness-key`
    (`JPS-INVOCATION-AUDIT-WITNESS`, exit 3).
  - The statements are one set. Each is checked once, by its form (`witness-malformed`), its
    Ed25519 signature over `judgment-pack-gateway/witness/1:` and its canonical form without the
    signature, under the key its `keyId` names and by the record signatures' equation
    (`witness-signature-invalid`), and its trail, the identity the trail's chained records carry
    (`witness-trail-mismatch`). Two that verify at one index and differ are
    `witness-equivocation`. The chain is read from index 0, never late, contiguous and linked, with
    checkpoint sequences increasing, conflicts at or below the latest checkpoint and a retirement
    last (`witness-chain-broken`); a head more than one index past the statements is
    `witness-head-unreached`. A reading with a head is current, without one historical. A witness
    finding is about no line of the trail, and its `line` is 0.
  - The checkpoint of every checkpoint statement that verifies is held to the trail as `--expect`'s
    are, with the same four findings; conflict and retirement statements are never held or
    credited. A chain with any witness finding is credited nothing;
    otherwise its checkpoints join the held ones for `checkpointed`, `witnessed` and
    `--require-checkpoint-through`, and the payload's `held` stays the holder's own. The coverage
    gains `countersigned`: `not-checked` without `--witness-key`, `failed` on a witness finding,
    otherwise `through` the highest credited checkpoint that matched with no failed check at or
    before it, or `none`. `--require-countersigned-through` fails, `countersigned-coverage-missing`,
    exit 1. The payload gains `witness` (statement lines read, statements checked, keys supplied,
    where the reading began and ended, the latest checkpoint statement, the conflicts' sequences,
    whether the chain is retired, and whether a continuation was saved) and
    `requiredCountersigned`. Additive output; `outputVersion` stays `"2"`.
  - A verification with no finding at all, given `--witness-save`, saves a continuation,
    `{"continuationVersion":"1","last":…,"latestCheckpoint":…}`, through a file renamed into
    place. `--witness-resume` reads on from one: its two statements are checked again, the chain
    continues at the index after its last, and its checkpoint is held against the trail again. A
    statement at or below its last index supplied is refused, a head below it is
    `witness-head-behind`, and a continuation out of shape is `witness-malformed`. A step that fails
    saves nothing. `--witness-save` refuses a destination that is a file the verification reads,
    other than the continuation `--witness-resume` read, by the identity of the file read, so
    another spelling, a symbolic link or a hard link is refused too; and anything already there that
    is not a regular file holding a continuation. With a finding the report is what it would be
    without `--witness-save`, exit 1, the refusal noted in the witness section's `saveRefused`;
    with none the refusal is the answer (`JPS-INVOCATION-AUDIT-WITNESS-SAVE`, exit 3). The directory
    is opened once and the continuation renamed into place in it, through the directory opened from
    Go 1.25 on and by its path, after checking it still names that directory, with Go 1.24; a change
    of the destination's name by another process between its last check and the rename is not
    detected.
  - Over 16 keys, 64 MiB of witness files, or 110,000 statements, a continuation's two counted and
    lines counted as the files are split, the reading is refused before any statement is checked
    (`JPS-AUDIT-WITNESS-REFUSED`, exit 3, with `keys-over-bound`, `bytes-over-bound`,
    `statements-over-bound` or `statement-before-continuation`); a key the rule refuses is
    `JPS-AUDIT-WITNESS-KEY-INVALID`, exit 3, with `key-not-canonical`, `key-small-order` or
    `key-not-on-curve`. A file that cannot be read is `JPS-AUDIT-WITNESS-READ` or
    `JPS-AUDIT-WITNESS-KEY-READ`, and a continuation that cannot be saved `JPS-AUDIT-WITNESS-SAVE`,
    exit 4.
  - The report states the record's fixed sentences, among them "Lines 1 to N are the lines that
    existed when a witness under a key supplied signed its statement for checkpoint N, which it
    states it did at T, if that witness is independent of the trail's operator.", and two of this
    runtime's: "That any line is covered by a statement of a witness under a key supplied: no
    statement that was read is credited with one." and, for conflict statements, "Which of two
    records is the trail's at the sequence of each of the N conflict statement(s) read, the first
    at sequence S: …". A report without `--witness-key` keeps every sentence it had.
  - The gateway's 54 witness vectors (`corpus/witness/` at `c916ee9`) are copied into the tests
    with a lock of their digests, and every one reads as it states. The guide's "Reading a
    witness's statements" states the rules.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.

## 0.27.1 - 2026-10-05

- **Every `audit verify` report says the trail is silent about refused and rehearsed evaluations**
  (ADR-0048; #224). A change to the report's text, and to no check or exit code.
  - The `doesNotEstablish` list now ends, whatever was supplied (`--expect`, `--public-key`,
    `--tsa-roots`) and whatever was found, with one more fixed sentence: "Whether any evaluation was
    refused at the gate, rehearsed, or failed before a disposition: the trail records decisions, not
    attempts, so its silence is not evidence that none were (ADR-0048)."
  - Before, a report with a held checkpoint, the one a counterparty reads, said nothing about
    evaluations never written to the trail. No other sentence changes, and `outputVersion` stays
    `"2"`; a reader that shows the sentences verbatim, as Desk does, shows one more.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.

## 0.27.0 - 2026-10-05

- **A signing key kept where another user could remove or replace it is refused** (ADR-0047 §2b;
  #221). A security posture change: a key placement that signed before may now be refused.
  - Every directory on a signing key's path, from the root to the key's own, must be owned by root
    or by the user the runtime runs as, and writable by neither its group nor others unless its
    sticky bit is set. Before, only the key file's owner and mode were read, so a key in a 0777
    directory, or under one, signed: whoever else could write that directory could remove or rename
    the key, and signing stopped while `packs validate` had reported `passed`. Root's ownership
    excuses no writable mode, and group membership is not read. The sticky bit excuses a directory,
    the key's own included: nobody else can then remove or rename a key they do not own, so a key
    in a private directory under `/tmp` still signs. The key file's own rules are unchanged.
  - A refused key signs nothing and fails no decision, as any refused key: records are written
    unsigned, and `packs validate` fails the `audit-signing-key` check with one of two new reasons,
    which name the directory: "the directory `<dir>` on the signing key's path can be written by its
    group or by other users (mode `0777`) and has no sticky bit, so another user could remove or
    replace the key; chmod go-w `<dir>` fixes it", or "the directory `<dir>` on the signing key's
    path is owned by uid `N`, neither root nor the user this runtime runs as (uid `M`), so that user
    could remove or replace the key". The check's name and the frame of its detail are unchanged.
  - `jpack audit key public` and `jpack audit key rotate --next` refuse such a key with
    `JPS-AUDIT-KEY-REFUSED` and the same reasons. `jpack audit key generate` holds the directories
    it would write into first, and refuses with `JPS-AUDIT-KEY-REFUSED`, exit 1, writing nothing; it
    had no such refusal before. It now writes the seed relative to the key's directory as that walk
    holds it, rather than by its path, and removes the seed again if it is then not read back as a
    key by its path (`JPS-AUDIT-KEY-READ`, as before). The Go package gains
    `audit.ErrKeyDirectoryWritable`, `audit.ErrKeyDirectoryNotOwned`, `audit.WriteSeed` and
    `audit.ErrSeedNotReadBack`.
  - Migration: `packs validate` names the directory, and each refusal has its own fix. A directory
    its group or others can write: `chmod go-w <dir>`, which the reason names. A directory another
    user owns: give it to root or to the user the runtime runs as, which `chmod` does not do, or
    move the key. Every directory from the root is held, so moving the key into a private directory
    beneath a refused one does not restore signing; move it where every directory on its path is
    owned by root or that user and writable by nobody else unless sticky. The records written in
    between are unsigned, and the next signed record covers them through the chain.
  - Unchanged: Windows, where no key signs; the sidecar; `audit verify` and its findings. The rule
    holds the owners and modes as each key is opened. It does not see an access-control list the
    permission bits do not show, a mount, a change after the open, or root; and a hard link another
    user makes to the key, where the system allows it, still stops signing as a key with two names.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.

## 0.26.0 - 2026-10-03

- **The audit trail is chained over its exact bytes, on by default** (ADR-0047 §1; #206).
  - Each record this runtime appends to `evaluations.jsonl` also carries `trail` (the trail's
    identity, 128 random bits in hex, fixed when chaining starts), `sequence` (its line number in the
    file, from 1) and `previous` (the SHA-256 of the exact bytes of the line before it, without its
    newline, in the `sha256:` form). They follow `recordVersion`; the record is otherwise byte for
    byte what it was, and `&`, `<` and `>` are still written as they are. Additive, so
    `recordVersion` stays `"1"`. Runner's `verify-run` (v0.4.0) and Gateway's `readRuntimeRecord`
    (v0.8.1) read records by exact member names and accept them.
  - No existing line is rewritten. The first chained record after lines that are not chained commits
    to all of them at once: its `previous` is the SHA-256 of the whole file before it (the SHA-256 of
    the empty string for a new trail), and its `sequence` continues the line count. A chain started
    again after unchained lines keeps the identity it had.
  - The writer holds an exclusive, cooperative lock on the trail file while it reads the last line,
    numbers every record it writes (a graph run's node records, then its composite, the composite
    last as before), writes, and syncs the file and then its directory, on every append. The digest
    of the line before is taken over the bytes read from the file, never over a re-encoding. A line
    is recognised as chained by its JSON members, the same way when the chain is continued and when
    it starts again.
  - The writer refuses to append, `JPS-AUDIT-WRITE` with exit 4 and a message saying why, and leaves
    the trail as it was:
    - after a last line with no newline, a write that did not complete;
    - when a line it must read to continue the chain is longer than 128 MiB, rather than taking that
      line for unchained; and it writes no line that long itself, refusing such a record instead;
    - when the lock cannot be taken for a reason that may pass, such as the system running out of
      lock records.

    Only where the platform or file system offers no lock at all is the record written unchained. A
    failure to sync the file or its directory, or to open the directory, is reported as a failed
    append; the bytes are written by then and stay.
  - It is on in every project that keeps a trail, under the configVersion it already declares.
    `jpack.json` may turn it off with `"audit": {"dir": "...", "chain": false}` under the new
    configVersion `"6"`, and then records are written exactly as before, without the lock or a read.
    The schema's `$id` is now `urn:judgmentpack:runtime:jpack-config:6`. Configurations under `"1"`
    to `"5"` read as before; `chain` under `"5"` or earlier is refused, and the refusal names `"6"`.
  - The links show whether the lines are consistent with one another, not that the history is
    authentic: an edit to any line but the last breaks a link, but the last line can be edited, and
    a trail cut short or rewritten from any line on with its links recomputed, without breaking
    one. Only a commitment held outside the operator's reach, covering those lines, tells them
    apart; `jpack audit` below checks the links and hands such a commitment over.
  - A file the trail writer creates is now opened to append, so a second writer that appends to it
    first is not written over.
  - No evaluation changes, and no payload changes. What this runtime conforms to is stated in
    `CONFORMANCE.md`, unchanged.
- **`jpack audit verify`, `audit checkpoint` and `audit repair`** (ADR-0047 §1; #207).
  - `audit verify` reads the project's trail, or `--trail <file>`, over its exact bytes, and checks
    every `trail`, `sequence` and `previous` from the first chained record on, by the writer's own
    rules. It exits 1 on any failed check, each a named finding (`previous-mismatch`,
    `sequence-mismatch`, `trail-mismatch`, `incomplete-last-line`, `line-too-long`,
    `discontinuity-malformed`, `discontinuity-mismatch`, and the `checkpoint-*` findings), and 0
    otherwise. Its size is read under the writer's lock, shared, and the bytes before it without the
    lock, so it neither delays a writer nor sees half a write. The report gives the coverage (legacy
    prefix, chained, unchained, uncovered, damaged, signed, checkpointed) and,
    in fixed sentences, what the result establishes and what it does not. Without `--expect` it is
    the integrity of one supplied chain, and says that the last line, a suffix rewritten with its
    links recomputed, and a trail cut short are not detected.
  - `audit checkpoint` prints the checkpoint of the last chained record: one line,
    `{"checkpointVersion":"1","recordDigest":…,"sequence":…,"trail":…}`, in its RFC 8785 canonical
    form, whose `recordDigest` is the SHA-256 of the record's exact line bytes. It refuses a trail
    that fails a check. `audit verify --expect <checkpoint>` then fails a trail that is shorter, has
    another identity, or has another record at that sequence, and counts the lines up to it as
    checkpointed. Time-stamped checkpoints are #208.
  - `audit repair` starts a new segment after a write that did not complete. It removes and rewrites
    nothing: under the writer's lock it ends the damaged bytes with a newline, keeping them in place
    as a line of their own, and appends a discontinuity record naming that line, its length and its
    digest, which links over it to what a record in its place would have followed. The writer then
    chains after it, and `verify` reports the trail as segments (`"status": "segmented"`, exit 0),
    never as intact across the break. It refuses when the last line is complete, for a project whose
    audit member says `"chain": false`, where no lock can be taken, for damage over 128 MiB, and when
    the incomplete last line is itself a discontinuity record (`JPS-AUDIT-REPAIR-DISCONTINUITY`): a
    repair does not repair a repair. `verify` reports a discontinuity naming another discontinuity,
    or a line over 128 MiB, as malformed and excuses nothing, so no discontinuity's decision can be
    undone and an over-bound line is never excused.
  - A report lists the first 100 findings, discontinuities and segments, and counts them all
    (`findingsTotal`, `discontinuitiesTotal`, `segmentsTotal`).
  - The discontinuity record is a third kind of line, `"kind": "discontinuity"`, with no pack, inputs
    or disposition; `recordVersion` stays `"1"`, as it did when the graph composite, which has no pack
    or inputs, was added. Gateway's `readRuntimeRecord` (v0.8.1) refuses any kind but `evaluation`,
    and Runner's `verify-run` (v0.4.0) requires `evaluation` and never reads a repaired trail, so
    neither mistakes one for a decision.
  - No MCP tool: a verification an agent runs on its own server's trail shows nothing to someone who
    does not trust that server's operator, and repair writes.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.
- **Handing checkpoints to a holder, and requiring their coverage** (ADR-0047 §2a, C4; #208, part
  1).
  - `jpack audit checkpoint --since <sequence>` prints the checkpoint of every chained record after
    that sequence, one canonical line each, in sequence order, at most `--limit` (default 1000) of
    them; `--format json` lists them with `"more"`. A deliverer (Desk, a job, a hook) polls with the
    last sequence it handed over and gives each checkpoint to a holder the operator does not control.
    Nothing is written for it: recording a decision never waits for or depends on a hand-over, and
    the audit directory still holds only the trail. A checkpoint is a function of its record's
    bytes, so a retry hands over the same line. The runtime keeps no record of what was handed over,
    since the operator could rewrite one: the holder's copy is what counts.
  - `jpack audit verify --expect <file>` now takes a file of checkpoints, one per line, and may be
    given more than once. Every held checkpoint must match. The records up to the highest one that
    matched, with no failed check at or before it, are reported as witnessed, and the chained records
    after it as unwitnessed. `--require-checkpoint-through <sequence>` fails
    (`checkpoint-coverage-missing`, exit 1) while any record up to that sequence is unwitnessed.
  - The verification payload's `expect` member is replaced by `held` (`supplied`, `matched`,
    `failed`, `latest`, `status`) and `required`, and the coverage gains `witnessed`,
    `unwitnessed` and `stamped` (below). The `audit` commands have not been released, so nothing
    released changes.
  - A held checkpoint shows the records it covers are the ones that existed when it was handed over,
    to anyone who trusts the holder's copy, and nothing about later records, checkpoints the holder
    did not keep, or when.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.
- **Opt-in detached signatures, with key rotation** (ADR-0047 §2b; #209).
  - A project names an Ed25519 seed held outside the project: `"audit": {"dir": "...",
    "signingKey": "<absolute path>"}` under configVersion `"6"`, or the `JPACK_SIGNING_KEY`
    environment variable, which names the key instead when set. The variable is process-wide: once
    inherited, it signs every chained trail the process records for, under any configVersion,
    including projects that never named a key. `signingKey` under `"5"` or earlier is refused
    naming `"6"`, and with `"chain": false` it is refused. The seed is 64 hexadecimal characters, the
    form the gateway's `keygen` writes.
  - The key is checked as it is opened: its path is walked from the filesystem's root a directory
    at a time, each held open. It is refused, and signs nothing, when its path is relative or has a
    symbolic link anywhere in it, when a component changes between its look and its open, when any
    directory on its path is the project's directory (by device and inode), when it is not one
    regular file with one name, and when another user owns it or its group or others can read or
    write it. On Windows, and on any platform without unix ownership and modes, a key's privacy
    cannot be checked, so every key is refused there and records are unsigned. `packs validate`
    reports why, as the new `audit-signing-key` check on the configuration, which also fails a key
    that is not the key in force. No output carries key material: keys are named by `keyId`, the
    gateway's form.
  - After each chained record is written and synced, and still under the trail's lock, one line is
    appended to `signatures.jsonl` beside the trail, in its RFC 8785 canonical form:
    `{"keyId","kind":"record-signature","record","sequence","sidecarVersion":"1","signature","trail"}`,
    `record` being the SHA-256 of the record's exact line bytes, signed over
    `judgment-pack-runtime/record-signature/1:` and the canonical form of
    `{"record","sequence","trail"}`. The record line is not changed. Discontinuity records are signed
    like any chained record.
  - Signing never fails a decision. A signature that cannot be written, a refused key, and a key that
    is not the key in force all leave the record unsigned: pending, never failed. A sidecar line a
    failed write left without its newline decides nothing, and the writer ends it with `~` so it
    stays unreadable.
  - `jpack audit key generate <seed-file>` writes a new seed its owner alone can read and prints only
    its public key; `jpack audit key public <seed-file>` prints a key's public key; `jpack audit key
    rotate --next <seed-file>` appends a `key-rotation` line made with the key in force, naming the
    next key and the trail's last line. A writer signs only with the key in force, so the old key
    signs nothing from then on, and a key put in place without a rotation never starts.
  - `jpack audit verify --public-key <file>` reads the sidecar beside the trail, or `--signatures
    <file>`, in step with the trail, and checks every line. New findings: `signature-invalid`,
    `signature-record-mismatch`, `signature-no-record`, `rotation-invalid`, `signature-key-revoked`,
    `sidecar-out-of-order` and `signature-missing`. The coverage's `signed` is now `not-checked`
    without a key, and otherwise `through` the highest sequence whose own record carries a valid
    signature with no failed check of the chain at or before it, or `none`; it gains `signedRecords`
    and `unsignedRecords`, and the payload gains `signatures` (the sidecar as read) and
    `requiredSigned`. A record with no signature is unsigned, not a failure;
    `--require-signed-through <sequence>` fails, `signature-missing`, while the signatures do not
    reach that sequence. `--public-key` given more than once pins the keys a trail may rotate
    through, in order, and `--revoked <file>` names keys not to trust from a sequence on: revocation
    is the verifier's, out of band.
  - The guide states the sidecar's format and the verification rule in full, with a fixed test
    vector, for Gateway's `requireSignedRecord` and Runner to verify without reading this code.
  - A signature establishes nothing against the operator, who holds the key, and nothing after the
    key is copied or stolen; the report says both in fixed sentences, and the guide says what a
    holder of a rotated-away key can and cannot do.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.
- **Checkpoints stamped by an RFC 3161 time-stamping authority, as a configured option** (ADR-0047
  §2a, C2; #208, part 2).
  - `"audit": {"dir": "...", "timestampAuthority": "https://..."}` under configVersion `"6"` names
    the authority; `timestampAuthority` under `"5"` or earlier is refused naming `"6"`, and with
    `"chain": false` it is refused. Only http and https addresses are accepted.
  - `jpack audit stamp` (or `--tsa <address>`) reads and verifies the trail, refusing one that fails
    a check, and asks the authority to stamp the SHA-256 of the current checkpoint's canonical form,
    with a nonce and a request for its certificate. The reply must grant the request, stamp that
    digest, return the nonce, and carry a token whose signature holds; the token is then kept in
    `stamps.jsonl` beside the trail, one canonical line `{"checkpoint","stampVersion":"1","token"}`
    per stamp, under that file's own lock. It is idempotent by the checkpoint's digest: a checkpoint
    already stamped is not asked for again.
  - Nothing on the decision path contacts the authority. A decision is appended first, and stamped
    when a scheduler, Desk or a person runs `audit stamp`; the runtime keeps no schedule. A stamp
    that fails, unreachable, refused or not for the request, writes nothing and leaves the trail and
    every decision as they were (`JPS-AUDIT-STAMP-UNREACHABLE`, `-REJECTED`, `-INVALID`, exit 4).
    No message names the authority's address, which may carry credentials.
  - `jpack audit verify --tsa-roots <file>` checks every stamp against roots the verifier supplies.
    New findings: `stamp-malformed`, `stamp-signature-invalid`, `stamp-imprint-mismatch`,
    `stamp-untrusted` (no chain to a root at the token's own time, an expired certificate then
    among them), `stamp-usage-invalid` (not for time-stamping alone, by a critical extension),
    `stamp-policy-mismatch` (`--tsa-policy <oid>`), `stamp-revoked`, `stamp-checkpoint-mismatch` (a
    trusted stamp of a checkpoint the trail no longer holds: the trail was rewritten since) and
    `stamp-coverage-missing` (`--require-stamped-through <sequence>`). `--stamps <file>` names the
    stamps file.
  - Revocation is checked only against complete lists supplied with `--tsa-crls` (no delta, scoped
    or indirect list, no critical list extension, and no critical entry extension but the reason
    code, the one decoded and applied), issued by a certificate's issuer at or
    after the stamp's time and while the certificate was valid; a stamp no such list speaks for is
    reported as not checked, never as good, and nothing is fetched.
  - The coverage's `stamped` is now `not-checked` without roots, and otherwise `through` the highest
    sequence a trusted stamp covers with no failed check of the trail at or before it, or `none`. A
    stamp lends its time only to records the chain links to it, so neither the time reported nor
    the lag reaches past a failed check.
    The payload gains `stamps` (lines, unreadable, trusted, revocation checked and not checked, the
    time the stamped records existed by, and the lag between each covered record's `at` and the
    first trusted stamp covering it) and `requiredStamped`.
  - The token is parsed and verified by a new package written on `encoding/asn1` and `crypto/x509`,
    with no new dependency. It reads an exact subset of RFC 3161 and RFC 5652: SignedData version 3
    naming the signer's digest algorithm, one signer of the version its identifier takes, signed
    attributes binding the content type, the TSTInfo's digest and the signing certificate in every
    ESS binding present (with at most a signing time and an RFC 6211 algorithm protection beside
    them, each decoded), an accuracy a time span holds, and RSA PKCS #1 v1.5 or ECDSA over SHA-256,
    SHA-384 or SHA-512. What is read is held to DER, each structure being what its own DER encoding
    gives back byte for byte; what verification does not need is refused (unsigned attributes,
    embedded revocation data, unread signed attributes, algorithm parameters other than absent or
    NULL, ESS policies or a second ESS entry, anything beside a reply's status and token). Carried
    and not held to DER here: the certificates, as `crypto/x509` parses them; the issuer names
    compared byte for byte with the signing certificate's; and the TSTInfo's `tsa` name and
    non-critical extension values, never read. Tokens made by OpenSSL are checked in as test
    fixtures.
  - A stamp establishes that the checkpoint existed by the time the authority states, as that
    authority attests. It does not establish when a record was made (`at` stays the operator's
    word), anything against an authority that is not independent of the operator, or revocation
    status where it was not checked; the report says each in fixed sentences.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.
- **Record signatures: public keys that permit forgery are refused, and the reading rules a second
  implementation needs are stated** (ADR-0047 §2b; #216).
  - A public key is refused unless it is the canonical encoding of a point of the Ed25519 curve
    whose order does not divide 8. Under a key of small order, the all-zero key among them, Go's
    `crypto/ed25519` accepts a signature anyone can make without a private key, and it reads a y of
    2^255−19 or more, or an x of 0 with its sign bit set, as another point. The encoding is checked
    before anything reduces it. `audit verify --public-key` refuses such a key
    (`JPS-AUDIT-PUBLIC-KEY-INVALID`), `--revoked` refuses a revocation naming one
    (`JPS-AUDIT-REVOKED-INVALID`), and a rotation to one is `rotation-invalid` and hands nothing
    over, however it is signed. No key a seed derives is refused, so `audit key generate`, `public`
    and `rotate` are unchanged.
  - The guide's "Record signatures, exactly" now lists the eight keys of small order and fixes the
    signature check: RFC 8032's check without the cofactor and with a canonical scalar, as Go's
    `crypto/ed25519` verifies, never the cofactored check §5.1.7 also allows, with a vector only the
    cofactored check accepts. It states the reading rules: what a verifier holding one record and
    not its trail checks, taking T and S from the record's own members, and that this establishes
    only that a key in force by the sidecar's own order signed those bytes, not `audit verify`'s
    answer, which can differ either way where a line is damaged; that a rotation is anchored on the
    last undamaged chained line at or before it; that the first line for a sequence in order decides
    and a later one is out of order; that a rotation counts where it stands in the sidecar, and one
    that fails hands nothing on; that the 4096-byte bound does not count the newline; that an
    integer is spelled only as one (`3.0`, `3e0` and `03` are not); that names and strings are their
    decoded values; that a record copied out of its trail is checked with its sidecar's lines up to
    its own signature line; and that a reader trusting keys outright follows no rotation. Each is
    what `audit verify` already did. A test holds the one-record rule to `audit verify`, record by
    record, over sidecars reordered, cut, repeated, edited and forged and over trails with damaged
    lines, wherever the trail context the guide names holds.
  - The guide also states, for a second implementation (#218): that a trail line is the bytes before
    a newline, bytes after the last one being an incomplete last line and never classified, and that
    the 128 MiB bound does not count the newline; which line is a chained record (one JSON object,
    no member given twice, `trail` 32 lowercase hex, `sequence` an integer from 1 to 2^53−2,
    `previous` `sha256:` and 64 lowercase hex), and that a line with one of those members missing or
    of another form is unchained, not a failed check; when a discontinuity record is well formed
    (its four members, their forms and limits, and the line it names, which may not itself be a
    discontinuity: one JSON object, no member given twice, whose `kind` is `discontinuity`), and
    that a well-formed one excuses that line even when its length or digest then fails; which
    findings are the chain's checks that the signed coverage stops at (`sequence-mismatch`,
    `previous-mismatch`, `trail-mismatch`, `discontinuity-malformed`, `discontinuity-mismatch`,
    `line-too-long`), and that damage a well-formed discontinuity names, a held checkpoint, a stamp
    and an incomplete last line are not; and that a finding about the sidecar is placed at the trail
    line it is about, with the sidecar line in its detail, except `signature-missing`, placed at the
    sequence required. Each is what `audit verify` already did but one, now fixed in the code: every
    integer of the chain, the sidecar, a checkpoint, a revocation and a discontinuity is digits
    alone, so `-0`, which a discontinuity's `bytes` read as 0, is refused with every other sign (a
    citation's `callIndex` still reads `-0` as 0, as the gateway's grammar does). A table test holds
    every stated rule of the grammar to the parsers.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.

## 0.25.0 - 2026-10-02

- **Six statements that said more than the program does, corrected** (#200), and the `author_pack`
  prompt now states the type trap (#199, item 3).
  - The README and the guide named configVersions `"1"` to `"3"` and said "this runtime reads all
    three"; they now name `"4"` (ADR-0044) and say all four.
  - `packs lint`'s fact-producer failure, its help and the README said an unproduced pointer makes
    every rule touching it escalate, "and the system looks conservative". A rule under
    `onUnknown: ignore` is skipped instead, and the fallback may answer without the fact; they now say
    so.
  - `author_pack` said every diagnostic names "the fix"; most do, and it now says that.
  - The guide said `onUnknown: escalate` "hands it to a human"; it requests a handoff, which nothing
    delivers.
  - ADR-0044 said a project "can keep the agent to reviewed law"; it keeps the agent's recorded
    decisions there, and a rehearsal or a test surface still answers under a draft, as the ADR says
    above.
  - `author_pack`'s conditions step now says that equality is type-exact: a fact of another JSON type,
    or `null`, makes `equals` false and `not-equals` true, never unknown, so a detector written as
    `equals true` falls through to the fallback; and that a caller-supplied Boolean is safer tested as
    `not(equals false)`. A test holds each of those claims to the evaluator's answer.
  - No evaluation changes. What this runtime conforms to is stated in `CONFORMANCE.md`, unchanged.
- **`experimental compare` warns when the packs are different decisions, and when no input
  resolved** (#201). Two packs whose ids differ are still compared, since that may be deliberate,
  but the human output's first line now says they are two decisions rather than two versions of
  one, and the payload carries `"differentDecisions": true`, omitted when the ids are the same or
  either was never read. The totals now count the inputs unresolved under both versions,
  `inputs.unresolvedUnderBoth` in the payload, whether or not they differ: such an input reached no
  outcome under either version, so it cannot show a change in which outcome it gets. When that is
  every input, the human output says the comparison could not see a change in any outcome and
  points to `packs suggest --base`, whose candidates carry a reviewed row's other facts and
  evidence. Candidates from plain `packs suggest` state only the pointer each varies; over a pack
  whose rules on its other facts escalate an unknown, every one was unresolved under both versions,
  and a moved threshold reported `0 differ`. No evaluation changes, and `CONFORMANCE.md` is
  unchanged. The members are additive output under VERSIONING.md's MINOR rule; `outputVersion`
  stays `"2"`. The human totals line gains a clause, and the two warnings are new lines.
- **The audit record says when its inputs could not have matched, and a project can refuse such
  inputs** (ADR-0046; #199).
  - An evaluation record carries `unknownCauses` and `typeMismatches`, gathered from the
    evaluation's trace: each distinct note once, in the order the trace first names it, in the
    trace's own shape (pointers, types and causes, never values). A graph run's node records carry
    their own node's notes, and the composite carries none. Each member is omitted when empty, so
    a record with nothing to note is byte for byte what it was. Additive; `recordVersion` stays
    `"1"`. Runner's `verify-run` and Gateway's `readRuntimeRecord` read records by exact member
    names and accept them.
  - `jpack.json` may set `"requireComparableFacts": true` under the new configVersion `"5"`.
    `experimental evaluate`, `experimental_evaluate`, and `experimental graph evaluate` for each
    node then refuse, once the inputs are admitted and before anything is evaluated, an evaluation
    in which a fact some comparison of the pack reads is present and of a JSON type that comparison
    can never match: a type no `equals`, `not-equals` or `in` operand has (`null` included), or,
    for an ordered comparison, anything but a decimal string, a string outside the decimal grammar
    included (`JPS-FACTS-COMPARABLE-REQUIRED`, exit 1, no record). The check is static over every
    comparison the pack states, including those the walk would short-circuit or skip. Its work is
    bounded by the evaluation's work limit, and a check that would pass that limit refuses under the
    same code, whatever the pack compares. An absent fact is not refused. Declared rehearsals are
    refused too. The test surfaces are not. The message names each pointer, the fact's type and
    what the comparison can match, never a value. The refusal is the project's, not an evaluation
    error: it is not part of the evaluator contract and carries no §8.4 class, so `CONFORMANCE.md`
    is unchanged, since it already says the project surfaces choose which inputs reach the
    evaluator.
  - The schema's `$id` is now `urn:judgmentpack:runtime:jpack-config:5`. Configurations under `"1"`
    to `"4"` read as before. The member under `"4"` or earlier is refused, and the refusal names
    `"5"`.
- **ADR-0047 accepted: how a decision record becomes defensible to someone who does not trust its
  operator** (#203). It is a design record only, and nothing in this release implements it: a
  record written by this version is neither chained, signed nor witnessed. The chain writer,
  `jpack audit verify`, independent checkpoints and detached signatures are tracked as #206 to
  #209.

## 0.24.0 - 2026-10-01

- **`jpack experimental compare`: the inputs two versions of a pack decide differently** (ADR-0045;
  #187). `jpack experimental compare <old-pack> <new-pack> --inputs <file>` evaluates every input
  under both pack documents and lists the inputs whose results differ: their §8.3 canonical
  dispositions, their handoff targets, or a refusal on one side. Each difference gives both results
  and names what changed; inputs that are the same are counted. The inputs are a matrix, whose
  expectations play no part (it is still admitted under its own rules), or a `packs suggest`
  candidates document, which this command is the first to read back under its closed shape. The
  command opens no project, records nothing, consults no lock, carries `"rehearsal": true`, and
  exits 0 whenever it ran; a run whose differences would pass 16 MiB of compact JSON is refused
  rather than truncated. It is
  the tenth surface to reach the evaluator, and `CONFORMANCE.md`'s claim-scope sentence and the
  README name it. No MCP tool yet.

- **The payload says whether the reviewed set was applied, and a project can require it**
  (ADR-0044; #180).
  - The evaluation payloads of `experimental evaluate` and `experimental_evaluate`, and the
    composite of `experimental graph evaluate`, carry `reviewed` as the audit record does. It is
    present in a project with a reviewed-set lock, `true` for declared law that matched, and
    `false` for a draft (a pack named by path or passed as text, or an undeclared graph document).
    When it is `true`, `reviewedSet` names the lock's revision. A rehearsal and a project with no
    lock carry neither. The human output adds one line. Additive output; `outputVersion` stays
    `"2"`.
  - `jpack.json` may set `"requireReviewed": true` under the new configVersion `"4"`. The deciding
    surfaces then refuse, before evaluating, every run that applies a draft and every run while the
    project has no lock (`JPS-LOCK-REVIEW-REQUIRED`, exit 1, no record). Declared rehearsals are not
    refused.
  - The member binds only a caller who neither chooses the configuration a run reads nor can edit it
    or the lock, such as an agent limited to the tools of an MCP server someone else launched. Naming
    another configuration applies that configuration's rules, naming one that is not there means no
    project and no requirement, and turning it off is an edit the lock records as drift for declared
    runs. `SECURITY.md`, the README and the ADR say so.
  - The schema's `$id` is now `urn:judgmentpack:runtime:jpack-config:4`. Configurations under `"1"`
    to `"3"` read as before.

- **The `test_pack` prompt's probes say what the evaluator answers, and when** (#176). The prompt
  told an agent to probe required evidence by evaluating with no evidence document and to expect
  `missing-required-evidence`; that run answers `unknown`, because an omitted requirement is unknown
  and only one marked `absent` gives `missing-required-evidence`. The probe now marks one
  requirement `absent`, a new probe runs with no document, and the repair guidance says `absent`
  where it said omitted. Review of that change found the other probes' predictions true only under
  conditions the prompt did not state, so every probe now starts from a stated baseline (the pack
  applicable, required evidence present, no exception true) and says what it assumes: a leaf that
  an `all` or `any` sibling decides changes nothing; `onUnknown` is read in the pack rather than
  inferred from the result; a handoff follows only a configured trigger; an absent requirement
  outranks an omitted one; applicability that reads evidence answers first; and each exception
  effect has its own probe. The ordered-comparison probe names the `not-comparable` cause the trace
  records. A test holds every answer the probes and the repair guidance predict to the evaluator's
  answer through `experimental_evaluate`, on a pack built so each probe can be made alone, with each claim's words
  pinned beside its probe.

- **An audit record names the executable that wrote it** (ADR-0043; #181). A record's `tool` member
  now carries `digest`, the SHA-256 of the running executable in the `sha256:` form, the third fact
  of the replay tuple `docs/building-with-packs.md` names beside the pack's digest and the version.
  The runtime reads it once per process, when the first record is composed. On Linux it reads
  `/proc/self/exe`, so a binary replaced after start is still the one hashed, and it omits the
  member rather than fall back to the path when that cannot be opened. Elsewhere it reads the path
  the platform reports, which names a replaced file if the path was replaced after start. The member
  is omitted wherever the executable cannot be read whole. It is the program's account of itself,
  evidence and not proof. The member is additive, so `recordVersion` stays `"1"`; payloads are
  unchanged.

- **`packs test --require-matrix`, and `require_matrix` on `experimental_test_packs`** (ADR-0042;
  #179). A run can now require every selected pack to have a matrix. A selected pack that declares
  none is then reported `mismatch` with a detail saying so, the run's status is `mismatch`, and the
  CLI exits 1. Without the opt-in such a pack is reported `skipped`, as before, and a run whose
  other packs passed still exits 0. The payload carries `requireMatrix: true` exactly when asked:
  additive output under VERSIONING.md's MINOR rule, and `outputVersion` stays `"2"`. The MCP
  argument is a strict boolean; null and every other type are refused. Coverage still never gates
  (ADR-0014).

- **`experimental graph evaluate --rehearsal`** (ADR-0041; #182). A graph run can now be declared a
  rehearsal on ADR-0028's terms: every node evaluates as it would otherwise, no audit record is
  appended for any node or for the composite, no reviewed set is consulted for the configuration,
  the graph or any node's pack, and the composite payload carries `"rehearsal": true`, with the
  same `REHEARSAL:` line in the human output. The README already listed graph evaluation among the
  surfaces a declared rehearsal exempts; that is now true. The member is additive output under
  VERSIONING.md's MINOR rule; `outputVersion` stays `"2"`. There is no MCP graph evaluation tool, so
  there is no MCP form. The README, `docs/architecture.md` and the audit description in the
  `jpack.json` schema now say that a graph evaluation records one line per node and one for the
  composite, where they said one line per evaluation.

- **The evaluation payload says what left a result unknown** (ADR-0040; #178, #186). Three members
  are added, each omitted when it has nothing to say, so a payload where nothing was unknown,
  nothing crossed JSON types and no required evidence went wanting is byte for byte what it was.
  - `unknownCauses` on a trace entry whose condition is `unknown` names the leaves the unknown came
    from: a fact pointer that is `absent`, a value an ordered comparison finds `not-comparable` (a
    JSON number where a decimal string is required, with its `factType`), or an evidence
    requirement whose presence is `unknown`. A leaf whose unknown a sibling's verdict overrode is not
    a cause and is not listed. The root pointer `""` is kept as `"path": ""`.
  - `typeMismatches` on any trace entry names each distinct `equals`, `not-equals` or `in`
    comparison it evaluated whose fact value has a JSON type no operand has, once, whatever the
    verdict. `"true"` compared with `true` is unequal under §7.4, and the entry now says the two
    could not have been equal.
  - `unmetEvidence` beside the trace, and on each graph node evaluation, names every required
    requirement §8 step 2 found `absent` or `unknown`, in declared order. Step 2 still has no trace
    stage (ADR-0027 clause 6).

  No verdict, disposition, reason or handoff changes. The members are additive output under
  VERSIONING.md's MINOR rule; `outputVersion` stays `"2"`. The two ADR-0027 byte-goldens that hold
  an unknown entry now carry its cause. The human output adds an `unmet evidence:` line and one
  bracket per cause and per mismatch on a trace line, and the `explain_disposition` prompt names the
  members and tells a narrator to name no cause the record does not hold. ADR-0020's statement that
  a trace entry carries no pointer is superseded for these two members.

- **`packs suggest --base` keeps the base row's evidence** (#177). A candidate made from a base row
  carried the row's facts and dropped its `evidenceAvailability`. On the specification's
  `minimal-expense-approval`, with a base row that marks both required requirements `present`, every
  value candidate, evaluated as emitted, therefore stopped at the evidence step with reason
  `unknown` and never reached the rule it was derived to probe. ADR-0024 describes such a candidate
  as "this reviewed row, with one pointer moved", and the row's evidence is part of the row. A value,
  membership or absence candidate now carries the row's `evidenceAvailability` unchanged, and an
  evidence candidate is the row's document with the one requirement moved, every other member as the
  row stated it; its rationale says so. When the row states no evidence document, value, membership
  and absence candidates state none and an evidence candidate names only the requirement it moves,
  both as before. A row whose evidence document is not an object has no requirement to move within
  it: the evidence axis is declined and reported under the new dimension `unmovable-base-evidence`,
  and the other candidates carry the row's document unchanged. A candidate keeps the evidence its
  row stated; whether it reaches a rule is still up to the row, whose `absent` or `unknown`
  requirements stop it where they stopped the row. Runs without `--base` are unchanged.

- **`spec examples --spec-version`, and `spec_version` on `list_examples` and `get_example`: the
  examples the evaluator admits can now be reached** (#175). The runtime bundles a valid example set
  for each specification version it carries, and every surface served the `0.1.0-draft` set only,
  which the evaluator refuses (§11). Naming `0.2.0-draft` serves that version's set: the same eight
  fixtures, each declaring `0.2.0-draft`, so a pack made from one needs no `specVersion`
  re-declaration. That clears the evaluator's version check and nothing else:
  `required-extension-supported` declares a required extension, and the evaluator refuses it unless
  that extension is supported, as before. The default is unchanged, and an explicitly empty version
  is the default, as it is for `spec test-conformance` and every MCP `spec_version`. A version this
  runtime does not bundle is refused as `spec schema` and `get_schema` refuse one
  (`JPS-CAPABILITY-SPEC-VERSION`, exit 2, on the CLI). Every listing and every example's metadata
  gains `evaluatorSpecVersion` beside `specVersion`; `--write` still copies the fixture's exact bytes
  and adds nothing. The human output says whether a pack made from the set must be re-declared
  before it is evaluated. The `author_pack`
  prompt now asks for the examples with `spec_version` `"0.2.0-draft"`. The members are additive
  output under VERSIONING.md's MINOR rule; `outputVersion` stays `"2"`. An unknown member of
  `list_examples` or `get_example` is refused as before, and its message now names `spec_version`
  among the accepted members.

- **`experimental evaluate --rfc0016-outcome-values`: a draft-RFC prototype of the specification's
  RFC 0016 (Draft), outcome values** (ADR-0039). An outcome declares named values under
  `org.judgmentpack.outcome-values`, each a constant or a copy of one fact, of type `string`,
  `decimal` or `boolean`. When evaluation produces that outcome, the disposition carries them in a
  `value` member. When a declared value does not resolve, no outcome is produced: the result is
  `unresolved` with reason `unknown`, the fallback is not tried, and handoff follows §8.1. The trace
  names each value of the produced outcome under the stage `outcome-value` and says whether it
  resolved; it never carries a value. Every successful payload carries `draftPrototype` with `rfc`
  of `"0016"`, and with a new `outcomes` member where an outcome of the pack declares values. The
  name is reserved, so a pack carrying a declaration is not valid under any published JPS version:
  `spec validate` rejects it and the evaluator without the flag refuses it, both as before. The
  flag is CLI only and is mutually exclusive with `--rfc0008-quantifiers`
  (`JPS-INVOCATION-DRAFT-RFC`). Four codes are minted, `codeStability: "provisional"` like every
  other: that one, and `JPS-EVALUATION-RFC0016-GRAMMAR` with `JPS-EVALUATION-RFC0016-DECLARATION`
  and `JPS-EVALUATION-RFC0016-REQUIRED` as the diagnostics it names.

  Without the flag no input is admitted, refused or answered differently. A disposition made
  without it has no `value` member and is byte for byte what it was, the `draftPrototype` member of
  a run under `--rfc0008-quantifiers` is what it was, and every reader of an expected disposition
  refuses `value`. One message changes: such an expectation was refused as a member this runtime
  does not know, and is now refused under a sentence that names the draft. A pack that carries a
  value declaration is not an input the evaluator class of JPS Core defines; see `CONFORMANCE.md`.
  A pack that carries none is the input it was.

## 0.23.1 - 2026-09-27

- **`experimental_get_test_matrix_contract` answers a call that omits `arguments`**: MCP makes the
  member optional, and 0.23.0 refused the omitted form with
  `The "experimental_get_test_matrix_contract" arguments must be an object.` while answering `{}`
  and `null`. The three forms are now the same call and return the same contract, as they already
  did for `describe_runtime`, `list_examples` and `list_packs`. A call carrying any member is
  refused as before.

- **Four counts of the surfaces reaching the evaluator, or of the experimental MCP tools, agree
  with the lists beside them again**: `README.md` said eight surfaces above a list of nine, and
  `CONFORMANCE.md` said "all eight" three lines after naming nine. `docs/mcp-clients.md` counted
  three MCP tools reaching the evaluator where there are four, leaving out
  `experimental_test_cases`. `jpack mcp --help` counted six experimental tools where the server
  lists nine, leaving out `experimental_test_cases`, `experimental_get_test_matrix_contract` and
  `experimental_validate_test_matrix`. No surface, tool or claim changes. Tests now hold each of
  these counts, and the names listed beside it, to the evaluator's call sites or to the server's
  own tool listing; they check the numbers and the names, not the prose around them.

## 0.23.0 - 2026-09-27

- **The stdio transport refuses a request line whose Unicode is malformed, for every string
  argument of every tool — and everywhere else in the line** (ADR-0038): a line is now held to
  `utf8.Valid` before `json.Valid`,
  and to the carrier's unpaired-surrogate scan immediately after it. `json.Valid` does not judge
  UTF-8 — Go's decoder replaces invalid UTF-8 and invalid surrogate pairs with U+FFFD while
  unmarshalling a quoted string — so a raw invalid byte, or a lone `\ud800` escape written at the
  JSON-RPC argument level, used to reach `validate`, `experimental_validate_expectations` and
  every other tool as text the client never sent: `validate` answered `"status":"valid"` with all
  three layers passed for a pack whose title carried either defect, and
  `experimental_validate_expectations` answered `"status":"valid"` with a `canonical` `outcomeId`
  reading `allow` followed by U+FFFD. Both defects are answered as the parse errors they are —
  JSON-RPC `-32700` under a null `id`, with `Message is not valid UTF-8 JSON.` or
  `Message contains an unpaired surrogate escape at byte offset N.` and the rest of the carrier's
  sentence — and the session continues, so the next request is answered normally. §2.1 requires
  malformed input to be rejected rather than processed, and §8.3 requires canonicalized
  dispositions to compare byte for byte; the carrier already held both one level down, and the
  outbound half of the same standard is already held when a project document is served (ADR-0029).
  **Migration:** a client that sent such bytes and got an answer about repaired text gets a parse
  error now. Both checks read the whole line, before the request is read, so a line carrying
  either defect outside its arguments changes answer too, and one of those answers changes `id`:
  a method name carrying a lone escape was `-32601` `Unknown method: …` under the request's own
  `id` and is now `-32700` under a null one, a line that is not a JSON object was `-32600`, and a
  line that is neither valid UTF-8 nor valid JSON now names the encoding defect rather than the
  JSON one. An error under a null `id` names no request, by JSON-RPC §5's own rule: null is the
  `id` of any answer whose request id could not be read — for a parse error and for an invalid
  request alike — and §5 supplies no rule tying such an answer to any message sent. A client may
  attribute such a refusal to one of its messages only when it knows that no other message it
  sent could have earned it — a notification included, since a notification carrying either
  defect is refused under null exactly as a request is, so having one request outstanding does
  not make the refusal that request's. Otherwise the error stays uncorrelated, and no client may
  fail a request on the strength of it: a malformed line followed by a valid `ping` written
  behind it gets the refusal under null and the `ping` answered under its own `id`, which is the
  sequence every refusal test here sends — and when the malformed line is a notification, that
  `ping` is the only request there was.
  The two refusals differ in what they ask of a client. A raw invalid byte was never valid UTF-8,
  and MCP's stdio transport requires UTF-8, so that refusal changes nothing a conforming client
  sends. An unpaired surrogate **escape** is another matter: RFC 8259 §8.2 admits one in JSON's
  grammar — it says the behaviour of software that receives it is unpredictable, not that the text
  is malformed — and the escape is plain ASCII on the wire, so refusing it anywhere in the line is
  this runtime's stricter transport policy, taken because the carrier already refuses the same
  escape under RFC 8785 §3.2.2.2 one level down and §8.3's byte-identical canonical requirement is
  what that protects. A client that sent one got a repaired answer before and gets a parse error
  now. Well-formed input is untouched either way: a well-formed surrogate pair is a
  character and is admitted, a literal U+FFFD the client authored is valid UTF-8 and is admitted,
  and an escape written inside a document's or an expectation's own JSON is refused where it
  always was, by the carrier. No tool schema, payload member, exit code or CLI surface changes,
  and both bundled suites and the evaluation corpus pass unchanged; the evaluator's conformance
  claim is unaffected and stated, in full and only, in `CONFORMANCE.md`.
- **An expectation no pack can reach is reported under its own finding code** (ADR-0037):
  `experimental_validate_expectations` now answers `JPS-EXPECTATION-UNREACHABLE`, beside a message
  quoting the rule, for the three shapes §8.3's grammar admits and §8's step order or §5's identifier
  grammar rule out for every conforming pack — an `unresolved` result retaining `not-applicable`,
  which §8 step 1 produces only under kind `not-applicable`; `no-match` beside any other reason,
  which §8 records only at step 10, after every step that records another reason has already produced
  `unresolved`; and an `outcomeId` outside `^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`, a string no conforming
  pack can declare. The code means the expectation and not the candidate has to change, so branch on
  the code and not the status, as `JPS-EXPECTATION-LIMIT` already asks. It is not a third `status` and
  not a new member; the aggregate rule is unchanged, and an unreachable entry carries no `canonical`,
  because it is not text to store. The check runs after the §8.3 grammar gate: an input that is both
  malformed and unreachable is reported for its grammar defect under `JPS-EXPECTATION-INVALID`, and
  only an input that is legal §8.3 and unreachable gets the new code. A valid finding is still
  necessary and not sufficient — pack-dependent reachability, an outcome a particular pack declares
  or a handoff it configures, is not checked and needs a pack this tool never sees.
  **Migration:** an expectation of one of those three shapes was reported `valid` before and is
  reported `invalid` under `JPS-EXPECTATION-UNREACHABLE` now; correct the expectation, which the
  message names the rule for. Nothing stored or evaluated changes, because no pack produced any of
  these shapes: the shared disposition decoder is untouched, and so are `packs test`,
  `experimental_test_packs`, the graph matrix rows, the coverage and profile derivations that witness
  probes from those rows, and `evaluate-corpus` — an `unresolved` row retaining `not-applicable`
  still decodes, still witnesses the step-1 halt the coverage derivation reads it as, and is still
  compared exactly as before. No bundled artifact, corpus, example or conformance fixture changes —
  the new fixtures are this runtime's own MCP tests — and the evaluator's conformance claim is
  untouched and stated, in full and only, in `CONFORMANCE.md`.

- **A project configuration may declare an empty `packs` object, so a new project can be read
  before its first pack exists**: the embedded `jpack.json` schema required at least one pack, so
  `{"configVersion":"3","packs":{}}` was refused by every surface that reads the configuration —
  by the CLI with `JPS-PROJECT-CONFIG-SCHEMA` at exit `1`, and by the MCP server's project tools
  with a tool error quoting the schema failure. That minimum is gone, under every `configVersion`,
  and the configuration now loads: `packs list` reports no packs declared and `packs validate`
  reports `valid` over 0/0 packs, both at exit `0`, and the MCP server's `list_packs` answers
  `valid` with an empty `packs` list. `packs lock` writes a lock that pins the configuration's
  digest and no document, and `packs verify` against it reports `valid` over 0/0 documents, both
  at exit `0`. A pack named by path to `experimental evaluate`, or passed as text to
  `experimental_evaluate`, is now evaluated in such a project rather than refused, and recorded
  when the configuration declares `audit`. Loading is not testing: `packs test` and
  `experimental_test_packs` answer `skipped` with a zero summary, and `packs test` and `packs lint`
  exit `1`, under the existing rules that a run over zero rows or zero checks is never reported as
  passed. The `packs` member is still required and must still be an object, so a configuration that
  omits it or sets it to `null` is refused as before. `packs schema` reports new `bytes` and
  `sha256` under the same `schemaId`; the configuration versions the schema accepts, pack
  documents, matrices and the evaluator are unchanged.
  **Migration:** a check that relied on the schema refusal to fail a project declaring no packs now
  gets exit `0` from `packs list`, `packs validate`, `packs lock` and `packs verify`; `packs test`
  and `packs lint` still exit `1` over an empty project. A copy of the schema written by an earlier
  `packs schema --write` still refuses an empty `packs` object; write it again.

- **Three experimental MCP tools check a proposed test matrix and run one against exact pack
  text, without a project** (ADR-0036): `experimental_get_test_matrix_contract` takes no
  arguments, though a call must still carry `arguments` (`{}` or `null`) — one that omits the
  member is refused, which `describe_runtime` does not do — and returns the matrix carrier this
  runtime admits: `matrixVersion` `"3"`, the supported and default versions, the closed root and
  row member names, the version that introduced each later member, the required and exactly-one
  members, each row member's type, and the 16 MiB and 10,000-case limits.
  `experimental_validate_test_matrix` takes a `matrix` JSON string and answers, under
  `contractVersion` `"1"`, an aggregate `status`, root `findings`, and one `results` entry per case
  carrying its `index`, its `id` where it has one, its `status` and its `findings`; each finding
  has a `code`, a JSON Pointer `path` and a `message`, and the codes are `MATRIX-JSON`,
  `MATRIX-SHAPE`, `MATRIX-VERSION`, `MATRIX-MEMBER`, `MATRIX-ID`, `MATRIX-FACTS`, `MATRIX-ROW`,
  `MATRIX-EXPECTATION` and `MATRIX-LIMIT`. A root defect is reported with an empty `results`;
  otherwise every case is accounted for. Each case is held to the decoder a project matrix file
  passes and its `expectedDisposition` to the shared disposition decoder, so an unreadable
  expectation that `packs validate` lets through, and `packs test` reports as a mismatching row,
  is reported here. `MATRIX-LIMIT` means the input was not admitted, not that a case is wrong. The
  tool evaluates no pack and checks no policy, coverage or reachability: a valid report does not
  mean any case would pass, and an expectation `experimental_validate_expectations` reports under
  `JPS-EXPECTATION-UNREACHABLE` can be `valid` here. `experimental_test_cases` takes `pack` and
  `matrix` as JSON strings and runs the matrix against exactly that pack through the path
  `experimental_test_packs` uses — the same row comparison, handoff-target budget, coverage and
  profile — and answers with the same payload, with `configPath` and `configVersion` empty and the
  pack entry named by the pack's own `id`, with an empty `path`. It needs no configured project,
  reads no project file, consults no reviewed set and appends no audit record. The pack is refused
  over 10 MiB and the matrix over 16 MiB before anything runs (both travel in one request line,
  which the transport bounds at 16 MiB), and a report over 16 MiB is refused rather than
  truncated. A pack that is not acceptable JSON or not a JSON object, or a matrix the project
  matrix decoder refuses — an empty one included — is a tool error rather than a `mismatch` entry;
  a pack that decodes but is not conformant is reported row by row, and an unreadable
  `expectedDisposition` as a mismatching row, as `packs test` reports them. All three tools carry
  `experimental: true`, refuse any argument they do not name, and write nothing.
  `CONFORMANCE.md`'s claim scope now names `experimental_test_cases` among the nine surfaces
  reaching the shared evaluator; the evaluator is unchanged, and `packs test` and
  `experimental_test_packs` answer as before.

- **An `experimental_validate_expectations` call over 256 expectations is refused before its
  array is built**: the 1–256 bound on `expectations` was checked only after the whole array had
  been decoded into one value per element, so a call over the bound paid to hold every element it
  sent before it was refused, and one request line of short elements carries millions of them. The
  elements are now counted by a streaming decoder that reuses one buffer, keeps none of them and
  stops at the 257th, and only a batch within the bound is built into one value per element; a
  test holds the refusal of 1,048,576 elements to at most 8,192 allocations, where building the
  array first took 1,048,640. The checks that run before the count still read the arguments whole
  as raw bytes, so what the refusal no longer pays for is holding the elements, not reading the
  line. Every answer is unchanged: an `expectations` member that is not an array is still
  refused for its shape ahead of `spec_version`, an absent or `null` member is still the empty
  batch the count refuses, the count refusal still reads
  `An expectation validation call must carry 1–256 expectations.`, and a non-string element is
  still named by its index. No schema, payload member, finding code or CLI surface changes.

- **Reporting a diagnostic located under a long member name no longer takes time quadratic in
  the name's length**: the JSON Pointer a carrier, structural or semantic diagnostic reports as its
  `instancePath` is now accumulated in one buffer, where it used to be rebuilt by string
  concatenation one character at a time, copying everything already written at each step. Every
  reader held to the default carrier limits admits a member name of up to one megabyte, or as long
  as its own cap on the whole file allows — among them the MCP `validate` tool and `spec validate`,
  the pack, facts and evidence an evaluation reads, and the project, graph, lock and conformance
  readers — so a document with a name that long and a defect located under it, such as
  `JPS-CARRIER-DUPLICATE-MEMBER` for the name itself, held the call for tens of seconds to minutes
  before the answer came back, and a name over that bound cost more still: the
  `JPS-RESOURCE-STRING-LIMIT` refusal reports no location, but it built the pointer to the whole
  name first. A regression test now requires a one-megabyte name's pointer within one second. The
  escaping is unchanged and every `instancePath` stays byte-identical: `~` and `/` still become
  `~0` and `~1`, multi-byte names pass through as written, and a test now pins that case beside the
  reserved ones. No finding code, message, schema, exit code or CLI surface changes, and no client
  needs to change anything.

## 0.22.0 - 2026-09-16

- **Proposed exact expectations are checked before an authoring client admits them**
  (ADR-0035): the new `experimental_validate_expectations` MCP tool takes 1–256 complete expected
  §8.3 dispositions as JSON text and reports one indexed finding for each — the runtime's canonical
  disposition text where the expectation is a legal §8.3 value, and a code and the rule that refused
  it where it is not. It reaches no pack, project, evaluator, audit record, source, credential or
  network, and only `0.2.0-draft` is supported. Each input is bounded at 16 KiB, depth 16, 1,024 JSON
  value nodes and 8 KiB per string; a `JPS-EXPECTATION-LIMIT` finding means the input was not
  admitted rather than that Core prohibits its meaning, so branch on the code and not the status.
  A valid finding is necessary and not sufficient: it says the text is a legal disposition, not that
  any pack can produce it, and not that an outcome id it admits names a declared outcome. Reason and
  trigger sets are normalized rather than refused, so the canonical text of a valid finding — not the
  text submitted — is what this runtime compared. The payload carries the usual versioned envelope
  and `experimental: true`.
- **The shared disposition decoder holds three representation rules it previously lost**, and one
  §8.3 rule about the disposition itself. Typed Go decoding cannot tell absent from null from empty,
  so these were accepted before and are refused now: `reasons` missing or null on an `outcome`
  result; `outcomeId` present as `""` or `null` on a result whose kind is not `outcome`; and
  `triggeredBy` present as `[]` or `null` beside `"state": "none"`. Separately, a retained
  `exception-escalation` reason is a direct handoff request whatever the pack's escalation object
  says (§8, §8.1), so a disposition that retains it without a `requested` handoff naming it is
  refused as the unproducible value it is.
  **Migration:** every reader of an expected disposition inherits these — `packs test` and
  `experimental_test_packs`, the graph matrix's headline and `expectedNodes` rows through
  `experimental graph test` and `experimental_test_graphs`, the coverage and profile derivations
  that witness probes from those rows, and `evaluate-corpus`. A stored row carrying one of these
  shapes passed before and is reported as a mismatch now, naming the rule; `packs validate` does not
  flag it, because a matrix loads without decoding its expectations. Correct the stored expectation
  to an explicit §8.3 value: write `"reasons": []`, drop the `outcomeId` member rather than emptying
  it, drop `triggeredBy` rather than emptying it, and give a retained `exception-escalation` reason
  its `"state": "requested"` and a `triggeredBy` naming it. Empty arrays are not wildcards. No
  bundled corpus, example or fixture changes: both bundled suites and the evaluation corpus pass
  unchanged, and the evaluator's conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`.
- A defect in `kind` or `handoff.state` is now named where it is. A misspelled, wrong-cased or
  wrong-typed value beside a member whose presence that value governs was reported as a presence
  defect in the other member — a `kind` of `"Outcome"` was reported as an `outcomeId` rule. The
  presence rules now read only a value their section admits, and anything else is reported as the
  vocabulary or type error it is.

## 0.21.0 - 2026-09-14

- **A matrix is profiled against its history** (ADR-0034): when any row of a pack's matrix
  declares an `origin`, the pack's `packs test` entry carries a `profile` — agreement by origin
  (rows, passed, mismatched, in the run's own terms), coverage by origin (how many derived probes
  that origin's rows witness, derived exactly when the suite's coverage is), and, for each
  comparison boundary the pack draws, where each origin's rows place the compared fact — below,
  at and above the literal by the evaluator's own comparison — how many of those disagree, and
  the nearest value on each side, with the nearest disagreeing one. It reads the run already made,
  evaluates nothing twice and moves no status; the pack is read once for the suite's coverage and
  every origin's alike, the threshold placement reads the literal once per boundary and each fact
  once per row per boundary, each origin's spelling is rendered once, its work — per row with an
  origin, an agreement,
  a witnessing of every coverage probe, a placement per boundary — is counted before anything is
  witnessed or placed, and a profile beyond `MaxProfileWork` (2^20 units) refuses the run as one
  that does not fit (`JPS-RESOURCE-MATRIX-PROFILE`) rather than truncating it. A row may carry `cites` under `matrixVersion "3"`:
  the receipts its facts were transcribed under, in the gateway's citation shape and held to the
  grammar a decision record's citations are (ADR-0033), carried on the row's result as the values
  it declared (session, index, signature) and verified by nothing here. The `replay_history` MCP prompt states the method: documents write
  the rules, past decisions test them, a slice is held out until the draft is frozen, and every
  disagreement and every threshold is a question for the policy owner. The report members are
  additive output under VERSIONING.md's MINOR rule and move no `outputVersion`; `cites` is a
  closed-input change gated by `matrixVersion "3"` under its closed-input rule; the evaluator's
  conformance claim is unaffected and stated, in full and only, in `CONFORMANCE.md`.

## 0.20.0 - 2026-09-13

- **A decision record cites the receipts it relied on** (ADR-0033): `experimental evaluate
  --cites <file>`, `experimental graph evaluate --cites <file>` and the MCP `experimental_evaluate`
  tool's `cites` argument take an array of `{sessionId, callIndex, signature}` — the shape the
  gateway's action receipt gives the same member — and every record the run leaves carries it as
  `cites`, recorded as given: the runtime holds the document to that shape and to nothing else
  (`callIndex` an integer literal, `-0` read as `0` as the gateway's grammar reads it), verifies
  no receipt and reads no store. A document not of the shape is refused as a bad
  invocation before the evaluator is reached. The member is omitted when none were supplied, so
  existing records are unchanged; it is additive, and `recordVersion` stays `"1"` as it did for
  `reviewed`. A rehearsal records nothing, citations included. Additive output under
  VERSIONING.md's MINOR rule; the evaluator's conformance claim is unaffected and stated, in full
  and only, in `CONFORMANCE.md`.
- **The MCP server reads the JSON-RPC envelope exactly and once**: a request's members, its
  `params` object's, and every tool's `arguments` are held to being given once and spelled
  exactly as the schema advertises — a member twice, or one that differs from a known member
  only by case, is refused where Go's decoder used to keep the last of two and fold the case;
  the four tools that held no member list of their own (`validate`, `test_conformance`,
  `get_schema`, `get_example`) now refuse an unknown member too, as their schemas'
  `additionalProperties: false` always said. Syntax is judged first: only JSON's own whitespace
  is passed over around a message, and what is not JSON is the parse error under a null id. A
  message that is valid JSON but not a Request object is an invalid request (`-32600`) whether or
  not it carries an id — not an object (an array, since batches are not served, or a scalar); a
  member twice or by another case; no `jsonrpc` of `"2.0"`; no `method` string; `params` that
  are not an object or an array; an id that is not a string or an integer — answered under the
  id when a member spelled exactly `id` is there once, valid, and nothing is spelled as it by
  another case, and under null otherwise. A valid request with no id is a notification and gets
  no answer, its errors included: a refusal of its params or an unknown method goes unanswered,
  and nothing is dispatched. A request that names a notification method under an id is answered
  with method-not-found rather than dropped. A stricter gate on the transport, declared here;
  the tools' inputs and outputs are unchanged.

## 0.19.0 - 2026-08-24

- **A graph row asserts the handoff target** (ADR-0032, closes #128): under `graphMatrixVersion
  "2"`, `expectedHandoffTarget` asserts the composite's reported target — the result node's own,
  the value a target-only pack edit reaches while every disposition byte stays identical — and
  `expectedNodeHandoffTargets` asserts named nodes' (each such node also named in
  `expectedNodes`). ADR-0025's semantics, extended whole: decoded-value comparison by the one
  (now exported) comparator, capped renderings reported as `expectedHandoffTarget`/
  `actualHandoffTarget` pairs on the row and on the node comparison, null as an assertion, and
  "unavailable" exactly where a run was refused under an expected composite. The version
  machinery is the pack matrix's, built for this surface: silence reads as version 1, and a
  version-2 member under version 1 is refused with the version it would take. Unasserted rows,
  and documents that omit `graphMatrixVersion` or declare a supported version, are byte for byte
  what they were; the gate itself is stricter in three declared ways — a wrong-typed
  `graphMatrixVersion` keeps its shape classification with a better sentence, a null or empty
  `graphMatrixVersion` that the old decoder silently read as the default is now refused, and the
  unsupported-version refusal now names every accepted version. ADR-0025's graph-surface
  deferral is discharged via the index annotation, its text untouched. The row members are a
  closed-input change gated by `graphMatrixVersion "2"` under VERSIONING.md's closed-input rule;
  the result members are additive output under its MINOR rule and move no `outputVersion`; the
  evaluator's conformance claim is unaffected and stated, in full and only, in `CONFORMANCE.md`.

- **The graph matrix reports each compared node's trace, on request** (ADR-0031, closes #127):
  `experimental_test_graphs` accepts an optional boolean `include_traces`, and `experimental
  graph test` grows `--include-traces` on both its forms (JSON report only; the human rendering
  is unchanged). Asked, each reported node comparison
  whose node the walk evaluated carries `trace` — the node evaluation's own member under
  ADR-0027's pinned contract, `[]` at minimum, walk-ordered internally while the comparison list
  stays lexicographic. Only nodes a row names are compared and only compared nodes carry one, so
  a row that fails before node comparisons carries none; traces are charged by the existing
  report budget, so a matrix that fits without them may be refused with them. Omitted is off,
  and off is the previous payload byte for byte. ADR-0027 §0's determination that matrix row
  results carry no traces is partially superseded, for graph matrix node comparisons only, by
  the index annotation; its text is untouched. Additive under VERSIONING.md's MINOR rule; the
  evaluator's conformance claim is unaffected and stated, in full and only, in `CONFORMANCE.md`.

- **Graph matrix runs and validations bind themselves to the document they loaded** (ADR-0030,
  closes #132): the matrix suite entry, its validation twin, and the direct single-graph test
  and validation envelopes carry `graphSha256` — the bare-hex digest of the exact bytes the run
  decoded, read off the one load. Equality with `experimental_get_graph`'s own `sha256` proves
  rows fetched in one call and the document fetched in another describe one revision; the member
  is absent exactly when the document did not load, beside the detail or diagnostics that say
  why. Additive under VERSIONING.md's MINOR rule; the evaluator's conformance claim is
  unaffected and stated, in full and only, in `CONFORMANCE.md`.

- **Graph rows members are held to their exact spelling** — `encoding/json` case-folds member
  names, so a rows document carrying `"Cases"` or `"ID"` bound past the strict decoder and was
  silently read as the members it is not. The hold the pack matrix has carried since ADR-0025,
  and the argument decoders since ADR-0028, now runs on the graph rows document and on every row
  before decoding: a spelling that differs from a known member only in case is refused naming
  the exact one, and a wholly unknown member is refused as such — so a document relying on the
  fold is newly refused. The review of this change found the same fold one level deeper, in the
  one gate every expected disposition passes (`DecodeDisposition`): `"Kind"`, `"OutcomeID"`, or a
  handoff carrying `"State"` bound and canonicalized as the members they are not — on the pack
  matrix as much as the graph rows — including beside the canonical spelling, which the fold
  silently overwrote. The gate now holds the disposition's members and its handoff member's to
  their exact §8.3 spellings, once, for every reader; and a `cases` element that is not a JSON
  object is refused as the shape defect it is rather than misdiagnosed as a row without an id.
  The evaluator's conformance claim is unaffected and stated, in full and
  only, in `CONFORMANCE.md`.

- **The configured graphs are served over the wire, read-only** (ADR-0029, closes #126):
  `experimental_list_graphs` resolves every configured graph — the configured id beside the
  document's own id and version, the declared result node, node and edge counts (`nodeCount`/`edgeCount`, present exactly when identity decoding succeeded
  and `nodes` is a JSON object / `edges` a JSON array; absent, never zero, otherwise), the
  paths, `rowsDeclared`, and the description the configuration schema always said was "for a human or an agent
  reading the inventory" — and `experimental_get_graph { graph_id }` serves one document's exact
  bytes beside its metadata, through the same rooted reader every project read uses, under the
  graph surface's own byte limit. The CLI twin `experimental graph list` renders the same
  resolved inventory from the same function, so the surfaces cannot disagree about a project that
  exists; with no configuration the CLI errors as `packs list` does, and the MCP listing answers
  empty with a note. Listing and serving are
  not validating: readable, in-limit, valid-UTF-8 bytes that fail decoding are listed with the
  reason and served with status `undecodable` (read failures, root-escaping paths, oversized
  documents, and invalid-UTF-8 bytes are refusals carrying theirs), and
  `experimental graph validate` is where a broken graph is an error. Neither
  tool evaluates, writes, holds a credential, or opens a connection; the payload digest is
  `sha256` bare hex per the payload convention, and `formatVersion` on these payloads is the
  document's own declaration, read off the served bytes the way a served pack's `specVersion` is.
  Two defects the same review closed on `get_pack`: a case-folded argument alias (`"PACK_ID"`)
  bound past the strict decoder and is now held to the exact spelling, and a document whose bytes
  are not valid UTF-8 was silently transcoded by the text frame (replacement characters, so the
  text disagreed with the `bytes` and `sha256` the metadata stated) and is now refused with the
  path to read directly — both fetch tools serve through one helper that says so.
  The evaluator's conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.

## 0.18.0 - 2026-08-24

- **The evaluation trace is a pinned contract** (ADR-0027): the trace's implemented properties are
  now stated as contract and held by byte-golden tests, with no change to a single emitted byte.
  The contract binds successful standalone evaluation payloads and each graph node's evaluation:
  entries appear in walk order — the authored applicability when one exists, then every exception
  in document order, then every rule in document order — and once the rule stage is reached every
  authored rule appears exactly once: evaluated, or `not-evaluated` with `skipped: true` when a
  forced outcome ended the walk (skipping takes precedence over suppression labels, the
  suppression's target included), or `not-evaluated` with `suppressed: true`. An unknown that
  resolution ignored stays visible with its `onUnknown`; the §8 step-2 evidence inspection has no
  trace stage (its findings surface as disposition reasons); and a §8.4 refusal reports the zero
  payload, never an in-progress record. The trace is a pure function of the admitted documents,
  the evidence tri-states, and the caller's effective options under one evaluator release — which
  is what lets the audit trail store inputs instead of payloads and still answer for the trace by
  replay. Its status is unchanged: informative, outside every §8.3 equality, and no witness for
  coverage or conformance.
- **An evaluation can be declared a rehearsal** (ADR-0028, closes #124): `--rehearsal` on
  `experimental evaluate` and boolean `"rehearsal"` on the `experimental_evaluate` MCP tool
  declare one run a rehearsal, not a decision. The evaluation runs identically — same engine,
  same disposition, same pinned trace — but no audit record is appended (ADR-0018) and no
  reviewed set is consulted (ADR-0019), which is exactly the standing a matrix row has always had
  (ADR-0021), and the payload carries `"rehearsal": true` beside `experimental`, stating in band
  that this was not a decision. The declaration is never inferred: omitting it is the ordinary
  call, recorded exactly when the project declares a trail, and the MCP argument is held to its
  exact spelling and type — `"REHEARSAL"`, an explicit `null`, and every non-boolean are refused
  as the argument errors they are, because a declaration that turns recording off must never be
  manufactured by a decoding accident. What-if exploration — edit the facts, re-evaluate,
  compare — now leaves the trail exactly as it found it. The payload member is additive under
  VERSIONING.md's MINOR rule; `outputVersion` stays `2`.

- **The declared graph matrix runs over MCP** (ADR-0026): `experimental_test_graphs` runs every
  configured graph's matrix, or one by its configured key in `graph_id`, and returns exactly the
  payload the graph project walk emits. It closes the reopening condition ADR-0021 recorded when
  it deferred the graph twin. An optional `supported_extensions` list applies uniformly to every
  node of every row; omitting it and passing an empty array are the same run. Like the packs
  tool it writes nothing — no audit record (ADR-0018) and no reviewed-set consultation
  (ADR-0019), which are two independently guarded invariants rather than one — and a mismatching
  or skipped run is a successful call carrying its status.
- **A runaway graph matrix stops early instead of running to the end** (ADR-0026):
  `graph.Options.ReportBudget` stops a run whose retained report components pass the budget, after
  which the remaining rows are never evaluated. It is a mitigation, and its scope is stated as an
  invariant rather than a list of exceptions: it constrains only the bytes retained in the report
  as it is composed, and everything a run holds in order to produce that report — the decoded
  matrix, preallocated slices, coverage witnesses — is bounded by `MaxRowsBytes` and the carrier
  limits instead. The CLI leaves the budget unset and streams to a terminal an operator can
  interrupt.
- The conformance claim surface grows from seven to eight; `CONFORMANCE.md` and its mechanical
  enumeration test name the new tool.

## 0.17.0 - 2026-08-09

- **A matrix row can assert the handoff target, because no disposition can carry it** (ADR-0025):
  a `packs test` row may declare `expectedHandoffTarget`, the one further assertion beside
  `expectedDisposition`. It exists because JPS §8.3 keeps a pack's configured escalation target
  **outside** the disposition — this runtime reports it beside one, as `handoffTarget` — so a pack
  edit reaching only `escalation.target.name` leaves `kind`, `outcomeId`, `reasons`,
  `handoff.state`, and `handoff.triggeredBy` byte-identical and every row of a disposition-only
  matrix still passes. That is Study 013's holdout cell h02, written adversarially by that study's
  cross-vendor reviewer and caught in the study only downstream, once the corrupted target had
  already reached a tool argument. The member has three states and they are three different
  statements: an object with `kind` and `name` (both required, neither empty) asserts that exact
  target by string equality; the literal `null` asserts the evaluation reports **no** target; and
  **absent asserts nothing**, so a matrix written before this release — where it was otherwise valid,
  in the sense the two carrier fixes below narrow — is judged by byte-identical behavior and its row
  results carry no new member. It is an **assertion and not a coverage line** —
  a mismatch moves the row, the pack entry, the run, and the exit code exactly as a disposition
  mismatch does, which is why ADR-0014 and ADR-0023's never-gate stance for *derived* probes is
  untouched and unamended. It rides beside `expectedDisposition` only, refused at load on the graph
  surface's `expectedNodes` precedent: a refused evaluation reports no target to compare. Both sides
  are rendered by one writer (`result.HandoffTarget.Canonical`), reported as `expectedHandoffTarget`
  and `actualHandoffTarget` on the row and printed as one line beside the disposition pair; the
  mismatch detail names which side states a destination rather than repeating two authored strings a
  third time. Folding the target into `expectedDisposition` was refused because that section's
  composition is normative and the target's separateness is what makes a disposition portable;
  always asserting it was refused because it breaks every existing matrix and makes the runtime
  compare the pack against itself. What it holds is the target the pack *configures* — no delivery
  is observed, and a green row does not make the destination the right one.

  **`matrixVersion` moves to `"2"`, and this is the compatibility rule.** A matrix is a **closed
  input** under VERSIONING.md — an older reader *rejects* a document carrying a member it does not
  know rather than ignoring it — so adding a member moves the version whatever the addition is,
  exactly as `graphs` moved `configVersion` to `"2"`. A matrix declaring `"1"`, and a matrix
  declaring no version at all, is read as the shape it was written for and — where it was
  **otherwise valid**, in the sense the two carrier fixes below narrow — is **unchanged in every
  byte**; a row in one that asserts a target is refused by name, naming the version it would take.
  Only `"2"` admits `expectedHandoffTarget`. The declared version is settled before anything
  version-specific decodes, so a document from a future version gets a refusal about the version
  rather than about a member. `outputVersion` stays `"2"` — that is the output side, where a
  consumer ignores what it does not know, and the two rules are deliberately decided separately.

  Two defects older than this change were found by its adversarial review and fixed with it. **A
  "closed" matrix shape was accepting case-folded aliases**: `encoding/json` matches member names
  case-insensitively even under `DisallowUnknownFields`, so `{"Facts":…}` decoded into `facts` and a
  document carrying both spellings had one silently overwrite the other. Member names are now
  checked against the carrier-decoded document, where the authored spelling still exists, and an
  alias is refused rather than read — for every row member, not only the new one. **The carrier was
  silently repairing invalid Unicode**: Go replaces an unpaired surrogate escape such as `"\ud800"`
  with U+FFFD without complaint, so two different documents could canonicalize to the same bytes and
  a byte comparison §8.3 requires to be exact quietly stopped being one. RFC 8785 §3.2.2.2 makes
  such a value invalid rather than replaceable, and `carrier.Decode` now terminates on it — for
  every pack, matrix, facts, evidence, configuration, and graph document. An escape and the literal
  it names are still one string; NFC and NFD are still two.

  Both reported renderings are **bounded**, at 256 bytes with a SHA-256 digest tail on ADR-0023's
  shape, and the run carries a **4 MiB aggregate budget** charged as each row's result is composed:
  a pack may configure a target name §2.1 admits at a megabyte and a matrix may declare ten thousand
  rows, which uncapped is a report in the gigabytes built from inputs every carrier limit accepts.
  Crossing the aggregate budget refuses the run and writes nothing, because a report cut short looks
  exactly like a complete one. A capped rendering is a **display value and never an equality key**:
  the comparison is decided on the decoded targets — presence, then each member in full — because
  sixty-four bits of digest deciding whether a suite passes would be a probabilistic answer to a
  question with an exact one. And because a budget on *retained* bytes says nothing about the work
  spent producing them, the pack's target is **rendered once per pack per run** — where the pack is
  loaded, above the row loop, and only when some row asserts one — and handed to every row as a
  value: §8.1 gives a pack one escalation target, so rendering per row makes ten thousand rows
  against a megabyte-long name ten gigabytes of repeated canonicalizing and hashing that no
  retained-bytes budget can see. Caching it instead of hoisting it is not enough, and the attempts
  are recorded because each failed the same way: keyed on the target's *content*, a run mixing two
  capability sets compares an equal megabyte per row, because `supportedExtensions` selects a
  distinct admission and each admission decodes the pack separately; stored on the *admission*, a
  matrix that uses sixty-four one-off capability sets and repeats a sixty-fifth re-renders on every
  remaining row, because `maxAdmissions` bounds what is retained and not what is computed. The
  rendering is a function of the pack's bytes alone, so it belongs where a pack is loaded; the row
  path then holds no cache, no lock, and no counter. The rendering type is **opaque and bound to the pack it
  was minted from** — unexported members, `PackHandoffTarget` as its only constructor and the only
  place a target is rendered, and the SHA-256 of the pack's bytes carried alongside so a row uses a
  rendering only when it belongs to the pack it evaluated. So "the row path renders nothing" is
  enforced rather than documented, and a rendering belonging to another pack degrades to
  `unavailable` instead of putting a destination that pack never declared into the report. The
  binding is a digest rather than a comparison of the decoded targets, deliberately: both operands
  of that comparison come from the *pack*, so it would scan a megabyte-long target once per row —
  unlike the row-versus-pack comparison the verdict makes, which the matrix's own byte limit bounds.
  Thirty-two bytes, whatever the pack weighs, checked ahead of everything else the handle carries so
  a foreign one degrades the report rather than failing the row. A rendering minted elsewhere over
  the *same* bytes reports honestly, since the same bytes declare the same target. **An admitted
  pack is now a snapshot**: `AdmitPack` copies the bytes it is given and answers every later
  question from that copy, because a digest of bytes the caller can still edit binds nothing — edit
  the slice in place into a same-length pack after admitting it, and the stale digest would accept
  the first pack's rendering while the evaluation decoded the second. The pack byte limit is decided
  once, in `AdmitPack`, ahead of both the copy and the digest, so an oversized pack is refused
  rather than scanned by work this change added; every evaluating path replays that one decision,
  and `Admits` keeps the conformance-only semantics it documented long before. A pack's hard byte limit is
  consulted before any of this decodes a pack, so an oversized document is not scanned first — and
  the refusal itself still travels the ordinary row path, so every expectation is canonicalized and
  every payload keeps the shape it had. The actual side of the pair carries a third value, **`unavailable`**
  (`unavailable (evaluation refused)` on the human surface), for a row whose evaluation was refused:
  reporting `null` there would say an evaluation reported no target when no evaluation happened. The
  **graph** surface is deliberately unchanged and its matrices stay blind to a target-only pack edit;
  a graph row stating the member is refused, and the deferral and its remaining gap are recorded.
  The conformance claim is
  unaffected and stated, in full and only, in `CONFORMANCE.md`, which no line of this entry
  restates.

## 0.16.0 - 2026-08-07

- **Replaying a decision: pin the tuple, not the pack**: `docs/building-with-packs.md` gains a
  closing section recording the replay discipline issue #93 surfaced — a pack hash alone does not
  make a decision replayable, because JPS §11's exactness means a later evaluator correctly
  refuses an unedited older pack. The unit of replay is three facts recorded together: the pack's
  SHA-256, the evaluator release that ran, and the executable's digest; old releases stay
  published so replay is a fetch-by-tag, verify-checksums, never-use-latest operation. The
  `JPS-EVALUATION-PACK-SPEC-VERSION` diagnostic now names that path beside the one-edit
  re-declaration it already explained, so the guidance appears at the moment of refusal.

- **Derive candidate test-row inputs from a pack's own literals, and never their expectations**
  (ADR-0024): a new `jpack packs suggest` reads the packs a project declares and emits a
  `candidatesVersion`/`candidates` document — facts documents at the values each pack's own
  conditions imply, with an id, `origin: "generated"`, sometimes an `evidenceAvailability`, and a
  rationale: a sentence saying what the candidate places and which declaration implies it, closed by
  the sentence every candidate ends with — no expectation is stated, write one from the policy text
  or delete this candidate. It carries **neither
  `expectedDisposition` nor `expectedErrorClass`**, and that absence is the design rather than an
  omission: an expectation is the member that says what a pack *should* decide, deriving one from
  the pack would be ADR-0014's circular oracle. Nothing it emits can be scored, through refusals the
  matrix loader already makes and this change neither adds nor can relax: a candidate pasted
  **verbatim** into a `cases` array is refused first for its `rationale`, a member of no row, which
  fails the loader's strict decode before any row is examined — the layer that keeps the generator's
  prose out of anything scoreable — and with the rationale removed it is refused again, by name, for
  declaring neither expectation. A sentinel was refused for the same reason it is tempting: a slot
  invites a fill and the fill is one token, where absence makes a reviewer author the expectation
  from the policy text — `kind`, `outcomeId`, `reasons`, and `handoff` for an outcome disposition,
  which is the shape of the authoring act rather than a check the loader performs; what it enforces
  is the weaker "exactly one of `expectedDisposition` and `expectedErrorClass`". The emitted document is not a
  matrix either, so a `jpack.json` matrix path aimed at a raw candidate file is refused twice over.
  Per fact pointer the values are the compared literal itself, one unit either side of it at the
  precision the pack authored it in (`"5000"` steps by 1, `"70.0"` by 0.1, clamped at six digits and
  said so), the midpoints of adjacent literals — which invent no granularity, because 2 divides 10
  and the midpoint of two terminating decimals is itself one — and one unit outside the outermost
  literals: at most `4n+1` values (`6n+1` under `--include-hugs`, off by default, which adds the
  pair two decimal places finer than each literal's authored precision — under the same six-digit
  floor the step carries, so a literal authored at five digits is hugged one place finer instead of
  two and one at six or more gets no pair, both reported rather than delivered quietly),
  deduplicated by the
  evaluator's own decimal identity so `70` and `70.0` derive one lattice. Because that makes them
  one boundary, the step is read off the **finest** spelling any of the boundary's sites authored
  rather than off whichever rule declared it first: otherwise reordering two rules would change the
  lattice, and a derivation must be a function of what a pack says and not of the order it says it
  in. Each stated member of an `in`, `equals`, or `not-equals` operand gets a
  candidate too, the negative witness is an *absence* rather than an invented non-member, and the
  three tri-states of each declared evidence requirement are a separate axis never crossed with the
  numeric one. Composition is **one factor or axis at a time**: a value or membership candidate
  varies exactly one pointer and holds the rest at a base assignment — `--base <rowId>` makes that an
  already-reviewed matrix row, so a candidate reads as "this reviewed row, with one pointer moved" —
  an evidence candidate varies no pointer at all, and with no base the single absence candidate
  states no facts, because there is nothing to hold the other pointers at. A run's size is therefore
  the sum over pointers and axes and never their product, because volume is what turns review into
  rubber-stamping. A plausible-looking full
  record is never synthesized: that is the generator inventing a policy world. This does not reverse
  ADR-0023's refused option E, and the record states the hinge rather than leaving it implied: E was
  refused as a *demand*, "a probe built on it would demand a row at a value nobody can justify",
  where a generated value is an *offer* that moves no probe, no status, and no exit code and costs
  one delete. The command runs no evaluator, derives no expectation, and gates nothing: nothing is
  written unless `--write <file>` or `--write -` says so, a destination the configuration declares as
  a pack, matrix, graph, or `rows` document is refused **by name** — the exclusive open cannot make
  that refusal, because it would happily create a declared matrix that does not exist yet, and the
  check resolves both ends through their symlinks, the destination *and every declared path*, so
  neither an aliased root nor a configuration that names its own documents through an alias is a
  second spelling that walks past it — and past `--max` (500) the run
  refuses rather than truncating, since a truncated candidate set looks exactly like a complete one.
  The cap is charged as candidates are composed rather than read off the finished document: a cap
  checked at the end would bound what is returned and nothing about the work done to reach it.
  A non-positive `--max` is refused by name rather than read as the default, because a caller who
  asked for at most zero candidates and silently received five hundred was not answered. There is a
  16 MiB bound on the emitted document beside the count, on `MaxMatrixBytes`' own footing and for a
  reason the count cannot cover: every candidate carries a whole facts document, so a run's size is
  the candidate count times its base row, and a base row is bounded only by `MaxMatrixBytes`. It
  bounds the *written* form rather than a compact measure of the same values, because indentation
  multiplies with nesting depth: a base row a hundred containers deep wrapping very many
  one-character tokens is legal on every carrier bound, under a megabyte composed, and hundreds of
  megabytes written. It is charged as each candidate is composed rather than measured at the end, so
  at most one candidate's encoding is held while it is measured and the document's own bytes are
  never accumulated; crossing it refuses whole — naming a **bound** rather than a measurement, since
  each candidate is charged its written encoding plus a fixed envelope, alongside the budget and what
  each remedy actually does — rather than writing a partial document. A pack using draft RFC 0008 collection quantifiers has that dimension reported
  as skipped, never silently omitted. Two runs over an unchanged pack write identical bytes.
  Alongside it, `packs test` reports a per-pack `origins` count of the rows by the origin each
  declares, in both formats: `origin` was already a member of the case carrier and already loaded
  silently while meaning nothing, and it now means provenance and is **counted, never gated** — a
  gate would be defeated by deleting one member, and would teach the deletion that destroys the only
  signal measuring how much of a suite a generator supplied. The count is an added member, so
  `outputVersion` stays `"2"`. `evaluation.DecimalString` is a new export because `DecimalKey` cannot
  render — it returns big.Rat's canonical form, `"81/2"` for 40.5, which §7.4 declines to compare —
  and it refuses rather than rounds any value whose decimal expansion does not terminate;
  `DecimalValue` and `PointerTokens` are exported beside it so this package holds no second decimal
  admission and no second implementation of the `~1`/`~0` escapes. The walk ADR-0023 introduced is
  split into an enumeration half and a leaf half so the generator's membership sites reuse it without
  widening it, held to a pure refactor by a golden over every fixture: widening a shared walk would
  widen a demand. The record is honest about what it does not fix — this makes coverage cheaper to
  reach, and cheaper coverage under unchanged review discipline is worse-justified coverage — and
  registers the falsifier that would show it: an acceptance rate near 100% for generated candidates
  refutes the premise. Generated rows get no special credit in the coverage report, because that is
  the metric that would reward the rubber-stamp. CLI-only in this cut: an MCP tool handing an agent
  candidate rows and an expectation-shaped hole in one turn is the rubber-stamping vector, and
  ADR-0021 set the precedent of a CLI surface lived with first.

- **Derive a boundary probe for every ordered comparison** (ADR-0023): the coverage report beside
  `packs test`'s rows gains a second probe family, `boundary:<pointer>:<literal>` — one probe per
  distinct fact pointer and decimal value a pack's own conditions compare with `greater-than`,
  `greater-than-or-equal`, `less-than`, or `less-than-or-equal`, covered by a row whose facts place
  that pointer's value exactly at the literal. It catches the defect nothing else here can see: a
  rule described as "5000 or more" that compares `greater-than "5000"` is two individually valid
  members disagreeing at exactly one input, and a suite with rows at 4999 and 5001 is green while
  saying nothing about which reading the pack carries. Identity is per pointer and value, not per
  site and not per operator — sites sharing them ask one question of a row's facts, so a threshold
  compared in three places with two operators is one probe, and `70` and `70.0` are one boundary
  because equality is the evaluator's own decimal comparison. A JSON number at the pointer witnesses
  nothing, because §7.4 cannot compare it at all. The witness is expectation-gated as well as
  facts-located: a row expecting a §8.4 error class, a row whose expectation does not decode, and a
  row whose facts do not decode each state nothing about the boundary. The expectation also decides,
  from §8's evaluation order, whether that row's evaluation could have reached the comparison at
  all, and §8 reads a pack's conditions at three points with a different halt in front of each:
  `applicability` (step 1) is exercised by any row whose expectation decodes; an exception's `when`
  (step 3) by every row except one expecting `not-applicable`, because step 2 records missing
  evidence without returning and §8 halts on it only at step 5, after every exception effect has
  been inspected; and a normal rule's `when` (steps 6-7) only by a row whose expectation does not
  prove that step-5 halt — a retained `missing-required-evidence` proves it whatever else the reason
  set contains, and so does a retained `exception-escalation`. A merged probe is covered only when
  every stage its sites sit at has an eligible row at the literal, so a rule-sited threshold cannot
  read covered because some row settled an applicability-sited copy of it. Each rendered pointer,
  literal, and declaration id is capped at 128 bytes with a SHA-256 tail beyond that, so the
  report's size follows the pack's thresholds and not the megabyte the carrier allows each of those
  strings — without the cap, a pack inside every carrier limit could push the report past the MCP
  surface's response bound and turn a call that used to succeed into a refusal. The walk is
  structure-keyed — `applicability`, `rules[].when`, `exceptions[].when`, descending only through
  `all`, `any`, and `not` — so a condition-shaped object carried inside a `value` literal or an
  `extensions` slot derives no probe: an over-reported probe is a demand for a row nothing could
  satisfy. The graph surface derives none of this family, because an edge may inject the very fact a
  node compares. Coverage still informs and never gates: a missing boundary moves no status, no
  summary, and no exit code, and the probes are new values in the existing `coverage` array, so
  `outputVersion` stays `"2"`. One human line changes — the count sentence now reads "*n/m* derived
  probes are witnessed by a row", true of both families. This record also narrows the scope of the
  affirmative half of ADR-0014's witness determination — "witnessed by what a row expects" now
  states the disposition family's rule rather than a universal — and keeps its prohibitive half,
  "never by what it produced", verbatim for both: a row's facts are an authored input in the row
  document, not a product of the evaluator. The `test_pack` prompt's ordered-comparison *type* probe
  is deliberately still not derived; it is a named follow-up. The conformance claim is unaffected
  and stated, in full and only, in `CONFORMANCE.md`.

## 0.15.0 - 2026-08-05

- **Lint every consulted pointer against a producer declaration** (ADR-0022): a new `jpack packs
  lint` holds the packs a project declares to a producer declaration — every fact pointer a pack's
  conditions consult must be covered by a producer (at the pointer or an ancestor, the declared
  subtree contract; or at a descendant, which structurally makes the ancestor resolvable), every
  declared evidence requirement must have a supplier, and nothing may be supplied that nothing
  declares — per pack in hints mode, project-wide for a manifest's evidence list, because
  evidence ids are pack-local names. Without `--producers`, the configuration's own facts and
  evidence hints are the declaration, read in the direction `packs validate` never checks:
  validate holds every hint to the document, and lint holds the document to a producer. With
  `--producers`, an explicit manifest (`{"producersVersion":"1","facts":[...],"evidence":[...]}`,
  a closed input decoded through the strict carrier with its value domains checked, `-` for
  stdin) is the declaration instead, for an application whose producer set is wider than its
  hints. The defect this catches never errors at run time — a consulted pointer no source feeds
  is merely unknowable, every rule touching it escalates, and the system looks conservative
  rather than broken — which is why it is a build gate and why its status follows `packs test`'s
  discipline: a failed check exits 1, an unreadable declared document fails rather than skips,
  and a run in which nothing was checkable is reported skipped, never passed, and exits 1 too. A
  pack using the known draft-RFC collection quantifiers reports its fact half as a named
  `quantifier-scope` skip rather than either verdict, on ADR-0020's recorded narrowness — and
  the detection is operator-keyed so a data literal cannot silently suppress the gate. The
  payload is its own type with a skipped-carrying summary and `outputVersion` stays `"2"`. The
  conformance claim is unaffected and stated, in full and only, in `CONFORMANCE.md`, which no
  line of this entry restates.

## 0.14.0 - 2026-08-05

- **Run a project's instance matrix over MCP** (ADR-0021): a new `experimental_test_packs` tool
  runs every declared pack's instance matrix — or the one an optional `pack_id` names — through
  the same evaluator and the same comparison `jpack packs test` uses, and returns the payload that
  command already emits: each row's agreement or divergence, by the RFC 8785 canonical disposition
  compared byte for byte or the §8.4 error class and phase the row expects, with the derived
  coverage report of ADR-0014 beside each pack's rows, informing and never gating. The method for
  building a matrix has been served over MCP since ADR-0008 and the means to run one had not: a
  client with no shell in front of it was taught a regression discipline it could not execute, and
  the substitute — replaying rows through `experimental_evaluate` and comparing client-side —
  re-implements the comparison and drops the coverage report, which under-reports silently. The
  posture is unchanged: the tool reads the project tree the server was launched in, takes no path
  over the wire, holds no credential, opens no connection, and writes nothing at all — a matrix
  row is a rehearsal and not a decision, so it appends no audit record (ADR-0018) and consults no
  reviewed set (ADR-0019), the same split both records drew. A mismatching or skipped run is a
  successful call carrying its payload; tool errors are kept for what stopped the run from
  happening — a bad argument, an unknown decision id, a configuration that is there and will not
  load, or no configuration at all — while a pack or matrix unreadable inside a run is that pack's
  own in-band mismatch, exactly as the CLI reports it. A marshaled report over 16 MiB is refused
  with its size and the CLI command that streams the same report, never truncated: a truncated
  suite report would under-report silently. Both surfaces' payloads gain one member,
  `evaluatorSpecVersion`, so the applied contract version stays in band even for a run whose every
  pack was skipped. `outputVersion` stays `"2"`, and CONFORMANCE.md's claim-scope
  enumeration now names seven surfaces rather than six, held mechanically by the test that counts
  evaluator constructor sites; the conformance claim itself is unaffected and stated, in full and
  only, in `CONFORMANCE.md`, which no line of this entry restates.
- **Report the fact pointers a pack's conditions read** (ADR-0020): every `packs list --format
  json` row and every MCP `list_packs` row now carries `consultedFactPaths` — the pointers the
  pack's conditions read, sorted and deduplicated, from the same whole-document walk `packs
  validate` holds a configuration's fact-hint keys to, which recognizes a condition by carrying
  `op` and a string `path` rather than by the operator names this runtime happens to know. The
  list was computed and deliberately withheld, and the consequence was that a consumer needing it
  re-walked the document with a walk keyed to the operators it knew — which under-reports the
  moment a pack uses another fact-reading shape, invisibly, because a pointer never listed is
  never mentioned to the person who needed it. An application can now name the candidate pointers
  an unresolved disposition may be waiting on, and can check at build time that every consulted
  pointer has a producer. The empty string is the root pointer and is reported like any other;
  the list over-approximates by design — a condition-shaped object carried as data is listed too
  — so its values are candidate pointers from an untrusted document, never proof of a read. `outputVersion` stays `"2"`: an added member is backward-compatible under
  VERSIONING.md's machine-output rule, so the bump issue #73 asked for was declined in the open —
  it breaks every consumer that pins the version and buys nothing. Human `packs list` output is
  unchanged, and the row still reports what the document says rather than a verdict on it: a
  document that could not be read carries `[]` beside its `detail`, exactly as
  `evidenceRequirements` does. The conformance claim is unaffected and stated, in full and only,
  in `CONFORMANCE.md`, which no line of this entry restates.

## 0.13.0 - 2026-08-02

- **Pin the reviewed set, and refuse to decide under law that left it** (ADR-0019): `jpack packs
  lock` writes `jpack.lock.json` beside the configuration — the digest of the configuration's exact
  bytes and of every pack and graph it declares, generated, sorted, and byte-deterministic — and
  `jpack packs verify` names every difference from it: `config-drift`, `document-drift`,
  `document-missing`, `lock-entry-missing`, `locked-but-undeclared`, exit `1` on any. The file's
  *presence* is the whole of the opt-in: it is a sibling found by convention rather than a member
  declared in `jpack.json` (a configuration that named its own lock could rename it), so no
  `configVersion` moves, the configuration schema is untouched, and a project with no lock file
  behaves exactly as before. With one, the three deciding surfaces — `experimental evaluate`,
  `experimental graph evaluate`, and the MCP `experimental_evaluate` tool — hold the law that one
  evaluation applies to the reviewed set before evaluating — against the exact bytes about to be
  evaluated, never a second read of the path they came from — and refuse a mismatch fail-closed with
  the provisional code `JPS-LOCK-VERIFY` at exit `1`, naming both honest ways forward: declare the
  amendment with `packs lock`, or restore the reviewed bytes. `packs lock` refuses to write over a
  document the configuration declares, or to emit a lock past the byte limit its own readers apply;
  a matrix or a graph's rows are deliberately not pinned, because the surfaces that read them
  neither record nor decide. A run consults the reviewed set once and every check it makes is
  against that one revision; the lock is held to the shape its generator writes when it is read, and
  an entry recorded at a path the configuration does not declare is its own `path-mismatch`
  finding. `packs test`, `experimental graph
  test`, and `experimental evaluate-corpus` consult it never — the author's loop is free and only
  decisions are classified, the same split the audit trail draws. A pack named by path, or passed
  as text over MCP, is a draft: evaluated, never refused for being unlocked. Where an audit trail is
  configured, each record gains an optional `reviewed` member — `true` when every document applied
  was declared and its exact evaluated bytes matched the reviewed set, `false` for a draft, absent
  when the project keeps no lock;
  `recordVersion` stays `"1"`, because an added member is backward-compatible under the same rule
  VERSIONING.md applies to `outputVersion`. What this is *not*, stated in the record and in the
  documents: it is not a wall. Anything that can edit a pack can re-run `packs lock`, and this
  runtime cannot tell that from an author amending policy on purpose. It makes the amendment
  explicit and recorded. The conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.

- **Say which side to change when a `configVersion` is from a newer toolchain** (#69): a
  configuration declaring a plain integer above the newest version this runtime reads now earns a
  steer beside the accepted list — upgrade the runtime, and do not edit the declaration down,
  because that discards what the configuration declares. An unparseable declaration says nothing
  about which side is behind and keeps the unsteered message. Diagnostic text only; no surface,
  payload, or exit class changes. It was observed live: an agent refused on a `configVersion "3"`
  project by an older sandbox edited the declaration down, evaluated, and reverted — the incident
  ADR-0019 above is the structural answer to. The conformance claim is unaffected and stated, in
  full and only, in `CONFORMANCE.md`, which no line of this entry restates.

## 0.12.0 - 2026-08-02

- **Record evaluations when the project asks for it, and only then** (ADR-0018): `configVersion "3"`
  adds one root member to `jpack.json` — `"audit": {"dir": "<relative-dir>"}` — and declaring it is
  the whole of the opt-in. Each completed evaluation of `experimental evaluate`, `experimental graph
  evaluate` (one record per node plus one for the composite headline), and the MCP
  `experimental_evaluate` tool then appends one JSON line to `<dir>/evaluations.jsonl`: the
  timestamp, the surface, the pack's `id`, `version`, `specVersion` and the SHA-256 of its exact
  bytes, the facts and evidence documents as they reached the engine with the `evidenceSupplied`
  flag that keeps an omitted document distinct from an empty one, and the disposition as the RFC
  8785 canonical bytes the run itself produced. `packs test`, `experimental graph test`, and
  `experimental evaluate-corpus` reach the same evaluator and record nothing — a matrix row is a
  check on a pack, not a decision anyone took — and a refused evaluation records nothing either,
  because it produces no disposition at all. A graph run is one run for that purpose: its node
  records are held and written together with the composite, so a run refused at its third node
  leaves nothing for the first two. A record that cannot be written refuses the run with exit `4`
  and the provisional code `JPS-AUDIT-WRITE`, reporting no disposition; the evaluation is never
  influenced, having already completed. The append goes through the directory handle
  `internal/fssecure` already holds open on the configuration's own directory, under exactly the
  refusals a read is held to plus two of the write's own — an existing trail is opened without
  `O_CREATE` and an absent one exclusively, so a symlink swapped in behind the check loses the race
  instead of being followed into existence, and a trail file with more than one link is refused
  where the platform reports the count — and no surface is handed a pathname. `packs validate` gains
  one check on the configuration itself, `audit-dir-inside-root`, which resolves the declared
  directory's final component because everything written beneath it resolves through that component,
  so a directory that leaves the project — a symlink out of it included — fails the gate instead of
  failing every later evaluation. Every record carries a run id, one per invocation, and a graph
  run's composite line is that run's commit marker: a flat append cannot be atomic against an I/O
  failure partway through a write, so a reader tells a complete run from an abandoned one by that
  rule rather than by trusting the writer. Records name the build that produced them, the bundled
  artifacts evaluated against, the graph's `formatVersion` and document digest, and the draft-RFC
  label whenever the payload carries one; inputs are recorded as JSON values, compacted by the line
  encoder rather than kept as source bytes. A reviewed record also names the revision that made its
  claim true — `reviewedSet` carries the lock's own digest, its `lockVersion`, and the configuration
  digest compared — because the lock is replaced in place and the Boolean alone is a claim nothing
  outside the run can re-derive. On unix the trail file is kept owner-only; on Windows a
  Go file mode sets the read-only attribute and does not restrict the DACL, so confidentiality there
  is the containing directory's ACL. Two consequences worth reading before upgrading a project: declaring `audit` requires
  `configVersion "3"`, which an older runtime refuses as unsupported while naming what it accepts;
  and the three evaluating surfaces now resolve the project configuration on every run, so a
  configuration that *is there* and cannot be read now refuses an evaluation whose pack was named by
  path or passed as text, where it previously succeeded without the configuration being read at all.
  A project that declares no `audit` member, or none at all, is written to by nothing and behaves
  exactly as before. The conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.

## 0.11.0 - 2026-07-30

- **Say what a facts document is, where the mistake happens**: the `experimental_evaluate`
  tool's `facts` description and the CLI `--facts` help now state that the facts document is
  the nested document fact pointers descend into — `{"request":{"type":...}}` for the pointer
  `/request/type` — and never a flat object with pointer-named members, a shape that mirrors
  how `jpack.json` fact hints are keyed and does not resolve the pointers a pack spells
  unescaped. Help text only. A preflight refusal of the all-pointer-named shape was drafted
  and withdrawn under review: a pack can declare the escaped pointer `/~1a~1b`, which reads
  exactly a member literally named `/a/b`, so the shape is a legal facts document and §8.2
  permits no refusal of it. The conformance claim is unaffected and stated, in full and only,
  in `CONFORMANCE.md`, which no line of this entry restates.

- **`author_graph` grows the testing and declaration steps** (ADR-0008's surface; method text
  only): a new step walks writing the graph matrix and running `experimental graph test` —
  `expectedNodes` is what pins an upstream node, the coverage report informs and never gates,
  expectations come from the source statement and never from a run, and a probe that cannot be
  constructed is a question for the policy text, not a row to force — and the hand-over step now
  proposes the `jpack.json` graphs entry (configVersion `"2"`, ADR-0017) beside the document,
  with the human committing the configuration edit exactly as they commit the graph. No
  evaluation surface changes. The conformance claim is unaffected and stated, in full and only,
  in `CONFORMANCE.md`, which no line of this entry restates.

## 0.10.0 - 2026-07-30

- **Declare graphs in `jpack.json`, and walk them like matrices** (ADR-0017): `configVersion`
  becomes `"2"` — this runtime reads both `"1"` and `"2"`, and a `"1"` configuration keeps
  loading everywhere unchanged — and a `"2"` configuration may declare `graphs`: the project's
  own name for each graph, its document path, and optionally its rows document. `experimental
  graph test` and `experimental graph validate` with no argument then walk the declared graphs
  (`--id` selects one), each entry exactly the path-named form's run, rows and coverage
  included; the path-named forms are unchanged. A test walk in which no row ran reports
  `skipped` and exits 1 — a green gate over nothing tested is not a pass — while the validate
  walk reports zero declared graphs as `skipped` at exit 0. Declaring a graph is the one thing
  that costs `configVersion "2"`, which an older runtime refuses as unsupported while naming
  what it accepts; the schema's own `if/then` states that gate once, and `packs schema` now
  reports `supportedConfigVersions` beside the newest version. This partially supersedes
  ADR-0015's determination that graphs stay out of `jpack.json` (its verb-and-payload
  separation stands: nothing graph-shaped enters `packs test`), and reverses the 0.9.0 entry's
  sentence that the stable `jpack.json` shape was untouched by the experimental surface —
  reversed here, not edited there. The `graphs` member and the walk are part of the
  experimental surface and vanish with it. The conformance claim is unaffected and stated, in
  full and only, in `CONFORMANCE.md`, which no line of this entry restates.

- **Report derived coverage in `experimental graph test`** (ADR-0016): the payload carries a
  `coverage` array beside its rows — per node, ADR-0014's own pack derivation renamed
  `node:<nodeId>:<packProbe>`, witnessed by a row's `expectedNodes` entry and, for the declared
  result node, by the row's headline expectation (the composite headline is that node's
  disposition echoed, so it is one probe family, not two); per edge, `edge:<index>:resolved` and
  `edge:<index>:unresolved`, each derived only while the upstream's declarations can reach that
  branch and witnessed by the upstream node's expected disposition kind. One graph-specific
  narrowing: an edge-fed required requirement can never be absent under the default
  `onUnresolved` — a caller entry for an edge-fed requirement is refused, so the state set is
  closed — and its `missing-required-evidence` probe is then not derived rather than pretended
  to. Coverage informs and never gates: no status or exit code moves, witnesses pass the same
  strict disposition gate every comparison shares, and what ran never witnesses — only what the
  rows expect. `coverage` is an additive member, so `outputVersion` is unchanged. The shipped
  fixture's rows now pin the screening node their unresolved row is named for — a fixture
  defect this report found. The conformance claim is unaffected and stated, in full and only,
  in `CONFORMANCE.md`, which no line of this entry restates.

## 0.9.0 - 2026-07-30

- **Add `experimental graph test`**: run a graph matrix — rows carrying one inputs document and
  exactly one expectation each — and judge every row exactly as a pack matrix row is judged:
  the RFC 8785 canonical §8.3 byte comparison, applied to the composite headline and to every
  node a row names in `expectedNodes` (an unnamed node is unchecked, the row author's stated
  choice), or the §8.4 class and phase a refusal row expects. A row whose expectation is not a
  legal disposition is the row's own mismatch, never compared loosely — the same strict gate
  every comparison shares. Exit 0 when every row matched, 1 otherwise; graphs and rows stay
  path-named, and the stable `jpack.json` shape is deliberately untouched by this experimental
  surface. The conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.

- **Add two method prompts, `present_pack` and `author_graph`** (ADR-0008's surface, grown to
  six): `present_pack` guides presenting one pack to an audience grounded in the document
  alone — every statement traceable to a member, the representation labeled as one reading,
  omissions stated, and no outcome ever simulated in place of an evaluation; `author_graph`
  guides composing existing packs into an experimental graph document — declare only
  relationships the source states, check both ends of every verbatim edge (a permission is
  not a performed act), record verbatim what cannot be declared, and hand the proposal to a
  human, the packs themselves never edited. `author_pack` now names `specVersion`
  `0.2.0-draft` — the one version the experimental evaluator admits — where it previously
  named `0.1.0-draft` and steered its own step 7 into a §11 refusal. Method text only; no
  evaluation surface changes, and the conformance claim is unaffected and stated, in full and
  only, in `CONFORMANCE.md`, which no line of this entry restates.

- **Report derived matrix coverage in `packs test`** (ADR-0014): each entry whose matrix loaded,
  whose pack the evaluator admits, and whose declarations derive any probe carries a
  `coverage` array — the probe classes the pack's own
  declarations derive (one per producible
  declared outcome — one a rule, exception, or fallback names — then `not-applicable`, `missing-required-evidence`, `unknown`, `conflict`,
  `exception-escalation`, and `no-match`, each only where the pack makes it reachable), and
  which of them some row's expected disposition witnesses. Coverage informs and never gates:
  no status or exit code moves, a probe's detail states "no row expects this" and nothing more,
  and probes no expectation can witness (a forced outcome, the ordered-comparison type probe)
  are not derived rather than pretended to. `coverage` is an additive member, so
  `outputVersion` stays `"2"`; the §8 reason vocabulary is now exported from the evaluator
  package so the derivation reads the strings the resolver writes. The conformance claim is
  unaffected and stated, in full and only, in `CONFORMANCE.md`, which no line of this entry
  restates.

- **Record the applicability stage in the trace**, so no disposition an authored applicability
  decides arrives over an empty one. §8 step 1 is the single stage that can decide an entire
  evaluation, and both of its terminal branches returned before any exception or rule was
  reached: a pack whose applicability evaluated `false` or `unknown` produced a
  `not-applicable` or `unresolved` disposition with an empty `trace[]` — a record naming no
  condition a reader could place the disposition against, and the same record whatever the
  pack had asked. An authored applicability is now recorded whatever it evaluates to, as an
  entry whose `stage` is `applicability`; an omitted one is the literal `true` with no
  authored condition to report and still records nothing — so a pack without one that stops
  at the §8 step-2 evidence gate still returns an empty trace, with the retained reasons as
  the account. The entry carries no `id`, applicability being one unnamed condition on the
  pack rather than an authored declaration with one, so `id` is now `omitempty` and the human
  renderers print such an entry as its stage alone — both of them through one function,
  rather than the two copies of that formatting that had to agree by inspection. The
  `explain_disposition` prompt's trace walk names the new stage and what a terminal
  applicability means, so a narration reports the pack declining the question or failing to
  reach it instead of a rule that did not fire. `stage` gains a value within an unchanged
  member and `outputVersion` stays `"2"`, on the 0.7.0 precedent that a value change within
  unchanged members is not a protocol break; a consumer matching `stage` exhaustively must
  accept `applicability` beside `exception` and `rule`, exactly as a consumer matching
  `tool.name` had to accept `jpack`. The trace remains informative — ADR-0014's refusal of
  trace-based coverage turns on that, and nothing here pins a trace minimum or invites
  coverage to read one — and the conformance claim is unaffected and stated, in full and
  only, in `CONFORMANCE.md`.

## 0.8.0 - 2026-07-30

- **Add an experimental graph surface** (ADR-0015), prototyping the composition the
  specification's RFC 0002 (Draft) proposes: `experimental graph validate | evaluate | explain`
  read a closed-schema graph document — `formatVersion` `"1"`, distinct from the document's own
  identity `version`, echoed in payloads as `formatVersion` beside `graphId` and `graphVersion`
  — and `experimental graph schema` prints the schema those documents are held to. A graph
  composes packs the project's `jpack.json` declares into a directed acyclic
  structure — a node references one configured decision id, and an edge feeds an upstream
  node's outcome downstream as a fact written at an RFC 6901 pointer, as tri-state evidence
  availability (`present` for an outcome; the edge's declared `onUnresolved`, default
  `unknown`, otherwise), or both. Duplicate and overlapping fact targets, evidence targets fed
  twice, cycles, and over-deep pointers are validation errors; a feed colliding with a
  caller-supplied input is a refusal, never a merge. Evaluation runs every node in
  deterministic topological order, each as one ordinary experimental evaluation by the
  unchanged engine; the composite payload is an envelope of per-node §8.3 dispositions with
  the declared result node's echoed as its headline and every requested handoff aggregated
  beside it, and a node the engine refuses refuses the whole run with the node named and its
  §8.4 class intact. No JPS version defines a graph, a composition, or a composite result:
  every payload is labeled a non-normative runtime convention, the surface may change or be
  removed without compatibility promise, and the conformance claim is unaffected and stated,
  in full and only, in `CONFORMANCE.md`, which no line of this entry restates.

## 0.7.0 - 2026-07-29

- **Rename the command binary to `jpack`**, dropping the `judgment-pack` executable and the
  short-alias arrangement: release archives now carry one binary, `jpack`, built from
  `cmd/jpack`. The long name was the friction a two-binary alias only papered over, so while
  the project has no downstream users the alias becomes the name. The project, repository,
  archive names (`judgment-pack_<version>_<os>_<arch>`), GHCR image
  (`ghcr.io/judgment-pack/judgment-pack`), and MCP registry identity
  (`io.github.Judgment-Pack/judgment-pack`) are unchanged; the executable inside them is
  `jpack`, the OCI entrypoint is `/jpack`, `--version` prints `jpack <version>`, and the MCP
  `serverInfo.name` and every payload's `tool.name` now carry the value `jpack`. That is a
  value change within unchanged members, so `outputVersion` stays `"2"`; a consumer matching
  `tool.name == "judgment-pack"` must match `jpack` instead. The conformance claim is
  unaffected and stated, in full and only, in `CONFORMANCE.md`, which no line of this entry
  restates.
- **Remove the diagram surface entirely** — the `packs diagram` CLI command, the
  `get_pack_diagram` MCP tool (added 0.6.0–0.6.2), and the internal renderer. Mermaid is a
  format, not universal: clients render it unevenly, and a fixed picture is one reading of a
  pack among many. Representation belongs to the interpretation layer — a client's model
  presenting the document to its audience, grounded in `get_pack` — and, later, to an MCP
  Apps surface the server carries. Removed by the maintainer's decision while the project has
  no downstream users; the conformance claim is unaffected and stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.
- **Harden the authoring method prompts against test-satisfying pack edits**, from live agent
  behavior: `author_pack` now states that `evidenceRequirementRefs` is a citation the evaluator
  never reads, and `test_pack` now names the arbiter for every matrix divergence — the policy
  text — with the rule that the pack is never weakened to make an author's own expectation
  pass, and that `missing-required-evidence` usually indicts the row's evidenceAvailability.
  Method text only; no evaluation surface changes, and the conformance claim is stated, in
  full and only, in `CONFORMANCE.md`, which no line of this entry restates.

## 0.6.2 - 2026-07-29

- **Add the `get_pack_diagram` MCP tool**: one declared pack as the deterministic Mermaid
  flowchart the CLI's `packs diagram` emits — same document, same bytes, on the same strict
  carrier decode every other surface uses. Motivated by live agent behavior: with only
  `get_pack` available, a model asked for a diagram fetches the document and draws its own
  paraphrase; with the rendering one tool call away, the deterministic picture is the path of
  least resistance, and the tool's description says plainly to use it verbatim. The
  conformance claim is stated, in full and only, in `CONFORMANCE.md`, which no line of this
  entry restates.

## 0.6.1 - 2026-07-29

- **`packs diagram` lays the flowchart out in the resolution model's reading order**:
  applicability, evidence, exceptions, rules, outcomes, then the terminal states, ranked
  top-to-bottom with invisible edges — the reader follows the pack's own evaluation flow
  instead of a renderer's packing. Rendering only; no evaluation surface changes, and the
  conformance claim is stated, in full and only, in `CONFORMANCE.md`, which no line of this
  entry restates.

## 0.6.0 - 2026-07-29

- **Add `packs diagram`**: render one declared pack as a deterministic Mermaid flowchart —
  applicability, evidence requirements, rules, exceptions, outcomes, fallback, and escalation,
  in document order, the same bytes on every run. Member nodes quote the document;
  resolution-state nodes (not-applicable, unresolved, no rule fired) are synthesized and
  labeled as what they are. A reading aid derived from the pack, never a second statement of
  it: it adds no member, decides nothing, and diagrams a document exactly as written whether
  or not it validates. GitHub and VS Code render the output in fenced blocks labeled
  `mermaid`. Evidence draws `reads` edges for what conditions actually test
  (`evidence-present`) and `cites` edges for `evidenceRequirementRefs` citations; escalating
  unknowns route to an unresolved node — only `escalation.triggers` decides a handoff;
  colliding sanitized ids stay distinct vertices; labels neutralize the renderer's hazard
  bytes (backticks, `%%` directives, entity-lookalike `#`, empty labels); the frontmatter
  title is a quoted YAML scalar; and the document is decoded once, by the same strict carrier
  every other surface uses, with resource limits refused as operational (exit 4), not
  invalid.
- **Add the `explain_disposition` method prompt** (MCP `prompts` capability, ADR-0008), the
  fourth beside `author_pack`, `test_pack`, and `fix_pack`: non-normative guidance for
  narrating an evaluation payload strictly from the record it carries — ground every
  sentence in a payload or pack member, walk the `trace[]` in order, show how the
  disposition follows from it, and hold the line: the narrative must not soften, overrule,
  or extend the disposition, and the payload asserts nothing about the wisdom of acting on
  it (JPS §3.5). The evaluator's conformance claim is stated, in full and only, in
  `CONFORMANCE.md`, which no line of this entry restates.

## 0.5.0 - 2026-07-28

- **Distribute the released binary as an OCI image and publish it to the MCP registry**
  (ADR-0013). Post-gate release jobs build a `scratch` image from the published release
  archives — never a rebuild — push it to `ghcr.io/judgment-pack/judgment-pack`
  (linux amd64/arm64) under the immutable version tag, execute it anonymously on native
  runners of both architectures, and only after that passing run attest the digest,
  fast-forward `latest` (non-prereleases only), and publish the server to the official
  MCP registry as `io.github.Judgment-Pack/judgment-pack` via GitHub OIDC. Released
  image version tags are refused rather than overwritten, and an image whose smoke test
  fails is left unpromoted, unattested, and unpublished. `docs/mcp-clients.md` documents
  the container and registry install paths. The image carries the same `CONFORMANCE.md`,
  `LICENSE`, `NOTICE`, and `THIRD_PARTY_NOTICES` the archives do; the conformance claim
  is stated, in full and only, in `CONFORMANCE.md`, which no line of this entry restates.
  Nothing about the runtime itself changes: local execution, keyless, network-free, no
  HTTP surface (ADR-0004).
- The pre-gate release archive smoke matrix gains native `linux/arm64`
  (`ubuntu-24.04-arm`); previously that platform was published without ever being
  executed.
- CI validates the rendered MCP registry `server.json` template against the vendored
  registry schema — and against the server-side rules the registry enforces beyond it,
  learned live during the release candidates: an OCI package carries its version in the
  `identifier` tag and must not have a `version` member.

## 0.4.0 - 2026-07-28

- **Add the `jpack.json` project convention** (ADR-0012), a **non-normative convention of this
  runtime** and not part of the Judgment Pack Specification. It gives a project one name per decision
  that works identically from a shell, a CI step, and an agent's tool call. It is optional end to end:
  every command still takes a pack by path, every MCP tool still takes one as text, and a project
  without the file loses no capability. The configuration is selected by `--config`, then
  `JPACK_CONFIG`, then `./jpack.json`, and its schema is closed — every member it does not name is
  rejected, so a misspelled key is an error rather than an intention silently dropped. The published
  schema pins `configVersion` to the one value this runtime accepts, so a configuration held to those
  exact bytes in an editor or a CI step is held to what the runtime will actually read.
  - **New top-level `packs` namespace.** `packs list` reports the resolved inventory (the project's
    decision id, the pack document's own id and version, path, description, and `expectedVersion`
    status). `packs validate [--id X]` checks the configuration and then six named steps per pack —
    path containment, document validation, the `expectedVersion` pin, the optional filename
    cross-check, the hint keys, and matrix well-formedness — each reported as `passed`, `failed`, or
    `skipped`, so a check that passed is distinguishable from one the configuration never asked for.
    `packs test [--id X]` runs each pack's instance matrix through the **experimental** evaluator,
    which its help says plainly. `packs schema` prints the embedded configuration schema, on the same shape and with
    the same `--write` guards `spec schema` has. `packs validate` and `packs test` each exit `1` on any
    failure, so the CI gate is one line: `judgment-pack packs validate && judgment-pack packs test`.
  - **A project's matrix rows are the specification corpus's own case-carrier shape**, and they are run
    by the same code: `id`, `facts`, `evidenceAvailability`, `supportedExtensions`, and exactly one of
    `expectedDisposition` and `expectedErrorClass` (with an optional `expectedErrorPhase`). A row with a
    disposition passes on RFC 8785 canonical byte equality; a row with a class passes when the
    evaluation is refused with that class and phase. A builder's row is a corpus row once it names
    its pack fixture — the one member a corpus row adds, because a project matrix names its pack in
    the configuration — and a pack that declares no matrix is reported **skipped** rather than passed.
    A run in which no row ran at all is reported **skipped** and exits `1`: a green gate over zero rows
    would say a project was tested when nothing was.
  - **`configVersion` is a single integer as a string**, on the `outputVersion` precedent rather than
    semantic versioning; `"1"` is the only accepted value, and anything else is refused as `unsupported`
    with a message naming what this runtime does accept. **There is no templating, no target or
    environment blocks, and no selection**: a templated pack was never the pack anyone reviewed,
    environments are one file per environment by convention, and choosing which decision to ask stays
    with the application. Approval is your pull request; there is no approval state in the file.
  - **Identity is stated once and referenced three times.** The pack document's `id` and `version`
    members are what a pack is. `expectedVersion` in the configuration, the optional
    `<decision-id>-<semver>.pack.json` filename, and the new `packId`/`packVersion` payload members are
    each a *validated reference* to that statement: any of them may disagree with the document, every
    disagreement is an error, and none of them can win one. The filename convention is never required —
    a file named anything else has that check `skipped` — and it is binding when followed, on both the
    decision id and the version.
  - **Additive payload members, no protocol-version change.** Every evaluation payload, and every
    evaluation-corpus row, now carries `packId` and `packVersion`, read off the document that was
    actually evaluated. Two `VERSIONING.md` rules, read together, keep **`outputVersion` at `"2"`**:
    its compatibility-dimensions clause makes a break in machine-output compatibility the thing that
    increments the protocol version, and its MINOR bullet classes an added output field as a
    backward-compatible change. A consumer that never reads these members reads the payload it read
    before. A row or payload that produced no disposition carries neither member: there was no
    evaluation to read an identity off.
  - **`experimental evaluate --pack-id X`** resolves one decision id through the configuration
    (honoring `--config` and `JPACK_CONFIG`). It is mutually exclusive with the pack argument;
    supplying both, or neither, is an invocation error rather than a precedence rule. It is documented
    in the README command block and in the builder's guide, and it reads through the same rooted
    reader every other project read uses. It yields the pack's *bytes*, never a pathname for the
    generic reader to open again: a returned pathname would have to be reopened as a second
    operation on a filesystem that may have changed in between, which is precisely the interval the
    handle-bound reader below exists to remove.
  - **New MCP tools `list_packs` and `get_pack`**, and an optional `pack_id` argument on
    `experimental_evaluate` (mutually exclusive with `pack`, with the same presence and null-rejection
    discipline the existing arguments have). The server reads `JPACK_CONFIG` or the directory it was
    launched in and takes no path over the wire (ADR-0006); with no configuration, `list_packs` answers
    **empty with an explanation of where the runtime looked** rather than failing. `get_pack` serves a
    document that was read and did not decode with a status of `undecodable` and a `detail` saying why,
    rather than calling it valid with empty identity members — the same thing `list_packs` says about
    the same file. Every tool's `inputSchema` stays a flat object: the pack/`pack_id` exclusion is
    stated in both property descriptions and enforced by the handler rather than advertised as a
    composed schema keyword a bridge may drop. The server stays read-only, keyless, and offline.
  - **Hints are non-normative agent guidance and the runtime never resolves one.** A `facts` hint is
    keyed by the RFC 6901 pointer a pack reads, an `evidence` hint by a declared evidence-requirement
    id, and each says in the project's own words where the value is held. This runtime holds no
    credential, opens no network connection, and never reads a source a hint names (ADR-0004,
    ADR-0006). The gathering is the agent's, and an unsourceable fact is reported `unknown` rather than
    guessed, so the pack escalates instead of deciding on an invention. Because nothing else ever
    resolves a hint key, `packs validate` checks it against the pack document: an `evidence` key must
    be a declared evidence-requirement id, and a `facts` pointer must be one some condition reads or an
    ancestor of one. A misspelled key is a failed check rather than an instruction an agent follows.
  - **Every file access is bound to a handle held open on the configuration's own directory** through
    the new `fssecure.Relative` and `fssecure.Root`. A path that escapes is refused **twice**: when the
    configuration is validated, before anything is read, and again at read time, where resolution
    against the handle catches an escape through a symlinked component that a lexical check cannot
    see. The read-time half is a handle rather than a pathname so that **containment holds through the
    open and not merely up to it** — a pathname checked and then opened leaves an interval in which an
    intermediate directory component can be swapped for a symlink pointing out of the root, and the
    open follows it, with a post-hoc check on the opened file unable to notice. `internal/fssecure`
    opens the project directory once, at load, and resolves every later read relative to that handle
    through Go's `os.Root`. A final component that is a symlink is still refused whatever it points at,
    and only a regular file is read. Every surface that reaches a pack through the configuration takes
    this one reader — none is handed a pathname to open itself — and `packs validate` asks its
    containment question of the same handle, so a symlinked-component escape fails the check named for
    containment rather than the one after it. The project's root is the handle's own directory rather
    than a second derivation from the configuration path, so the root and the configuration bytes
    cannot describe two different directories.
  - **The minimum Go version is now 1.24** (from 1.21). `os.Root` is the standard library's
    handle-bound opener and is the containment primitive above; hand-rolling one per platform to keep
    an older floor would be reimplementing a security primitive for no gain. The release workflow
    continues to pin its own supported toolchain independently.
  - **A configuration must declare at least one pack.** The schema's `packs` object carries
    `minProperties: 1`, and the test runner independently demotes any run that executed zero rows to
    `skipped` regardless of how many packs were selected. Either alone would leave a hole: without the
    schema constraint an empty project is a valid configuration, and without the runner's demotion any
    other route to an empty selection reports a clean run over nothing.
  - New documentation: [`docs/building-with-packs.md`](docs/building-with-packs.md), the builder's
    guide — the packs-as-code lifecycle, the three-owner model (the application selects, the agent
    gathers and never invents, the pack judges, with `not-applicable` as the misrouting net), hints in
    practice, `expectedVersion` discipline, the filename convention, and the
    data-sufficiency-as-another-pack pattern. A README section and an
    [`docs/mcp-clients.md`](docs/mcp-clients.md) section cover the same ground briefly. Every new help
    text, tool description, and label is **reference-only**: `packs test` says where the evaluator's
    conformance claim is stated and states no part of it, and the claim-surface inventory now walks the
    new CLI help texts and the new MCP tool descriptions and asserts them by name.

- **Take the §3.4.1 conformance decision, and add the root [`CONFORMANCE.md`](CONFORMANCE.md) it is
  stated in** (ADR-0011). This entry is **reference-only**, deliberately: §3.4.1 fixes the entire form
  such a statement may take, so the class, the version scope, the corpus, the results, the evidence and
  its limits, the activation point, and everything not asserted are in that file and in no other
  sentence in this repository — a partial restatement here would be the partial form §3.4.1 forbids.
  Read `CONFORMANCE.md` for all of it; what follows is what changed in this runtime to make the
  decision takeable, and each item is a change to behavior, output, or documentation rather than a
  restatement of the file. Activation is not release-conditional — §3.4.1 requires no tag — so a
  development build from this history behaves exactly like a released one, and `CONFORMANCE.md` states
  where activation begins and how long it persists.
  - **Breaking: the evaluator now evaluates only a pack declaring `specVersion` `0.2.0-draft`.** §11
    makes the declared value exact — an unedited `0.1.0-draft` pack "must be re-declared before an
    implementation claiming this draft evaluates it" — so a pack declaring any other version is refused
    as `pack-not-conformant` in the `preflight` phase with the new
    `JPS-EVALUATION-PACK-SPEC-VERSION` code, on `experimental evaluate`, `experimental evaluate-corpus`,
    and `experimental_evaluate` alike, with and without `--rfc0008-quantifiers`. There is no legacy path.
    **Migration is one edit per pack:** change the `specVersion` string to `0.2.0-draft` and nothing
    else, because §11 says that version changes no part of the document format — every member, every
    cross-field rule, and every document-conformance verdict of §§3.1–3.3 is unchanged. Document
    validation is untouched: `spec validate` still validates a `0.1.0-draft` pack against its own
    published schema, and document conformance needs no evaluator (§3.4). This supersedes ADR-0010's
    rejection of that behavior, which was sound only while nothing was claimed.
  - **The §10 limits the class requires are supplied first**, which is the precondition ADR-0010
    deferred and named. `resource-exhaustion` is now reachable on the ordinary Core path and not only
    under `--rfc0008-quantifiers`: an **evaluation-work limit of 20,971,520 units** per evaluation
    (`DefaultCoreWorkLimit`, configurable per evaluation) is charged over every condition node, §8
    iteration, pointer resolution, and compared byte, using the accounting model the draft-RFC prototype
    already documented — so one model now serves both paths, plus one unit per authored evidence
    requirement, exception, and rule, charged before §8 step 1. Each condition tree's charge completes
    before any predicate in it runs, so an exhausted limit is an explicit `resource-exhaustion` error in
    the `evaluation` phase with no disposition and no partial state, never a truncated result. The
    number is **derived in code** as twice the carrier's 10 MiB per-document byte cap, so it cannot
    drift from it. That ratio is an arithmetic fact about two numbers and **gives no whole-evaluation
    guarantee**: three documents may be admitted, and a unit is charged per use rather than once per
    admitted byte. Every row of the bundled corpus charges under 1,000 units, which measures those rows
    and bounds nothing else.
  - The **collection-size limit is the carrier's 250,000-node cap**, documented as the §10 limit it is
    rather than duplicated as a second mechanism: every input is admitted under that cap, so no admitted
    document holds a larger collection and Core constructs none of its own. Reaching it is
    `malformed-input` in the `preflight` phase, which is §10's own phase split and stricter than an
    evaluation-phase check of the same bound.
  - **The `experimental` namespace stays and no command is renamed**; what changes is what it says.
    "Experimental" now means only what it always meant about stability — this surface may change or be
    removed without compatibility promise — and every surface that denied a claim is now **reference-only**:
    the CLI help, the human output header, the corpus label, the MCP tool descriptions, the `test_pack`
    prompt, the draft-RFC prototype note, the README, and the docs each say that the conformance claim is
    stated, in full and only, in `CONFORMANCE.md`, and no sentence outside that file states any part of
    it. That is §3.4.1's requirement and not a style choice: it fixes the entire form a claim may take, so
    a surface naming the class and the version while omitting the corpus version, the results, and the
    every-row statement would be making a partial claim §3.4.1 forbids. The rule is **enforced over the
    maintained prose too**, not only over the runtime's output: the inventory test walks this CHANGELOG's
    Unreleased section, the README, every document under `docs/`, the decision record, and the *rendered*
    MCP prompts, and it fails on an assembled claim — one statement holding the class, the exact version,
    and the corpus version or its results — as well as on a claiming or denying phrase. Two dated records
    (ADR-0007, ADR-0010) and released sections of this file are outside the walk, since neither is a
    statement about the current posture and rewriting decision history to match one would be the worse
    defect.
  - **Breaking, with `outputVersion` incremented from `"1"` to `"2"` on every payload.** The in-band
    `conformanceClaim` member — which carried `"none"` — is **removed** and replaced by
    `conformanceClaimReference`, whose value is the fixed string `"CONFORMANCE.md"`: a locator, not a
    claim. Renaming a member breaks a consumer that read the old name, and
    [`VERSIONING.md`](VERSIONING.md) requires a change that breaks machine-output compatibility to
    increment the protocol version deliberately, so it is incremented — for every command's payload, not
    only the evaluation ones, because one protocol version describes one output contract.
    **Migration:** read `conformanceClaimReference` where `conformanceClaim` was read and expect the fixed
    value `"CONFORMANCE.md"`; a consumer that asserted `conformanceClaim == "none"` should instead treat
    the reference as opaque and read the claim from that file. Branch on `evaluatorSpecVersion` (still
    `"0.2.0-draft"`) for the contract version, and on `specVersion` for the pack's own — the two must now
    agree for a pack to be evaluated at all. A consumer that pins `outputVersion` must accept `"2"`; every
    other member of every payload is unchanged.
- Bundle JPS `0.2.0-draft` alongside `0.1.0-draft`, imported from the specification tag
  `v0.2.0-draft` with the maintainer tool. The new bundle adds the evaluation corpus of §3.4.1 — its
  manifest, that manifest's schema, and the four pack fixtures its twenty rows name — which the
  import tool now carries for any specification version that publishes one. `spec validate` accepts a
  pack declaring either version and still selects the schema by the version the document itself
  declares; `spec schema`, `spec test-conformance --spec-version`, `version`, `get_schema`, and
  `describe_runtime` all reach both. **No default changes**: every surface that selects a version for
  a caller who named none still selects `0.1.0-draft`. The release gate now verifies the lock of
  every bundled version rather than only the default one, and the one `artifactProvenance` string in
  the runtime description now describes every bundle, so a development snapshot in a
  non-default version can no longer hide behind the default version's provenance.
- Align the EXPERIMENTAL evaluator to the evaluator conformance class of Core `0.2.0-draft`
  (ADR-0010), under the `experimental` namespace and claiming nothing *as that change landed* — JPS
  §3.4.1 defines the one form an evaluator-conformance claim may take, and taking that decision was
  left to a separate ADR, which the entry above is. The contract is applied to a
  pack of either bundled version whatever that pack declares, so every evaluation payload and every
  `evaluationError` now names the contract's own version in a new `evaluatorSpecVersion` member beside
  the pack's `specVersion`: §11 says these semantics existed for no consumer under `0.1.0-draft`, so a
  payload carrying only the pack's version would read as a `0.1.0-draft` disposition, which does not
  exist. Three normative sections are implemented:
  - **§8.2 input preflight.** Inputs are admitted in Core's order — pack, facts, evidence,
    required-extension set — and the preflight completes before §8 step 1, so no result can outrace
    an input error: a pack whose applicability is false, presented with an evidence document carrying
    an undeclared key, is now the input error rather than the `not-applicable` disposition. An omitted
    evidence document is the implicit empty object, the only form its absence takes.
  - **§8.3 portable disposition.** Under `--format json` without `--pretty`, the `disposition` member
    is now written in its RFC 8785 canonical form, produced by a new stdlib-only `internal/jcs` encoder
    over the strings, arrays, and objects a disposition is made of. `--pretty` indents the whole
    payload and reaches inside that member too, so under it the member order and both sets stay
    canonical and the exact bytes do not appear; §8.3 requires canonicalization where a byte comparison
    is required, so a comparison recanonicalizes either side it did not produce. `handoff` gains
    `triggeredBy`, the retained reasons that triggered a request, present exactly when the state is
    `requested`. Canonicalization is also the one place that refuses a disposition §8.3 forbids, so no
    value assembled outside the engine can violate any invariant that section states about the
    disposition alone: the `kind`, `handoff.state`, and reason vocabularies, its three presence rules,
    the exact reason set of a `not-applicable` result, and `triggeredBy` being a subset of `reasons`.
    **Breaking for a consumer of the experimental payload:** the disposition no longer echoes the
    pack's escalation target, which §8.3 keeps out of it; the target moved to a sibling
    `handoffTarget` member. Human output is unchanged prose, now naming the triggering reasons.
  - **§8.4 error contract.** Every refused evaluation reports exactly one of the four Core classes in
    band, as a new `evaluationError` member carrying `class` and `phase`, with no disposition at all;
    the existing `JPS-*` codes stay beside the class as the finer detail. The classes are evaluated in
    Core's fixed order, which is the preflight order, so an unsupported required extension is now
    reported as `unsupported-required-extension` rather than folded into
    `JPS-EVALUATION-PACK-NOT-CONFORMANT`, and a malformed input outranks it on the same inputs.
    Reaching a limit while admitting an input is `malformed-input`, and that now includes the input
    byte limit on every surface: the CLI reports an oversized input inside the preflight instead of
    refusing it at the read, so it carries a class and takes its place in the fixed order — an
    oversized facts document no longer outranks a non-conformant pack. `resource-exhaustion` is the one
    class of the evaluation phase, and as this change left it, it was reached only by the
    `--rfc0008-quantifiers` work budget — no evaluation-work charge was levied on the Core path at all.
    The conformance-claim entry above closes that gap in the same release, so the `resource-exhaustion`
    a consumer sees is the Core path's too. Both surfaces report the same envelope: an `experimental_evaluate` refusal
    is an in-band MCP tool error whose `structuredContent` is the `evaluationError` payload the CLI
    writes, so the class, the phase, and `evaluatorSpecVersion` are machine-readable there too rather
    than sentences a client has to classify itself.
  - **§8.2 on the MCP surface.** `experimental_evaluate` now decodes each document argument's presence
    separately from its value, so the two meanings §8.2 gives an absent and an empty evidence document
    stay apart on the wire: omitting the key is the implicit empty object and evaluates, while a key
    present with an empty string is a supplied document and is `malformed-input`. A present-but-empty
    `pack` or `facts` likewise enters the preflight — `pack-not-conformant` and `malformed-input` —
    instead of being reported as an unclassified missing argument, an absent required key stays an
    invocation failure with no class, and an explicit `null` is rejected as the argument-type error the
    declared string schema makes it.
- Add `judgment-pack experimental evaluate-corpus`, which runs the bundled evaluation corpus for one
  exact specification version and reports every row: the disposition compared as §8.3 defines
  disposition equality — both sides through the same canonicalizer, so a set's stored order is not a
  difference — or the expected §8.4 class and phase. Its output is labelled as corpus results in both
  formats and a mismatch exits 1. **A run is not a claim**: §3.4.1 makes corpus results the required
  and non-exhaustive evidence a statement of that class rests on, and this repository states one in full
  and only in `CONFORMANCE.md` (see the entry above). Run the verb for the current result rather than
  reading one out of a changelog, since a mismatching row would decide nothing by itself (§3.4). The
  verb is CLI only; the MCP surface does not expose it.

## 0.3.0 - 2026-07-28

- Add a DRAFT-RFC PROTOTYPE of the specification's RFC 0008 (Draft), bounded collection quantifiers,
  behind the new `judgment-pack experimental evaluate --rfc0008-quantifiers` flag (ADR-0009, under
  ADR-0007's experimental umbrella). The flag admits three condition operators — `exists`, `every`,
  and `uniform` — with the RFC's element re-rooting, its pinned empty-array values, its
  aggregate-depth bound of two, and a candidate work-accounting model the RFC itself leaves open.
  Every successful evaluation payload produced this way carries a new output member,
  `draftPrototype`, naming the operators used and stating that a pack using one is NOT valid under
  any published JPS version; a refusal carries no such member, because a grammar or work-limit
  failure is reported through the ordinary operational-error envelope. Four diagnostic codes are
  minted, `codeStability: "provisional"` like every other: `JPS-EVALUATION-RFC0008-GRAMMAR`,
  `JPS-EVALUATION-RFC0008-DEPTH`, `JPS-EVALUATION-RFC0008-SHAPE`, and
  `JPS-RESOURCE-EVALUATION-WORK-LIMIT`. **No conformance claim and no validation behavior changes**:
  `spec validate` is untouched and still rejects every pack using an operator, the evaluator without
  the flag refuses one for the same reason, the MCP surface does not expose the flag, and everything
  the draft grammar does not add is still held to full document conformance through the pack's Core
  projection. The operators belong to an open proposal that may never be accepted.
- Make §7.4 equality total in the EXPERIMENTAL evaluator. JSON numbers are compared as normalized
  tokens — sign, significant digits, adjusted exponent — rather than through arbitrary-precision
  arithmetic, so `1e3`, `1000`, and `1.0e3` are one value, `-0` equals `0`, and a pair no arithmetic
  type can hold (`1e999999999` against `2e999999999`) compares `false` instead of degrading to
  `unknown`. `equals`, `not-equals`, and `in` therefore always decide, and `uniform` needs no arm
  beyond RFC 0008's five clauses: an evaluator's inability to represent an admitted value is a
  resource condition, not a semantics two implementations would have to agree on. Ordered comparison
  is unchanged — still defined only over §2.2 decimal strings — and `spec validate`, the conformance
  corpus, and the exit classes are untouched.
- Add the MCP `prompts` capability (ADR-0008): three non-normative authoring-method prompts —
  `author_pack`, `test_pack`, `fix_pack` — served as static, versioned text that the client's model
  executes with the client's key. The server still calls no model, holds no key, and opens no
  network connection; serving a prompt is read-only, like `get_schema`. Method content distills the
  expressiveness studies: the resolution-model shapes that avoid conflicts, the `onUnknown`
  discipline, the decimal-string rule for ordered comparisons, the prepared-facts ledger, and the
  instance-matrix logic probe. Following a prompt does not make a pack conformant, and no prompt
  interprets any policy.

## 0.2.0 - 2026-07-27

- Add an EXPERIMENTAL evaluator (ADR-0007): `judgment-pack experimental evaluate` and the
  `experimental_evaluate` MCP tool apply the JPS Core §§7–8 experiment, as pinned by the
  specification's RFC 0006 (Draft), to one conformant pack, one facts document, and an optional
  tri-state evidence-availability input, returning a disposition (kind, reasons, handoff) and a
  trace. It claims NO evaluator conformance — JPS `0.1.0-draft` forbids such claims — authorizes
  nothing, evaluates only fully conformant packs, and may change or be removed without
  compatibility promise. The nine walked instances committed in RFC 0006's appendix run as this
  surface's acceptance tests. Validation behavior, claims, and exit classes are unchanged.

## 0.1.0 - 2026-07-25

- Add a `NOTICE` file identifying Brian Jin as the copyright holder and carrying
  the attribution required for the embedded Judgment Pack Specification artifacts, and ship it in
  the release archives.
- Record the embedded specification bundle in `THIRD_PARTY_NOTICES`. The bundle is Apache-2.0
  material from a separate project and appears in neither `go.mod` nor `go.sum`, so the previous
  Go-modules-only framing omitted it.
- Re-vendor the embedded specification bundle from `Judgment-Pack/judgment-pack-spec`, replacing the
  pre-neutralization pin. The two schema `$id` values now carry the permanent
  `https://judgmentpack.org/schema/` identifiers. Machine-visible: `spec schema` reports a new
  `schemaId`, `sha256`, and `bytes`, and the bundle digest changes. No validation behavior changes
  and all 47 conformance cases still pass — the corpus is byte-identical to the previous pin.
- Pin the bundle to an exact commit rather than a tag. The specification's release tooling requires
  a tag string to equal `specVersion`, so the permanent identifiers on its `main` branch cannot be
  republished under a second `0.1.0-draft` tag. The release gate already treats a full-length commit
  digest as an immutable reference; the pin moves back to a tag once a specification version
  carrying those identifiers is published.
- Pin the machine contract in tests: `outputVersion`, `tool.name`, the six exit classes, and the
  four envelope members every JSON payload carries. These were previously enforced only by
  convention, so a rename or an accidental version bump passed silently.
- Add a `judgment-pack mcp` subcommand: a hand-rolled, dependency-free Model Context Protocol server
  over stdio that exposes the offline validation, conformance, and description operations as MCP
  tools. It holds no credential, opens no network connection, and evaluates nothing. See ADR-0003.
- Make validator diagnostics self-sufficient. Structural and carrier messages now name the offending
  value and the fix — the allowed enum values, the identifier grammar with an example, the required
  and actual collection counts, the valid condition `op` values, the exact effect/operand mismatch for
  an exception, and (for carrier parse errors) the line, column, and byte offset with the decoder's
  reason. Messages and provisional codes only; all 47 conformance cases still pass and the
  machine-output contract is unchanged.
- Unify diagnostic code prefixes under `JPS-`. The CLI-invocation codes previously prefixed `JPR-`
  are now `JPS-INVOCATION-*`; the process exit class, not the prefix, carries the error category.
  Codes remain provisional. See ADR-0005.
- Populate the `extensions` summary in `spec validate` JSON output even when a document is invalid at
  the semantic layer, so a declared required extension is no longer dropped from the summary.
- Surface the embedded valid conformance fixtures read-only: `list_examples` / `get_example` MCP
  tools and a `spec examples [name] [--write …]` CLI command. They give a filesystem-less client a
  conformant starting point for Create, return the exact digest-locked bytes the bundle embeds, and
  label every payload `kind: version-pinned-conformance-fixture` so a fixture is never mistaken for
  an authored template. Read-only, offline, keyless, dependency-free. See ADR-0006 and the new
  `docs/authoring-lifecycle.md`.

## 0.0.1 - 2026-07-23

- Establish `judgment-pack-runtime` as the vendor-neutral reference runtime for the Judgment Pack
  Specification (JPS) under the `Judgment-Pack` organization. This project originated as the
  `protoss-cli` reference validator and was renamed and relocated to a vendor-neutral home; it is a
  reference implementation, not the only valid one.
- Provide the offline `judgment-pack spec` command namespace (`validate`, `test-conformance`,
  `schema`) plus `version`, built as the `judgment-pack` binary with a `jpack` short alias.
- Implement strict carrier, structural, semantic, and extension-capability validation. The runtime
  validates documents only; it does not evaluate rules, choose an outcome, or authorize an action,
  matching the JPS `0.1.0-draft` scope (no evaluator conformance class).
- Embed and integrity-check JPS `v0.1.0-draft`, pinned byte-for-byte to its immutable upstream
  release tag.
- Provide bundled and local conformance-suite execution, versioned JSON output, and stable process
  exit classes.
- Provide cross-platform release archives, SHA-256 checksums, and build-provenance attestations.

### Known follow-ups

- The embedded specification bundle is pinned to the pre-neutralization upstream tag
  (`v0.1.0-draft`), whose schema `$id` values use temporary repository-hosted URLs. (Resolved in
  Unreleased by re-vendoring from `Judgment-Pack/judgment-pack-spec` at an exact commit. The
  original entry attributed the delay to the specification project not having published a neutral
  tag; the permanent identifiers were in fact already on its `main` branch.)
- No `GOVERNANCE`/`MAINTAINERS`/`CODEOWNERS` files exist yet. (The `NOTICE` file is added in
  Unreleased. `LICENSE` is deliberately left byte-identical to the canonical Apache-2.0 text: its
  appendix is a template for marking your own files, not a field to fill, and editing it costs a
  clean Apache-2.0 match on automated license scanners. The copyright holder is named in `NOTICE`.)
