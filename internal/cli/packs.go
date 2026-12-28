package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/carrier"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/display"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/evaluation"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/fssecure"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/graph"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/lock"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/project"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/result"
)

// configFlagUsage is one sentence, used identically wherever the configuration
// can be selected, so the resolution order is never described two ways.
const configFlagUsage = "path to the project's jpack.json; defaults to $JPACK_CONFIG, then ./jpack.json"

// packsCommand is the project-convention namespace (ADR-0012).
//
// It is deliberately a top-level namespace and not a member of spec: nothing
// under it is specified. spec commands answer questions the Judgment Pack
// Specification defines; these answer questions about how one project happens to
// keep its packs, which is this runtime's convention and no other
// implementation's obligation.
func (a *App) packsCommand() *cobra.Command {
	packs := &cobra.Command{
		Use:   "packs",
		Short: "Work with the packs a project declares in its jpack.json (a runtime convention)",
		Long: "Operate on the packs a project declares in its jpack.json (ADR-0012). This convention is " +
			"this runtime's and is NOT part of the Judgment Pack Specification: it names a project's packs and " +
			"where their files are, so one short decision id reaches the same pack from a shell, from a CI step, " +
			"and from an agent's tool call. It selects nothing at decision time -- choosing which decision to ask " +
			"is the application's, and the pack itself judges whether it applies -- it templates nothing, and it " +
			"declares no pack's version as a truth of its own. The pack document's own id and version members are " +
			"what a pack is; the configuration's expectedVersion pin, the optional filename convention, and the " +
			"packId and packVersion members of an evaluation payload are references checked against that document " +
			"rather than second places a version is stated. Every file is read through one rooted reader, and a " +
			"declared path that leaves the configuration's own directory is refused when the configuration is " +
			"validated and again when the file is read. The configuration is selected by --config, then " +
			"$JPACK_CONFIG, then ./jpack.json. Hints a configuration carries are non-normative guidance for an " +
			"agent gathering inputs: this runtime holds no credential, opens no network connection, and never " +
			"reads a source one names. One command here, packs test, runs the EXPERIMENTAL evaluator -- that " +
			"surface may change or be removed without compatibility promise, and the conformance claim for it is " +
			"stated, in full and only, in CONFORMANCE.md, which this text does not restate.",
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			return command.Help()
		},
	}
	// --config is registered on the seven subcommands that read a configuration
	// rather than on this one as a persistent flag. packs schema prints an
	// embedded artifact and packs describe reads one pack document; neither
	// touches a configuration, and a flag inherited into its help would promise
	// an effect it does not have, and neither do packs sign and packs
	// verify-signature, which read one pack file, its signature and a key
	// (ADR-0083), nor packs diff, which reads two or three pack files
	// (ADR-0086). packs covers registers a --config of its own that selects no
	// project and has its own usage line.
	packs.AddCommand(
		a.packsListCommand(),
		a.packsValidateCommand(),
		a.packsTestCommand(),
		a.packsSuggestCommand(),
		a.packsLockCommand(),
		a.packsVerifyCommand(),
		a.packsCoversCommand(),
		a.packsLintCommand(),
		a.packsSchemaCommand(),
		a.packsDescribeCommand(),
		a.packsDiffCommand(),
		a.packsSignCommand(),
		a.packsVerifySignatureCommand(),
	)
	return packs
}

// packsSuggestCommand derives candidate test-row inputs from a pack's own
// literals (ADR-0024). It emits facts and never rows: the expectation is the
// member that says what a pack should decide, deriving it from the pack would
// be the circular oracle, and its absence — not a placeholder — is what the
// matrix loader already refuses on.
func (a *App) packsSuggestCommand() *cobra.Command {
	format := "human"
	id := ""
	baseRow := ""
	configPath := ""
	writeTarget := ""
	maximum := project.DefaultMaxCandidates
	includeHugs := false
	command := &cobra.Command{
		Use:   "suggest",
		Short: "Derive candidate test-row INPUTS from a pack's own literals; they are not rows until you write the expectation",
		Long: "Read the packs a project declares and emit candidate test-row inputs -- facts documents at the " +
			"values each pack's own conditions imply -- as a candidatesVersion/candidates document, never as matrix " +
			"rows. Each candidate carries an id, origin \"generated\", a facts document, sometimes an " +
			"evidenceAvailability, and a rationale: a sentence saying what it places and why the pack implies it, " +
			"closed by the sentence every candidate ends with -- no expectation is stated, write one or delete the " +
			"candidate. It carries NEITHER expectedDisposition NOR expectedErrorClass, and that absence is the " +
			"point: an expectation is the member that says what the pack should decide, and deriving one from the " +
			"pack would be the circular oracle. Nothing it emits can be scored, through refusals the matrix loader " +
			"already makes: a candidate pasted VERBATIM into a cases array is refused for the rationale it carries, " +
			"which is a member of no row, and with that removed it is refused again -- by name -- for declaring " +
			"neither expectation. The emitted document is not a matrix either; a jpack.json matrix path aimed at " +
			"one is refused by the loader twice over. Per pointer the values are the compared literal itself, one " +
			"unit either side of it at the precision the pack authored it in, the midpoints between adjacent " +
			"literals, and one unit outside the outermost ones; composition is one factor or axis at a time -- a " +
			"value or membership candidate moves ONE pointer and holds the rest at a base assignment, an evidence " +
			"candidate moves no pointer at all -- so a run's size is the sum over pointers and never their " +
			"product. --base names an already-reviewed row of that pack's matrix " +
			"to vary from, which is what makes a candidate read as \"this reviewed row, with one pointer moved\": " +
			"every candidate holds that row's facts and its evidenceAvailability, and an evidence candidate moves " +
			"one requirement within the row's document, or states only that requirement when the row states " +
			"none; without it the facts carry only the varied pointer. It " +
			"runs no evaluator, derives no expectation, " +
			"decides nothing, and moves no exit code: a value the policy text does not decide is a candidate you " +
			"delete, and deleting one is a first-class outcome of reviewing this file. --format renders the report " +
			"about the run, on stdout, or on stderr when --write - takes stdout for the document; --write - and " +
			"--format json are refused together, because one stream cannot carry two documents. Nothing is written " +
			"unless --write names a new file or -, and a destination this configuration declares as a pack, a " +
			"matrix, a graph, or a rows document is refused.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			const commandName = "packs suggest"
			if err := validateFormat(format); err != nil {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			if writeTarget == "-" && format == "json" {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-STDOUT", "--write - cannot be combined with --format json: the candidate document and the report about the run are two documents, and one stream cannot carry both.")
			}
			// --max is registered carrying the default, so an absent flag arrives
			// as 500 and only a typed one can be non-positive. It is refused
			// rather than read as "the default": a run asked for at most zero
			// candidates was asked for nothing, and answering it with five
			// hundred is the silent substitution this family refuses everywhere.
			if maximum <= 0 {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-SUGGEST-MAX",
					fmt.Sprintf("--max bounds how many candidate inputs one run may emit, so it must be a positive count; %d bounds nothing this run could offer. Omit --max to accept the default of %d.",
						maximum, project.DefaultMaxCandidates))
			}
			if writeTarget != "" && writeTarget != "-" && fssecure.IsRemotePath(writeTarget) {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-OUTPUT", "Remote filesystem output paths are not supported.")
			}
			loaded, failure := a.loadProject(configPath, commandName, format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			// The destination is checked before a single pack is read. A generated
			// candidate file landing on a declared pack, matrix, graph, or rows
			// document would put machine-supplied inputs where reviewed law is,
			// and the exclusive open cannot say that: it refuses an existing file
			// with an I/O error and accepts a declared path that does not exist
			// yet, which is the case a reviewer would never notice.
			if writeTarget != "" && writeTarget != "-" {
				if owner, declared := loaded.DeclaresOutputPath(writeTarget); declared {
					return a.operational(commandName, format, result.ExitInvalid, "JPS-SUGGEST-PATH",
						fmt.Sprintf("The candidate document would be written at %s, which this configuration declares as %s. Candidates are inputs nobody has reviewed; a declared document is law somebody did. Name another destination; nothing was written.",
							display.Sanitize(writeTarget), display.Sanitize(owner)))
				}
			}
			output, document, projectFailure := loaded.Suggest(project.SuggestOptions{
				ID:          id,
				BaseRow:     baseRow,
				Max:         maximum,
				IncludeHugs: includeHugs,
			}, commandName)
			if projectFailure != nil {
				return a.projectFailure(commandName, format, projectFailure)
			}
			contents, err := project.EncodeCandidates(document)
			if err != nil {
				return a.operational(commandName, format, result.ExitInternal, "JPS-SUGGEST-ENCODE", "The candidate document could not be encoded.")
			}
			// With the document on stdout the report goes to stderr, so a piped
			// stdout is exactly the document's bytes and the skipped dimensions
			// are still stated. Emitting the document and swallowing the report
			// would be silence over a gap.
			stream := a.out
			if writeTarget == "-" {
				if _, err := a.out.Write(contents); err != nil {
					return &handledExit{code: result.ExitIO}
				}
				stream = a.errOut
			} else if writeTarget != "" {
				if err := writeNewFile(writeTarget, contents); err != nil {
					return a.operational(commandName, format, result.ExitIO, "JPS-SUGGEST-WRITE", "Candidate destination must be a new writable file.")
				}
				output.WrittenTo = writeTarget
			}
			if err := a.renderPackSuggestion(stream, format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			return nil
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format for the report about the run: human or json")
	command.Flags().StringVar(&id, "id", id, "derive candidates for one declared pack by its decision id instead of all of them")
	command.Flags().StringVar(&baseRow, "base", baseRow, "vary from this already-reviewed row of the selected pack's matrix, holding its facts and evidence; requires --id")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	command.Flags().StringVar(&writeTarget, "write", writeTarget, "write the candidate document to a new file or -; omit to report the derivation without emitting it")
	command.Flags().IntVar(&maximum, "max", maximum, "refuse, rather than truncate, past this many candidates in one run; must be a positive count")
	command.Flags().BoolVar(&includeHugs, "include-hugs", includeHugs, "also emit the pair two decimal places finer than each literal's authored precision, clamped at 10^-6: a literal authored at five digits is hugged one place finer instead of two, one at six or more gets no pair, and the report names both")
	return command
}

// packsLintCommand holds every consulted pointer to a producer (ADR-0022) —
// the inverse of validate's hint-key check. validate holds the declared
// hints to the document; lint holds the document's consulted pointers to a
// producer declaration, because the defect it catches never errors on its
// own: a pointer no source feeds is merely unknowable, so a rule touching it
// escalates, or under onUnknown ignore is skipped and the fallback answers.
func (a *App) packsLintCommand() *cobra.Command {
	format := "human"
	id := ""
	configPath := ""
	producersPath := ""
	command := &cobra.Command{
		Use:   "lint",
		Short: "Check that every pointer the packs consult has a producer",
		Long: "Check the packs a project declares against a producer declaration: every fact pointer a pack's " +
			"conditions consult must have a producer, every declared evidence requirement must have a supplier, " +
			"and nothing may be supplied that nothing declares -- per pack in hints mode, where the declaration " +
			"is pack-local, and project-wide for a manifest's evidence list. Without --producers, the configuration's own facts and evidence hints are the producer " +
			"declaration — a hint is the project saying where that answer lives. With --producers, an explicit " +
			"manifest ({\"producersVersion\":\"1\",\"facts\":[...pointers],\"evidence\":[...ids]}) is the " +
			"declaration instead, for an application whose producer set is wider than its hints. A facts producer " +
			"declares the pointer and the whole subtree beneath it — the lint checks declarations, never running " +
			"systems — and a consulted entry may be a condition-shaped value the pack carries as data (ADR-0020), " +
			"which fails here until it is declared or restructured. A consulted pointer no producer supplies " +
			"never errors at run time: the condition is unknowable, so a rule touching it escalates, or under " +
			"onUnknown ignore is skipped and the fallback answers without it — this command is where that defect fails loudly " +
			"instead. A pack using draft-RFC collection quantifiers reports its fact half as skipped rather than " +
			"checked, because element-relative pointers cannot be held to a flat producer set (ADR-0020, " +
			"ADR-0022); a skipped check is reported, never silently passed. The project-wide evidence check " +
			"asks whether the manifest supplies anything no configured pack declares, so --id withholds it: " +
			"selecting one pack cannot distinguish an orphaned id from evidence another configured pack " +
			"legitimately declares. It is reported skipped with that reason, never passed, and a full run " +
			"still fails on a genuine orphan — the selected pack's own coverage checks are unaffected. " +
			"Exit 0 when a check passed and none " +
			"failed, 1 otherwise — a run in which nothing was checkable is skipped, not passed.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateFormat(format); err != nil {
				return a.operational("packs lint", format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			var manifest *project.Producers
			if producersPath != "" {
				if producersPath != "-" && (strings.Contains(producersPath, "://") || fssecure.IsRemotePath(producersPath)) {
					return a.operational("packs lint", format, result.ExitInvocation, "JPS-INVOCATION-INPUT", "Remote filesystem input paths are not supported.")
				}
				data, err := a.readPack(producersPath, project.MaxProducersBytes)
				if err != nil {
					return a.operational("packs lint", format, result.ExitIO, "JPS-LINT-PRODUCERS-READ", "The producer manifest could not be read: "+err.Error())
				}
				decoded, decodeErr := project.DecodeProducers(data)
				if decodeErr != nil {
					return a.operational("packs lint", format, result.ExitInvocation, "JPS-INVOCATION-PRODUCERS", decodeErr.Error())
				}
				manifest = decoded
			}
			loaded, failure := a.loadProject(configPath, "packs lint", format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			output, projectFailure := loaded.Lint(manifest, id, "packs lint")
			if projectFailure != nil {
				return a.projectFailure("packs lint", format, projectFailure)
			}
			if err := a.renderPackProducersLint(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			code := result.ExitSuccess
			if output.Status != "passed" {
				code = result.ExitInvalid
			}
			return &handledExit{code: code}
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&id, "id", id, "lint one declared pack by its decision id instead of all of them")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	command.Flags().StringVar(&producersPath, "producers", producersPath, "path to a producer manifest or -; omit to lint against the configuration's own hints")
	return command
}

func (a *App) packsLockCommand() *cobra.Command {
	format := "human"
	configPath := ""
	command := &cobra.Command{
		Use:   "lock",
		Short: "Declare the project's current documents as its reviewed set",
		Long: "Write the project's reviewed-set lock (ADR-0019): a generated sibling of jpack.json named " +
			"jpack.lock.json, pinning the exact bytes of the configuration and of every pack and graph it " +
			"declares. Running this command IS the amendment -- it is how a project says, in a file a reviewer " +
			"can diff, that the law changed on purpose. It reviews nothing and approves nothing: your pull " +
			"request is still the approval, exactly as it is for the documents themselves. The file is " +
			"deterministic, so re-running it over an unchanged tree rewrites identical bytes and leaves no diff " +
			"to read. Its presence is what turns verification on: with no lock file, nothing anywhere in this " +
			"runtime behaves differently, and with one, the deciding surfaces refuse to evaluate law that differs " +
			"from it (declared rehearsals excepted, ADR-0028). A configuration that does not load is refused before anything is written -- a lock over a " +
			"configuration this runtime cannot read would declare a set nobody can check.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			const commandName = "packs lock"
			if err := validateFormat(format); err != nil {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			loaded, failure := a.loadProject(configPath, commandName, format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			lockName, named := loaded.LockName()
			if !named {
				return a.projectFailure(commandName, format, loaded.LockNameFailure())
			}
			// The generated file never lands on a document the configuration
			// declares. Writing there would destroy declared law with a
			// generated artifact and then record the digest of what it
			// destroyed — the one write in this runtime that could take
			// something away.
			if owner, declared := loaded.DeclaresPath(lockName); declared {
				return a.operational(commandName, format, result.ExitInvalid, "JPS-LOCK-PATH",
					fmt.Sprintf("The reviewed-set lock would be written at %s, which this configuration declares as %s. Rename that document, or name the configuration something whose lock lands elsewhere; nothing was written.",
						display.Sanitize(loaded.LockPath()), display.Sanitize(owner)))
			}
			// The audit directory is the other thing a generated file must not
			// land on or above: a file there leaves the directory uncreatable,
			// and every later evaluation then refuses after evaluating because
			// its record cannot be written.
			if loaded.ContainsAuditDir(lockName) {
				return a.operational(commandName, format, result.ExitInvalid, "JPS-LOCK-PATH",
					fmt.Sprintf("The reviewed-set lock would be written at %s, which is the audit directory this configuration declares, or a component above it. Move one of the two; nothing was written.",
						display.Sanitize(loaded.LockPath())))
			}
			// The arithmetic that says the lock cannot fit is available from the
			// configuration alone, so it is done before a single document is
			// read: a generator must not spend an unbounded read hashing
			// thousands of documents only to find its own output unreadable.
			if least, tooLarge := lock.TooLargeToWrite(loaded, project.MaxLockBytes); tooLarge {
				return a.operational(commandName, format, result.ExitIO, "JPS-RESOURCE-LOCK-BYTE-LIMIT",
					fmt.Sprintf("The reviewed set of %d declared document(s) cannot encode within the %d-byte limit every reader of this file applies — %d bytes at the least; nothing was written or read.",
						len(loaded.IDs)+len(loaded.GraphIDs), project.MaxLockBytes, least))
			}
			document, lockFailure := lock.Generate(loaded)
			if lockFailure != nil {
				return a.lockFailure(commandName, format, lockFailure)
			}
			contents, err := lock.Encode(document)
			if err != nil {
				return a.operational(commandName, format, result.ExitInternal, "JPS-LOCK-ENCODE", "The reviewed-set lock could not be encoded.")
			}
			// A generator must not emit a document its own reader refuses. Past
			// the limit the lock would be unreadable by packs verify and by
			// every deciding surface, and the refusal's steer — run packs lock
			// — would regenerate the same unreadable file.
			if int64(len(contents)) > project.MaxLockBytes {
				return a.operational(commandName, format, result.ExitIO, "JPS-RESOURCE-LOCK-BYTE-LIMIT",
					fmt.Sprintf("The reviewed set of %d declared document(s) encodes to %d bytes, past the %d-byte limit every reader of this file applies; nothing was written.",
						len(loaded.IDs)+len(loaded.GraphIDs), len(contents), project.MaxLockBytes))
			}
			if err := loaded.WriteLock(contents); err != nil {
				return a.operational(commandName, format, result.ExitIO, "JPS-LOCK-WRITE", "The reviewed-set lock could not be written into the configuration's own directory.")
			}
			output := lockReport(loaded, document, commandName)
			output.WrittenTo = loaded.LockPath()
			if err := a.renderPackLock(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			return nil
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	return command
}

func (a *App) packsVerifyCommand() *cobra.Command {
	format := "human"
	configPath := ""
	command := &cobra.Command{
		Use:   "verify",
		Short: "Check the project's documents against its reviewed-set lock",
		Long: "Compare a project's current documents against the reviewed set its jpack.lock.json declares " +
			"(ADR-0019), and report every difference by name: config-drift when the configuration's own bytes " +
			"changed, document-drift when a declared pack or graph changed, document-missing when one cannot be " +
			"read, lock-entry-missing when the configuration declares a document the reviewed set does not name, " +
			"locked-but-undeclared when the reviewed set names one the configuration dropped, and " +
			"path-mismatch when an entry records a path the configuration does not declare. Every " +
			"difference is reported, not the first. It says what changed and never whether the change was " +
			"right: an amendment and a tampering look identical to a runtime, and only the people reviewing the " +
			"diff can tell them apart. Exit 0 when the project matches its reviewed set, 1 when anything " +
			"differs. A project with no lock has nothing to verify against, which is reported as an operational " +
			"refusal naming the command that would create one rather than as a failed verification.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			const commandName = "packs verify"
			if err := validateFormat(format); err != nil {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			loaded, failure := a.loadProject(configPath, commandName, format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			if _, named := loaded.LockName(); !named {
				return a.projectFailure(commandName, format, loaded.LockNameFailure())
			}
			if !loaded.HasLock() {
				return a.lockFailure(commandName, format, lock.NoLockFailure(loaded))
			}
			set, lockFailure := lock.Open(loaded)
			if lockFailure != nil {
				return a.lockFailure(commandName, format, lockFailure)
			}
			output := verificationReport(loaded, set.Document, lock.Verify(loaded, set.Document), commandName)
			if err := a.renderPackLockVerification(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			code := result.ExitSuccess
			if output.Status != "valid" {
				code = result.ExitInvalid
			}
			return &handledExit{code: code}
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	return command
}

// packsCoversCommand answers whether a reviewed-set lock covers one pack's or
// one graph's exact bytes, with no project opened (ADR-0072). It is the
// question a host asks that froze a pack outside the project and must hold it
// to the project's reviewed set without becoming a second reader of the lock.
//
// It is its own verb rather than a form of packs verify because the two take
// different inputs and answer different questions. packs verify selects a
// project (--config, then $JPACK_CONFIG, then ./jpack.json), finds the lock by
// convention beside it, and re-reads every declared document. This command
// selects nothing: the lock and the document are named files, and --config,
// when given, is one more file to compare and never a project to open. One
// verb whose --config meant either thing, depending on whether --pack was
// also given, would open a project for an invocation that forgot one flag.
func (a *App) packsCoversCommand() *cobra.Command {
	format := "human"
	lockPath := ""
	id := ""
	packPath := ""
	graphID := ""
	graphPath := ""
	configPath := ""
	command := &cobra.Command{
		Use:   "covers",
		Short: "Check that a reviewed-set lock covers one pack's or graph's exact bytes, without opening a project",
		Long: "Answer whether a reviewed-set lock (ADR-0019) covers one document's exact bytes, without opening a " +
			"project (ADR-0072): --lock names the lock file, --id the pack's decision id in it and --pack the file " +
			"holding the pack's bytes, or --graph-id and --graph for a graph. The lock is decoded by the reader every " +
			"deciding surface uses, within the same byte limit, and the SHA-256 of the bytes read is compared with " +
			"the lock's entry for the id. lock-entry-missing is reported when the lock has no entry for the id, and " +
			"document-drift when the bytes differ from the entry's digest. No configuration is looked for: neither " +
			"$JPACK_CONFIG nor ./jpack.json is read. With --config, that one file is loaded as every --config command " +
			"loads it, nothing it declares is read, and the report also names config-drift when its bytes are not the " +
			"configuration the lock pins, path-mismatch when the path it declares for the id is not the path the " +
			"entry records, and locked-but-undeclared when it does not declare the id. These are the names, and " +
			"where the condition is the same the words, packs verify reports. Nothing is evaluated, written or " +
			"recorded. Every file is read as one bounded regular file, never through a final symbolic link, and a " +
			"file that cannot be read is refused rather than reported as not covered. Exit 0 when the lock covers the " +
			"bytes and 1 when it does not. A lock or configuration that is not the shape its reader accepts is " +
			"refused with the code packs verify and every --config command give it, which for a malformed lock is " +
			"also 1, so the payload's status says which: invalid with findings, or error with a diagnostic.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			const commandName = "packs covers"
			if err := validateFormat(format); err != nil {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			invocation := func(message string) error {
				return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-COVERS", message)
			}
			if lockPath == "" {
				return invocation("--lock names the reviewed-set lock to compare against, and is required.")
			}
			// One document per run, named by its id in the reviewed set and by
			// the file holding its bytes. A flag of the other kind beside it is
			// refused rather than ignored: a run that quietly dropped --graph
			// would answer a question the caller did not ask.
			kind, documentID, documentPath, documentFlag, limit := "", "", "", "", int64(0)
			switch {
			case id != "" && graphID != "":
				return invocation("--id names a pack and --graph-id a graph; name one document per run.")
			case id != "" && graphPath != "":
				return invocation("--graph goes with --graph-id; a pack's bytes are given with --pack.")
			case graphID != "" && packPath != "":
				return invocation("--pack goes with --id; a graph's bytes are given with --graph.")
			case id != "" && packPath != "":
				kind, documentID, documentPath, documentFlag, limit = "pack", id, packPath, "--pack", carrier.HardMaxBytes
			case graphID != "" && graphPath != "":
				kind, documentID, documentPath, documentFlag, limit = "graph", graphID, graphPath, "--graph", graph.MaxGraphBytes
			default:
				return invocation("Name the document to check: --id and --pack for a pack, or --graph-id and --graph for a graph.")
			}
			for _, input := range []struct{ flag, value string }{{"--lock", lockPath}, {documentFlag, documentPath}, {"--config", configPath}} {
				if input.value == "" {
					continue
				}
				if input.value == "-" {
					return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-INPUT",
						input.flag+" takes a file path, not -: packs covers reads no standard input.")
				}
				if strings.Contains(input.value, "://") || fssecure.IsRemotePath(input.value) {
					return a.operational(commandName, format, result.ExitInvocation, "JPS-INVOCATION-INPUT",
						"URL and remote filesystem inputs are not supported for "+input.flag+"; use a local file.")
				}
			}
			// The lock is read within the bound the project reader applies and
			// decoded by the same function, so a lock a project would refuse is
			// refused here in the same words.
			lockBytes, err := a.readInput(lockPath, project.MaxLockBytes, "the --lock file")
			if errors.Is(err, fssecure.ErrTooLarge) {
				return a.operational(commandName, format, result.ExitIO, "JPS-RESOURCE-LOCK-BYTE-LIMIT",
					fmt.Sprintf("The reviewed-set lock %s exceeds the %d-byte limit every reader of this file applies; nothing was compared.",
						display.Sanitize(lockPath), project.MaxLockBytes))
			}
			if err != nil {
				return a.operational(commandName, format, result.ExitIO, "JPS-LOCK-READ",
					fmt.Sprintf("The reviewed-set lock %s could not be read as one bounded regular file; nothing was compared.", display.Sanitize(lockPath)))
			}
			set, lockFailure := lock.Decode(lockPath, lockBytes)
			if lockFailure != nil {
				return a.lockFailure(commandName, format, lockFailure)
			}
			// A document that cannot be read is a refusal and never a finding:
			// not covered is a statement about bytes, and there are none.
			documentBytes, err := a.readInput(documentPath, limit, "the "+documentFlag+" file")
			if errors.Is(err, fssecure.ErrTooLarge) {
				return a.operational(commandName, format, result.ExitIO, "JPS-RESOURCE-INPUT-BYTE-LIMIT",
					fmt.Sprintf("The %s file %s exceeds the %d-byte limit a project reads a declared %s within; nothing was compared.",
						documentFlag, display.Sanitize(documentPath), limit, kind))
			}
			if err != nil {
				return a.operational(commandName, format, result.ExitIO, "JPS-INPUT-READ",
					fmt.Sprintf("The %s file %s could not be read as one bounded regular file; nothing was compared.", documentFlag, display.Sanitize(documentPath)))
			}
			// --config is loaded as the file it names and nothing else: never
			// through Locate, so neither $JPACK_CONFIG nor ./jpack.json is
			// consulted, and nothing the configuration declares is read.
			var loaded *project.Project
			if configPath != "" {
				opened, failure := project.Load(configPath)
				if failure != nil {
					if failure.Code == "JPS-PROJECT-CONFIG-READ" {
						// The project reader's sentence steers at $JPACK_CONFIG,
						// which this command never reads.
						failure.Message = fmt.Sprintf("The --config file %s could not be read as one bounded regular file; nothing was compared.", display.Sanitize(configPath))
					}
					return a.projectFailure(commandName, format, failure)
				}
				defer opened.Close()
				loaded = opened
			}
			subject := lock.AppliedPack(documentID, documentBytes)
			if kind == "graph" {
				subject = lock.AppliedGraph(documentID, lock.Digest(documentBytes))
			}
			output := coverageReport(lockPath, configPath, set, subject, lock.Covers(set.Document, subject, loaded), commandName)
			if err := a.renderPackLockCoverage(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			code := result.ExitSuccess
			if output.Status != "valid" {
				code = result.ExitInvalid
			}
			return &handledExit{code: code}
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&lockPath, "lock", lockPath, "path to the reviewed-set lock to compare against (required)")
	command.Flags().StringVar(&id, "id", id, "the pack's decision id in the reviewed set; requires --pack")
	command.Flags().StringVar(&packPath, "pack", packPath, "path to the file holding the pack's exact bytes; requires --id")
	command.Flags().StringVar(&graphID, "graph-id", graphID, "the graph's id in the reviewed set, instead of --id; requires --graph")
	command.Flags().StringVar(&graphPath, "graph", graphPath, "path to the file holding the graph document's exact bytes; requires --graph-id")
	command.Flags().StringVar(&configPath, "config", configPath, "path to a jpack.json to compare as well; it selects no project, and $JPACK_CONFIG and ./jpack.json are never read")
	return command
}

// coverageReport composes the payload packs covers writes. The findings are
// the lock package's, in its order, and any one of them makes the status
// invalid.
func coverageReport(lockPath, configPath string, set *lock.Set, subject lock.Applied, checks []lock.Check, command string) result.PackLockCoverage {
	output := result.PackLockCoverage{
		OutputVersion: result.OutputVersion,
		Tool:          result.CurrentTool(),
		Command:       command,
		Status:        "valid",
		Kind:          result.ProjectKind,
		LockPath:      lockPath,
		LockDigest:    set.Digest,
		LockVersion:   set.Document.LockVersion,
		ConfigDigest:  set.Document.Config.Digest,
		ConfigPath:    configPath,
		ID:            subject.ID,
		Findings:      []result.LockFinding{},
	}
	entries := set.Document.Packs
	if subject.Kind == "graph" {
		entries = set.Document.Graphs
		output.GraphDigest = subject.Digest
	} else {
		output.PackDigest = subject.Digest
	}
	if entry, ok := entries[subject.ID]; ok {
		output.Entry = &result.LockedID{Kind: subject.Kind, ID: subject.ID, Path: entry.Path, Digest: entry.Digest}
	}
	for _, check := range checks {
		output.Findings = append(output.Findings, result.LockFinding{
			Name:   check.Name,
			Kind:   check.Kind,
			ID:     check.ID,
			Path:   check.Path,
			Detail: check.Detail,
		})
		output.Status = "invalid"
	}
	return output
}

// lockReport composes the payload packs lock writes: the reviewed set as it was
// just declared, in the sorted order every project payload uses.
func lockReport(loaded *project.Project, document lock.Document, command string) result.PackLock {
	output := result.PackLock{
		OutputVersion: result.OutputVersion,
		Tool:          result.CurrentTool(),
		Command:       command,
		Status:        "valid",
		Kind:          result.ProjectKind,
		ConfigPath:    loaded.ConfigPath,
		LockPath:      loaded.LockPath(),
		LockVersion:   document.LockVersion,
		ConfigDigest:  document.Config.Digest,
		Entries:       []result.LockedID{},
	}
	for _, id := range loaded.IDs {
		entry := document.Packs[id]
		output.Entries = append(output.Entries, result.LockedID{Kind: "pack", ID: id, Path: entry.Path, Digest: entry.Digest})
	}
	for _, id := range loaded.GraphIDs {
		entry := document.Graphs[id]
		output.Entries = append(output.Entries, result.LockedID{Kind: "graph", ID: id, Path: entry.Path, Digest: entry.Digest})
	}
	output.Summary.Total = len(output.Entries)
	output.Summary.Passed = len(output.Entries)
	return output
}

// verificationReport composes the payload packs verify writes. The summary
// counts declared documents rather than findings, and the configuration's own
// drift is a configuration-level check beside them: the configuration is not one
// of the documents the counts are about.
func verificationReport(loaded *project.Project, document lock.Document, checks []lock.Check, command string) result.PackLockVerification {
	output := result.PackLockVerification{
		OutputVersion: result.OutputVersion,
		Tool:          result.CurrentTool(),
		Command:       command,
		Status:        "valid",
		Kind:          result.ProjectKind,
		ConfigPath:    loaded.ConfigPath,
		LockPath:      loaded.LockPath(),
		LockVersion:   document.LockVersion,
		Findings:      []result.LockFinding{},
	}
	// The summary counts declared documents, which is what Total is. A finding
	// about the configuration is a configuration-level check, and one about an
	// entry the configuration no longer declares counts nowhere in a total of
	// documents the configuration declares — it gets its own number. Failures
	// are keyed by kind and id together, because a pack and a graph may share
	// an id and two drifted documents must not collapse into one.
	failed := map[string]bool{}
	for _, check := range checks {
		switch check.Name {
		case lock.CheckConfigDrift:
			output.Checks = append(output.Checks, result.PackCheck{
				Name:   check.Name,
				Status: result.PackCheckFailed,
				Detail: check.Detail,
			})
		case lock.CheckUndeclaredInConfig:
			output.StaleEntries++
		default:
			failed[check.Kind+"/"+check.ID] = true
		}
		output.Findings = append(output.Findings, result.LockFinding{
			Name:   check.Name,
			Kind:   check.Kind,
			ID:     check.ID,
			Path:   check.Path,
			Detail: check.Detail,
		})
		output.Status = "invalid"
	}
	output.Summary.Total = len(loaded.IDs) + len(loaded.GraphIDs)
	output.Summary.Failed = len(failed)
	output.Summary.Passed = output.Summary.Total - output.Summary.Failed
	if len(output.Checks) == 0 {
		output.Checks = append(output.Checks, result.PackCheck{Name: lock.CheckConfigDrift, Status: result.PackCheckPassed})
	}
	return output
}

// lockFailure reports one reviewed-set failure through the same operational
// path every other refusal takes. Like a project failure it carries no §8.4
// class: a lock that does not match is not an evaluation error, because no
// evaluation was attempted.
func (a *App) lockFailure(command, format string, failure *lock.Failure) error {
	return a.operational(command, format, failure.ExitCode, failure.Code, failure.Message)
}

func (a *App) packsListCommand() *cobra.Command {
	format := "human"
	configPath := ""
	command := &cobra.Command{
		Use:   "list",
		Short: "List the project's packs: decision id, the document's own id and version, path, description",
		Long: "List every pack the project's jpack.json declares. Each row carries the project's decision id " +
			"beside the pack document's own id and version, which are two different names and are reported as two " +
			"members for that reason, plus the path, the description, whether a matrix is declared, and whether an " +
			"expectedVersion pin agrees with the document. It reads each pack document to report its identity and " +
			"does not validate it: a project's inventory has to be readable while one pack is mid-edit, and a pack " +
			"that could not be read is listed with the reason instead of being dropped. Run packs validate for the " +
			"verdict on each document.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateFormat(format); err != nil {
				return a.operational("packs list", format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			loaded, failure := a.loadProject(configPath, "packs list", format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			if err := a.renderPackInventory(format, loaded.Inventory("packs list")); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			return nil
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	return command
}

func (a *App) packsValidateCommand() *cobra.Command {
	format := "human"
	id := ""
	configPath := ""
	failOnAdvisory := false
	command := &cobra.Command{
		Use:   "validate",
		Short: "Check the project configuration and every pack it declares",
		Long: "Check one project's jpack.json and the files it points at. The configuration itself is held to " +
			"the embedded schema printed by packs schema and to a configVersion this runtime accepts; a " +
			"configuration that fails either is refused before a single pack is read. Each declared pack is then " +
			"checked in seven named steps, and every step is reported with its status so a reader can tell a check " +
			"that passed from one that was never asked for: the declared path resolves inside the configuration's " +
			"own directory, lexically and when resolved against the handle held open on that directory; the pack document " +
			"validates through the semantic layer, exactly as spec validate reports it; an expectedVersion pin, " +
			"when the entry carries one, equals the version the pack document declares; the filename, when it " +
			"follows the optional <decision-id>-<semver>.pack.json convention, names the configuration's key and " +
			"the document's version -- a filename outside the convention is not a defect and is skipped, and one " +
			"inside it is held to it; every hint key names something the pack document has -- an evidence hint a " +
			"declared evidence-requirement id, a fact hint a pointer some condition reads -- because a hint this " +
			"runtime never resolves is instructions an agent follows; a declared matrix loads as rows; and, for a " +
			"Core 0.5.0 pack, each outcome's severity annotation, where it states one, is a level of the Spec's " +
			"annotation vocabulary 1.0.0 -- low, medium, high or critical, matched exactly, never a list -- which " +
			"fails the pack though Core admits it, and which is skipped, with the reason, for another specVersion, " +
			"a pack Core refuses, or a profile this runtime does not read (annotation-vocabulary, ADR-0088); spec " +
			"validate does not apply it. The entry's vocabulary member states the version applied, the result and " +
			"each finding, and carries the vocabulary's JPS-VOCABULARY-SEVERITY-IDENTIFIER advice. Beside a " +
			"pack whose document check passed, the advice spec validate reports for the same bytes -- the " +
			"non-normative JPS-RULES-OVERLAP warnings of Core 0.3.0, 0.5.0 and 0.6.0 -- is carried as the entry's " +
			"advisories, and moves no status and no exit code (ADR-0081), unless --fail-on-advisory is given: then " +
			"every selected pack's checks end with an advisories check, failed for a pack that draws any advice, " +
			"the vocabulary's included, " +
			"and the payload carries failOnAdvisory: true. Any advice fails, a not-excluded advisory included -- one " +
			"that says only that the analysis could not rule an overlap out within its budget -- unlike spec " +
			"test-conformance --strict, which fails only an exact overlap; for rules meant to be disjoint, rewrite " +
			"the conditions so the exclusion is exact, or gate that pack in a separate --id run without the option. It " +
			"evaluates nothing and runs no row: that is packs test. Exit 0 when every check passed, 1 when any " +
			"failed.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateFormat(format); err != nil {
				return a.operational("packs validate", format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			loaded, failure := a.loadProject(configPath, "packs validate", format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			output, projectFailure := loaded.ValidateWith(a.engine, id, "packs validate", project.ValidateOptions{FailOnAdvisory: failOnAdvisory})
			if projectFailure != nil {
				return a.projectFailure("packs validate", format, projectFailure)
			}
			if err := a.renderPackValidation(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			code := result.ExitSuccess
			if output.Status != "valid" {
				code = result.ExitInvalid
			}
			return &handledExit{code: code}
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&id, "id", id, "check one declared pack by its decision id instead of all of them")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	command.Flags().BoolVar(&failOnAdvisory, "fail-on-advisory", failOnAdvisory, "fail a pack that draws any JPS-RULES-OVERLAP advice, a not-excluded one included (unlike spec test-conformance --strict, which fails only an exact overlap; ADR-0081), or any JPS-VOCABULARY-SEVERITY-IDENTIFIER advice (ADR-0088)")
	return command
}

func (a *App) packsTestCommand() *cobra.Command {
	format := "human"
	id := ""
	configPath := ""
	requireMatrix := false
	minCoverage := 0
	requireBoundaries := false
	strength := false
	failOnSurvivor := false
	maxVariants := project.DefaultMaxVariants
	command := &cobra.Command{
		Use:   "test",
		Short: "EXPERIMENTAL SURFACE: run each pack's instance matrix through the evaluator",
		Long: "Run every declared pack's instance matrix through this runtime's evaluator and report every row. " +
			"This command runs the EXPERIMENTAL evaluator (ADR-0007, ADR-0011): that surface may change or be " +
			"removed without compatibility promise, and the conformance claim for it is stated, in full and only, " +
			"in CONFORMANCE.md -- read that file for the claim, its exact version scope, its evidence, and " +
			"everything it does not assert. This text states no part of it, and neither does any payload this " +
			"command writes; every payload carries a conformanceClaimReference member pointing at that file. A row " +
			"is judged exactly as a row of the bundled evaluation corpus is, by the same code: the RFC 8785 " +
			"canonical §8.3 disposition compared byte for byte against the row's, or the §8.4 error class and " +
			"phase the row expects. Matrix rows share with that corpus the fields the comparator reads -- id, facts, " +
			"evidenceAvailability, supportedExtensions, and exactly one of expectedDisposition and " +
			"expectedErrorClass -- and carry one project-only extension: expectedHandoffTarget, an optional " +
			"assertion beside a disposition about the escalation target §8.3 keeps outside it, stated as a " +
			"{kind, name} object or as the literal null for no target, and requiring matrixVersion \"2\". The two " +
			"are not the same document: corpus admission additionally requires pack, origin, supportedExtensions, " +
			"focus, and specSection, and its closed schema refuses expectedHandoffTarget, so lifting a row means " +
			"supplying those members and removing any target assertion. What this reports is what one project's own rows did: it is not the " +
			"specification's corpus, it is evidence about the pack a project wrote rather than about this " +
			"implementation, and no row is an authorization or a statement that acting on a disposition is correct " +
			"(§3.5). By default a pack that declares no matrix is reported as skipped and never as passed, and a " +
			"run in which no row ran at all is reported skipped rather than passed unless a mismatch was found: a " +
			"green gate over zero rows would say a project was tested when nothing was. With --require-matrix, a " +
			"selected pack that declares no matrix is reported mismatch and fails the run (ADR-0042), and the " +
			"payload carries requireMatrix: true. The coverage report informs by default and moves no status. With " +
			"--min-coverage N, a pack whose matrix ran fails the run unless at least N percent (a whole number from 0 " +
			"to 100) of its derived probes are witnessed by a row; a pack for which no coverage was derived does not " +
			"meet any level. With --require-boundaries, a pack whose matrix ran fails the run when a derived boundary " +
			"probe is witnessed by no row. A pack that fails either is reported mismatch, its entry names the " +
			"requirement in unmetRequirements and its detail says why, and the payload carries minCoverage and " +
			"requireBoundaries as asked (ADR-0080). Neither option touches a pack with no matrix. Each pack selects its exact Core 0.2.0-draft, 0.3.0 base, 0.5.0 base or 0.6.0 base contract; one run refuses mixed contracts. Core 0.3 routed assertions use complete handoff.routes, and expectedHandoffTarget is incompatible with routed packs. A Core 0.3 run refuses atomically if the retained exact expected and actual canonical disposition text exceeds 10 MiB. Exit " +
			"0 when every row matched its expectation, 1 when any did not, 1 when no row ran, and 1 under " +
			"--require-matrix when a selected pack declares no matrix, and 1 under --min-coverage or " +
			"--require-boundaries when a pack does not meet it. " +
			"With --strength, the run also measures each tested pack's test strength, an EXPERIMENTAL option " +
			"(ADR-0084): it derives variants of the pack in memory, each one small change to the pack's own " +
			"declarations (a comparison bound moved one unit, an operator reversed, one member of an all or any " +
			"dropped, an outcome swapped, an onUnknown changed, and on Core 0.5.0 and 0.6.0 one entry of a referenced value set " +
			"removed), runs the pack's own matrix against each, and reports each variant as noticed, when some row's " +
			"result differs from its expectation, or survived, when no row's does. A change that leaves no pack this " +
			"runtime admits is counted not derivable and never reported as a survivor. A survivor is either a gap in " +
			"the matrix or a variant that behaves exactly as the pack does; this command cannot tell which, and the " +
			"result proves nothing about the pack. Variants run only for a pack all of whose rows matched. Nothing is " +
			"written beside the pack. Each pack may derive at most --max-variants changes (default 1000); every " +
			"selected pack is counted first, and a pack that derives more refuses the whole run before any variant of " +
			"any pack runs. The payload carries a strength member per " +
			"pack and for the run, present only under --strength. By default it informs and moves no status; with " +
			"--fail-on-survivor, a pack whose matrix ran fails the run when a variant survives or none could run, " +
			"named fail-on-survivor in unmetRequirements, and the command exits 1. --fail-on-survivor and " +
			"--max-variants are refused without --strength.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateFormat(format); err != nil {
				return a.operational("packs test", format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			options := project.TestOptions{RequireMatrix: requireMatrix, RequireBoundaries: requireBoundaries}
			if cmd.Flags().Changed("min-coverage") {
				level := minCoverage
				options.MinCoverage = &level
			}
			if failure := project.CheckMinCoverage(options.MinCoverage); failure != nil {
				return a.projectFailure("packs test", format, failure)
			}
			if !strength && (failOnSurvivor || cmd.Flags().Changed("max-variants")) {
				return a.operational("packs test", format, result.ExitInvocation, "JPS-INVOCATION-STRENGTH-OPTION", "--fail-on-survivor and --max-variants apply to a test-strength run; add --strength.")
			}
			if strength {
				options.Strength = &project.StrengthOptions{MaxVariants: maxVariants, FailOnSurvivor: failOnSurvivor}
			}
			if failure := project.CheckStrength(options.Strength); failure != nil {
				return a.projectFailure("packs test", format, failure)
			}
			loaded, failure := a.loadProject(configPath, "packs test", format)
			if failure != nil {
				return failure
			}
			defer loaded.Close()
			output, projectFailure := loaded.TestWith(evaluation.NewEngine(a.engine), id, "packs test", options)
			if projectFailure != nil {
				return a.projectFailure("packs test", format, projectFailure)
			}
			if err := a.renderPackTest(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			code := result.ExitSuccess
			if output.Status != "passed" {
				code = result.ExitInvalid
			}
			return &handledExit{code: code}
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&id, "id", id, "run one declared pack's matrix by its decision id instead of all of them")
	command.Flags().StringVar(&configPath, "config", configPath, configFlagUsage)
	command.Flags().BoolVar(&requireMatrix, "require-matrix", requireMatrix, "fail the run when a selected pack declares no matrix, instead of reporting it skipped (ADR-0042)")
	command.Flags().IntVar(&minCoverage, "min-coverage", minCoverage, "fail the run when a pack whose matrix ran has fewer than this percentage (0 to 100) of its derived probes witnessed by a row (ADR-0080)")
	command.Flags().BoolVar(&requireBoundaries, "require-boundaries", requireBoundaries, "fail the run when a pack whose matrix ran has a derived boundary probe no row witnesses (ADR-0080)")
	command.Flags().BoolVar(&strength, "strength", strength, "EXPERIMENTAL: also run variants of each tested pack against its matrix and report the variants no row notices (ADR-0084)")
	command.Flags().BoolVar(&failOnSurvivor, "fail-on-survivor", failOnSurvivor, "with --strength, fail a pack whose matrix ran when any variant survives or none could run (ADR-0084)")
	command.Flags().IntVar(&maxVariants, "max-variants", maxVariants, "with --strength, the most changes one pack may derive before the run is refused (ADR-0084)")
	return command
}

// packsSchemaCommand mirrors spec schema, including its two write guards. The
// schema it prints is this runtime's own and names no specification version:
// jpack.json is a runtime convention with a version of its own.
func (a *App) packsSchemaCommand() *cobra.Command {
	format := "human"
	writeTarget := ""
	command := &cobra.Command{
		Use:   "schema",
		Short: "Inspect or write the jpack.json configuration schema",
		Long: "Print the JSON Schema this runtime holds a jpack.json to, or write its exact bytes. The schema is " +
			"closed: every member it does not name is rejected, so a misspelled key in a configuration is an error " +
			"rather than a silently ignored intention. It describes a convention of this runtime and not any part " +
			"of the Judgment Pack Specification, which is why it names no specification version and carries a " +
			"configVersion of its own.",
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateFormat(format); err != nil {
				return a.operational("packs schema", format, result.ExitInvocation, "JPS-INVOCATION-FORMAT", err.Error())
			}
			if writeTarget == "-" && format == "json" {
				return a.operational("packs schema", format, result.ExitInvocation, "JPS-INVOCATION-STDOUT", "--write - cannot be combined with --format json.")
			}
			if writeTarget != "" && writeTarget != "-" && fssecure.IsRemotePath(writeTarget) {
				return a.operational("packs schema", format, result.ExitInvocation, "JPS-INVOCATION-OUTPUT", "Remote filesystem output paths are not supported.")
			}
			schemaBytes := project.Schema()
			if writeTarget == "-" {
				if _, err := a.out.Write(schemaBytes); err != nil {
					return &handledExit{code: result.ExitIO}
				}
				return nil
			}
			output := project.SchemaDescription("packs schema")
			if writeTarget != "" {
				if err := writeNewFile(writeTarget, schemaBytes); err != nil {
					return a.operational("packs schema", format, result.ExitIO, "JPS-SCHEMA-WRITE", "Schema destination must be a new writable file.")
				}
				output.WrittenTo = writeTarget
			}
			if err := a.renderConfigSchema(format, output); err != nil {
				return &handledExit{code: result.ExitIO}
			}
			return nil
		},
	}
	command.Flags().StringVar(&format, "format", format, "output format: human or json")
	command.Flags().StringVar(&writeTarget, "write", writeTarget, "write the schema's exact bytes to a new file or -")
	return command
}

// loadProject resolves and loads the project configuration for one command,
// reporting a load failure in that command's own format. The returned error is
// already a handled exit; a caller returns it unchanged.
func (a *App) loadProject(configPath, command, format string) (*project.Project, error) {
	loaded, failure := project.Load(project.Locate(configPath))
	if failure != nil {
		return nil, a.projectFailure(command, format, failure)
	}
	if info, err := loaded.ConfigFile(); err == nil {
		a.inputs = append(a.inputs, inputFile{info: info, what: "the project's configuration"})
	}
	return loaded, nil
}

// projectFailure reports one project-convention failure through the same
// operational path every other refusal takes. There is no §8.4 class here and
// there must not be: a configuration this runtime could not read is not an
// evaluation error, because no evaluation was ever attempted.
func (a *App) projectFailure(command, format string, failure *project.Failure) error {
	if failure.Code == "profile-unsupported" {
		return a.evaluationFailure(command, format, &evaluation.Failure{Code: failure.Code, Profile: failure.Profile, ExitCode: failure.ExitCode})
	}
	return a.operational(command, format, failure.ExitCode, failure.Code, failure.Message)
}
