package result

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"unicode/utf8"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/jcs"
)

// OutputVersion is the machine-output protocol version of every payload this
// runtime writes. VERSIONING.md makes it a protocol version and not the CLI
// release version, and requires a change that breaks machine-output
// compatibility to increment it deliberately. It became "2" when the
// experimental-evaluation payloads replaced their conformanceClaim member with
// the conformanceClaimReference member of this file (ADR-0011): a consumer that
// read the old member name finds no member of that name, which is a break and
// not an added field. The CHANGELOG entry for that change carries the migration.
const (
	OutputVersion = "2"
	CLIName       = "jpack"
)

// CLIVersion may be replaced at build time with -ldflags once releases are approved.
var CLIVersion = "0.0.0-dev"

const (
	ExitSuccess     = 0
	ExitInvalid     = 1
	ExitUnsupported = 2
	ExitInvocation  = 3
	ExitIO          = 4
	ExitInternal    = 5
)

type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func CurrentTool() Tool {
	return Tool{Name: CLIName, Version: CLIVersion}
}

type Diagnostic struct {
	Code          string `json:"code"`
	CodeStability string `json:"codeStability"`
	Layer         string `json:"layer"`
	Severity      string `json:"severity"`
	InstancePath  string `json:"instancePath"`
	Message       string `json:"message"`
	Profile       string `json:"profile,omitempty"`
	*OverlapAdvice
}

// OverlapAdvice is optional so ordinary diagnostics retain comparable value identity.
type OverlapAdvice struct {
	Certainty          string          `json:"certainty,omitempty"`
	Rules              []OverlapRule   `json:"rules,omitempty"`
	Overlap            *OverlapRegion  `json:"overlap,omitempty"`
	WitnessFacts       json.RawMessage `json:"witnessFacts,omitempty"`
	Effect             string          `json:"effect,omitempty"`
	SuggestedRewrite   *OverlapRewrite `json:"suggestedRewrite,omitempty"`
	RewriteUnavailable string          `json:"rewriteUnavailable,omitempty"`
}

// Overlap fields carry non-normative Core §3.3.1 authoring advice.
type OverlapRule struct {
	ID      string `json:"id"`
	Outcome string `json:"outcome"`
}
type OverlapRegion struct {
	SharedValues  []any  `json:"sharedValues,omitempty"`
	Path          string `json:"path"`
	From          string `json:"from,omitempty"`
	FromInclusive *bool  `json:"fromInclusive,omitempty"`
}
type OverlapRewrite struct {
	RuleID string         `json:"ruleId"`
	When   map[string]any `json:"when"`
}

// MarshalJSON preserves the exact normative profile refusal diagnostic.
func (d Diagnostic) MarshalJSON() ([]byte, error) {
	if d.Code == "profile-unsupported" {
		return json.Marshal(struct {
			Code    string `json:"code"`
			Profile string `json:"profile"`
		}{d.Code, d.Profile})
	}
	type plain Diagnostic
	return json.Marshal(plain(d))
}

func ErrorDiagnostic(code, layer, instancePath, message string) Diagnostic {
	return Diagnostic{
		Code:          code,
		CodeStability: "provisional",
		Layer:         layer,
		Severity:      "error",
		InstancePath:  instancePath,
		Message:       message,
	}
}

// WarningDiagnostic is ErrorDiagnostic for something a result reports beside
// its outcome rather than instead of one.
func WarningDiagnostic(code, layer, instancePath, message string) Diagnostic {
	warning := ErrorDiagnostic(code, layer, instancePath, message)
	warning.Severity = "warning"
	return warning
}

type Layer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type ValidationScope struct {
	RequestedThrough        string `json:"requestedThrough"`
	FullDocumentConformance bool   `json:"fullDocumentConformance"`
}

type Extensions struct {
	Required    []string `json:"required"`
	Supported   []string `json:"supported"`
	Unsupported []string `json:"unsupported"`
}

type Artifact struct {
	SpecVersion  string `json:"specVersion"`
	BundleDigest string `json:"bundleDigest"`
	Provenance   string `json:"provenance"`
}

type Validation struct {
	OutputVersion        string          `json:"outputVersion"`
	Tool                 Tool            `json:"tool"`
	Command              string          `json:"command"`
	Status               string          `json:"status"`
	SpecVersion          string          `json:"specVersion,omitempty"`
	ValidationScope      ValidationScope `json:"validationScope"`
	Layers               []Layer         `json:"layers"`
	Extensions           Extensions      `json:"extensions"`
	Diagnostics          []Diagnostic    `json:"diagnostics"`
	DiagnosticsTruncated bool            `json:"diagnosticsTruncated"`
	Artifact             *Artifact       `json:"artifact,omitempty"`
}

func NewValidation(through string) Validation {
	return Validation{
		OutputVersion: OutputVersion,
		Tool:          CurrentTool(),
		Command:       "spec validate",
		ValidationScope: ValidationScope{
			RequestedThrough:        through,
			FullDocumentConformance: through == "semantic",
		},
		Layers:      []Layer{},
		Diagnostics: []Diagnostic{},
		Extensions: Extensions{
			Required:    []string{},
			Supported:   []string{},
			Unsupported: []string{},
		},
	}
}

type ExpectedDiagnostic struct {
	Code string `json:"code"`
	Path string `json:"path"`
}

type Case struct {
	AdvisoryStatus     string              `json:"advisoryStatus,omitempty"`
	SkipReason         string              `json:"skipReason,omitempty"`
	ID                 string              `json:"id"`
	ExpectedStatus     string              `json:"expectedStatus"`
	ActualStatus       string              `json:"actualStatus"`
	Status             string              `json:"status"`
	ExpectedDiagnostic *ExpectedDiagnostic `json:"expectedDiagnostic"`
	// ExpectedDiagnostics is every finding a case gives where its manifest
	// entry lists more than one (0.5.0 onward), ExpectedDiagnostic first;
	// omitted otherwise.
	ExpectedDiagnostics  []ExpectedDiagnostic `json:"expectedDiagnostics,omitempty"`
	ActualDiagnostics    []Diagnostic         `json:"actualDiagnostics"`
	DiagnosticsTruncated bool                 `json:"diagnosticsTruncated"`
	// StrayDiagnostics lists, under --strict only, the reported diagnostics the
	// case's manifest entry does not expect.
	StrayDiagnostics []Diagnostic `json:"strayDiagnostics,omitempty"`
}

type SuiteSummary struct {
	Skipped    int `json:"skipped,omitempty"`
	Total      int `json:"total"`
	Passed     int `json:"passed"`
	Mismatched int `json:"mismatched"`
}

type AdvisorySummary struct {
	Total      int `json:"total"`
	Passed     int `json:"passed"`
	Mismatched int `json:"mismatched"`
}

type Suite struct {
	Advisories            *AdvisorySummary `json:"advisories,omitempty"`
	OutputVersion         string           `json:"outputVersion"`
	Tool                  Tool             `json:"tool"`
	Command               string           `json:"command"`
	Status                string           `json:"status"`
	SpecVersion           string           `json:"specVersion"`
	SuiteVersion          string           `json:"suiteVersion"`
	CorpusDigest          string           `json:"corpusDigest"`
	CorpusDigestAlgorithm string           `json:"corpusDigestAlgorithm"`
	Provenance            string           `json:"provenance"`
	Summary               SuiteSummary     `json:"summary"`
	Cases                 []Case           `json:"cases"`
	Diagnostics           []Diagnostic     `json:"diagnostics"`
	DiagnosticsTruncated  bool             `json:"diagnosticsTruncated"`
}

type Schema struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	SpecVersion   string `json:"specVersion"`
	SchemaID      string `json:"schemaId"`
	Bytes         int    `json:"bytes"`
	SHA256        string `json:"sha256"`
	Provenance    string `json:"provenance"`
	WrittenTo     string `json:"writtenTo,omitempty"`
}

type EvaluatorCapability struct {
	SpecVersion       string   `json:"specVersion"`
	SupportedProfiles []string `json:"supportedProfiles,omitempty"`
}

type Version struct {
	EvaluatorCapabilities []EvaluatorCapability `json:"evaluatorCapabilities"`
	OutputVersion         string                `json:"outputVersion"`
	Tool                  Tool                  `json:"tool"`
	Command               string                `json:"command"`
	Status                string                `json:"status"`
	SupportedSpecs        []string              `json:"supportedSpecVersions"`
	ArtifactProvenance    string                `json:"artifactProvenance"`
}

// ExampleKind labels the example payloads: the bundled examples are the
// runtime's digest-locked conformance fixtures surfaced read-only, not authored
// templates. It appears in-band so a consumer never mistakes one for a template.
const ExampleKind = "version-pinned-conformance-fixture"

type ExampleSummary struct {
	Name        string `json:"name"`
	Focus       string `json:"focus"`
	SpecSection string `json:"specSection"`
}

// Examples lists one bundled version's valid examples. SpecVersion is the
// version the listed documents declare; EvaluatorSpecVersion is the applicable
// evaluator contract, or the legacy guidance for the validation-only default. A reader
// needs both to know whether a document made from an example can be evaluated
// without re-declaring it.
type Examples struct {
	OutputVersion        string           `json:"outputVersion"`
	Tool                 Tool             `json:"tool"`
	Command              string           `json:"command"`
	Status               string           `json:"status"`
	SpecVersion          string           `json:"specVersion"`
	EvaluatorSpecVersion string           `json:"evaluatorSpecVersion"`
	Provenance           string           `json:"provenance"`
	Kind                 string           `json:"kind"`
	Examples             []ExampleSummary `json:"examples"`
}

type Example struct {
	OutputVersion        string `json:"outputVersion"`
	Tool                 Tool   `json:"tool"`
	Command              string `json:"command"`
	Status               string `json:"status"`
	SpecVersion          string `json:"specVersion"`
	EvaluatorSpecVersion string `json:"evaluatorSpecVersion"`
	Name                 string `json:"name"`
	Focus                string `json:"focus"`
	SpecSection          string `json:"specSection"`
	Bytes                int    `json:"bytes"`
	SHA256               string `json:"sha256"`
	Provenance           string `json:"provenance"`
	Kind                 string `json:"kind"`
	WrittenTo            string `json:"writtenTo,omitempty"`
}

// --- experimental evaluation (ADR-0007; spec RFC 0006) ---

// EvaluationClaimReference is carried by every experimental-evaluation payload,
// and it is a locator rather than a claim: the conformance claim is stated, in
// full and only, in CONFORMANCE.md, and this member says where to read it
// (ADR-0011).
//
// It is deliberately not a restatement. §3.4.1 fixes the entire form a claim may
// take — the class, one exact specVersion, the corpus version, the results
// obtained, and in the claim's own words that every row of that corpus version
// passed — so a payload member naming only a class and a version would carry part
// of that form and omit the rest, which is the partial claim §3.4.1 forbids. The
// payload therefore points at the one document that carries all of it and asserts
// nothing about conformance itself. The version scope a consumer needs in band is
// EvaluatorSpecVersion, which is a fact about the contract this evaluator applied
// and not a claim about conformance to it.
//
// The member was "none" under ADR-0007 and ADR-0010, when denying a claim was
// accurate; it is now a reference, and its member name changed with its meaning
// (conformanceClaimReference, OutputVersion "2").
const EvaluationClaimReference = "CONFORMANCE.md"

// EvaluatorSpecVersion is the legacy default evaluator contract. Explicit Core
// 0.3 operations use EvaluatorContract instead. Evaluation payloads report the
// selected contract separately from the pack's declared specVersion; the two
// must agree before evaluation. This constant remains unchanged for legacy
// callers, expected-disposition readers, and recorded results.
const EvaluatorSpecVersion = "0.2.0-draft"

// HandoffTarget echoes the pack's declared escalation target when a handoff is
// requested. It is reported beside the disposition and never inside it: §8.3
// keeps the configured target out of the disposition object, so a disposition
// can never disagree with the pack it came from.
type HandoffTarget struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// NoHandoffTarget is the rendering of "no target at all" — the JSON literal a
// row writes to assert it, and what Canonical returns for an evaluation that
// reported none.
//
// HandoffTargetUnavailable is the third state a *reported* target can be in, and
// it is deliberately not null: it says the report cannot state a target, where
// null says an evaluation reported none. Substituting null would report a §8.3
// statement no evaluation made.
//
// It has three causes, and a consumer tells the first from the others by whether
// the row carries an §8.4 class. The evaluation was **refused**, so it produced
// no answer at all. Or the evaluation produced one and **no rendering was
// computed** for the pack — a state no surface of this runtime reaches, since
// the caller that owns a row loop renders once for the pack before the loop.
// Or a rendering was supplied that was minted from **different pack bytes**,
// which is refused rather than repeated: the report declines to name a
// destination rather than risk naming the wrong one (ADR-0025). That last
// refusal is by the bytes and not by the target, so a rendering of a *different*
// pack that happens to declare the *same* destination degrades too — honest
// rather than pedantic, because what such a handle proves is only where it came
// from, and it did not come from here.
const (
	NoHandoffTarget          = "null"
	HandoffTargetUnavailable = "unavailable"
)

// The rendering budget of a reported handoff target, on ADR-0023's own footing
// and for its own reason. A target's kind and name are authored strings §2.1
// bounds only at a megabyte each, and a matrix may declare MaxMatrixCases rows;
// a report retaining an uncapped rendering per row is gigabytes built out of
// inputs every carrier limit admits, which crosses the MCP response bound and
// turns a call that used to succeed into a refusal.
//
// So the rendering is bounded here, at the one writer, rather than guarded at
// each of its readers. Within the budget a target renders exactly as it
// canonicalizes; beyond it the rendering is the prefix, an ellipsis, and the
// first HandoffTargetDigestHex hex digits of the SHA-256 of the full canonical
// bytes.
//
// A capped rendering is a **display value and never an equality key.** The
// digest tail makes an accidental collision between two authored targets
// unlikely, and unlikely is not the standard a comparison is held to: sixty-four
// bits of digest deciding whether a suite passes would be a probabilistic answer
// to a question with an exact one. Whatever compares two targets compares the
// decoded values — presence, then each member in full — and reads these
// renderings only to say what it saw.
const (
	HandoffTargetBudget    = 256
	HandoffTargetDigestHex = 16
)

// Canonical renders one escalation target as the value a row asserts it with:
// the RFC 8785 form of the {kind, name} object, and the JSON literal null for
// no target at all. The nil receiver is the "no target" case and is answered
// rather than refused, because a target's absence is a statement about an
// evaluation exactly as its presence is (ADR-0025).
//
// It is not a disposition and never becomes one: §8.3 keeps the configured
// target outside the disposition object, so this is a second value reported
// beside that one. Both sides of the report are produced here, so a row's
// expectation and an evaluation's report are rendered by one writer and never
// by two — but what those two sides are *compared* by is the decoded values,
// not this rendering (see the budget above).
//
// Like Disposition.Canonical it refuses a value that is not a legal target
// rather than serializing one: §8.1 states both members of an escalation
// target, and a pack declaring an empty kind or name is refused long before an
// evaluation could report one. The engine builds no such value; an exported
// type can be handed one, and serializing it would put a target no pack can
// declare on both sides of a comparison.
func (h *HandoffTarget) Canonical() ([]byte, error) {
	if h == nil {
		return []byte(NoHandoffTarget), nil
	}
	if h.Kind == "" || h.Name == "" {
		return nil, errors.New("an escalation target states a non-empty kind and a non-empty name (§8.1)")
	}
	return jcs.Encode(map[string]any{"kind": h.Kind, "name": h.Name})
}

// Rendered is Canonical under the budget above: the value a row result carries,
// and only that. Every reader that *reports* a target goes through it, so
// nothing retains an unbounded rendering — and no reader that *decides*
// anything goes through it at all.
func (h *HandoffTarget) Rendered() (string, error) {
	canonical, err := h.Canonical()
	if err != nil {
		return "", err
	}
	if len(canonical) <= HandoffTargetBudget {
		return string(canonical), nil
	}
	digest := sha256.Sum256(canonical)
	tail := "…" + hex.EncodeToString(digest[:])[:HandoffTargetDigestHex]
	prefix := string(canonical[:max(HandoffTargetBudget-len(tail), 0)])
	for len(prefix) > 0 && !utf8.ValidString(prefix) {
		prefix = prefix[:len(prefix)-1]
	}
	return prefix + tail, nil
}

// Handoff is the disposition's handoff object (§8.3): the state, and — exactly
// when the state is "requested" — the non-empty subset of the retained reasons
// that triggered the request. A direct exception escalation on a pack with no
// escalation object is a requested handoff with no Core-defined destination.
type Handoff struct {
	State       string   `json:"state"`
	TriggeredBy []string `json:"triggeredBy,omitempty"`
	// Routes is nil for target-only packs and nonnil (including empty) for routed packs.
	Routes []HandoffTarget `json:"routes,omitempty"`
}

// Disposition is the portable disposition of JPS Core §8.3: kind ("outcome",
// "not-applicable", or "unresolved"), the outcome id exactly when kind is
// "outcome", the retained reason set as a sorted duplicate-free array (empty
// exactly when kind is "outcome"), and the handoff object. Under JPS Core
// 0.2.0-draft it carries these members and no others. Core 0.3 additionally
// carries handoff.routes exactly when the pack declares escalation.routes.
// Contract is operation metadata and never a portable disposition member.
//
// Value is the one member that is not Core's. The specification's RFC 0016
// (Draft) proposes it, and the evaluator sets it under that RFC's opt-in and
// nowhere else (ADR-0039): the values the produced outcome declares, each a
// string or a Boolean. It is nil for every disposition made without the opt-in,
// and the canonical form then has no such member, so those bytes are what they
// were before the member existed. A reader of expected dispositions refuses the
// member (evaluation.DecodeDisposition), because an expectation is held to §8.3
// as published.
//
// It serializes as its own RFC 8785 canonical form, so the disposition member of
// any JSON payload this runtime writes without --pretty is the byte sequence
// §8.3 requires two implementations to agree on, with no second serializer to
// drift from. Under --pretty the member order and both sets are still canonical,
// but the payload's indentation reaches inside this member too, so those exact
// bytes are not present: §8.3 requires canonicalization "where a byte comparison
// is required", and a byte comparison must recanonicalize either side it did not
// itself produce.
type Disposition struct {
	Contract  EvaluatorContract `json:"-"`
	Kind      string            `json:"kind"`
	OutcomeID string            `json:"outcomeId,omitempty"`
	Reasons   []string          `json:"reasons"`
	Handoff   Handoff           `json:"handoff"`
	Value     map[string]any    `json:"value,omitempty"`
}

// Canonical returns the disposition's RFC 8785 canonicalization: members ordered
// by name, both sets serialized as sorted duplicate-free arrays, an absent
// outcomeId or triggeredBy omitted rather than written as null, and no
// whitespace. Sorting happens here as well as at the source of the sets, so a
// caller cannot produce a non-canonical byte sequence by assembling a
// disposition itself.
//
// It refuses a value that is not a legal §8.3 disposition rather than serializing
// one, enforcing every invariant that section states about the disposition alone:
// the three enumerated vocabularies (kind, handoff.state, and the reason set's
// members), the three iff rules a Go struct cannot express — outcomeId is present
// iff kind is "outcome", reasons is empty iff kind is "outcome", and triggeredBy
// is present iff the handoff state is "requested" — the exact reason set of a
// not-applicable result, triggeredBy being a subset of reasons, and the direct
// request a retained exception-escalation reason is. Core 0.3 permits that
// direct request to select no route, retaining its reason with state none. The one place
// canonicalization lives is therefore also the place that holds a caller to them.
// The engine builds no illegal value; an exported type can be handed one.
//
// The one §8.3 requirement it cannot enforce is the one that is not about the
// disposition alone: that outcomeId "MUST name a declared outcome of the pack
// evaluated" is a fact about a pack this type never sees, so it stays where the
// pack is — the engine names only ids it read from the pack, and semantic
// validation has already refused a pack whose rules name an undeclared outcome.
// Whether the handoff state agrees with the pack's escalation object (§8.1) is
// pack-dependent in the same way and is likewise the engine's.
func (d Disposition) Canonical() ([]byte, error) {
	return d.CanonicalWith(d.Contract)
}

func (d Disposition) CanonicalWith(contract EvaluatorContract) ([]byte, error) {
	d.Contract = contract
	if err := d.validate(); err != nil {
		return nil, err
	}
	// The persisted members are the fields of CanonicalDispositionShape and no
	// others (#342). Routes is written whenever it is non-nil, [] included.
	shape := CanonicalDispositionShape{Kind: d.Kind, OutcomeID: d.OutcomeID, Reasons: sortedSet(d.Reasons), Value: d.Value}
	shape.Handoff.State = d.Handoff.State
	shape.Handoff.Routes = d.Handoff.Routes
	if len(d.Handoff.TriggeredBy) > 0 {
		shape.Handoff.TriggeredBy = sortedSet(d.Handoff.TriggeredBy)
	}
	return encodeDeclared(shape)
}

// MarshalJSON writes the canonical form of §8.3.
func (d Disposition) MarshalJSON() ([]byte, error) {
	return d.Canonical()
}

// The three closed vocabularies of §8.3. A value outside any of them is not a
// disposition at all: "no other value is admitted" is that section's own wording
// for the reason set, and kind and handoff.state are stated as enumerations.
// The evaluation engine has its own constants for the reasons it produces; these
// are the gate every disposition passes on its way to bytes, whoever built it.
var (
	dispositionKinds   = []string{"outcome", "not-applicable", "unresolved"}
	handoffStates      = []string{"none", "requested"}
	dispositionReasons = []string{
		"not-applicable",
		"missing-required-evidence",
		"unknown",
		"conflict",
		"no-match",
		ReasonExceptionEscalation,
	}
)

// ReasonExceptionEscalation is the one reason of §8.3 that is a direct handoff
// request rather than a trigger-selected one (§8, §8.1). It is named here
// because the disposition's own validity depends on it, and not only the
// engine's accounting of what it produced.
const ReasonExceptionEscalation = "exception-escalation"

// validate holds one disposition to every §8.3 invariant that is about the
// disposition alone: the three closed vocabularies, the three presence iff rules,
// the exact reason set of a not-applicable result, and triggeredBy ⊆ reasons.
//
// None of the presence rules can be a struct tag: an omitempty tag omits an empty
// value, and §8.3 makes an empty value in those positions illegal rather than
// absent. The reason set is compared as a set, since duplicates in the assembled
// value are the caller's and not a difference in the disposition.
func (d Disposition) validate() error {
	if err := d.Contract.Validate(); err != nil {
		return err
	}
	if d.Contract.Core030Rules() && d.Value != nil {
		return errors.New("§8.3: Core 0.3 admits no value member")
	}
	if d.Handoff.Routes != nil {
		if !d.Contract.Core030Rules() {
			return errors.New("§8.3: routes is not admitted by this evaluator contract")
		}
		if len(d.Handoff.Routes) > 8 {
			return errors.New("§4.1: base handoff routes exceeds 8")
		}
		if (len(d.Handoff.Routes) > 0) != (d.Handoff.State == "requested") {
			return errors.New("§8.3: routed handoff state must agree with selected routes")
		}
		for _, target := range d.Handoff.Routes {
			if !slices.Contains([]string{"human-role", "queue", "system"}, target.Kind) || target.Name == "" {
				return errors.New("§6.7: route target requires an admitted kind and nonempty name")
			}
		}
	}

	if !slices.Contains(dispositionKinds, d.Kind) {
		return fmt.Errorf("§8.3: kind must be \"outcome\", \"not-applicable\", or \"unresolved\"; got %q", d.Kind)
	}
	if !slices.Contains(handoffStates, d.Handoff.State) {
		return fmt.Errorf("§8.3: handoff.state must be \"requested\" or \"none\"; got %q", d.Handoff.State)
	}
	reasons := sortedSet(d.Reasons)
	for _, reason := range reasons {
		if !slices.Contains(dispositionReasons, reason) {
			return fmt.Errorf("§8.3: %q is not a reason the disposition admits", reason)
		}
	}
	if d.Kind == "outcome" {
		if d.OutcomeID == "" {
			return errors.New("§8.3: outcomeId must be present when kind is \"outcome\"")
		}
		if len(reasons) > 0 {
			return errors.New("§8.3: reasons is empty if and only if kind is \"outcome\"")
		}
	} else {
		if d.OutcomeID != "" {
			return errors.New("§8.3: outcomeId must be absent when kind is not \"outcome\"")
		}
		if len(reasons) == 0 {
			return errors.New("§8.3: reasons is empty if and only if kind is \"outcome\"")
		}
	}
	// §8.3: "When kind is not-applicable its one member is not-applicable." A
	// not-applicable result carrying any other reason, or another reason beside it,
	// is a different result reported under that kind.
	if d.Kind == "not-applicable" && (len(reasons) != 1 || reasons[0] != "not-applicable") {
		return errors.New("§8.3: the reason set of a not-applicable result is exactly {\"not-applicable\"}")
	}
	if (d.Handoff.State == "requested") != (len(d.Handoff.TriggeredBy) > 0) {
		return errors.New("§8.3: handoff.triggeredBy is present, and non-empty, if and only if state is \"requested\"")
	}
	// §8.3: triggeredBy "is always a subset of reasons". With reasons empty exactly
	// when kind is "outcome", this is also what makes an outcome with a requested
	// handoff illegal rather than merely unproduced: it would name a trigger the
	// retained reason set does not contain.
	for _, trigger := range d.Handoff.TriggeredBy {
		if !slices.Contains(reasons, trigger) {
			return fmt.Errorf("§8.3: handoff.triggeredBy must be a subset of reasons; %q is not a retained reason", trigger)
		}
	}
	// A direct request names itself when a handoff is made. Core 0.3 routed
	// packs can retain that reason but select no route (§8.1), in which case
	// state is none and triggeredBy is absent. Legacy and target-only packs
	// preserve the unconditional direct-request invariant.
	if !(d.Contract.Core030Rules() && d.Handoff.Routes != nil && d.Handoff.State == "none") && slices.Contains(reasons, ReasonExceptionEscalation) != slices.Contains(d.Handoff.TriggeredBy, ReasonExceptionEscalation) {
		return errors.New("§8.3: a retained \"exception-escalation\" reason is a direct request, so handoff.state must be \"requested\" and handoff.triggeredBy must name it (§8.1)")
	}
	return d.validateValue()
}

// validateValue holds the value member to what draft RFC 0016 states about the
// disposition alone: the member is present only when kind is "outcome", it is
// then a non-empty object, every member name is a value name, and every member
// is a string or a Boolean. A nil map is the absent member. A map that is not
// nil and holds nothing is refused, because the RFC makes a value declaration
// non-empty and an empty object would be a member no declaration produces.
//
// The other half of the RFC's rule is not about the disposition alone. That the
// member is present whenever the named outcome carries a declaration, and that
// its names are the declared ones, are facts about a pack this type never sees.
// They stay with the evaluator, as the rule that outcomeId names a declared
// outcome does.
func (d Disposition) validateValue() error {
	if d.Value == nil {
		return nil
	}
	if d.Kind != "outcome" {
		return errors.New("draft RFC 0016: value must be absent when kind is not \"outcome\"")
	}
	if len(d.Value) == 0 {
		return errors.New("draft RFC 0016: value, when present, has one member for each declared value and a declaration is not empty")
	}
	for _, name := range slices.Sorted(maps.Keys(d.Value)) {
		if !OutcomeValueName(name) {
			return fmt.Errorf("draft RFC 0016: %q is not a value name", name)
		}
		switch member := d.Value[name].(type) {
		case bool:
		case string:
			if !utf8.ValidString(member) {
				return fmt.Errorf("draft RFC 0016: value %q is a string that is not a sequence of Unicode scalar values", name)
			}
		default:
			return fmt.Errorf("draft RFC 0016: value %q must be a string or a Boolean; got %T", name, member)
		}
	}
	return nil
}

// OutcomeValueName reports whether name is a value name of draft RFC 0016: one
// lowercase ASCII letter, then ASCII letters and digits. The whole name is held
// to that, so a name that ends in a line feed is refused. It is written as a
// loop over the bytes and not as a pattern, because the RFC warns that a
// pattern's end anchor may admit what the rule refuses, and a loop has no
// anchor to get wrong. The evaluator's admission gate reads the same function,
// so the gate and the disposition cannot disagree about a name.
func OutcomeValueName(name string) bool {
	if name == "" || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for index := 1; index < len(name); index++ {
		character := name[index]
		letter := (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z')
		if !letter && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

// sortedSet is one §8.3 reason set as it must be serialized: ascending by
// Unicode code point, duplicate-free, and an empty set as an empty array.
func sortedSet(values []string) []string {
	output := make([]string, 0, len(values))
	for _, value := range values {
		if !slices.Contains(output, value) {
			output = append(output, value)
		}
	}
	slices.Sort(output)
	return output
}

// Evaluation-error classes of JPS Core §8.4, in the fixed precedence order that
// section requires: the first class that applies to one evaluation's inputs is
// the class reported. An evaluation error is never a disposition.
const (
	ClassPackNotConformant            = "pack-not-conformant"
	ClassMalformedInput               = "malformed-input"
	ClassUnsupportedRequiredExtension = "unsupported-required-extension"
	ClassResourceExhaustion           = "resource-exhaustion"
)

// Evaluation-error phases of JPS Core §8.4: a limit reached while admitting an
// input (§8.2) belongs to the preflight, and one reached while evaluating an
// admitted input belongs to the evaluation.
const (
	PhasePreflight  = "preflight"
	PhaseEvaluation = "evaluation"
)

// EvaluationError names the §8.4 class of an evaluation error and the phase it
// was reached in. It is the coarse, portable identity of the failure; the
// diagnostic beside it keeps this runtime's finer JPS-* code, which is the
// detail and not the class. EvaluatorSpecVersion names the Core version whose
// §8.4 contract assigned the class, which is a fact about this evaluator and not
// about the pack that was refused.
type EvaluationError struct {
	Class                string `json:"class"`
	Phase                string `json:"phase"`
	EvaluatorSpecVersion string `json:"evaluatorSpecVersion"`
}

// TraceEntry records one stage of the §8 walk — the applicability, an
// exception, or a rule — including rules the walk never evaluated, which appear
// as not-evaluated with the skipped or suppressed label that says why. The
// trace is informative: §8 requires an unknown that resolution ignored to remain
// visible, and permits recording contributing ids. A pack's applicability is one
// unnamed condition rather than an authored declaration, so its entry carries no
// id at all rather than an empty one. ADR-0027 states the record's contract —
// walk order, exactly-once rule completeness and the precedence between its
// not-evaluated shapes, no stage for the step-2 evidence inspection, and no
// leaked in-progress record on a refused evaluation — and the byte-goldens
// that pin it.
//
// ADR-0040 adds two members that say why an entry came out as it did. Each is
// omitted when it has nothing to say, so an entry that carries neither is byte
// for byte what ADR-0027 pinned. UnknownCauses is present only on an entry whose
// condition is unknown, and names every leaf the unknown came from — and only
// those: a leaf whose unknown a sibling's verdict overrode is not a cause.
// TypeMismatches names every equality comparison the entry's condition
// evaluated whose fact value and operand differ in JSON type, whatever the
// verdict, because the two values could not have been equal and the verdict
// does not say so. Neither member changes a verdict or a disposition.
type TraceEntry struct {
	Stage          string         `json:"stage"`
	ID             string         `json:"id,omitempty"`
	Condition      string         `json:"condition"`
	Effect         string         `json:"effect,omitempty"`
	Outcome        string         `json:"outcome,omitempty"`
	Suppressed     bool           `json:"suppressed,omitempty"`
	OnUnknown      string         `json:"onUnknown,omitempty"`
	Skipped        bool           `json:"skipped,omitempty"`
	UnknownCauses  []UnknownCause `json:"unknownCauses,omitempty"`
	TypeMismatches []TypeMismatch `json:"typeMismatches,omitempty"`
}

// UnknownCause is one leaf of a condition that evaluated unknown and left its
// entry unknown (ADR-0040). Path names a fact pointer, or EvidenceRequirement an
// evidence-present condition's requirement; one of the two is set, except for
// the cause "unsupported" on a node that states neither, which sets neither.
// Path and Within are pointers to strings because "" is a JSON Pointer of its
// own, selecting the whole document it is resolved against, and must survive
// serialization as "" rather than vanish as an unset member would. Within is
// the collection pointer of the draft RFC 0008 aggregate whose elements Path
// was resolved against, the innermost one when aggregates nest, and is absent
// for a pointer resolved against the facts document itself. An
// evidence-present condition inside an aggregate still reads the evaluation's
// evidence, not an element, so its cause carries no Within.
//
// Cause is one of:
//   - "absent": the pointer selects nothing in the document it was resolved in;
//   - "not-comparable": an ordered comparison selected a value that is not a
//     §2.2 decimal string, and FactType names the JSON type it has;
//   - "not-an-array": a quantifier's collection pointer selected something that
//     is not an array, whose type FactType names;
//   - "unknown": an evidence-present condition read a requirement whose
//     presence is unknown, stated or omitted;
//   - "unsupported": a condition shape this evaluator does not decide, which a
//     conformant pack cannot state and is reported rather than hidden.
type UnknownCause struct {
	Path                *string `json:"path,omitempty"`
	EvidenceRequirement string  `json:"evidenceRequirement,omitempty"`
	Within              *string `json:"within,omitempty"`
	Cause               string  `json:"cause"`
	FactType            string  `json:"factType,omitempty"`
}

// TypeMismatch is one equality comparison (equals, not-equals or in) whose fact
// value has a different JSON type from its operand, or for in from every member
// of its operand (ADR-0040). §7.4 makes equality type-preserving, so the two
// values are unequal whatever they are: equals and in are false, not-equals is
// true. This records that they could not have been equal, which the verdict
// alone does not say. OperandTypes lists the operand's JSON types in
// first-appearance order: one for equals and not-equals, the distinct member
// types for in. Path is always present, "" included; Within is as for
// UnknownCause. One entry lists a mismatch once however many times its
// condition compared it, in the order the walk first met it.
type TypeMismatch struct {
	Path         string   `json:"path"`
	Within       *string  `json:"within,omitempty"`
	Operator     string   `json:"operator"`
	FactType     string   `json:"factType"`
	OperandTypes []string `json:"operandTypes"`
}

// UnmetEvidence is one required evidence requirement whose presence stopped an
// evaluation at §8 step 2 (ADR-0040): "absent" or "unknown", in the order the
// pack declares its requirements. It is reported beside the trace and never
// inside it, because step 2 evaluates no condition and ADR-0027 gives it no
// trace stage; the disposition's reasons are unchanged by it.
type UnmetEvidence struct {
	Requirement string `json:"requirement"`
	State       string `json:"state"`
}

// DraftPrototype marks an evaluation that ran under a draft-RFC grammar
// extension rather than a published JPS version. It is present exactly when the
// caller opted into such a grammar, and it says in band what the operators are
// and that the pack carrying them is not valid under the specification the rest
// of the payload names. A consumer that ignores it is reading a disposition
// produced by operators no JPS version defines.
//
// One evaluation runs under at most one draft RFC, so RFC names one (ADR-0039).
// Operators lists the draft condition operators the pack uses, which only
// RFC 0008 adds; under any other draft it is the empty array and not absent,
// because the member was always present and a consumer may read it without
// asking first. Outcomes lists the ids of the outcomes that carry a value
// declaration of RFC 0016, sorted. It is absent under RFC 0008, so the marker
// of that draft is byte for byte what it was before this member existed, and
// absent under RFC 0016 for a pack that declares no value.
type DraftPrototype struct {
	RFC                       string   `json:"rfc"`
	Status                    string   `json:"status"`
	Operators                 []string `json:"operators"`
	Outcomes                  []string `json:"outcomes,omitempty"`
	PackValidUnderSpecVersion bool     `json:"packValidUnderSpecVersion"`
	Note                      string   `json:"note"`
}

// Evaluation is the experimental-evaluation envelope. Experimental is always
// true so no consumer can read the payload as a standard: this surface may change
// or be removed without compatibility promise (ADR-0007).
// ConformanceClaimReference is always set and always the same locator; it makes
// no claim, and the claim it locates is CONFORMANCE.md's alone.
// SpecVersion is the version the evaluated pack declares; EvaluatorSpecVersion is
// the version of the evaluator contract applied to it (§8.2–§8.4). Both are always
// present, and this evaluator requires them to agree: §11 makes the declared value
// exact, so a pack declaring another version is refused rather than evaluated.
//
// Rehearsal is present exactly when the caller declared the run a rehearsal
// (ADR-0028): the evaluation ran identically, no audit record was appended and
// no reviewed set was consulted, and the payload states in band that this was
// not a decision — a consumer that reads the member cannot mistake a rehearsal
// for one. It is never inferred; absence means the caller made no such
// declaration, not that one was recorded.
//
// Reviewed says which law the decision was judged under, as the audit record
// says it (ADR-0019, ADR-0044). It is present exactly when the project declares
// a reviewed-set lock and the run was not a declared rehearsal: true when every
// document the run applied was named as declared law and matched the lock, with
// ReviewedSet naming the lock's revision, and false when any was a draft -- a
// pack named by path or passed as text, or a graph document the configuration
// does not declare. It is absent, not false, for a project with no lock and for
// a rehearsal, which consults none: neither was judged against a reviewed set.
//
// PackID and PackVersion echo the evaluated pack's own id and version members.
// They are additive members and not a new fact: they are read off the document
// that was evaluated, so a payload cannot name a pack the evaluation did not
// read. That is what makes them safe to echo — a project configuration's pinned
// version, a filename, and this echo are all validated references to the one
// statement of identity the pack document carries, never independent truths
// beside it (ADR-0012). Adding them does not move OutputVersion, on two
// VERSIONING.md rules read together: its compatibility-dimensions clause makes a
// break in machine-output compatibility the thing that increments the protocol
// version, and its MINOR bullet classes an added output field as a
// backward-compatible change. A consumer that never read these members reads the
// same payload it read before, so nothing broke.
//
// Diagnostics are warnings about the run beside its disposition, never a
// refusal and never part of the disposition or the audit record: today one,
// JPS-AUDIT-UNSIGNED, when the run is recorded and the signing key its project
// names will not sign the record (ADR-0071). It is absent when there are none,
// an additive member on the same rule as PackID.
type Evaluation struct {
	OutputVersion             string          `json:"outputVersion"`
	Tool                      Tool            `json:"tool"`
	Command                   string          `json:"command"`
	Status                    string          `json:"status"`
	Experimental              bool            `json:"experimental"`
	Rehearsal                 bool            `json:"rehearsal,omitempty"`
	Reviewed                  *bool           `json:"reviewed,omitempty"`
	ReviewedSet               *ReviewedSet    `json:"reviewedSet,omitempty"`
	ConformanceClaimReference string          `json:"conformanceClaimReference"`
	SpecVersion               string          `json:"specVersion"`
	EvaluatorSpecVersion      string          `json:"evaluatorSpecVersion"`
	PackID                    string          `json:"packId"`
	PackVersion               string          `json:"packVersion"`
	DraftPrototype            *DraftPrototype `json:"draftPrototype,omitempty"`
	Disposition               Disposition     `json:"disposition"`
	HandoffTarget             *HandoffTarget  `json:"handoffTarget,omitempty"`
	UnmetEvidence             []UnmetEvidence `json:"unmetEvidence,omitempty"`
	Contributors              []Contributor   `json:"contributors,omitempty"`
	Trace                     []TraceEntry    `json:"trace"`
	Artifact                  *Artifact       `json:"artifact,omitempty"`
	Diagnostics               []Diagnostic    `json:"diagnostics,omitempty"`
}

// Contributor identifies a rule or forcing exception that actually supplied the
// final outcome. Contributors are complete, sorted by kind then code-point ID,
// and absent for fallback and non-outcome results. IDs are exact pack localIds;
// the kind distinguishes the rule and exception namespaces. This is informative
// evaluation metadata, outside the closed Core disposition (ADR-0067).
type Contributor struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// ReviewedSet names the revision of a project's reviewed set (ADR-0019) that
// made a run's Reviewed true: the digest of the exact lock bytes the checks
// used, the shape those bytes declared, and the configuration digest that was
// compared.
//
// It is named because the lock is replaced in place. Without it a reader
// holding a record or a payload and a lock file cannot tell whether that lock
// is the one the decision was judged under, and the Boolean would be a claim
// nothing outside the run can re-derive. It is present exactly when Reviewed is
// true: a draft was judged under no reviewed set, and a project with no lock
// has none to name. The audit record carries the same shape (ADR-0044).
type ReviewedSet struct {
	LockDigest   string `json:"lockDigest"`
	LockVersion  string `json:"lockVersion"`
	ConfigDigest string `json:"configDigest"`
}

// EvaluationCorpusLabel labels an evaluation-corpus run under the specVersion
// of the claim in CONFORMANCE.md, EvaluatorSpecVersion. A run is results, and
// the claim those results are evidence for is one document with one scope:
// §3.4.1 makes corpus results required evidence for the claim and not
// exhaustive evidence of it, so a passing run neither is the claim nor
// exhausts it. The label points at the claim rather than denying one, which is
// what it did before ADR-0011.
const EvaluationCorpusLabel = "corpus results, the required evidence for the claim in CONFORMANCE.md"

// EvaluationCorpusOutsideScopeLabel labels a run under any other specVersion.
// A claim attaches to one exact version and is not inherited (§3.4.1, §11), so
// the results of such a run are not evidence for the recorded claim; the label
// says that the run's version is outside the claim's version scope and where
// that scope is stated, and points at the claim rather than denying one.
const EvaluationCorpusOutsideScopeLabel = "corpus results under a specVersion outside the version scope of the claim in CONFORMANCE.md"

// EvaluationCorpusLabelFor is the label of a run under specVersion.
func EvaluationCorpusLabelFor(specVersion string) string {
	if specVersion == EvaluatorSpecVersion {
		return EvaluationCorpusLabel
	}
	return EvaluationCorpusOutsideScopeLabel
}

// EvaluationCorpusCase is one evaluation-corpus row's result. Expected and
// actual are the RFC 8785 canonical dispositions compared byte for byte — both
// produced by the same canonicalizer, so the comparison is disposition equality
// as §8.3 defines it and not raw equality of what the manifest stores — or the
// §8.4 class and phase for a row that expects an error instead of a disposition.
//
// PackID and PackVersion echo the identity members of the pack this row ran
// against, exactly as an evaluation payload does, and are absent for a row that
// produced no disposition — whether the refusal came before the pack was
// admitted or after, as a reached §10 limit does. The echo is read off the
// evaluation that produced it, and inventing one from the row's carrier would be
// the independent truth this echo is deliberately not.
//
// ExpectedHandoffTarget and ActualHandoffTarget are the second comparison, and
// they appear **together**, exactly when the row asked for one (ADR-0025). Each
// carries one of three values: a target's rendering under the budget above, the
// literal null for no target, or HandoffTargetUnavailable. So the pair says
// which of the two sides names a destination as well as which destination it
// names, and it never quietly loses one half.
//
// "unavailable" is the honest third state and the reason the pair is a triple
// rather than a pair of renderings: it says this report cannot state a target,
// where null says an evaluation reported none. Its causes are enumerated at
// HandoffTargetUnavailable — a refused evaluation, no rendering computed for the
// pack, or a supplied rendering minted from different pack bytes — and the first
// is told from the rest by ActualErrorClass being set. None of them moves a
// verdict: the comparison reads the decoded targets, so a degraded report is a
// report that says less, never a row that decides differently. A row that
// declares no expectedHandoffTarget carries neither member, and its result is
// byte for byte what it was before that member existed.
type EvaluationCorpusCase struct {
	ID                    string `json:"id"`
	Origin                string `json:"origin"`
	SpecSection           string `json:"specSection"`
	PackID                string `json:"packId,omitempty"`
	PackVersion           string `json:"packVersion,omitempty"`
	Status                string `json:"status"`
	Expected              string `json:"expected"`
	Actual                string `json:"actual"`
	ExpectedErrorClass    string `json:"expectedErrorClass,omitempty"`
	ActualErrorClass      string `json:"actualErrorClass,omitempty"`
	ExpectedErrorPhase    string `json:"expectedErrorPhase,omitempty"`
	ActualErrorPhase      string `json:"actualErrorPhase,omitempty"`
	ExpectedHandoffTarget string `json:"expectedHandoffTarget,omitempty"`
	ActualHandoffTarget   string `json:"actualHandoffTarget,omitempty"`
	// Cites is the row's own citations, when a project row declares them
	// (ADR-0034): the receipts the row's facts were transcribed under, in the
	// gateway's shape, carried as the values the row declared -- session,
	// index and signature, held to their grammar when the matrix loaded --
	// and verified by nothing here. Omitted when the row cites nothing.
	Cites  []Citation `json:"cites,omitempty"`
	Detail string     `json:"detail,omitempty"`
}

// Citation names one gateway receipt by session, index and signature -- the
// shape an action receipt's citations have and a decision record's (ADR-0033)
// -- as a matrix row declared it. The runtime resolves none.
type Citation struct {
	SessionID string `json:"sessionId"`
	CallIndex int64  `json:"callIndex"`
	Signature string `json:"signature"`
}

// EvaluationCorpus is one run of the evaluation corpus bundled for an exact
// specification version. Like every experimental-evaluation payload it carries
// Experimental and ConformanceClaimReference, and it additionally carries Label so
// no reader can take a passing run for the claim of §3.4.1.
type EvaluationCorpus struct {
	OutputVersion             string                 `json:"outputVersion"`
	Tool                      Tool                   `json:"tool"`
	Command                   string                 `json:"command"`
	Status                    string                 `json:"status"`
	Experimental              bool                   `json:"experimental"`
	ConformanceClaimReference string                 `json:"conformanceClaimReference"`
	Label                     string                 `json:"label"`
	SpecVersion               string                 `json:"specVersion"`
	SuiteVersion              string                 `json:"suiteVersion"`
	CorpusStatus              string                 `json:"corpusStatus"`
	CorpusLabel               string                 `json:"corpusLabel"`
	Provenance                string                 `json:"provenance"`
	Summary                   SuiteSummary           `json:"summary"`
	Cases                     []EvaluationCorpusCase `json:"cases"`
}

// --- the jpack.json project convention (ADR-0012) ---

// ProjectKind labels every payload of the project convention, in band, as what
// it is: a convention of this runtime and not part of the specification. A
// consumer that meets one of these payloads without reading ADR-0012 still
// learns from the payload itself that nothing here is normative, and that no
// other JPS implementation is obliged to understand a jpack.json.
const ProjectKind = "non-normative-runtime-convention"

// PackMatrixLabel labels every project matrix run. A project's matrix is the
// project's own rows about the project's own packs; it is not the specification's
// evaluation corpus, and running it reports what those rows did. The evaluator
// that ran them is the experimental one, whose conformance claim is stated, in
// full and only, in CONFORMANCE.md; this label points there and says nothing of
// its own about it.
const PackMatrixLabel = "project matrix results: rows a project wrote about its own packs, run through the experimental evaluator; that evaluator's conformance claim is stated, in full and only, in CONFORMANCE.md"

// The status of one derived coverage probe in a packs test report. A probe is
// covered when some row witnesses it — by its expectation for a disposition
// probe, by its authored facts for a boundary probe — and missing when no row
// does. There is no third status: a probe the pack's own declarations make
// unreachable is not derived at all, because listing it as skipped would state
// a reachability claim in a status field.
const (
	MatrixProbeCovered = "covered"
	MatrixProbeMissing = "missing"
)

// MatrixProbe is one derived coverage probe: a behavior or a comparison
// boundary the pack's own declarations make reachable, and whether any matrix
// row witnesses it. Coverage reads what the rows document — a disposition
// probe is witnessed by what a row expects, a boundary probe by what a row's
// authored facts state — and never what an evaluation produced. A covered
// probe says "a row states this", never that the row is right, and a matrix
// with every probe covered has stated something about every derivable
// behavior, which is not a statement that the pack decides well or that its
// rows expect the right things.
type MatrixProbe struct {
	Probe  string `json:"probe"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// The status of one check in a packs validate report. A skipped check is one the
// configuration did not ask for — an absent expectedVersion, an absent matrix,
// absent hints, a filename outside the optional convention — or one an earlier
// failure left nothing to run, and it is reported rather than silently omitted,
// so a reader can tell "this passed" from "this was never checked".
const (
	PackCheckPassed  = "passed"
	PackCheckFailed  = "failed"
	PackCheckSkipped = "skipped"
)

// The expectedVersion outcomes of one inventory row. "unset" means the entry
// pins no version, "matches" and "differs" compare the pin against the pack
// document's own version member, and "unknown" means the document could not be
// read to compare against — which is not a match and is never reported as one.
const (
	PackVersionUnset   = "unset"
	PackVersionMatches = "matches"
	PackVersionDiffers = "differs"
	PackVersionUnknown = "unknown"
)

// ProjectHint is one non-normative agent hint declared in a jpack.json entry:
// where a fact or a piece of evidence is held, and how to obtain it. The runtime
// carries it and never acts on it — it holds no credential, opens no connection,
// and reads no source (ADR-0004, ADR-0006, ADR-0012). Key is the RFC 6901 JSON
// Pointer for a fact hint and the declared evidence-requirement id for an
// evidence hint.
type ProjectHint struct {
	Key    string `json:"key"`
	Source string `json:"source,omitempty"`
	Hint   string `json:"hint,omitempty"`
}

// PackSummary is one resolved inventory row: the project's decision id beside
// the pack document's own identity, which are two different names and are
// reported as two members for that reason. Detail is present when the document
// could not be read or decoded, in which case the identity members are empty
// rather than guessed.
//
// ConsultedFactPaths is the pointers the document's conditions carry, sorted
// and deduplicated (ADR-0020); the empty string is the root pointer. It
// reports what the document says, not a verdict on it: listing is not
// validating, a string that is not a legal pointer is reported verbatim, and
// a document that could not be read carries [] beside its Detail exactly as
// evidenceRequirements does. The list over-approximates by design — an
// object shaped like a condition but carried as data is collected too — so a
// consumer treats it as candidate pointers from an untrusted document, never
// as instructions or as proof of a read. An additive member, so outputVersion
// stays "2" by the same two VERSIONING.md rules ADR-0012 cites.
type PackSummary struct {
	ID                    string        `json:"id"`
	PackID                string        `json:"packId"`
	PackVersion           string        `json:"packVersion"`
	Path                  string        `json:"path"`
	MatrixPath            string        `json:"matrixPath,omitempty"`
	Matrix                bool          `json:"matrix"`
	Description           string        `json:"description,omitempty"`
	ExpectedVersion       string        `json:"expectedVersion,omitempty"`
	ExpectedVersionStatus string        `json:"expectedVersionStatus"`
	EvidenceRequirements  []string      `json:"evidenceRequirements"`
	ConsultedFactPaths    []string      `json:"consultedFactPaths"`
	Facts                 []ProjectHint `json:"facts"`
	Evidence              []ProjectHint `json:"evidence"`
	Detail                string        `json:"detail,omitempty"`
}

// PackInventory is the resolved project inventory. Status is "none" when no
// configuration was found at the resolved location, which is an answer and not a
// failure: a project may simply not use the convention, and Note says where the
// runtime looked.
type PackInventory struct {
	OutputVersion string        `json:"outputVersion"`
	Tool          Tool          `json:"tool"`
	Command       string        `json:"command"`
	Status        string        `json:"status"`
	Kind          string        `json:"kind"`
	ConfigPath    string        `json:"configPath"`
	ConfigVersion string        `json:"configVersion,omitempty"`
	Note          string        `json:"note,omitempty"`
	Packs         []PackSummary `json:"packs"`
}

// PackDocument is the metadata beside one pack document served by decision id.
// The bytes travel separately, exactly as a bundled example's do.
//
// Status is "valid" when the served bytes decoded and the identity members below
// were read off them, and "undecodable" when they did not, in which case Detail
// says why and those members are empty rather than guessed. Neither value is a
// verdict on the document's conformance: serving a pack does not validate it,
// and spec validate is what reports that.
type PackDocument struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	Kind          string `json:"kind"`
	ConfigPath    string `json:"configPath"`
	ID            string `json:"id"`
	PackID        string `json:"packId"`
	PackVersion   string `json:"packVersion"`
	SpecVersion   string `json:"specVersion"`
	Path          string `json:"path"`
	Description   string `json:"description,omitempty"`
	Bytes         int    `json:"bytes"`
	SHA256        string `json:"sha256"`
	Detail        string `json:"detail,omitempty"`
}

// PackCounts summarizes a per-pack report: one count per pack checked, and one
// pack is either passed or failed. A check the configuration never asked for is
// skipped per check rather than per pack, which is where PackCheckSkipped
// reports it — a pack with four passed checks and one skipped has passed.
type PackCounts struct {
	Total  int `json:"total"`
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}

// PackCheck is one named check applied to one configured pack.
type PackCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// PackValidationEntry is every check applied to one configured pack, in the
// order they were applied. A failed check that makes a later one meaningless —
// a path that escapes the project root — leaves the rest skipped rather than
// reporting checks that never ran.
type PackValidationEntry struct {
	ID     string      `json:"id"`
	Path   string      `json:"path"`
	Status string      `json:"status"`
	Checks []PackCheck `json:"checks"`
	// Advisories are the diagnostics spec validate reports beside a valid
	// verdict for the same pack bytes: the non-normative JPS-RULES-OVERLAP
	// warnings of Core 0.3.0, 0.5.0 and 0.6.0 (ADR-0066, ADR-0081), carried as spec
	// validate carries them. Advice moves no Status and no exit code. Absent
	// when the document check did not pass or the pack draws no advice.
	Advisories []Diagnostic `json:"advisories,omitempty"`
	// AdvisoriesTruncated is true when the advice stopped at the validation
	// output limit, as spec validate's diagnosticsTruncated says.
	AdvisoriesTruncated bool `json:"advisoriesTruncated,omitempty"`
	// Vocabulary is the annotation-vocabulary check's own report for the
	// pack's bytes (ADR-0088), present whenever they were read. Its findings
	// and advisories are the vocabulary's, never spec validate's, so
	// Advisories above stays exactly what spec validate reports.
	Vocabulary *VocabularyReport `json:"vocabulary,omitempty"`
}

// VocabularyReport is one annotation-vocabulary check (ADR-0088): the
// vocabulary and version applied, the result (pass, refused or not-checked),
// and when not checked, the reason (spec-version, core-refused with the Core
// layer, or profile-unsupported). Findings are its refusals, one per refused
// outcome; Advisories are its identifier advisories. Both are always arrays.
type VocabularyReport struct {
	Vocabulary string       `json:"vocabulary"`
	Version    string       `json:"version"`
	Result     string       `json:"result"`
	Reason     string       `json:"reason,omitempty"`
	CoreLayer  string       `json:"coreLayer,omitempty"`
	Findings   []Diagnostic `json:"findings"`
	Advisories []Diagnostic `json:"advisories"`
}

// PackValidation is one packs validate report.
//
// Checks are the checks about the configuration itself rather than about any
// one pack — today the containment of the audit directory, which no pack entry
// owns. They are a separate list because the summary counts packs: a
// configuration-level failure moves Status without moving a pack count, and
// folding it into a pack's checks would report it against a pack that is fine.
// An additive member, so outputVersion stays "2" by the same two VERSIONING.md
// rules ADR-0012 cites.
type PackValidation struct {
	OutputVersion string                `json:"outputVersion"`
	Tool          Tool                  `json:"tool"`
	Command       string                `json:"command"`
	Status        string                `json:"status"`
	Kind          string                `json:"kind"`
	ConfigPath    string                `json:"configPath"`
	ConfigVersion string                `json:"configVersion"`
	Summary       PackCounts            `json:"summary"`
	Checks        []PackCheck           `json:"checks,omitempty"`
	Packs         []PackValidationEntry `json:"packs"`
	// FailOnAdvisory is true exactly when the caller asked that a pack that
	// draws advice fail the run (ADR-0081); each pack's checks then end with
	// the advisories check. Absent otherwise.
	FailOnAdvisory bool `json:"failOnAdvisory,omitempty"`
}

// LintCounts is one packs lint summary. Unlike PackCounts it carries a
// skipped member, because a lint entry has three outcomes and a summary that
// folded skipped packs into neither number would misdescribe its own total.
type LintCounts struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// PackProducersLintEntry is one pack's producer lint: whether every pointer
// its conditions consult has a producer, and whether declared and supplied
// evidence agree. Status follows the packs test
// discipline — "skipped" when nothing was checkable, never "passed".
type PackProducersLintEntry struct {
	ID          string      `json:"id"`
	PackID      string      `json:"packId"`
	PackVersion string      `json:"packVersion"`
	Path        string      `json:"path"`
	Status      string      `json:"status"`
	Checks      []PackCheck `json:"checks"`
}

// PackProducersLint is one packs lint report (ADR-0022). It is its own
// payload rather than a member of an existing one, on the same reasoning
// PackLock records: a surface this new should be removable without taking a
// member out of a payload consumers already read. ProducersSource says which
// producer declaration the run was held to — the configuration's own hints,
// or an explicit manifest.
type PackProducersLint struct {
	OutputVersion   string                   `json:"outputVersion"`
	Tool            Tool                     `json:"tool"`
	Command         string                   `json:"command"`
	Status          string                   `json:"status"`
	Kind            string                   `json:"kind"`
	ConfigPath      string                   `json:"configPath"`
	ConfigVersion   string                   `json:"configVersion"`
	ProducersSource string                   `json:"producersSource"`
	Summary         LintCounts               `json:"summary"`
	Checks          []PackCheck              `json:"checks,omitempty"`
	Packs           []PackProducersLintEntry `json:"packs"`
}

// PackLock is one packs lock report: the reviewed set this run declared
// (ADR-0019). It is its own payload rather than a member of an existing one,
// on ADR-0017's precedent — a surface this new should be removable without
// taking a member out of a payload consumers already read.
type PackLock struct {
	OutputVersion string     `json:"outputVersion"`
	Tool          Tool       `json:"tool"`
	Command       string     `json:"command"`
	Status        string     `json:"status"`
	Kind          string     `json:"kind"`
	ConfigPath    string     `json:"configPath"`
	LockPath      string     `json:"lockPath"`
	LockVersion   string     `json:"lockVersion"`
	ConfigDigest  string     `json:"configDigest"`
	Summary       PackCounts `json:"summary"`
	Entries       []LockedID `json:"entries"`
	WrittenTo     string     `json:"writtenTo,omitempty"`
}

// LockedID is one declared document in the reviewed set, reported in the
// sorted order every project payload uses.
type LockedID struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

// PackLockVerification is one packs verify report: every difference between a
// project's current documents and the reviewed set its lock declares.
//
// Summary counts the documents the configuration declares, and nothing else, so
// Passed plus Failed is always Total. Two findings are therefore outside it and
// each is reported in its own place: the configuration's own drift, which is a
// configuration-level check exactly as it is in PackValidation, and an entry the
// reviewed set names that the configuration no longer declares, which is counted
// by StaleEntries because it is not one of the documents Total is about. Every
// finding of every kind is in Findings regardless.
type PackLockVerification struct {
	OutputVersion string        `json:"outputVersion"`
	Tool          Tool          `json:"tool"`
	Command       string        `json:"command"`
	Status        string        `json:"status"`
	Kind          string        `json:"kind"`
	ConfigPath    string        `json:"configPath"`
	LockPath      string        `json:"lockPath"`
	LockVersion   string        `json:"lockVersion"`
	Summary       PackCounts    `json:"summary"`
	StaleEntries  int           `json:"staleEntries"`
	Checks        []PackCheck   `json:"checks,omitempty"`
	Findings      []LockFinding `json:"findings"`
}

// LockFinding is one named difference between a document and the reviewed set.
// Kind is "pack", "graph", or absent for the configuration itself: a pack and a
// graph may share an id, so the pair is the finding's identity.
type LockFinding struct {
	Name   string `json:"name"`
	Kind   string `json:"kind,omitempty"`
	ID     string `json:"id,omitempty"`
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// PackLockCoverage is one packs covers report: whether one reviewed-set lock
// covers one pack's or one graph's exact bytes, with no project opened
// (ADR-0072).
//
// LockDigest names the exact lock bytes compared against, as an audit record's
// reviewedSet does, and ConfigDigest is the configuration digest that lock
// pins, not a digest of any file this run read. ConfigPath is present when
// --config named a configuration to compare as well. PackDigest or
// GraphDigest, never both, is the SHA-256 of the bytes read, and Entry is the
// lock's entry for the id when it has one. Findings use the names packs
// verify reports.
type PackLockCoverage struct {
	OutputVersion string        `json:"outputVersion"`
	Tool          Tool          `json:"tool"`
	Command       string        `json:"command"`
	Status        string        `json:"status"`
	Kind          string        `json:"kind"`
	LockPath      string        `json:"lockPath"`
	LockDigest    string        `json:"lockDigest"`
	LockVersion   string        `json:"lockVersion"`
	ConfigDigest  string        `json:"configDigest"`
	ConfigPath    string        `json:"configPath,omitempty"`
	ID            string        `json:"id"`
	PackDigest    string        `json:"packDigest,omitempty"`
	GraphDigest   string        `json:"graphDigest,omitempty"`
	Entry         *LockedID     `json:"entry,omitempty"`
	Findings      []LockFinding `json:"findings"`
}

// PackDescription is one packs describe report in JSON: the view of one
// admitted pack, which is experimental. View holds the exact bytes of the
// view's canonical JSON as a string, so the outer encoding, indented or not,
// cannot change them; a reader decodes the string to get those bytes back.
// The view carries its own viewVersion, which moves independently of
// OutputVersion.
type PackDescription struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	View          string `json:"view"`
}

// PackFilteredDescription is one packs describe --filter report in JSON: the
// filtered view of one admitted pack, which is experimental and is not the
// pack. FilteredView holds the exact bytes of the filtered view's canonical
// JSON as a string, as PackDescription's View does; its own
// filteredViewVersion moves independently of OutputVersion.
type PackFilteredDescription struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	FilteredView  string `json:"filteredView"`
}

// PackDiff is one packs diff report in JSON: the structural comparison of two
// admitted packs, which is experimental (ADR-0086). Diff holds the exact bytes
// of the comparison's canonical JSON as a string, as PackDescription's View
// does; its own diffVersion moves independently of OutputVersion.
type PackDiff struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	Diff          string `json:"diff"`
}

// PackThreeWayDiff is one packs diff --base report in JSON: the three-way
// structural comparison of two admitted packs with their common base, which
// is experimental (ADR-0086). ThreeWayDiff holds the exact bytes of its
// canonical JSON as a string; its own threeWayDiffVersion moves independently
// of OutputVersion.
type PackThreeWayDiff struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	ThreeWayDiff  string `json:"threeWayDiff"`
}

// PackSignature is one packs sign report in JSON: the signature document it
// wrote, by path, and what that document names (ADR-0083).
type PackSignature struct {
	OutputVersion    string `json:"outputVersion"`
	Tool             Tool   `json:"tool"`
	Command          string `json:"command"`
	Status           string `json:"status"`
	Signature        string `json:"signature"`
	SignatureVersion string `json:"signatureVersion"`
	PackDigest       string `json:"packDigest"`
	PublicKey        string `json:"publicKey"`
	KeyID            string `json:"keyId"`
}

// PackSignatureCheck is one packs verify-signature report in JSON, written
// once the signature was accepted (ADR-0083): what the signature document
// names, and the pack's validation status for the same bytes, checked after
// the signature. Status is "valid" when that status is valid, else
// "pack-invalid" or "pack-unsupported". A refused signature is an
// operational error instead, and the pack is not read as a document.
type PackSignatureCheck struct {
	OutputVersion    string `json:"outputVersion"`
	Tool             Tool   `json:"tool"`
	Command          string `json:"command"`
	Status           string `json:"status"`
	Signature        string `json:"signature"`
	SignatureVersion string `json:"signatureVersion"`
	PackDigest       string `json:"packDigest"`
	PublicKey        string `json:"publicKey"`
	KeyID            string `json:"keyId"`
	PackStatus       string `json:"packStatus"`
	SpecVersion      string `json:"specVersion,omitempty"`
}

// PackTestEntry is one pack's matrix run. Rows reuse the corpus row type,
// because a project matrix row is compared exactly as a corpus row is: the RFC
// 8785 canonical disposition byte for byte, or the expected §8.4 error class and
// phase.
//
// Coverage is present when the matrix loaded as rows, the evaluator admits
// the pack — one the preflight refuses never reaches §8, so no derivation
// describes it — and the pack's declarations derive at least one probe.
// Mismatched rows are included, because it reads what the rows document —
// their expectations, and their authored facts — which exist whether or not
// they held. It moves no Status by default — a missing probe is a fact about
// what the rows state, not a failed row (ADR-0014, ADR-0023) — and moves it
// only under a requirement the caller asked for (ADR-0080; UnmetRequirements).
// An additive member, so outputVersion stays "2" by the same two
// VERSIONING.md rules ADR-0012 cites.
// Origins counts the rows by the origin each declares, so a suite whose rows
// were mostly machine-supplied inputs says so where a reviewer and a CI log
// both read it (ADR-0024). It counts and never gates: an origin moves no
// status, no summary, and no exit code, because the member that decides
// anything about a row is its expectation and an expectation is always
// authored. Gating on it would be worse than useless — the marker is deletable
// in one edit, and a gate would teach exactly that deletion, destroying the one
// signal that measures how much of a suite a generator supplied. An additive
// member, so outputVersion stays "2" by the same two VERSIONING.md rules
// ADR-0012 cites.
type PackTestEntry struct {
	ID          string                 `json:"id"`
	PackID      string                 `json:"packId"`
	PackVersion string                 `json:"packVersion"`
	Path        string                 `json:"path"`
	MatrixPath  string                 `json:"matrixPath,omitempty"`
	Status      string                 `json:"status"`
	Summary     SuiteSummary           `json:"summary"`
	Rows        []EvaluationCorpusCase `json:"rows"`
	Coverage    []MatrixProbe          `json:"coverage,omitempty"`
	Origins     []OriginCount          `json:"origins,omitempty"`
	Profile     *MatrixProfile         `json:"profile,omitempty"`
	Detail      string                 `json:"detail,omitempty"`
	// UnmetRequirements names, in a fixed order, each coverage requirement
	// the caller asked for that this entry does not meet:
	// RequirementMinCoverage and RequirementBoundaries (ADR-0080). An entry
	// that misses one is a mismatch and its Detail says why. Absent when no
	// such requirement was asked for or every one asked for was met.
	UnmetRequirements []string `json:"unmetRequirements,omitempty"`
	// Strength is this pack's test-strength run (ADR-0084), present exactly
	// when the caller asked for one with --strength. Absent otherwise, so a
	// run that did not ask reads byte for byte as it did before.
	Strength *PackStrength `json:"strength,omitempty"`
}

// The coverage requirements a packs test run can be asked to hold each
// pack's coverage to (ADR-0080), named as the options that ask for them.
const (
	RequirementMinCoverage = "min-coverage"
	RequirementBoundaries  = "require-boundaries"
)

// RequirementNoSurvivor is the requirement --fail-on-survivor asks a packs
// test run to hold each pack whose matrix ran to: that every variant its
// test-strength run derives is noticed by some row (ADR-0084). It follows the
// coverage requirements in UnmetRequirements.
const RequirementNoSurvivor = "fail-on-survivor"

// StrengthLabel labels every test-strength run with what it measured and
// what it did not. A variant no row notices is one of two things the run has
// no way to tell apart, so the label says both and claims neither.
const StrengthLabel = "variants of each pack derived by one small change to its own declarations, each run against that pack's own matrix: a variant no row notices is either a gap in the matrix or a change that behaves exactly as the pack does, this run cannot tell which, and its result proves nothing about the pack or the policy it states"

// The variant kinds a test-strength run derives (ADR-0084).
const (
	VariantBoundMoved           = "bound-moved"
	VariantOperatorReversed     = "operator-reversed"
	VariantConditionDropped     = "condition-dropped"
	VariantOutcomeSwapped       = "outcome-swapped"
	VariantOnUnknownChanged     = "on-unknown-changed"
	VariantValueSetEntryRemoved = "value-set-entry-removed"
)

// The statuses of one variant, and of one pack's test-strength run.
const (
	VariantNoticed      = "noticed"
	VariantSurvived     = "survived"
	VariantNotDerivable = "not-derivable"
	StrengthRan         = "ran"
	StrengthSkipped     = "skipped"
)

// StrengthRun is the run-level record of a test-strength run: the label, the
// ceiling the caller ran it under, whether survivors fail the run, and the
// counts summed over every pack.
type StrengthRun struct {
	Label          string         `json:"label"`
	MaxVariants    int            `json:"maxVariants"`
	FailOnSurvivor bool           `json:"failOnSurvivor,omitempty"`
	Summary        StrengthCounts `json:"summary"`
}

// StrengthCounts counts one test-strength run. Derived counts the variants
// that are packs this runtime admits and so ran, and is Noticed plus
// Survived; NotDerivable counts the changes whose result was not such a pack
// and which therefore ran nothing.
type StrengthCounts struct {
	Derived      int `json:"derived"`
	Noticed      int `json:"noticed"`
	Survived     int `json:"survived"`
	NotDerivable int `json:"notDerivable"`
}

// PackStrength is one pack's test-strength run: whether it ran, its counts,
// and every variant it derived, sorted by id. Detail says why it did not run.
type PackStrength struct {
	Status   string            `json:"status"`
	Counts   StrengthCounts    `json:"counts"`
	Variants []StrengthVariant `json:"variants"`
	Detail   string            `json:"detail,omitempty"`
}

// StrengthVariant is one derived variant. ID is built from where the change
// is and what it is, never from a position in this list, so it names the
// same variant on every run over an unchanged pack. Change is the change in
// the pack's own words, old then new; NoticedBy is the first row, in matrix
// order, whose result differed from its expectation; Hint is a cheap
// description of a row that may notice the variant, read off the pack.
type StrengthVariant struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Declaration string `json:"declaration"`
	Change      string `json:"change"`
	Status      string `json:"status"`
	NoticedBy   string `json:"noticedBy,omitempty"`
	Hint        string `json:"hint,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

// MatrixProfile reads one pack's matrix against the history its rows came
// from (ADR-0034): the statuses the run assigned, grouped by the origin each
// row declares; the derived coverage restricted to each origin's rows; and,
// for each comparison boundary the pack draws, where each origin's rows place
// the compared fact and how many of those disagree. It is present only when
// some row declares an origin, it is derived from the run already made, and
// it moves no status: a disagreement is one of a pack defect, a past
// inconsistency and a policy change, and which is the policy owner's to say.
type MatrixProfile struct {
	Agreement  []OriginAgreement  `json:"agreement"`
	Coverage   []OriginCoverage   `json:"coverage,omitempty"`
	Thresholds []ThresholdProfile `json:"thresholds,omitempty"`
}

// OriginAgreement is how one origin's rows fared: the rows that declare it,
// how many passed and how many did not, in the run's own terms.
type OriginAgreement struct {
	Origin     string `json:"origin"`
	Rows       int    `json:"rows"`
	Passed     int    `json:"passed"`
	Mismatched int    `json:"mismatched"`
}

// OriginCoverage is how many of the derived probes some row of one origin
// witnesses, out of the probes there are: which of the pack's reachable
// behaviors that history ever exercised.
type OriginCoverage struct {
	Origin  string `json:"origin"`
	Covered int    `json:"covered"`
	Probes  int    `json:"probes"`
}

// ThresholdProfile is one comparison boundary the pack draws -- a fact
// pointer against a decimal literal -- and, per origin, where that origin's
// rows place the fact against it.
type ThresholdProfile struct {
	Pointer string            `json:"pointer"`
	Literal string            `json:"literal"`
	Origins []ThresholdOrigin `json:"origins"`
}

// ThresholdOrigin is one origin's rows against one boundary: below, at and
// above the literal, by the evaluator's own comparison (§7.4); a row whose
// fact is absent or not comparable there is counted on no side.
type ThresholdOrigin struct {
	Origin string        `json:"origin"`
	Below  ThresholdSide `json:"below"`
	At     ThresholdSide `json:"at"`
	Above  ThresholdSide `json:"above"`
}

// ThresholdSide counts the rows on one side of a boundary and how many of
// them disagree, and names the value nearest the literal on that side and
// the nearest disagreeing one, spelled as the row wrote them: the cases a
// policy owner asks about before moving a line. Nothing is a window; nearest
// is nearest.
type ThresholdSide struct {
	Rows               int    `json:"rows"`
	Disagreeing        int    `json:"disagreeing"`
	Nearest            string `json:"nearest,omitempty"`
	NearestDisagreeing string `json:"nearestDisagreeing,omitempty"`
}

// OriginCount is how many of one pack's matrix rows declare one origin, in
// sorted order of the origin. Only rows that declare one are counted, so a
// suite in which nothing declares an origin carries no member rather than a
// zero: the absence of the marker is not a claim that every row was hand
// written, and a count of "" would read like one.
type OriginCount struct {
	Origin string `json:"origin"`
	Rows   int    `json:"rows"`
}

// PackTest is one packs test run. It carries Experimental,
// ConformanceClaimReference, and EvaluatorSpecVersion like every other payload
// the evaluator produces, because the evaluator that produced its rows is that
// surface — the applied contract version stays in band (ADR-0011) even for a
// run whose every pack was skipped and carries no row to infer it from. An
// additive member, so outputVersion stays "2" by the same two VERSIONING.md
// rules ADR-0012 cites.
type PackTest struct {
	OutputVersion             string `json:"outputVersion"`
	Tool                      Tool   `json:"tool"`
	Command                   string `json:"command"`
	Status                    string `json:"status"`
	Experimental              bool   `json:"experimental"`
	EvaluatorSpecVersion      string `json:"evaluatorSpecVersion"`
	ConformanceClaimReference string `json:"conformanceClaimReference"`
	Label                     string `json:"label"`
	Kind                      string `json:"kind"`
	ConfigPath                string `json:"configPath"`
	ConfigVersion             string `json:"configVersion"`
	// RequireMatrix is true exactly when the caller asked that a declared pack
	// with no matrix fail the run rather than be skipped (ADR-0042). Absent
	// otherwise, so a run that did not ask reads as it did before.
	RequireMatrix bool            `json:"requireMatrix,omitempty"`
	Summary       SuiteSummary    `json:"summary"`
	Packs         []PackTestEntry `json:"packs"`
	// MinCoverage is the percentage of derived probes the caller required a
	// row to witness in each pack with a matrix, present exactly when the
	// caller asked (ADR-0080), so a stored report says which rule it was
	// judged under.
	MinCoverage *int `json:"minCoverage,omitempty"`
	// RequireBoundaries is true exactly when the caller required every
	// derived boundary probe of each pack with a matrix to be witnessed by a
	// row (ADR-0080). Absent otherwise.
	RequireBoundaries bool `json:"requireBoundaries,omitempty"`
	// Strength is present exactly when the caller asked for a test-strength
	// run (ADR-0084). Absent otherwise.
	Strength *StrengthRun `json:"strength,omitempty"`
}

// PackSuggestionLabel labels every packs suggest report with what the run
// produced and what it did not. It is the corpus label's discipline applied to
// a generator: the one thing a reader must not take from a candidate document
// is that anything in it has been decided.
const PackSuggestionLabel = "candidate test-row inputs derived from a pack's own literals: facts documents with no expectation, which are not rows and are not tests until a human writes the expectation from the policy text"

// SuggestionCounts summarizes one packs suggest run. Total counts the packs
// selected; Candidates counts the candidate inputs derived across all of them,
// which is the number a reviewer is about to read.
type SuggestionCounts struct {
	Total      int `json:"total"`
	Suggested  int `json:"suggested"`
	Skipped    int `json:"skipped"`
	Candidates int `json:"candidates"`
}

// SuggestionSkip is one derivation this run did not perform, and why. A
// dimension the generator cannot address is reported rather than silently
// omitted, on ADR-0022's skipped-not-passed precedent: a candidate set that
// quietly left out a pack's collection quantifiers would read as the whole
// derivable set when it is not.
type SuggestionSkip struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

// PackSuggestionEntry is one pack's derivation: how many candidate inputs it
// produced and every dimension it did not. Status is "suggested" when the pack
// derived at least one candidate and "skipped" when it derived none — never
// "passed", because nothing here was checked.
//
// Unreadable separates the two ways of deriving nothing, which are different
// facts and must not be reported as one. A pack this runtime read and found no
// derivable comparison in states no such comparison; a pack it could not read
// states nothing knowable at all, and a report that said "no comparison" of it
// would be asserting something about a document nobody parsed.
type PackSuggestionEntry struct {
	ID          string           `json:"id"`
	PackID      string           `json:"packId"`
	PackVersion string           `json:"packVersion"`
	Path        string           `json:"path"`
	Status      string           `json:"status"`
	Unreadable  bool             `json:"unreadable,omitempty"`
	Candidates  int              `json:"candidates"`
	Skipped     []SuggestionSkip `json:"skipped,omitempty"`
	Detail      string           `json:"detail,omitempty"`
}

// PackSuggestion is one packs suggest report (ADR-0024): the report *about* a
// derivation, which is a different artifact from the candidate document the
// derivation emits. The document goes to --write or to stdout and carries
// candidatesVersion and candidates; this payload carries the counts, the pack
// identities the candidates came from, and every skipped dimension. Keeping
// them apart is what lets the document stay inputs-only — a provenance member
// inside it would be a member of a file whose whole purpose is to be edited
// into a matrix — while a reader still learns which pack version a run read.
//
// It is its own payload rather than a member of an existing one, on the
// reasoning PackLock and PackProducersLint record: a surface this new should be
// removable without taking a member out of a payload consumers already read.
type PackSuggestion struct {
	OutputVersion     string                `json:"outputVersion"`
	Tool              Tool                  `json:"tool"`
	Command           string                `json:"command"`
	Status            string                `json:"status"`
	Kind              string                `json:"kind"`
	Label             string                `json:"label"`
	ConfigPath        string                `json:"configPath"`
	ConfigVersion     string                `json:"configVersion"`
	CandidatesVersion string                `json:"candidatesVersion"`
	Summary           SuggestionCounts      `json:"summary"`
	Packs             []PackSuggestionEntry `json:"packs"`
	WrittenTo         string                `json:"writtenTo,omitempty"`
}

// ConfigSchema describes the exact embedded jpack.json schema bytes, on the same
// shape spec schema reports for a bundled JPS schema. It names no specification
// version, because the configuration format is this runtime's and has a version
// of its own. ConfigVersion is the newest shape the schema describes;
// SupportedConfigVersions lists every one the runtime reads, so this payload
// cannot imply that an older shape stopped being read. The list is an added
// member, so outputVersion is unchanged under VERSIONING.md's machine-output
// rules.
type ConfigSchema struct {
	OutputVersion           string   `json:"outputVersion"`
	Tool                    Tool     `json:"tool"`
	Command                 string   `json:"command"`
	Status                  string   `json:"status"`
	Kind                    string   `json:"kind"`
	ConfigVersion           string   `json:"configVersion"`
	SupportedConfigVersions []string `json:"supportedConfigVersions"`
	SchemaID                string   `json:"schemaId"`
	Bytes                   int      `json:"bytes"`
	SHA256                  string   `json:"sha256"`
	WrittenTo               string   `json:"writtenTo,omitempty"`
}

type OperationalError struct {
	OutputVersion string `json:"outputVersion"`
	Tool          Tool   `json:"tool"`
	Command       string `json:"command"`
	Status        string `json:"status"`
	// EvaluationError is present exactly when the failure is an evaluation error
	// of JPS Core §8.4, naming its class and phase. Its absence means the failure
	// is an ordinary operational refusal — a bad invocation, an unreadable input,
	// an internal fault — which §8.4 does not classify.
	EvaluationError *EvaluationError `json:"evaluationError,omitempty"`
	Diagnostics     []Diagnostic     `json:"diagnostics"`
}

func NewOperationalError(command, code, message string) OperationalError {
	return NewOperationalResult(command, "error", code, message)
}

// NewEvaluationError reports one JPS Core §8.4 evaluation error: the class and
// phase in band, and this runtime's finer diagnostic code beside them. No
// disposition accompanies it, ever.
func NewEvaluationError(command, status, class, phase, code, message string) OperationalError {
	output := NewOperationalResult(command, status, code, message)
	output.EvaluationError = &EvaluationError{Class: class, Phase: phase, EvaluatorSpecVersion: EvaluatorSpecVersion}
	return output
}

func NewOperationalResult(command, status, code, message string) OperationalError {
	return OperationalError{
		OutputVersion: OutputVersion,
		Tool:          CurrentTool(),
		Command:       command,
		Status:        status,
		Diagnostics: []Diagnostic{
			ErrorDiagnostic(code, "operation", "", message),
		},
	}
}

// ExpectationFinding is one proposed expectation's admission finding (ADR-0035).
// A valid finding carries the canonical §8.3 text the runtime would compare
// against; an invalid one carries the code and the message that says which rule
// refused it. Neither carries the other's members, so a reader can tell the two
// apart without consulting the aggregate.
type ExpectationFinding struct {
	Index     int    `json:"index"`
	Status    string `json:"status"`
	Canonical string `json:"canonical,omitempty"`
	Code      string `json:"code,omitempty"`
	Message   string `json:"message,omitempty"`
}

// ExpectationReport is one admission check of proposed exact expectations
// (ADR-0035): one finding per input, in the order they were given, and an
// aggregate that is valid only when every finding is. It carries the same
// versioned envelope as every other payload this runtime writes, so a later
// change that breaks machine-output compatibility has an OutputVersion to move
// (VERSIONING.md), and it carries Experimental like every other payload on this
// runtime's experimental surface.
//
// Status is about admission, and reachability enters it only where reachability
// is a fact about the disposition alone: a valid finding says the text is a legal
// §8.3 disposition that §8's step order and §5's identifier grammar do not put
// beyond every conforming pack (ADR-0037). It does not say that any particular
// pack can produce it — pack-dependent reachability, an outcome this pack
// declares or a handoff it configures, is still not checked here.
type ExpectationReport struct {
	OutputVersion string               `json:"outputVersion"`
	Tool          Tool                 `json:"tool"`
	Command       string               `json:"command"`
	Status        string               `json:"status"`
	Experimental  bool                 `json:"experimental"`
	SpecVersion   string               `json:"specVersion"`
	Results       []ExpectationFinding `json:"results"`
}

func NewExpectationReport(command, specVersion string, findings []ExpectationFinding) ExpectationReport {
	status := "valid"
	for _, finding := range findings {
		if finding.Status != "valid" {
			status = "invalid"
		}
	}
	return ExpectationReport{
		OutputVersion: OutputVersion,
		Tool:          CurrentTool(),
		Command:       command,
		Status:        status,
		Experimental:  true,
		SpecVersion:   specVersion,
		Results:       findings,
	}
}
