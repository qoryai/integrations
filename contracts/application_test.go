package contracts_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"path"
	"reflect"
	"strings"
	"testing"

	"github.com/qoryai/forager/accesskey"
	"github.com/qoryai/integrations/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// applicationTypes are the Go types of the schemas of the application contract, each by the
// name of its schema and its fixture folder.
var applicationTypes = map[string]func() any{
	"processes":    func() any { return &contracts.ApplicationProcesses{} },
	"start":        func() any { return &contracts.ApplicationStart{} },
	"start-answer": func() any { return &contracts.ApplicationStartAnswer{} },
	"changes":      func() any { return &contracts.ApplicationChanges{} },
	"work-item":    func() any { return &contracts.ApplicationWorkItem{} },
	"answer":       func() any { return &contracts.ApplicationAnswer{} },
	"close":        func() any { return &contracts.ApplicationClose{} },
	"signing-keys": func() any { return &contracts.ApplicationSigningKeys{} },
	"refusal":      func() any { return &contracts.ApplicationRefusal{} },
}

// compileApplication compiles the schema of the application contract at name.schema.json, or fails
// the test.
func compileApplication(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	s, err := contracts.CompileApplication(name + ".schema.json")
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

// TestApplicationSchemasHaveATypeAndAnID pins that applicationTypes lists each schema of the application
// contract, and that the $id of each is ApplicationBase followed by its file name.
func TestApplicationSchemasHaveATypeAndAnID(t *testing.T) {
	files, err := fs.Glob(contracts.ApplicationFS, "*.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != len(applicationTypes) {
		t.Errorf("application/v1 has the schemas %v, and applicationTypes lists %d", files, len(applicationTypes))
	}
	for _, f := range files {
		if applicationTypes[strings.TrimSuffix(f, ".schema.json")] == nil {
			t.Errorf("%s has no Go type in applicationTypes", f)
		}
		doc, err := contracts.ApplicationDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		if id := doc.(map[string]any)["$id"]; id != contracts.ApplicationBase+"/"+f {
			t.Errorf("%s has the $id %v", f, id)
		}
	}
}

// TestApplicationFixturesValidate pins that each document under fixtures/<name>/ of the application
// contract is accepted by <name>.schema.json, with and without a member that the schema
// does not define, and that its Go type reads it and writes it back as the same document.
func TestApplicationFixturesValidate(t *testing.T) {
	for name, newValue := range applicationTypes {
		schema := compileApplication(t, name)
		files := treeFiles(t, contracts.ApplicationFS, path.Join("fixtures", name))
		if len(files) == 0 {
			t.Errorf("%s has no fixture", name)
		}
		for _, f := range files {
			doc, err := contracts.ApplicationDocument(f)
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
			b, err := fs.ReadFile(contracts.ApplicationFS, f)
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

// TestInvalidApplicationFixturesAreRefused pins that each document under fixtures/invalid of
// the application contract fails its schema for the reason in its name, and for no other.
func TestInvalidApplicationFixturesAreRefused(t *testing.T) {
	want := map[string]struct{ schema, reason string }{
		"processes-without-limit.json":                 {"processes", "/processes/0 required limit"},
		"processes-left-negative.json":                 {"processes", "/processes/0/limit/left minimum"},
		"start-version-2.json":                         {"start", "/version const"},
		"start-without-reference.json":                 {"start", "/ required reference"},
		"start-reference-201-characters.json":          {"start", "/reference maxLength"},
		"start-title-1025-characters.json":             {"start", "/title maxLength"},
		"start-url-http.json":                          {"start", "/url pattern"},
		"start-input-array.json":                       {"start", "/input type"},
		"start-person-email.json":                      {"start", "/person pattern"},
		"start-answer-without-work-item.json":          {"start-answer", "/ required work_item"},
		"changes-without-cursor.json":                  {"changes", "/ required cursor"},
		"changes-state-upper-case.json":                {"changes", "/entries/0/state pattern"},
		"work-item-waiting-without-seen.json":          {"work-item", "/ required seen"},
		"work-item-working-with-seen.json":             {"work-item", "/ "},
		"answer-without-person.json":                   {"answer", "/ required person"},
		"answer-decision-unknown.json":                 {"answer", "/decision enum"},
		"answer-request-changes-without-comment.json":  {"answer", "/ required comment"},
		"answer-approve-with-comment.json":             {"answer", "/ "},
		"answer-request-changes-with-edits.json":       {"answer", "/ "},
		"answer-edits-empty.json":                      {"answer", "/edits minItems"},
		"close-without-time.json":                      {"close", "/ required time"},
		"signing-keys-other-curve.json":                {"signing-keys", "/keys/0/crv const"},
		"refusal-at-without-slash.json":                {"refusal", "/at pattern"},
		"refusal-at-with-not-found.json":               {"refusal", "/error enum"},
		"refusal-edit-invalid-without-output.json":     {"refusal", "/ required output"},
		"refusal-output-with-not-found.json":           {"refusal", "/ "},
		"refusal-limit-reached-without-resets-at.json": {"refusal", "/ required resets_at"},
		"refusal-resets-at-with-not-found.json":        {"refusal", "/ "},
	}
	got := treeFiles(t, contracts.ApplicationFS, "fixtures/invalid")
	if len(got) != len(want) {
		t.Errorf("fixtures/invalid contains %d documents, and the test expects %d", len(got), len(want))
	}
	for _, f := range got {
		w, ok := want[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected reason", f)
			continue
		}
		doc, err := contracts.ApplicationDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		v, ok := compileApplication(t, w.schema).Validate(doc).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s was accepted", f)
			continue
		}
		if r := strings.Join(leaves(v), "; "); r != w.reason {
			t.Errorf("%s is refused for %q, want %q", f, r, w.reason)
		}
	}
}

// TestARequiredListOfTheApplicationContractIsNeverNull pins that a nil list that a schema of
// the application contract requires is written as the empty list, not as null, which the
// schema refuses.
func TestARequiredListOfTheApplicationContractIsNeverNull(t *testing.T) {
	for want, v := range map[string]any{
		`"processes":[]`: contracts.ApplicationProcesses{},
		`"entries":[]`:   contracts.ApplicationChanges{},
		`"outputs":[]`:   contracts.ApplicationWorkItem{Stage: &contracts.ApplicationNamed{}},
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

// TestTheConstantsOfTheApplicationContract pins the value of each constant of the
// application contract.
func TestTheConstantsOfTheApplicationContract(t *testing.T) {
	for got, want := range map[string]string{
		contracts.ApplicationNotFound:       "not_found",
		contracts.ApplicationInputInvalid:   "input_invalid",
		contracts.ApplicationEditInvalid:    "edit_invalid",
		contracts.ApplicationPersonUnknown:  "person_unknown",
		contracts.ApplicationForbidden:      "forbidden",
		contracts.ApplicationLimitReached:   "limit_reached",
		contracts.ApplicationWorkItemClosed: "work_item_closed",
		contracts.ApplicationChanged:        "changed",
		contracts.ApplicationWorking:        "working",
		contracts.ApplicationWaiting:        "waiting",
		contracts.ApplicationStopped:        "stopped",
		contracts.ApplicationDone:           "done",
		contracts.ApplicationClosed:         "closed",
		contracts.ApplicationApprove:        "approve",
		contracts.ApplicationRequestChanges: "request_changes",
	} {
		if got != want {
			t.Errorf("a constant is %q, want %q", got, want)
		}
	}
}

// TestTheKidOfASigningKeyIsItsFingerprint pins that kid in the fixture of the signing keys is
// the fingerprint of x as forager/accesskey calculates it, and that the example key in the
// README has the fingerprint that the README shows.
func TestTheKidOfASigningKeyIsItsFingerprint(t *testing.T) {
	b, err := fs.ReadFile(contracts.ApplicationFS, "fixtures/signing-keys/one.json")
	if err != nil {
		t.Fatal(err)
	}
	var keys contracts.ApplicationSigningKeys
	if err := json.Unmarshal(b, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range keys.Keys {
		p, err := accesskey.ParsePublicKey(k.X)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Fingerprint(); got != k.KID {
			t.Errorf("the key %s has the kid %s, and its fingerprint is %s", k.X, k.KID, got)
		}
	}
	readme, err := fs.ReadFile(contracts.ApplicationFS, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	access, _, _, _ := fixtureKeys(t)
	for _, want := range []string{access.PublicKey().String(), access.Fingerprint()} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README.md does not contain %s", want)
		}
	}
}
