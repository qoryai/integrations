package contracts_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// nounsExample is the valid description with change_nouns of one kind.
const nounsExample = "fixtures/example-source-change-kinds.json"

// TestChangeNounsAreCheckedAgainstChangeKinds pins which change_nouns the schema accepts
// and which the reader refuses: a key that change_kinds does not list is accepted by the
// schema, which cannot compare two members, and refused by CheckDescription with a
// message that starts with the fix, naming the first such key in the order of the keys.
func TestChangeNounsAreCheckedAgainstChangeKinds(t *testing.T) {
	schema := compile(t, "description.schema.json")
	pair := func(one, other string) map[string]any { return map[string]any{"one": one, "other": other} }
	const fix = `List the kind %q in change_kinds of the source role, or remove it from change_nouns: change_nouns has nouns only for kinds that change_kinds lists.`
	for _, c := range []struct {
		name  string
		kinds any
		nouns any
		ok    bool   // the schema accepts it
		want  string // what CheckDescription refuses, "" for nothing
	}{
		{"a noun for the only kind", []any{"pull-request"}, map[string]any{"pull-request": pair("pull request", "pull requests")}, true, ""},
		{"a noun for one of two kinds", []any{"pull-request", "reply"}, map[string]any{"reply": pair("reply", "replies")}, true, ""},
		{"a noun for each of two kinds", []any{"pull-request", "reply"}, map[string]any{"pull-request": pair("pull request", "pull requests"), "reply": pair("reply", "replies")}, true, ""},
		{"a noun for a kind that is not listed", []any{"reply"}, map[string]any{"pull-request": pair("pull request", "pull requests")}, true, fmt.Sprintf(fix, "pull-request")},
		{"a listed kind and an unlisted one", []any{"reply"}, map[string]any{"reply": pair("reply", "replies"), "pull-request": pair("pull request", "pull requests")}, true, fmt.Sprintf(fix, "pull-request")},
		{"two unlisted kinds", []any{"reply"}, map[string]any{"b-kind": pair("b", "bs"), "a-kind": pair("a", "as")}, true, fmt.Sprintf(fix, "a-kind")},
		{"16 listed kinds", kinds16(), nouns16(), true, ""},
		{"change_kinds that is a string, which the schema refuses", "pull-request", map[string]any{"pull-request": pair("pull request", "pull requests")}, false, ""},
		{"a key of 65 characters, which the schema refuses", []any{strings.Repeat("a", 65)}, map[string]any{strings.Repeat("a", 65): pair("pull request", "pull requests")}, false, ""},
		{"no change_kinds, which the schema refuses", nil, map[string]any{"pull-request": pair("pull request", "pull requests")}, false, ""},
	} {
		doc := changeDoc(t, nounsExample, false, func(d map[string]any) {
			source := d["roles"].(map[string]any)["source"].(map[string]any)
			delete(source, "applied_titles")
			if c.kinds == nil {
				delete(source, "change_kinds")
			} else {
				source["change_kinds"] = c.kinds
			}
			source["change_nouns"] = c.nouns
		})
		if err := validate(schema, doc); (err == nil) != c.ok {
			t.Errorf("%s: the schema returns %v, want accepted %v", c.name, err, c.ok)
		}
		if !c.ok {
			continue
		}
		err := contracts.CheckDescription(doc)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: CheckDescription returns %v", c.name, err)
		case c.want != "" && (err == nil || err.Error() != c.want):
			t.Errorf("%s: CheckDescription returns %v, want %q", c.name, err, c.want)
		}
	}
}

// kinds16 and nouns16 are 16 kinds and a noun for each, the most that change_kinds and
// change_nouns have.
func kinds16() []any {
	var out []any
	for i := range 16 {
		out = append(out, "kind-"+string(rune('a'+i)))
	}
	return out
}

func nouns16() map[string]any {
	out := map[string]any{}
	for _, k := range kinds16() {
		out[k.(string)] = map[string]any{"one": "change", "other": "changes"}
	}
	return out
}

// TestCheckDescriptionLeavesChangeNounsToTheSchemaWithoutASourceRole pins that a
// description with no source role, and a source role whose change_kinds is not a list,
// pass the reader's check, since the schema owns those rules.
func TestCheckDescriptionLeavesChangeNounsToTheSchemaWithoutASourceRole(t *testing.T) {
	for name, doc := range map[string]string{
		"no source role":             `{"version":1,"roles":{}}`,
		"no roles":                   `{"version":1}`,
		"change_kinds not a list":    `{"roles":{"source":{"change_kinds":"pull-request","change_nouns":{"reply":{"one":"a","other":"b"}}}}}`,
		"change_nouns not an object": `{"roles":{"source":{"change_kinds":["reply"],"change_nouns":"reply"}}}`,
		"change_nouns without kinds": `{"roles":{"source":{"change_nouns":{"reply":{"one":"a","other":"b"}}}}}`,
	} {
		if err := contracts.CheckDescription([]byte(doc)); err != nil {
			t.Errorf("%s: CheckDescription returns %v", name, err)
		}
	}
}
