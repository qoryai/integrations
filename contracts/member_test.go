package contracts_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// memberTypes are the Go types of the schemas of the member contract, each by the name of
// its schema and its fixture folder.
var memberTypes = map[string]func() any{
	"login-code":        func() any { return &contracts.MemberLoginCode{} },
	"login-code-answer": func() any { return &contracts.MemberLoginCodeAnswer{} },
	"login":             func() any { return &contracts.MemberLogin{} },
	"login-answer":      func() any { return &contracts.MemberLoginAnswer{} },
	"member":            func() any { return &contracts.Member{} },
	"take":              func() any { return &contracts.MemberTake{} },
	"take-answer":       func() any { return &contracts.MemberTakeAnswer{} },
	"decide":            func() any { return &contracts.MemberDecide{} },
	"hand-back":         func() any { return &contracts.MemberHandBack{} },
	"refusal":           func() any { return &contracts.MemberRefusal{} },
}

// compileMember compiles the schema of the member contract at name.schema.json, or fails
// the test.
func compileMember(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	s, err := contracts.CompileMember(name + ".schema.json")
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

// TestMemberSchemasHaveATypeAndAnID pins that memberTypes lists each schema of the member
// contract, and that the $id of each is MemberBase followed by its file name.
func TestMemberSchemasHaveATypeAndAnID(t *testing.T) {
	files, err := fs.Glob(contracts.MemberFS, "*.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(memberTypes) {
		t.Errorf("member/v1 has the schemas %v, and memberTypes lists %d", files, len(memberTypes))
	}
	for _, f := range files {
		if memberTypes[strings.TrimSuffix(f, ".schema.json")] == nil {
			t.Errorf("%s has no Go type in memberTypes", f)
		}
		doc, err := contracts.MemberDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		if id := doc.(map[string]any)["$id"]; id != contracts.MemberBase+"/"+f {
			t.Errorf("%s has the $id %v", f, id)
		}
	}
}

// TestMemberFixturesValidate pins that each document under fixtures/<name>/ of the member
// contract is accepted by <name>.schema.json, with and without a member that the schema
// does not define, and that its Go type reads it and writes it back as the same document.
func TestMemberFixturesValidate(t *testing.T) {
	for name, newValue := range memberTypes {
		schema := compileMember(t, name)
		files := treeFiles(t, contracts.MemberFS, path.Join("fixtures", name))
		if len(files) == 0 {
			t.Errorf("%s has no fixture", name)
		}
		for _, f := range files {
			doc, err := contracts.MemberDocument(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); err != nil {
				t.Errorf("%s: %v", f, err)
			}
			doc.(map[string]any)["example_added_member"] = "example"
			if err := schema.Validate(doc); err != nil {
				t.Errorf("%s with an added member: %v", f, err)
			}
			b, err := fs.ReadFile(contracts.MemberFS, f)
			if err != nil {
				t.Fatal(err)
			}
			v := newValue()
			if err := json.Unmarshal(b, v); err != nil {
				t.Errorf("%s: %v", f, err)
				continue
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			back, err := jsonschema.UnmarshalJSON(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			delete(doc.(map[string]any), "example_added_member")
			if !reflect.DeepEqual(back, doc) {
				t.Errorf("%s is written back as %s", f, out)
			}
		}
	}
}

// TestInvalidMemberFixturesAreRefused pins that each document under fixtures/invalid of
// the member contract fails its schema for the reason in its name, and for no other.
func TestInvalidMemberFixturesAreRefused(t *testing.T) {
	want := map[string]struct{ schema, reason string }{
		"login-code-version-2.json":                          {"login-code", "/version const"},
		"login-code-email-empty.json":                        {"login-code", "/email minLength"},
		"login-code-email-161-characters.json":               {"login-code", "/email maxLength"},
		"login-code-answer-attempt-42-characters.json":       {"login-code-answer", "/attempt pattern"},
		"login-without-password-and-code.json":               {"login", "/ required attempt,code"},
		"login-password-with-code.json":                      {"login", "/ "},
		"login-code-without-attempt.json":                    {"login", "/ required attempt"},
		"login-code-empty.json":                              {"login", "/code minLength"},
		"login-code-65-characters.json":                      {"login", "/code maxLength"},
		"login-password-empty.json":                          {"login", "/password minLength"},
		"login-password-1025-characters.json":                {"login", "/password maxLength"},
		"login-computer-with-space.json":                     {"login", "/computer pattern"},
		"login-answer-enrolment-code-of-a-node.json":         {"login-answer", "/enrolment_code pattern"},
		"login-answer-member-with-at.json":                   {"login-answer", "/member pattern"},
		"member-without-computer.json":                       {"member", "/ required computer"},
		"take-number-and-ticket.json":                        {"take", "/ oneOf"},
		"take-without-work-item.json":                        {"take", "/ required work_item_number; / required ticket"},
		"take-without-time.json":                             {"take", "/ required time"},
		"take-cancel-run-page-id.json":                       {"take", "/cancel_run pattern"},
		"take-workspace-without-organisation.json":           {"take", "/workspace pattern"},
		"take-answer-run-with-waits-for.json":                {"take-answer", "/ "},
		"take-answer-waits-for-unknown.json":                 {"take-answer", "/waits_for enum"},
		"take-answer-documents-with-time-limit.json":         {"take-answer", "/run/documents "},
		"take-answer-documents-with-model.json":              {"take-answer", "/run/documents/run_settings "},
		"take-answer-run-without-pushed-commits.json":        {"take-answer", "/run required pushed_commits"},
		"take-answer-decision-with-run.json":                 {"take-answer", "/ "},
		"take-answer-decision-with-waits-for.json":           {"take-answer", "/ "},
		"take-answer-decision-without-acts.json":             {"take-answer", "/decision required acts"},
		"take-answer-decision-seen-129-characters.json":      {"take-answer", "/decision/seen maxLength"},
		"take-answer-act-comment-unknown.json":               {"take-answer", "/decision/acts/0/comment enum"},
		"take-answer-question-two-recommended.json":          {"take-answer", "/decision/questions/0/options maxContains"},
		"take-answer-question-proposal-about-work-item.json": {"take-answer", "/decision/questions/0/about required type"},
		"take-answer-on-page-empty.json":                     {"take-answer", "/decision/on_page minItems"},
		"take-answer-output-changed-without-earlier.json":    {"take-answer", "/decision/outputs/1 required earlier"},
		"take-answer-output-earlier-without-files.json":      {"take-answer", "/decision/outputs/1/earlier required files"},
		"take-answer-output-filename-with-slash.json":        {"take-answer", "/decision/outputs/0/files/0/filename pattern"},
		"take-answer-waiting-comment-line-without-file.json": {"take-answer", "/decision/waiting_comments/0 dependentRequired/line"},
		"decide-without-seen.json":                           {"decide", "/ required seen"},
		"decide-answer-without-option-and-note.json":         {"decide", "/answers/0 required note"},
		"hand-back-without-time.json":                        {"hand-back", "/ required time"},
		"refusal-work-item-taken-without-since.json":         {"refusal", "/ required since"},
		"refusal-run-id-with-not-found.json":                 {"refusal", "/ "},
		"refusal-run-active-without-workspace.json":          {"refusal", "/ required workspace"},
		"refusal-workspace-with-not-found.json":              {"refusal", "/ "},
		"refusal-enforced-target-without-name.json":          {"refusal", "/ required target"},
		"refusal-several-workspaces-one.json":                {"refusal", "/workspaces minItems"},
		"refusal-error-upper-case.json":                      {"refusal", "/error pattern"},
	}
	got := treeFiles(t, contracts.MemberFS, "fixtures/invalid")
	if len(got) != len(want) {
		t.Errorf("fixtures/invalid contains %d documents, and the test expects %d", len(got), len(want))
	}
	for _, f := range got {
		w, ok := want[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected reason", f)
			continue
		}
		doc, err := contracts.MemberDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		v, ok := compileMember(t, w.schema).Validate(doc).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s was accepted", f)
			continue
		}
		if r := strings.Join(leaves(v), "; "); r != w.reason {
			t.Errorf("%s is refused for %q, want %q", f, r, w.reason)
		}
	}
}

// TestARequiredListOfTheMemberContractIsNeverNull pins that a nil list that a schema of the
// member contract requires is written as the empty list, not as null, which the schema
// refuses.
func TestARequiredListOfTheMemberContractIsNeverNull(t *testing.T) {
	for want, v := range map[string]any{
		`"pushed_commits":[]`: contracts.MemberRun{Documents: contracts.Documents{Inputs: json.RawMessage(`{"version":1}`)}},
		`"acts":[]`:           contracts.MemberDecision{},
		`"options":[]`:        contracts.MemberQuestion{},
	} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%T with a nil list is written as %s, want %s", v, b, want)
		}
	}
}
