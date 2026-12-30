// Package contracts embeds the integration contract, contracts/integration/v1, the
// provisioner contract, contracts/provisioner/v1, the run contract, contracts/run/v1,
// the explore contract, contracts/explore/v1, the machines contract,
// contracts/machines/v1, the diagnostics contract, contracts/diagnostics/v1, the member
// contract, contracts/member/v1, and the application contract, contracts/application/v1,
// and compiles their schemas.
//
// The contract is what a program of an integration reports about itself: `<program>
// describe` prints its description, description.schema.json, and a reader, `qory` or
// Qory Apiary, expands a declared integration from it. [Guide] is the step-by-step help
// of a description's source or application_adapter role.
//
// The contract also contains the requests an adapter, the program that reads a source of
// work such as a tracker, sends Qory Apiary, and their answers: [Adapter] at
// start-up, [SourceCollections], [SourceItems], [SourceItemComments], [ChangesSeen],
// [SourcesDisconnect] and [ConnectionsDisconnect], the change feed [Changes] it reads back, the
// [ChangesFailed] report of a comment or of a change request it stopped trying to
// post or apply, the [ChangesSubmitted] reply with which it reports what it did at the
// target for a change_request entry of the feed, the [WorkItemEvent] with which it reports
// that something changed or ended at a system it works with, the secrets it stores in Qory Apiary,
// [AdapterSecrets], sealed to the server key, and reads
// back sealed to its access key, [AdapterSecretsAnswer], the keys it stores for one
// connection, [ConnectionSecrets], and reads back, [ConnectionSecretsAnswer], the [Grant]
// it reports for a connection, the [GrantEnd] it reports when the source no longer covers a grant, and
// Qory Apiary's copy of grants, [Grants], the [Refusal] of a request, the
// [ConnectPass] a person brings when they connect the source, the [ConnectReturn] the adapter sends the person back with, and the [SetupPass] an
// instance admin brings when they set the adapter up at its source. Each type marshals
// to the document its schema accepts.
//
// Every request is signed with the adapter's access key exactly as
// github.com/qoryai/forager/accesskey signs a request (Request.Message,
// Key.SignRequest): the headers X-Qory-Access-Key-Id, X-Qory-Instance-Id,
// X-Qory-Contract-Version and X-Qory-Signature-Ed25519; a GET also sends and signs
// X-Qory-Timestamp, and a POST signs its raw body, whose time is checked for freshness.
//
// X-Qory-Contract-Version is the revision of the contract the adapter implements,
// [Revision] here, and Qory Apiary refuses one that is missing, sent twice, not a decimal
// integer, or a revision it does not serve, 400 unsupported_contract_version.
// Qory Apiary's answer contains only the members that the named revision defines. The
// change feed contains only the entry kinds that the named revision defines. An entry of
// a kind that a higher revision defines is skipped for that adapter and not sent. The
// feed's cursor still moves past it, so a replay from the start stays in step.
//
// The header alone does not select what an adapter accepts. Every answer whose content
// the revision bounds contains that revision in its signed body, as [Changes] does in
// Revision. The adapter refuses an answer that contains another revision than the one it
// implements and sent. It applies no entry of that answer, and neither sends nor stores
// its cursor. An answer's signature covers its body and is bound to the request's
// signature, so the revision that the answer was built for is signed.
//
// Each member and each entry kind belongs to the revision of the feed that defines it. An
// adapter ignores a member of the answer or of an entry that its revision does not define.
// The must_understand of an entry overrides that for the members it lists, as
// changes.schema.json describes. An adapter skips and acknowledges a change entry whose
// kind its revision does not define. It does the same for an entry whose must_understand
// lists a pointer that it does not define. It reads the kind and must_understand alone,
// applies nothing else in the entry, and moves its cursor past it. The exception is a
// change_request entry, which the adapter reports failed with reason refused
// (changes-failed.schema.json).
//
// Qory Apiary reads the bodies of adapter.schema.json, changes-submitted.schema.json,
// changes-failed.schema.json and work-item-events.schema.json by the same rule. It
// ignores an undefined member of the body, unless the must_understand of the body lists
// it. It refuses a body whose must_understand lists a pointer that it does not define.
// An adapter sends only the members of the revision that Qory Apiary implements.
//
// The description, the run documents and the documents of the provisioner and machines
// contracts follow the same rule of must_understand. A writer sends them to a reader that
// may define fewer members. Each schema describes the rule for its document. The Forager
// contract makes additions safe in the same way, with lenient answers whose unknown
// members are ignored.
//
// Qory Apiary refuses a time or a timestamp more than 300 seconds from its clock, either
// way, and a request whose signature it has already seen, with an unsigned 401;
// definitions.schema.json has the replay rule. That 401 is one uniform answer for
// everything about who is asking, whose causes refusal.schema.json lists, and nothing
// in it shows which cause applied. An X-Qory-Access-Key-Id, X-Qory-Instance-Id,
// X-Qory-Signature-Ed25519 or X-Qory-Timestamp sent twice, or an X-Qory-Instance-Id
// that is absent or outside its pattern, is refused 400 bad_request, and only those
// are. A retry is a new request: the adapter builds it again, a POST with a time and a
// GET with an X-Qory-Timestamp later than those of the request it retries, and signs it
// again. Each GET an instance sends has an X-Qory-Timestamp later than that of the
// previous GET it sent, so no two GETs of one instance have the same signature, and an
// answer bound to one GET verifies for no other. A request sent again unchanged has a
// signature Qory Apiary has seen, and is refused, 401; an adapter never takes that 401 as
// its access key being revoked. Every answer to a verified request is signed as
// accesskey's Answer is, and the adapter checks it under a server key it pinned at
// enrolment before using it. A 401 is always unsigned. A 413, 415 or 400 bad_request may
// be unsigned, because Qory Apiary may decide them before it verifies the request's
// signature. Every other answer is signed, and an adapter acts on no other unsigned
// answer. On an unsigned 401, 413, 415 or 400 bad_request, the adapter changes no state:
// no cursor, no run, no key. It treats the request as failed and sends it again, built
// anew, with backoff. It never takes a 401 as revocation, and never splits or drops items
// because of an unsigned 413. An unsigned 429 is not a 429: the adapter ignores its
// Retry-After and backs off as it does for any failed request. A POST whose Content-Type
// is not application/json is refused 415 unsupported_media_type; a GET has no body and no
// Content-Type, and is never refused 415. A POST body is application/json. An integer is
// written without a fraction or an exponent, and no object repeats a member, at any
// depth; Qory Apiary refuses either, 400 invalid_request. The numbers inside the
// description member of POST /v1/adapter follow description.schema.json instead, and may
// have a fraction or an exponent; no object inside it repeats a member either. A POST
// whose schema defines no answer body is answered, on success, with a signed 204 and no
// body. The adapter's access key is the integration's, enrolled once for the instance. An
// organisation reaches the adapter only through a connection, and no request refers to an
// organisation or a workspace. forager/accesskey is the reference signer; an adapter
// may sign to this text itself.
//
// Qory Apiary also calls an adapter, at the call_url the adapter declares in its
// start-up body: each call is a POST, a [Call], signed with Qory Apiary's server
// key over [CallDomain], and the adapter signs its answer, a [CallAnswer], with its
// access key over [CallAnswerDomain], bound to the call's signature. The calls are
// [RunCredential], with the path [RunCredentialPath], which the adapter answers with
// [RunCredentialAnswer]; [Resolve], with the path [ResolvePath], which it answers with
// [ResolveAnswer]; [Read], with the path [ReadPath], which it answers with
// [ReadAnswer]; and [ReadPublic], with the path [ReadPublicPath], which it answers with
// [ReadAnswer] too. The adapter has one access key for every organisation, so Qory Apiary
// uses a resolve result only under a grant that the run may use, or, for a result
// with Public set, without a grant and only to send a [ReadPublic]; it sends a [Read] or
// a [RunCredential] whose Purpose is "harness" only under a grant that the run may
// use: a grant of a live connection of the run's organisation, or, only to read a
// harness source, a grant whose organisation assigned that source to the run's
// organisation. It sends a
// [RunCredential] whose Purpose is "work" with no grant and with the ConnectionID of
// the collections of Resources, a live connection of the run's organisation when the
// call is sent, and the adapter uses only a grant that Qory Apiary's copy of
// grants, [Grants], has under that connection. Under an assignment, it sends a [RunCredential] only when
// the adapter's credential_scope is resource, with Resources set to the assigned
// source's resource alone; when credential_scope is grant, it reads the assigned
// source only with a [Read]. It sends a [ReadPublic] only with ResourceRef set to the
// PublicRef of a [Resolved] with Public set, under no grant, and never sends a
// [RunCredential] for a resource that it reads with a [ReadPublic].
// See resolve-answer.schema.json for the rule.
//
// The provisioner contract contains the requests with which a node pool's starter, the
// program that serves a node pool, claims a request for one machine, [Claim] and its
// [ClaimAnswer], whose run code and gateway URL it passes to the machine it creates,
// says it created the machine, [Dispatched], gives the dispatch back before
// dispatched, [Release], uploads the log of the machine it created for a dispatch, or
// the error text of its attempt to create one, [MachineLog], or reports the result of
// deleting that machine, or that it has no record of a machine for the dispatch,
// [MachineEnd]. The starter signs them with the pool's access key, a key of the pool
// kind enrolled for the node pool.
// They are signed, retried and refused with a [Refusal] exactly as the integration
// contract's requests above, and the claim answer contains the revision it was built
// for, [ProvisionerRevision] here, in Revision, as [Changes] does. The machine
// redeems the run code for the run key and the run's documents.
//
// The run contract contains the run's documents, documents.schema.json: one object, whose
// Go type is [Documents], with [RunSettings] and [Subject] among its members' types.
// The object is the documents member of Forager's run answer: the machine receives it,
// signed, in the 201 of the run code's redemption, and Forager passes it on unread. It
// is a document, not a request. The run contract also contains the next-session call of
// a run of several sessions: next-session-request.schema.json, whose Go type is
// [NextSessionRequest], next-session-answer.schema.json, whose Go type is
// [NextSessionAnswer], and next-session-refusal.schema.json, Qory Apiary's coded refusal
// of the request, as Forager's gateway passes it on with from apiary. A workflow session
// after session 1 starts only after a next-session answer. qory can run an agent hook as
// a session between two workflow sessions. The hook session takes the next Forager
// session number, and qory sends no next-session request for it, so the `session` numbers
// in the requests from 1 up can have gaps. It also contains the findings of a run's work
// item: findings.schema.json, whose Go type is [Findings], findings-post.schema.json,
// [FindingsPost], findings-post-answer.schema.json, [FindingsPostAnswer], and
// findings-refusal.schema.json, [FindingsRefusal]. It also contains a run's end,
// outcome.schema.json, whose Go type is [RunOutcome]: how the run ended, with the end
// codes, [EndCode], that qory sets in its reason for a failed run. The schema lists each
// end code with its cause. run/v1/README.md also describes the run that a member has, in a
// program on the member's computer: qory sends its calls to Qory Apiary, signed with a
// member key and with no gateway between them, and ends it with POST /v1/runs/<run_id>/end.
//
// The run contract also has the submit program contract, run/v1/submit-program/README.md:
// the plain inputs and result lines of the program that qory runs on a run with no run
// code, with the Go names of the inputs and keys, [SubmitEnvSystem] and the other
// constants of submit_program.go, [ParseSubmitLines] that reads the result lines,
// [MarkedDescription] that writes the description of the change request between the marker lines, and
// [NextTitle] that decides the title of the change request.
//
// The explore contract contains one schema, inputs.schema.json, which defines the
// inputs member of the run's documents, run/v1 documents.schema.json, for a run of the
// step workflow whose workflow reads these inputs, such as an Explore run. The inputs
// are a document of a step, not a request, and the signature of the run's documents
// covers them.
//
// The machines contract contains the protocol of a machine adapter, a program that makes
// and deletes machines at one vendor, which the provisioner runs as `<adapter>
// <command> --settings FILE`. Each command, check, make, list, log and delete, reads one
// request on standard input, [MachinesCheck] say, and writes one answer on standard
// output, [MachinesCheckAnswer], or writes a [MachinesError] and exits with status 1.
// Its documents travel between two programs on one host, and are not signed.
//
// The diagnostics contract contains the run diagnostics, diagnostics.schema.json: the
// document Qory Apiary returns about one run, the body of the 200 answer to GET
// /v1/runs/<run id>/diagnostics and the text that Copy diagnostics on the run page
// copies. The run diagnostics are a document, not a request, and are not signed. One
// answer is at most 8 MiB and has at most 5000 events. The same call with
// [DiagnosticsQueryEventsBefore] returns the run's earlier events, events.schema.json,
// with the same limits for each answer. The contract also contains the run list,
// runs.schema.json, [RunList]: the body of the 200 answer to GET /v1/runs, one page of the
// runs of the instance, the last one created first, and its refusal,
// runs-refusal.schema.json, [RunListRefusal]. GET /v1/runs and
// GET /v1/runs/<run id>/diagnostics both take a request signed with a diagnostics key.
// It also contains the variables and secrets in force at one scope, variables.schema.json,
// [VariableList], the body of the 200 answer to GET /v1/variables, signed with a
// diagnostics key; the body of the set, the POST /v1/variables/<name>,
// variable-set.schema.json, [VariableSet], and of the unset, the POST
// /v1/variables/<name>/unset, variable-unset.schema.json, [VariableUnset], both signed with
// a member key; and their refusal, variables-refusal.schema.json, [VariableRefusal].
// Version 1 changes only by adding members, codes and row states. Every contract ignores
// a member that its schema does not define, and the schemas of the diagnostics contract
// have always done so.
//
// The member contract contains the calls that qory makes when a member logs in from the
// terminal and takes a work item into a program there, contracts/member/v1/README.md:
// POST /v1/login/code, [MemberLoginCode] and [MemberLoginCodeAnswer], POST /v1/login,
// [MemberLogin] and [MemberLoginAnswer], both unsigned; and, signed with a member key,
// GET /v1/member, whose 200 answer is [Member], POST /v1/work-items/take, [MemberTake]
// and [MemberTakeAnswer], GET
// /v1/work-items/<work_item_id>/artifacts/<version_id>/files/<filename>, whose 200 answer
// is the file, POST /v1/work-items/<work_item_id>/decide, [MemberDecide], and POST
// /v1/work-items/<work_item_id>/hand-back, [MemberHandBack]. The refusal of all of them is
// refusal.schema.json, [MemberRefusal].
//
// The application contract contains the calls with which an application connected to Qory
// Apiary starts work items and gets the result, contracts/application/v1/README.md, signed
// with a key of the application: GET /v1/application/processes, whose 200 answer is
// [ApplicationProcesses], POST /v1/application/work-items, [ApplicationStart] and
// [ApplicationStartAnswer], GET /v1/application/work-items/changes, [ApplicationChanges], GET
// /v1/application/work-items/<work_item_id>, [ApplicationWorkItem], and its files as in the
// member contract, POST /v1/application/work-items/<work_item_id>/answer,
// [ApplicationAnswer], and POST /v1/application/work-items/<work_item_id>/close,
// [ApplicationClose]. Their refusal is refusal.schema.json, [ApplicationRefusal]. The
// unsigned GET /.well-known/qory-signing-keys returns [ApplicationSigningKeys].
//
// Each schema's $id is [Base] followed by the file's path under integration/v1,
// [ProvisionerBase] followed by its path under provisioner/v1, [RunBase] followed by
// its path under run/v1, [ExploreBase] followed by its path under explore/v1,
// [MachinesBase] followed by its path under machines/v1, [DiagnosticsBase] followed by
// its path under diagnostics/v1, [MemberBase] followed by its path under member/v1, or
// [ApplicationBase] followed by its path under application/v1, and [Compile],
// [CompileProvisioner], [CompileRun], [CompileExplore], [CompileMachines],
// [CompileDiagnostics], [CompileMember] and [CompileApplication] compile it by that path,
// with every embedded schema it refers to. A schema of the Forager
// contract that one of them refers to, whose $id starts with
// https://qory.dev/contracts/forager/v1/, is read from the forager module's
// contracts.FS, at the version go.mod pins. The tests in this package validate every
// fixture under integration/v1/fixtures, provisioner/v1/fixtures, run/v1/fixtures,
// explore/v1/fixtures, machines/v1/fixtures, diagnostics/v1/fixtures,
// member/v1/fixtures and application/v1/fixtures, so the schemas and the fixtures cannot drift apart.
package contracts

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"strings"

	forager "github.com/qoryai/forager/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Base is the $id every schema of the contract has, followed by the schema's path
// under integration/v1. It identifies the contract; nothing is fetched from it.
const Base = "https://qory.dev/contracts/integration/v1"

// ProvisionerBase is the $id every schema of the provisioner contract has, followed by
// the schema's path under provisioner/v1. It identifies the contract; nothing is
// fetched from it.
const ProvisionerBase = "https://qory.dev/contracts/provisioner/v1"

// RunBase is the $id every schema of the run contract has, followed by the schema's
// path under run/v1. It identifies the contract; nothing is fetched from it.
const RunBase = "https://qory.dev/contracts/run/v1"

// ExploreBase is the $id every schema of the explore contract has, followed by the
// schema's path under explore/v1. It identifies the contract; nothing is fetched from
// it.
const ExploreBase = "https://qory.dev/contracts/explore/v1"

// MachinesBase is the $id every schema of the machines contract has, followed by the
// schema's path under machines/v1. It identifies the contract; nothing is fetched from
// it.
const MachinesBase = "https://qory.dev/contracts/machines/v1"

// DiagnosticsBase is the $id every schema of the diagnostics contract has, followed by
// the schema's path under diagnostics/v1. It identifies the contract; nothing is fetched
// from it.
const DiagnosticsBase = "https://qory.dev/contracts/diagnostics/v1"

// MemberBase is the $id every schema of the member contract has, followed by the
// schema's path under member/v1. It identifies the contract; nothing is fetched from it.
const MemberBase = "https://qory.dev/contracts/member/v1"

// ApplicationBase is the $id every schema of the application contract has, followed by the
// schema's path under application/v1. It identifies the contract; nothing is fetched from
// it.
const ApplicationBase = "https://qory.dev/contracts/application/v1"

//go:embed all:integration all:provisioner all:run all:explore all:machines all:diagnostics all:member all:application
var embedded embed.FS

// FS is the contract directory, rooted at integration/v1: the README, the schema and
// the fixtures.
var FS = must(fs.Sub(embedded, "integration/v1"))

// ProvisionerFS is the provisioner contract's directory, rooted at provisioner/v1: the
// schemas and the fixtures.
var ProvisionerFS = must(fs.Sub(embedded, "provisioner/v1"))

// RunFS is the run contract's directory, rooted at run/v1: the schemas and the
// fixtures.
var RunFS = must(fs.Sub(embedded, "run/v1"))

// ExploreFS is the explore contract's directory, rooted at explore/v1: the schema and
// the fixtures.
var ExploreFS = must(fs.Sub(embedded, "explore/v1"))

// MachinesFS is the machines contract's directory, rooted at machines/v1: the schemas
// and the fixtures.
var MachinesFS = must(fs.Sub(embedded, "machines/v1"))

// DiagnosticsFS is the diagnostics contract's directory, rooted at diagnostics/v1: the
// schemas and the fixtures.
var DiagnosticsFS = must(fs.Sub(embedded, "diagnostics/v1"))

// MemberFS is the member contract's directory, rooted at member/v1: the README, the
// schemas and the fixtures.
var MemberFS = must(fs.Sub(embedded, "member/v1"))

// ApplicationFS is the application contract's directory, rooted at application/v1: the
// README, the schemas and the fixtures.
var ApplicationFS = must(fs.Sub(embedded, "application/v1"))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// trees are the contracts this package embeds, each by the base of its schemas' $id.
var trees = []struct {
	base string
	fsys fs.FS
}{
	{Base, FS}, {ProvisionerBase, ProvisionerFS}, {RunBase, RunFS},
	{ExploreBase, ExploreFS}, {MachinesBase, MachinesFS},
	{DiagnosticsBase, DiagnosticsFS}, {MemberBase, MemberFS},
	{ApplicationBase, ApplicationFS},
}

// Compile compiles one schema of the contract by its path under integration/v1,
// "description.schema.json" say. A schema of the contract it refers to, such as
// definitions.schema.json, is read from [FS] by its $id, a schema of the run contract,
// such as documents.schema.json, from [RunFS] by its $id, a schema of the Forager contract
// it refers to, such as auth.schema.json, from the forager module's contracts.FS by its
// $id, and the JSON Schema meta-schema a description's settings are checked against is
// the copy built into the compiler, so nothing is fetched.
func Compile(name string) (*jsonschema.Schema, error) { return compile(Base, FS, name) }

// CompileProvisioner compiles one schema of the provisioner contract by its path under
// provisioner/v1, "claim.schema.json" say. The path may end in a fragment,
// "definitions.schema.json#/$defs/dispatch_id" say, which compiles that definition. A
// schema it refers to, of this contract or of the integration contract, is read from
// [ProvisionerFS] or [FS] by its $id, so nothing is fetched.
func CompileProvisioner(name string) (*jsonschema.Schema, error) {
	return compile(ProvisionerBase, ProvisionerFS, name)
}

// CompileRun compiles one schema of the run contract by its path under run/v1,
// "documents.schema.json" or "next-session-request.schema.json" say. The path may end in
// a fragment, "documents.schema.json#/$defs/target" say, which compiles that
// definition. A schema it refers to, of this contract, of the integration contract or
// of the Forager contract, is read from [RunFS], [FS] or the forager module's
// contracts.FS by its $id, so nothing is fetched.
func CompileRun(name string) (*jsonschema.Schema, error) {
	return compile(RunBase, RunFS, name)
}

// CompileExplore compiles one schema of the explore contract by its path under
// explore/v1, "inputs.schema.json" say. A schema it refers to, of this contract or of
// the integration contract, is read from [ExploreFS] or [FS] by its $id, so nothing is
// fetched.
func CompileExplore(name string) (*jsonschema.Schema, error) {
	return compile(ExploreBase, ExploreFS, name)
}

// CompileMachines compiles one schema of the machines contract by its path under
// machines/v1, "make.schema.json" say. A schema it refers to, of this contract, of the
// provisioner contract or of the integration contract, is read from [MachinesFS],
// [ProvisionerFS] or [FS] by its $id, so nothing is fetched.
func CompileMachines(name string) (*jsonschema.Schema, error) {
	return compile(MachinesBase, MachinesFS, name)
}

// CompileDiagnostics compiles one schema of the diagnostics contract by its path under
// diagnostics/v1, "diagnostics.schema.json" say. A schema it refers to, of this
// contract, of the provisioner contract, of the member contract or of the integration
// contract, is read from [DiagnosticsFS], [ProvisionerFS], [MemberFS] or [FS] by its $id,
// so nothing is fetched.
func CompileDiagnostics(name string) (*jsonschema.Schema, error) {
	return compile(DiagnosticsBase, DiagnosticsFS, name)
}

// CompileMember compiles one schema of the member contract by its path under member/v1,
// "login.schema.json" say. A schema it refers to, of this contract, of the integration
// contract, of the run contract or of the Forager contract, is read from [MemberFS], [FS],
// [RunFS] or the forager module's contracts.FS by its $id, so nothing is fetched.
func CompileMember(name string) (*jsonschema.Schema, error) {
	return compile(MemberBase, MemberFS, name)
}

// CompileApplication compiles one schema of the application contract by its path under
// application/v1, "start.schema.json" say. A schema it refers to, of this contract, of the
// integration contract, of the run contract or of the member contract, is read from
// [ApplicationFS], [FS], [RunFS] or [MemberFS] by its $id, so nothing is fetched.
func CompileApplication(name string) (*jsonschema.Schema, error) {
	return compile(ApplicationBase, ApplicationFS, name)
}

// compile compiles the schema at name in fsys, whose $id is base followed by name. A
// fragment after # in name selects a part of that schema, such as a definition.
func compile(base string, fsys fs.FS, name string) (*jsonschema.Schema, error) {
	return compileWith(base, fsys, name, false)
}

// compileClosed is [compile] of the closed copy of the schema, as [CloseSchema] makes it.
// A schema it refers to is read as it is.
func compileClosed(base string, fsys fs.FS, name string) (*jsonschema.Schema, error) {
	if !closable[base+"/"+name] {
		return nil, fmt.Errorf("%s has no closed copy: its objects list only some of their members", name)
	}
	return compileWith(base, fsys, name, true)
}

// compileWith compiles the schema at name in fsys, or its closed copy.
func compileWith(base string, fsys fs.FS, name string, closed bool) (*jsonschema.Schema, error) {
	file, _, _ := strings.Cut(name, "#")
	doc, err := document(fsys, file)
	if err != nil {
		return nil, err
	}
	if closed {
		doc, _ = CloseSchema(doc)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if closed {
		c.UseLoader(closingLoader{})
	} else {
		c.UseLoader(loader{})
	}
	if err := c.AddResource(base+"/"+file, doc); err != nil {
		return nil, err
	}
	return c.Compile(base + "/" + name)
}

// loader reads a schema of an embedded contract by its $id, from [FS],
// [ProvisionerFS], [RunFS], [ExploreFS], [MachinesFS], [DiagnosticsFS], [MemberFS] or
// [ApplicationFS], or a schema of the Forager contract by its $id, from the forager
// module's contracts.FS, and refuses any other URL.
type loader struct{}

// Load returns the document of a schema of an embedded contract, or of the Forager
// contract, by its URL. It reads forager.FS when it is called, not when the package
// starts.
func (loader) Load(url string) (any, error) {
	for _, t := range trees {
		if name, ok := strings.CutPrefix(url, t.base+"/"); ok {
			return document(t.fsys, name)
		}
	}
	if name, ok := strings.CutPrefix(url, forager.Base+"/"); ok {
		return document(forager.FS, name)
	}
	return nil, fmt.Errorf("%s is not a schema of the contracts, and nothing is fetched", url)
}

// Document reads one JSON file of the contract, by its path under integration/v1, into
// the JSON types a schema validates: maps with string keys, slices, json.Number for
// numbers.
func Document(name string) (any, error) { return document(FS, name) }

// ProvisionerDocument reads one JSON file of the provisioner contract, by its path
// under provisioner/v1, as [Document] reads one of the integration contract.
func ProvisionerDocument(name string) (any, error) { return document(ProvisionerFS, name) }

// RunDocument reads one JSON file of the run contract, by its path under run/v1, as
// [Document] reads one of the integration contract.
func RunDocument(name string) (any, error) { return document(RunFS, name) }

// ExploreDocument reads one JSON file of the explore contract, by its path under
// explore/v1, as [Document] reads one of the integration contract.
func ExploreDocument(name string) (any, error) { return document(ExploreFS, name) }

// MachinesDocument reads one JSON file of the machines contract, by its path under
// machines/v1, as [Document] reads one of the integration contract.
func MachinesDocument(name string) (any, error) { return document(MachinesFS, name) }

// DiagnosticsDocument reads one JSON file of the diagnostics contract, by its path under
// diagnostics/v1, as [Document] reads one of the integration contract.
func DiagnosticsDocument(name string) (any, error) { return document(DiagnosticsFS, name) }

// MemberDocument reads one JSON file of the member contract, by its path under member/v1,
// as [Document] reads one of the integration contract.
func MemberDocument(name string) (any, error) { return document(MemberFS, name) }

// ApplicationDocument reads one JSON file of the application contract, by its path under
// application/v1, as [Document] reads one of the integration contract.
func ApplicationDocument(name string) (any, error) { return document(ApplicationFS, name) }

// document reads the JSON file at name in fsys.
func document(fsys fs.FS, name string) (any, error) {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	return jsonschema.UnmarshalJSON(bytes.NewReader(b))
}
