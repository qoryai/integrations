package contracts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// TestChangeRequestsOfTheRunDocumentsHaveTheirLimits pins change_requests of the run
// documents: 1 to 16 items are accepted, 0 and 17 are refused, and the list is absent
// when the run has none. An item has collection, write_path and why, all required, and ref,
// required unless why is grouped. why is source, named or grouped. base_ref is optional and
// has the rule of write_path.
func TestChangeRequestsOfTheRunDocumentsHaveTheirLimits(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	items := func(n int) []any {
		var list []any
		for i := 1; i <= n; i++ {
			list = append(list, map[string]any{"collection": "R_1001", "ref": fmt.Sprintf("#%d", i), "write_path": fmt.Sprintf("branch-%d", i), "why": "named"})
		}
		return list
	}
	inFirst := func(member string, v any) func(d map[string]any) {
		return func(d map[string]any) { d["change_requests"].([]any)[0].(map[string]any)[member] = v }
	}
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"one item", func(d map[string]any) {}, true},
		{"no list", func(d map[string]any) { delete(d, "change_requests") }, true},
		{"16 items", func(d map[string]any) { d["change_requests"] = items(16) }, true},
		{"17 items", func(d map[string]any) { d["change_requests"] = items(17) }, false},
		{"an empty list", func(d map[string]any) { d["change_requests"] = []any{} }, false},
		{"a list that is null", func(d map[string]any) { d["change_requests"] = nil }, false},
		{"why source", inFirst("why", "source"), true},
		{"why named", inFirst("why", "named"), true},
		{"why grouped", inFirst("why", "grouped"), true},
		{"why grouped with no ref", func(d map[string]any) {
			item := d["change_requests"].([]any)[0].(map[string]any)
			item["why"] = "grouped"
			delete(item, "ref")
		}, true},
		{"why named with no ref", func(d map[string]any) {
			item := d["change_requests"].([]any)[0].(map[string]any)
			item["why"] = "named"
			delete(item, "ref")
		}, false},
		{"why that is another word", inFirst("why", "mentioned"), false},
		{"why in upper case", inFirst("why", "Named"), false},
		{"why that is empty", inFirst("why", ""), false},
		{"a ref of 200 characters", inFirst("ref", strings.Repeat("r", 200)), true},
		{"a ref of 201 characters", inFirst("ref", strings.Repeat("r", 201)), false},
		{"an empty ref", inFirst("ref", ""), false},
		{"a ref with a NUL", inFirst("ref", "a\u0000b"), false},
		{"an empty collection", inFirst("collection", ""), false},
		{"a write_path of a branch with a slash", inFirst("write_path", "feature/shop-12"), true},
		{"a write_path of 255 characters", inFirst("write_path", strings.Repeat("é", 255)), true},
		{"a write_path of 256 characters", inFirst("write_path", strings.Repeat("é", 256)), false},
		{"an empty write_path", inFirst("write_path", ""), false},
		{"a write_path with a line feed", inFirst("write_path", "a\nb"), false},
		{"a write_path with a next line", inFirst("write_path", "a\u0085b"), false},
		{"a write_path with a line separator", inFirst("write_path", "a\u2028b"), false},
		{"a write_path with a trailing line feed", inFirst("write_path", "a\n"), false},
		{"a write_path with a paragraph separator", inFirst("write_path", "a\u2029b"), false},
		{"a write_path with a zero-width space", inFirst("write_path", "a\u200bb"), false},
		{"a write_path with a zero-width joiner", inFirst("write_path", "a\u200db"), true},
		{"a write_path of spaces", inFirst("write_path", "   "), true},
		{"a write_path with a NUL", inFirst("write_path", "a\u0000b"), false},
		{"a write_path that is a number", inFirst("write_path", 1), false},
		{"a base_ref of a branch with a slash", inFirst("base_ref", "release/2"), true},
		{"a base_ref of 255 characters", inFirst("base_ref", strings.Repeat("é", 255)), true},
		{"a base_ref of 256 characters", inFirst("base_ref", strings.Repeat("é", 256)), false},
		{"an empty base_ref", inFirst("base_ref", ""), false},
		{"a base_ref with a line feed", inFirst("base_ref", "a\nb"), false},
		{"a base_ref with a trailing line feed", inFirst("base_ref", "a\n"), false},
		{"a base_ref with a line separator", inFirst("base_ref", "a\u2028b"), false},
		{"a base_ref with a zero-width space", inFirst("base_ref", "a\u200bb"), false},
		{"a base_ref with a zero-width joiner", inFirst("base_ref", "a\u200db"), true},
		{"a base_ref with a NUL", inFirst("base_ref", "a\u0000b"), false},
		{"a base_ref that is true", inFirst("base_ref", true), false},
		{"a base_ref that is null", inFirst("base_ref", nil), false},
		{"a member that the schema does not define", inFirst("head_sha", "0123456789abcdef"), true},
	} {
		doc := fixture(t, "documents/change-requests-source.json")
		c.change(doc)
		if err := schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	for _, name := range []string{"collection", "ref", "write_path", "why"} {
		doc := fixture(t, "documents/change-requests-source.json")
		delete(doc["change_requests"].([]any)[0].(map[string]any), name)
		if schema.Validate(doc) == nil {
			t.Errorf("an item without %s is accepted", name)
		}
	}
}

// TestAnInvalidChangeRequestFixtureIsRefusedForOneDefectAlone pins that each invalid
// fixture of run documents whose name starts with documents-change-request is refused for
// its change_requests alone: the same documents with the change_requests of
// documents/change-requests-source.json are accepted.
func TestAnInvalidChangeRequestFixtureIsRefusedForOneDefectAlone(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	valid := fixture(t, "documents/change-requests-source.json")
	n := 0
	for _, f := range runFiles(t, "fixtures/invalid") {
		name := path.Base(f)
		if !strings.HasPrefix(name, "documents-change-request") {
			continue
		}
		n++
		doc, err := contracts.RunDocument(f)
		if err != nil {
			t.Fatal(err)
		}
		documents := doc.(map[string]any)
		if documents["change_requests"] == nil {
			t.Errorf("%s has no change_requests", f)
			continue
		}
		if schema.Validate(documents) == nil {
			t.Errorf("%s is accepted", f)
		}
		documents["change_requests"] = valid["change_requests"]
		if err := schema.Validate(documents); err != nil {
			t.Errorf("%s with the change_requests of documents/change-requests-source.json is refused: %v", f, err)
		}
	}
	if n == 0 {
		t.Error("fixtures/invalid contains no run documents with a refused change_requests")
	}
}

// TestTheMustUnderstandOfTheRunDocumentsTakesChangeRequests pins that the must_understand
// of the run documents accepts /change_requests, an item and each member of an item, and
// refuses a pointer to a member that no schema defines, and that CheckMustUnderstand
// resolves the same pointers through the type Documents.
func TestTheMustUnderstandOfTheRunDocumentsTakesChangeRequests(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	for pointer, ok := range map[string]bool{
		"/change_requests":                true,
		"/change_requests/0":              true,
		"/change_requests/15":             true,
		"/change_requests/0/collection":   true,
		"/change_requests/0/ref":          true,
		"/change_requests/0/write_path":   true,
		"/change_requests/0/why":          true,
		"/change_requests/0/base_ref":     true,
		"/change_requests/01":             false,
		"/change_requests/0/write_paths":  false,
		"/change_requests/0/base_refs":    false,
		"/change_requests/0/base_ref/0":   false,
		"/change_requests/0/head_sha":     false,
		"/change_requests/0/why/0":        false,
		"/change_requests/0/ref/0":        false,
		"/change_request":                 false,
		"/change_requests/0/collections":  false,
		"/change_requests/-":              false,
		"/change_requests/0/write_path/x": false,
	} {
		doc := fixture(t, "documents/change-requests-source.json")
		doc["must_understand"] = []any{pointer}
		if got := schema.Validate(doc); (got == nil) != ok {
			t.Errorf("must_understand with %s: %v, want accepted %v", pointer, got, ok)
		}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if got := contracts.CheckMustUnderstand(b, contracts.Documents{}); (got == nil) != ok {
			t.Errorf("CheckMustUnderstand with %s: %v, want accepted %v", pointer, got, ok)
		}
	}
}

// TestTheChangeRequestsFixturesReadIntoTheirGoType pins that each fixture of run documents
// with change_requests reads into [contracts.Documents] with no member left over, writes
// back to the same JSON, has /change_requests in its must_understand, and passes
// Documents.Check, and that the two values of why are the constants. It also pins that the
// fixtures have items with and without base_ref, and that must_understand lists
// /change_requests/N/base_ref for each item N that has one.
func TestTheChangeRequestsFixturesReadIntoTheirGoType(t *testing.T) {
	if contracts.ChangeRequestSource != "source" || contracts.ChangeRequestNamed != "named" {
		t.Errorf("the values of why are %q and %q, want source and named", contracts.ChangeRequestSource, contracts.ChangeRequestNamed)
	}
	why := map[string]int{}
	withBase, withoutBase := 0, 0
	n := 0
	for _, f := range runFiles(t, "fixtures/documents") {
		if !strings.HasPrefix(path.Base(f), "change-requests-") {
			continue
		}
		n++
		b, err := fs.ReadFile(contracts.RunFS, f)
		if err != nil {
			t.Fatal(err)
		}
		var d contracts.Documents
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(d.ChangeRequests) == 0 {
			t.Errorf("%s reads with no change_requests", f)
		}
		var members map[string]json.RawMessage
		if err := json.Unmarshal(b, &members); err != nil {
			t.Fatal(err)
		}
		var mustUnderstand []string
		if err := json.Unmarshal(members["must_understand"], &mustUnderstand); err != nil {
			t.Fatalf("%s: must_understand: %v", f, err)
		}
		for i, e := range d.ChangeRequests {
			why[e.Why]++
			if e.BaseRef == "" {
				withoutBase++
				continue
			}
			withBase++
			if pointer := fmt.Sprintf("/change_requests/%d/base_ref", i); !slices.Contains(mustUnderstand, pointer) {
				t.Errorf("%s: item %d has base_ref and its must_understand does not list %s", f, i, pointer)
			}
		}
		out, err := json.Marshal(d.ChangeRequests)
		if err != nil {
			t.Fatal(err)
		}
		var want bytes.Buffer
		if err := json.Compact(&want, members["change_requests"]); err != nil {
			t.Fatal(err)
		}
		if string(out) != want.String() {
			t.Errorf("%s: change_requests is written back as %s, want %s", f, out, want.String())
		}
		if !strings.Contains(string(members["must_understand"]), `"/change_requests"`) {
			t.Errorf("%s does not list /change_requests in must_understand", f)
		}
		if err := d.Check(); err != nil {
			t.Errorf("%s: Check returns %v", f, err)
		}
	}
	if n < 3 {
		t.Errorf("fixtures/documents has %d documents with change_requests, want 3 or more", n)
	}
	if withBase == 0 || withoutBase == 0 {
		t.Errorf("the fixtures have %d items with base_ref and %d without, want 1 or more of each", withBase, withoutBase)
	}
	if why[contracts.ChangeRequestSource] == 0 || why[contracts.ChangeRequestNamed] == 0 {
		t.Errorf("the fixtures have %d items with why source and %d with why named, want 1 or more of each", why[contracts.ChangeRequestSource], why[contracts.ChangeRequestNamed])
	}
}

// TestCheckReportsARepeatedChangeRequest pins the rule of Documents.Check for
// change_requests: no two items have the same collection and ref. The same ref in another
// collection and another ref in the same collection are not repeats, and an item that
// differs only in why or write_path still is one.
func TestCheckReportsARepeatedChangeRequest(t *testing.T) {
	item := func(collection, ref, why string) contracts.RunChangeRequest {
		return contracts.RunChangeRequest{Collection: collection, Ref: ref, WritePath: "branch", Why: why}
	}
	for _, c := range []struct {
		name  string
		items []contracts.RunChangeRequest
		want  string
	}{
		{"none", nil, ""},
		{"one", []contracts.RunChangeRequest{item("R_1", "#1", "source")}, ""},
		{"another ref", []contracts.RunChangeRequest{item("R_1", "#1", "source"), item("R_1", "#2", "named")}, ""},
		{"the same ref in another collection", []contracts.RunChangeRequest{item("R_1", "#1", "source"), item("R_2", "#1", "named")}, ""},
		{"the same collection and ref", []contracts.RunChangeRequest{item("R_1", "#1", "source"), item("R_1", "#1", "source")},
			`List each change request once: collection "R_1" and ref "#1" appear twice.`},
		{"the same collection and ref with another why", []contracts.RunChangeRequest{item("R_1", "#1", "source"), item("R_2", "#2", "named"), item("R_1", "#1", "named")},
			`List each change request once: collection "R_1" and ref "#1" appear twice.`},
		{"a collection and ref that run together", []contracts.RunChangeRequest{item("R_1#", "1", "source"), item("R_1", "#1", "named")}, ""},
	} {
		got := ""
		if err := (contracts.Documents{ChangeRequests: c.items}).Check(); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: Check returns %q, want %q", c.name, got, c.want)
		}
	}
}
