package contracts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// diagnosticsSchemas are the schemas of the diagnostics contract.
var diagnosticsSchemas = []string{
	"diagnostics.schema.json",
	"events.schema.json",
	"runs.schema.json",
	"runs-refusal.schema.json",
	"variables.schema.json",
	"variable-set.schema.json",
	"variable-unset.schema.json",
	"variables-refusal.schema.json",
}

// compileDiagnostics compiles a schema of the diagnostics contract, or fails the test.
func compileDiagnostics(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	s, err := contracts.CompileDiagnostics(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

// TestDiagnosticsFixturesValidate pins that each document under fixtures/<name>/ of the
// diagnostics contract is accepted by <name>.schema.json, and that every schema of the
// contract compiles and has a fixture.
func TestDiagnosticsFixturesValidate(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range diagnosticsSchemas {
		dir := strings.TrimSuffix(name, ".schema.json")
		schema := compileDiagnostics(t, name)
		for _, f := range treeFiles(t, contracts.DiagnosticsFS, path.Join("fixtures", dir)) {
			seen[dir] = true
			doc, err := contracts.DiagnosticsDocument(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
		if !seen[dir] {
			t.Errorf("%s has no fixture", name)
		}
	}
}

// TestInvalidDiagnosticsFixturesAreRefused pins that each document under
// fixtures/invalid of the diagnostics contract fails its schema for the reason in its
// name, and for no other.
func TestInvalidDiagnosticsFixturesAreRefused(t *testing.T) {
	want := map[string]struct{ schema, reason string }{
		"unknown-cause.json":                                  {"diagnostics", "/preparation/stopped/cause enum"},
		"unknown-fixer.json":                                  {"diagnostics", "/preparation/stopped/fixer enum"},
		"run-id-prefix.json":                                  {"diagnostics", "/run/id pattern"},
		"workflow-56-characters.json":                         {"diagnostics", "/run/workflow pattern"},
		"run-machine-empty.json":                              {"diagnostics", "/run/machine minProperties"},
		"run-machine-type-upper-case.json":                    {"diagnostics", "/run/machine/type pattern"},
		"run-machine-name-empty.json":                         {"diagnostics", "/run/machine/name pattern"},
		"run-machine-name-101-characters.json":                {"diagnostics", "/run/machine/name pattern"},
		"run-machine-name-line-feed.json":                     {"diagnostics", "/run/machine/name pattern"},
		"run-model-key-default-string.json":                   {"diagnostics", "/run/model_keys/0/default type"},
		"run-model-key-without-credential.json":               {"diagnostics", "/run/model_keys/0 required credential"},
		"run-model-key-without-default.json":                  {"diagnostics", "/run/model_keys/0 required default"},
		"run-model-key-name-empty.json":                       {"diagnostics", "/run/model_keys/0/name minLength"},
		"run-model-key-credential-empty.json":                 {"diagnostics", "/run/model_keys/0/credential minLength"},
		"run-model-key-provider-empty.json":                   {"diagnostics", "/run/model_keys/0/provider minLength"},
		"run-versions-wrong-type.json":                        {"diagnostics", "/run/qory_version type"},
		"run-target-scope-without-target-id.json":             {"diagnostics", "/run/target/scope pattern"},
		"version-2.json":                                      {"diagnostics", "/version const"},
		"events-without-events-omitted.json":                  {"diagnostics", "/ dependentRequired/events"},
		"events-page-without-events-omitted.json":             {"events", "/ required events_omitted"},
		"step-without-step-failed.json":                       {"diagnostics", "/preparation/stopped "},
		"two-dispatches.json":                                 {"diagnostics", "/dispatches maxItems"},
		"without-run.json":                                    {"diagnostics", "/ required run"},
		"step-failed-without-step.json":                       {"diagnostics", "/preparation/stopped required step"},
		"without-leaked-secrets.json":                         {"diagnostics", "/ required leaked_secrets"},
		"leaked-secret-id-with-other-kind.json":               {"diagnostics", "/leaked_secrets/0 "},
		"leaked-secret-step-without-step.json":                {"diagnostics", "/leaked_secrets/0 required step"},
		"leaked-secret-event-with-step.json":                  {"diagnostics", "/leaked_secrets/0 "},
		"leaked-secret-without-message.json":                  {"diagnostics", "/leaked_secrets/0 required message"},
		"leaked-secret-machine-log-without-machine-logs.json": {"diagnostics", "/leaked_secrets/0 "},
		"leaked-secret-access-key-with-run-id.json":           {"diagnostics", "/leaked_secrets/0/id pattern"},
		"runs-run-id-prefix.json":                             {"runs", "/runs/0/id pattern"},
		"runs-without-state.json":                             {"runs", "/runs/0 required state"},
		"runs-state-upper-case.json":                          {"runs", "/runs/0/state pattern"},
		"runs-number-0.json":                                  {"runs", "/runs/0/number minimum"},
		"runs-number-above-int64.json":                        {"runs", "/runs/0/number maximum"},
		"runs-work-item-number-0.json":                        {"runs", "/runs/0/work_item_number minimum"},
		"runs-work-item-number-alone.json":                    {"runs", "/runs/0 dependentRequired/work_item_number"},
		"runs-work-item-title-alone.json":                     {"runs", "/runs/0 dependentRequired/work_item_title"},
		"runs-duration-without-started-at.json":               {"runs", "/runs/0 dependentRequired/duration_seconds"},
		"runs-next-workspace-id.json":                         {"runs", "/next type; /next pattern"},
		"runs-negative-duration.json":                         {"runs", "/runs/0/duration_seconds minimum"},
		"runs-work-item-title-1025-characters.json":           {"runs", "/runs/0/work_item_title maxLength"},
		"runs-101-rows.json":                                  {"runs", "/runs maxItems"},
		"runs-empty-with-next.json":                           {"runs", "/next type"},
		"runs-without-next.json":                              {"runs", "/ required next"},
		"runs-refusal-invalid-request-without-parameter.json": {"runs-refusal", "/ required parameter"},
		"runs-refusal-parameter-with-unauthorized.json":       {"runs-refusal", "/ "},
		"runs-refusal-parameter-65-characters.json":           {"runs-refusal", "/parameter pattern"},
		"variables-secret-with-value.json":                    {"variables", "/variables/0 "},
		"variables-variable-without-value.json":               {"variables", "/variables/0 required value"},
		"variables-scope-unknown.json":                        {"variables", "/variables/0/scope enum"},
		"variable-set-secret-empty.json":                      {"variable-set", "/value minLength; /value pattern"},
		"variable-set-variable-line-feed.json":                {"variable-set", "/value pattern"},
		"variables-refusal-not-saved-without-field.json":      {"variables-refusal", "/ required field"},
		"waits-for-variables-empty.json":                      {"diagnostics", "/queue/waits_for_variables minItems"},
		"waits-for-variables-64-names.json":                   {"diagnostics", "/queue/waits_for_variables maxItems"},
		"output-failed-without-reason.json":                   {"diagnostics", "/outputs/0 required reason"},
		"member-session-without-since.json":                   {"diagnostics", "/run/member_session required since"},
		"member-session-with-gateway.json":                    {"diagnostics", "/run "},
		"member-session-with-log.json":                        {"diagnostics", "/ "},
		"member-session-with-step.json":                       {"diagnostics", "/preparation/steps maxItems"},
		"output-delivery-unknown.json":                        {"diagnostics", "/outputs/0/delivery enum"},
	}
	got := treeFiles(t, contracts.DiagnosticsFS, "fixtures/invalid")
	if len(got) != len(want) {
		t.Errorf("fixtures/invalid contains %d documents, and the test expects %d", len(got), len(want))
	}
	for _, f := range got {
		w, ok := want[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected reason", f)
			continue
		}
		doc, err := contracts.DiagnosticsDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		v, ok := compileDiagnostics(t, w.schema+".schema.json").Validate(doc).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s was accepted", f)
			continue
		}
		if r := strings.Join(leaves(v), "; "); r != w.reason {
			t.Errorf("%s is refused for %q, want %q", f, r, w.reason)
		}
	}
}

// TestDiagnosticsAcceptMembersTheSchemaDoesNotDefine pins that the schemas of the
// diagnostics contract accept a member they do not define: no object of its schemas sets
// additionalProperties to false, and each valid fixture with a member added to every
// object in it, the top level included, is still accepted.
func TestDiagnosticsAcceptMembersTheSchemaDoesNotDefine(t *testing.T) {
	for _, name := range diagnosticsSchemas {
		doc, err := contracts.DiagnosticsDocument(name)
		if err != nil {
			t.Fatal(err)
		}
		var walk func(where string, v any)
		walk = func(where string, v any) {
			switch v := v.(type) {
			case map[string]any:
				if a, ok := v["additionalProperties"]; ok && a == false {
					t.Errorf("%s: %s sets additionalProperties to false", name, where)
				}
				if _, ok := v["unevaluatedProperties"]; ok {
					t.Errorf("%s: %s sets unevaluatedProperties", name, where)
				}
				for k, sub := range v {
					walk(where+"/"+k, sub)
				}
			case []any:
				for _, sub := range v {
					walk(where+"/[]", sub)
				}
			}
		}
		walk("", doc)
	}
	for _, name := range diagnosticsSchemas {
		schema := compileDiagnostics(t, name)
		dir := strings.TrimSuffix(name, ".schema.json")
		for _, f := range treeFiles(t, contracts.DiagnosticsFS, path.Join("fixtures", dir)) {
			doc, err := contracts.DiagnosticsDocument(f)
			if err != nil {
				t.Fatal(err)
			}
			var add func(v any)
			add = func(v any) {
				switch v := v.(type) {
				case map[string]any:
					for _, sub := range v {
						add(sub)
					}
					v["example_added_member"] = "example"
				case []any:
					for _, sub := range v {
						add(sub)
					}
				}
			}
			add(doc)
			if err := schema.Validate(doc); err != nil {
				t.Errorf("%s with added members: %v", f, err)
			}
		}
	}
}

// diagnosticsTypes are the Go types of the schemas of the diagnostics contract that
// have one, each by the name of its fixture folder.
var diagnosticsTypes = map[string]func() any{
	"runs":              func() any { return &contracts.RunList{} },
	"runs-refusal":      func() any { return &contracts.RunListRefusal{} },
	"variables":         func() any { return &contracts.VariableList{} },
	"variable-set":      func() any { return &contracts.VariableSet{} },
	"variable-unset":    func() any { return &contracts.VariableUnset{} },
	"variables-refusal": func() any { return &contracts.VariableRefusal{} },
}

// TestRunListTypesRoundTripTheirFixtures pins that each valid fixture of a schema in
// diagnosticsTypes reads into its Go type and is written back as the fixture's bytes,
// compacted.
func TestRunListTypesRoundTripTheirFixtures(t *testing.T) {
	for dir, newValue := range diagnosticsTypes {
		for _, f := range treeFiles(t, contracts.DiagnosticsFS, path.Join("fixtures", dir)) {
			b, err := fs.ReadFile(contracts.DiagnosticsFS, f)
			if err != nil {
				t.Fatal(err)
			}
			v := newValue()
			if err := json.Unmarshal(b, v); err != nil {
				t.Errorf("%s: %v", f, err)
				continue
			}
			var want bytes.Buffer
			if err := json.Compact(&want, b); err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out, want.Bytes()) {
				t.Errorf("%s is written back as %s, want %s", f, out, want.Bytes())
			}
		}
	}
}

// TestRunListTypesMarshalToTheirSchemas marshals values of the types in diagnosticsTypes
// built in Go, lists with a nil Runs or Variables and a refusal for an empty parameter
// name among them, and validates each against its schema.
func TestRunListTypesMarshalToTheirSchemas(t *testing.T) {
	next := "rn_0123456789abcdeg"
	empty := ""
	limit := contracts.RunListQueryLimit
	eventsBefore := contracts.DiagnosticsQueryEventsBefore
	var zero int64
	values := []struct {
		schema string
		v      any
		want   string
	}{
		{"runs", contracts.RunList{}, `{"runs":[],"next":null}`},
		{"runs", contracts.RunList{Runs: []contracts.RunListRow{{
			ID: "rn_0123456789abcdeh", Number: 1,
			Organisation: contracts.RunListOrganisation{Slug: "example-org"},
			Workspace:    contracts.RunListWorkspace{ID: "ws_0123456789abcdef", Slug: "example"},
			State:        "running", CreatedAt: "2026-11-01T10:00:00Z", StartedAt: "2026-11-01T10:00:05Z",
			DurationSeconds: &zero,
		}}, Next: &next},
			`{"runs":[{"id":"rn_0123456789abcdeh","number":1,"organisation":{"slug":"example-org"},` +
				`"workspace":{"id":"ws_0123456789abcdef","slug":"example"},"state":"running",` +
				`"created_at":"2026-11-01T10:00:00Z","started_at":"2026-11-01T10:00:05Z","duration_seconds":0}],` +
				`"next":"rn_0123456789abcdeg"}`},
		{"runs-refusal", contracts.RunListRefusal{Error: contracts.RunListInvalidRequest, Parameter: &limit},
			`{"error":"invalid_request","parameter":"limit"}`},
		{"runs-refusal", contracts.RunListRefusal{Error: contracts.RunListInvalidRequest, Parameter: &empty},
			`{"error":"invalid_request","parameter":""}`},
		{"runs-refusal", contracts.RunListRefusal{Error: contracts.RunListInvalidRequest, Parameter: &eventsBefore},
			`{"error":"invalid_request","parameter":"events_before"}`},
		{"runs-refusal", contracts.RunListRefusal{Error: "unauthorized"}, `{"error":"unauthorized"}`},
		{"variables", contracts.VariableList{}, `{"variables":[]}`},
		{"variables", contracts.VariableList{Variables: []contracts.VariableEntry{
			{Name: "TEST_PASSWORD", Scope: contracts.VariableScopeWorkspace, Secret: true},
			{Name: "TEST_USER", Scope: contracts.VariableScopeTarget, Value: &empty},
		}},
			`{"variables":[{"name":"TEST_PASSWORD","scope":"workspace","secret":true,"locked":false},` +
				`{"name":"TEST_USER","scope":"target","secret":false,"locked":false,"value":""}]}`},
		{"variable-set", contracts.VariableSet{Version: contracts.Version, Time: "2026-12-01T10:00:00Z"},
			`{"version":1,"time":"2026-12-01T10:00:00Z","secret":false,"value":""}`},
		{"variables-refusal", contracts.VariableRefusal{Error: contracts.VariableInvalidRequest},
			`{"error":"invalid_request"}`},
	}
	for _, c := range values {
		b, err := json.Marshal(c.v)
		if err != nil {
			t.Errorf("%T: %v", c.v, err)
			continue
		}
		if string(b) != c.want {
			t.Errorf("%T is written as %s, want %s", c.v, b, c.want)
		}
		if err := validate(compileDiagnostics(t, c.schema+".schema.json"), b); err != nil {
			t.Errorf("%T marshals to %s, which fails %s.schema.json: %v", c.v, b, c.schema, err)
		}
	}
}

// TestARunListHasAtMostRunListMaxLimitRows pins that runs.schema.json accepts
// RunListMaxLimit rows and that one more fails it, and that the default limit is
// within it.
func TestARunListHasAtMostRunListMaxLimitRows(t *testing.T) {
	if contracts.RunListDefaultLimit < 1 || contracts.RunListDefaultLimit > contracts.RunListMaxLimit {
		t.Errorf("RunListDefaultLimit is %d, want 1 to %d", contracts.RunListDefaultLimit, contracts.RunListMaxLimit)
	}
	row := contracts.RunListRow{
		ID: "rn_0123456789abcdeh", Number: 1,
		Organisation: contracts.RunListOrganisation{Slug: "example-org"},
		Workspace:    contracts.RunListWorkspace{ID: "ws_0123456789abcdef", Slug: "example"},
		State:        "pending", CreatedAt: "2026-11-01T10:00:00Z",
	}
	schema := compileDiagnostics(t, "runs.schema.json")
	for _, n := range []int{contracts.RunListMaxLimit, contracts.RunListMaxLimit + 1} {
		b, err := json.Marshal(contracts.RunList{Runs: slices.Repeat([]contracts.RunListRow{row}, n)})
		if err != nil {
			t.Fatal(err)
		}
		err = validate(schema, b)
		if n <= contracts.RunListMaxLimit && err != nil {
			t.Errorf("%d rows are refused: %v", n, err)
		}
		if n > contracts.RunListMaxLimit && err == nil {
			t.Errorf("%d rows are accepted", n)
		}
	}
}

// TestRunListStatesAreTheRunStates pins that each state of run_state in
// diagnostics.schema.json is listed in the state of a row and the parameter state in
// runs.schema.json, in the RunListQueryState comment and in the State paragraph of the
// RunListRow comment, and that a row accepts each of them.
func TestRunListStatesAreTheRunStates(t *testing.T) {
	doc, err := contracts.DiagnosticsDocument("diagnostics.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var states []string
	for _, s := range doc.(map[string]any)["$defs"].(map[string]any)["run_state"].(map[string]any)["enum"].([]any) {
		states = append(states, s.(string))
	}
	if len(states) == 0 {
		t.Fatal("run_state in diagnostics.schema.json lists no state")
	}
	runs, err := contracts.DiagnosticsDocument("runs.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	row := runs.(map[string]any)["$defs"].(map[string]any)["row"].(map[string]any)
	top, _ := runs.(map[string]any)["description"].(string)
	_, parameter, _ := strings.Cut(top, " state: ")
	parameter, _, _ = strings.Cut(parameter, ". ")
	_, paragraph, _ := strings.Cut(declComment(t, "diagnostics.go", "RunListRow"), "State is the run's state")
	paragraph, _, _ = strings.Cut(paragraph, "\n\n")
	lists := map[string]string{
		"the state of a row in runs.schema.json":        row["properties"].(map[string]any)["state"].(map[string]any)["description"].(string),
		"the parameter state in runs.schema.json":       parameter,
		"the RunListQueryState comment":                 declComment(t, "diagnostics.go", "RunListQueryState"),
		"the State paragraph of the RunListRow comment": paragraph,
	}
	for where, list := range lists {
		if strings.TrimSpace(list) == "" {
			t.Errorf("%s is not found", where)
		}
	}
	schema := compileDiagnostics(t, "runs.schema.json")
	for _, s := range states {
		for where, list := range lists {
			if !strings.Contains(list, s) {
				t.Errorf("%s does not list %s", where, s)
			}
		}
		b := fmt.Appendf(nil, `{"runs":[{"id":"rn_0123456789abcdeh","number":1,"organisation":{"slug":"example-org"},`+
			`"workspace":{"id":"ws_0123456789abcdef","slug":"example"},"state":%q,"created_at":"2026-11-01T10:00:00Z"}],"next":null}`, s)
		if err := validate(schema, b); err != nil {
			t.Errorf("the state %s fails runs.schema.json: %v", s, err)
		}
	}
}

// declComment returns the doc comment of the constant or type name in the file of this
// package at file, or fails the test. For a declaration outside parentheses, the doc
// comment is the comment of the declaration.
func declComment(t *testing.T, file, name string) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range g.Specs {
			var doc *ast.CommentGroup
			var names []*ast.Ident
			switch v := spec.(type) {
			case *ast.ValueSpec:
				doc, names = v.Doc, v.Names
			case *ast.TypeSpec:
				doc, names = v.Doc, []*ast.Ident{v.Name}
			}
			if doc == nil && g.Lparen == token.NoPos {
				doc = g.Doc
			}
			for _, n := range names {
				if n.Name == name && doc != nil {
					return doc.Text()
				}
			}
		}
	}
	t.Fatalf("%s has no declaration %s with a doc comment", file, name)
	return ""
}

// TestRunListDescribesEachQueryParameter pins that the description of runs.schema.json
// describes each query parameter by the name of its constant.
func TestRunListDescribesEachQueryParameter(t *testing.T) {
	doc, err := contracts.DiagnosticsDocument("runs.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	description, _ := doc.(map[string]any)["description"].(string)
	for _, p := range []string{
		contracts.RunListQueryWorkspace, contracts.RunListQueryWorkItem, contracts.RunListQueryWorkflow,
		contracts.RunListQueryState, contracts.RunListQuerySince, contracts.RunListQueryBefore,
		contracts.RunListQueryLimit,
	} {
		if !strings.Contains(description, " "+p+": ") {
			t.Errorf("runs.schema.json does not describe the parameter %s", p)
		}
	}
}

// TestRunListEdgesAreAccepted pins the largest values that the run list and its refusal
// accept: a run number and a work item number of 9223372036854775807, the largest
// int64, a work item title of 1024 characters and a parameter name of 64.
func TestRunListEdgesAreAccepted(t *testing.T) {
	var zero int64
	list := contracts.RunList{Runs: []contracts.RunListRow{{
		ID: "rn_0123456789abcdeh", Number: math.MaxInt64,
		Organisation:   contracts.RunListOrganisation{Slug: "example-org"},
		Workspace:      contracts.RunListWorkspace{ID: "ws_0123456789abcdef", Slug: "example"},
		WorkItemNumber: math.MaxInt64, WorkItemTitle: strings.Repeat("x", 1024),
		State: "running", CreatedAt: "2026-11-01T10:00:00Z", StartedAt: "2026-11-01T10:00:00Z",
		DurationSeconds: &zero,
	}}}
	b, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(compileDiagnostics(t, "runs.schema.json"), b); err != nil {
		t.Errorf("a row with the largest numbers and title fails runs.schema.json: %v", err)
	}
	name := strings.Repeat("p", 64)
	b, err = json.Marshal(contracts.RunListRefusal{Error: contracts.RunListInvalidRequest, Parameter: &name})
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(compileDiagnostics(t, "runs-refusal.schema.json"), b); err != nil {
		t.Errorf("a parameter of 64 characters fails runs-refusal.schema.json: %v", err)
	}
}

// TestTheMachineOfARunIsItsTypeAndName pins the members that run.machine of the
// diagnostics defines: type, the machine type, and name, its display name. A document
// with another member, such as key, still passes, as for every object of this contract.
func TestTheMachineOfARunIsItsTypeAndName(t *testing.T) {
	doc, err := contracts.DiagnosticsDocument("diagnostics.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	run := doc.(map[string]any)["properties"].(map[string]any)["run"].(map[string]any)
	machine := run["properties"].(map[string]any)["machine"].(map[string]any)
	got := slices.Sorted(maps.Keys(machine["properties"].(map[string]any)))
	if !slices.Equal(got, []string{"name", "type"}) {
		t.Errorf("run.machine defines %v, want [name type]", got)
	}
}

// TestARunTargetIsACollectionWithAnOptionalAddress pins run.target of the diagnostics, the
// same target as definitions.schema.json, $defs.target: a collection ref is required, the
// address is optional and has a system and a path, and a target with a system and a path
// and no collection is refused. As for every object of this contract, a member the schema
// does not define is accepted.
func TestARunTargetIsACollectionWithAnOptionalAddress(t *testing.T) {
	schema := compileDiagnostics(t, "diagnostics.schema.json")
	address := func() map[string]any { return map[string]any{"system": "forge.example.com", "path": "acme/example"} }
	for _, c := range []struct {
		name   string
		target map[string]any
		ok     bool
	}{
		{"a collection and no address", map[string]any{"collection": "AP_1234"}, true},
		{"a collection and an address", map[string]any{"collection": "R_1001", "address": address()}, true},
		{"a member the schema does not define", map[string]any{"collection": "R_1001", "extra": "x"}, true},
		{"a collection of 200 characters", map[string]any{"collection": strings.Repeat("a", 200)}, true},
		{"a path of 200 characters", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": strings.Repeat("a", 200)}}, true},
		{"a member of the address the schema does not define", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/example", "extra": "x"}}, true},
		{"a path of 201 characters", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": strings.Repeat("a", 201)}}, false},
		{"a collection with U+0000", map[string]any{"collection": "R_\x00"}, false},
		{"a path with a line feed", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/\nexample"}}, false},
		{"a path with a tab", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/\texample"}}, false},
		{"a path with U+007F", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/\x7fexample"}}, false},
		{"a path with U+0000", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/\x00"}}, false},
		{"a path with a segment {}", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/{}/example"}}, false},
		{"a path with a }", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": "acme/example}"}}, false},
		{"no collection", map[string]any{"address": address()}, false},
		{"an empty collection", map[string]any{"collection": ""}, false},
		{"a collection of 201 characters", map[string]any{"collection": strings.Repeat("a", 201)}, false},
		{"a system and a path and no collection", address(), false},
		{"an address with no path", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com"}}, false},
		{"an address with no system", map[string]any{"collection": "R_1001", "address": map[string]any{"path": "acme/example"}}, false},
		{"an address with an empty path", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "forge.example.com", "path": ""}}, false},
		{"an address with a system in upper case", map[string]any{"collection": "R_1001", "address": map[string]any{"system": "Forge.example.com", "path": "acme/example"}}, false},
	} {
		doc, err := contracts.DiagnosticsDocument("fixtures/diagnostics/completed.json")
		if err != nil {
			t.Fatal(err)
		}
		doc.(map[string]any)["run"].(map[string]any)["target"] = c.target
		if err := schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheLogOfARunIsAtMost4MiBCharacters pins that the text of the run's log is accepted
// at 4194304 characters and refused at 4194305.
func TestTheLogOfARunIsAtMost4MiBCharacters(t *testing.T) {
	schema := compileDiagnostics(t, "diagnostics.schema.json")
	for _, c := range []struct {
		n  int
		ok bool
	}{{1048577, true}, {4194304, true}, {4194305, false}} {
		doc, err := contracts.DiagnosticsDocument("fixtures/diagnostics/completed.json")
		if err != nil {
			t.Fatal(err)
		}
		log, ok := doc.(map[string]any)["log"].(map[string]any)
		if !ok {
			t.Fatal("fixtures/diagnostics/completed.json has no log")
		}
		log["text"] = strings.Repeat("a", c.n)
		if err := schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("a log text of %d characters: %v, want accepted %v", c.n, err, c.ok)
		}
	}
}
