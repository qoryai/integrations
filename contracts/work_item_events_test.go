package contracts_test

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// eventFixture is the valid event of a kind that has a comment, and eventPlain a valid
// event of a kind that has none.
const (
	eventFixture = "fixtures/adapter/work-item-events/change-review-commented.json"
	eventPlain   = "fixtures/adapter/work-item-events/change-conflicted.json"
	eventExample = "fixtures/example-source-events.json"
)

// exampleEventKinds returns the event_kinds of the source role of the example
// description, example-source-events.json.
func exampleEventKinds(t *testing.T) []string {
	t.Helper()
	var d struct {
		Roles struct {
			Source struct {
				EventKinds []string `json:"event_kinds"`
			} `json:"source"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(read(t, eventExample), &d); err != nil {
		t.Fatal(err)
	}
	return d.Roles.Source.EventKinds
}

// workItemEventKind returns the kind of the event in b.
func workItemEventKind(t *testing.T, b []byte) string {
	t.Helper()
	var e struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(b, &e); err != nil {
		t.Fatal(err)
	}
	return e.Kind
}

// TestTheKindOfEachWorkItemEventFixtureIsDeclared pins that each valid event fixture has
// a kind that event_kinds of example-source-events.json lists, since an adapter sends only
// the kinds that its description lists, that the example lists the five kinds that the
// contract defines and one other, and that each defined kind has a fixture.
func TestTheKindOfEachWorkItemEventFixtureIsDeclared(t *testing.T) {
	declared := exampleEventKinds(t)
	used := map[string]bool{}
	for _, f := range files(t, "fixtures/adapter/work-item-events") {
		kind := workItemEventKind(t, read(t, f))
		used[kind] = true
		if !slices.Contains(declared, kind) {
			t.Errorf("%s has the kind %q, which event_kinds of %s does not list", f, kind, eventExample)
		}
	}
	for _, kind := range []string{contracts.EventChangeConflicted, contracts.EventChangeOutOfDate, contracts.EventChangeChecksFailed,
		contracts.EventChangeBaseFailed, contracts.EventChangeReviewCommented, "case.replied"} {
		if !slices.Contains(declared, kind) {
			t.Errorf("event_kinds of %s does not list %q", eventExample, kind)
		}
		if !used[kind] {
			t.Errorf("no valid fixture has the kind %q", kind)
		}
	}
	if got := contracts.EventChangeReviewCommented; got != "change.review_commented" {
		t.Errorf("EventChangeReviewCommented is %q", got)
	}
}

// TestAWorkItemEventHasExactlyOneSubject pins that the schema accepts an event with a
// change_request_id and its target, with a work_item_id, or with a collection_ref, and
// refuses an event with none of them, with two, or with a target and no change_request_id.
func TestAWorkItemEventHasExactlyOneSubject(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	target := map[string]any{"collection": "R_1001"}
	for _, c := range []struct {
		name   string
		change func(doc map[string]any)
		ok     bool
	}{
		{"a change_request_id and a target", func(d map[string]any) {}, true},
		{"a work_item_id", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
		}, true},
		{"a collection_ref", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["collection_ref"] = "R_1001"
		}, true},
		{"no subject", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
		}, false},
		{"a change_request_id and a work_item_id", func(d map[string]any) { d["work_item_id"] = "wi_8Kq2mZ4vX1" }, false},
		{"a change_request_id and a collection_ref", func(d map[string]any) { d["collection_ref"] = "R_1001" }, false},
		{"a work_item_id and a collection_ref", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
			d["collection_ref"] = "R_1001"
		}, false},
		{"all three", func(d map[string]any) {
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
			d["collection_ref"] = "R_1001"
		}, false},
		{"a change_request_id with no target", func(d map[string]any) { delete(d, "target") }, false},
		{"a target with a work_item_id and no change_request_id", func(d map[string]any) {
			delete(d, "change_request_id")
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
			d["target"] = target
		}, false},
		{"a target with a collection_ref and no change_request_id", func(d map[string]any) {
			delete(d, "change_request_id")
			d["collection_ref"] = "R_1001"
			d["target"] = target
		}, false},
		{"a change_request_id of another prefix", func(d map[string]any) { d["change_request_id"] = "wi_8Kq2mZ4vX1" }, false},
	} {
		// The kind is one that the contract does not use, so that the subject rule of the
		// kinds it uses does not decide the case.
		b := changeDoc(t, eventPlain, false, func(d map[string]any) {
			d["kind"] = "case.replied"
			c.change(d)
		})
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheKindsOfTheContractHaveTheirSubject pins that change.base_failed has a
// collection_ref and no other subject, that the other four kinds of the contract have a
// change_request_id with a target and no other subject, and that a kind that the contract
// does not use may have any one of the three.
func TestTheKindsOfTheContractHaveTheirSubject(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	subjects := map[string]func(d map[string]any){
		"change_request_id": func(d map[string]any) {},
		"work_item_id": func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
		},
		"collection_ref": func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["collection_ref"] = "R_1001"
		},
	}
	comment := map[string]any{"author_name": "Dana Example", "text": "Looks good.", "url": "https://code.example.com/acme/shop/pull/34#comment-1"}
	for kind, subject := range map[string]string{
		contracts.EventChangeConflicted:      "change_request_id",
		contracts.EventChangeOutOfDate:       "change_request_id",
		contracts.EventChangeChecksFailed:    "change_request_id",
		contracts.EventChangeReviewCommented: "change_request_id",
		contracts.EventChangeBaseFailed:      "collection_ref",
		"case.replied":                       "",
		"change.review_commented_elsewhere":  "",
		"changes.conflicted":                 "",
	} {
		for name, set := range subjects {
			b := changeDoc(t, eventPlain, false, func(d map[string]any) {
				d["kind"] = kind
				if kind == contracts.EventChangeReviewCommented {
					d["comment"] = comment
				}
				set(d)
			})
			want := subject == "" || subject == name
			if err := validate(schema, b); (err == nil) != want {
				t.Errorf("%s with %s: %v, want accepted %v", kind, name, err, want)
			}
		}
	}
}

// TestOnlyTheReviewCommentedKindHasAComment pins that comment is present exactly for the
// kind change.review_commented, that the kind has the state open alone, and that an event
// of another kind may be cleared.
func TestOnlyTheReviewCommentedKindHasAComment(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	comment := map[string]any{"author_name": "Dana Example", "text": "Looks good.", "url": "https://code.example.com/acme/shop/pull/34#comment-1"}
	for _, c := range []struct {
		name    string
		fixture string
		change  func(doc map[string]any)
		ok      bool
	}{
		{"the kind with a comment", eventFixture, func(d map[string]any) {}, true},
		{"the kind with no comment", eventFixture, func(d map[string]any) { delete(d, "comment") }, false},
		{"the kind, cleared", eventFixture, set("state", "cleared"), false},
		{"another kind with a comment", eventPlain, set("comment", comment), false},
		{"another kind with a comment, cleared", eventPlain, func(d map[string]any) { d["comment"] = comment; d["state"] = "cleared" }, false},
		{"another kind, cleared", eventPlain, set("state", "cleared"), true},
		{"a kind that the contract does not list, with a comment", eventPlain, func(d map[string]any) { d["kind"] = "case.replied"; d["comment"] = comment }, false},
		{"a kind that the contract does not list, cleared", eventPlain, func(d map[string]any) { d["kind"] = "case.replied"; d["state"] = "cleared" }, true},
		{"a kind that only starts like it", eventPlain, func(d map[string]any) { d["kind"] = "change.review_commented_late" }, true},
	} {
		b := changeDoc(t, c.fixture, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheMembersOfAWorkItemEventHaveTheirLimits pins each bound of kind, key, summary and
// of the comment: the limits of the definitions that the schema refers to.
func TestTheMembersOfAWorkItemEventHaveTheirLimits(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	inComment := func(member string, v any) func(d map[string]any) {
		return func(d map[string]any) { d["comment"].(map[string]any)[member] = v }
	}
	for _, c := range []struct {
		name    string
		fixture string
		change  func(d map[string]any)
		ok      bool
	}{
		{"a kind of 64 characters", eventPlain, set("kind", strings.Repeat("a", 64)), true},
		{"a kind of 65 characters", eventPlain, set("kind", strings.Repeat("a", 65)), false},
		{"a kind of one group", eventPlain, set("kind", "replied"), true},
		{"a kind of three groups", eventPlain, set("kind", "case.reply.late"), true},
		{"a group with digits and underscores", eventPlain, set("kind", "case.reply_2"), true},
		{"a group that starts with an underscore", eventPlain, set("kind", "case._reply"), false},
		{"a kind with a space", eventPlain, set("kind", "case. replied"), false},
		{"a kind in upper case", eventPlain, set("kind", "Case.replied"), false},
		{"an empty kind", eventPlain, set("kind", ""), false},
		{"a key of 256 characters", eventPlain, set("key", strings.Repeat("k", 256)), true},
		{"a key of 257 characters", eventPlain, set("key", strings.Repeat("k", 257)), false},
		{"a key of one character", eventPlain, set("key", "k"), true},
		{"a key with a space and a slash", eventPlain, set("key", "head 1/tip 2"), true},
		{"a summary of 300 characters", eventPlain, set("summary", strings.Repeat("é", 300)), true},
		{"a summary of 301 characters", eventPlain, set("summary", strings.Repeat("é", 301)), false},
		{"a summary with a carriage return", eventPlain, set("summary", "a\rb"), false},
		{"a summary with U+2028", eventPlain, set("summary", "a b"), false},
		{"a summary with U+202E", eventPlain, set("summary", "a‮b"), false},
		{"a summary with U+200D", eventPlain, set("summary", "a‍b"), true},
		{"a summary with a no-break space and a word", eventPlain, set("summary", " a"), true},
		{"a summary of no-break spaces", eventPlain, set("summary", "  "), false},
		{"an author name of 100 characters", eventFixture, inComment("author_name", strings.Repeat("é", 100)), true},
		{"an author name of 101 characters", eventFixture, inComment("author_name", strings.Repeat("é", 101)), false},
		{"an author name that is an address", eventFixture, inComment("author_name", "dana@example.org"), true},
		{"an author name with markup, which is plain text", eventFixture, inComment("author_name", "@dana [x](https://a.example)"), true},
		{"an author name with U+2029", eventFixture, inComment("author_name", "Dana Example"), false},
		{"a text of 65536 characters", eventFixture, inComment("text", strings.Repeat("t", 65536)), true},
		{"a text of 65537 characters", eventFixture, inComment("text", strings.Repeat("t", 65537)), false},
		{"an empty text", eventFixture, inComment("text", ""), true},
		{"a text with lines and markup", eventFixture, inComment("text", "# a\n\n- b\n<script>x</script>"), true},
		{"a text that is a number", eventFixture, inComment("text", 1), false},
		{"a url with a port and a fragment", eventFixture, inComment("url", "https://code.example.com:8443/acme/shop/pull/34#comment-4821"), true},
		{"a url with user information", eventFixture, inComment("url", "https://user@code.example.com/a"), false},
		{"a url that is not a string", eventFixture, inComment("url", nil), false},
		{"a comment that is null", eventFixture, set("comment", nil), false},
		{"a comment that is a string", eventFixture, set("comment", "Looks good."), false},
	} {
		b := changeDoc(t, c.fixture, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheEventKindsOfASourceRoleHaveTheirLimits pins event_kinds of the source role: 1 to
// 32 kinds, each once, each of the form of a kind, and the list goes with no other
// member.
func TestTheEventKindsOfASourceRoleHaveTheirLimits(t *testing.T) {
	schema := compile(t, "description.schema.json")
	kinds := func(n int) []any {
		return repeat(n, func(i int) any { return fmt.Sprintf("case.kind_%d", i) })
	}
	for _, c := range []struct {
		name  string
		kinds any
		ok    bool
	}{
		{"one kind", []any{"case.replied"}, true},
		{"32 kinds", kinds(32), true},
		{"33 kinds", kinds(33), false},
		{"no kind", []any{}, false},
		{"a kind twice", []any{"case.replied", "case.replied"}, false},
		{"a kind in upper case", []any{"Case.replied"}, false},
		{"a kind with a hyphen", []any{"case.re-plied"}, false},
		{"a kind that is not a string", []any{1}, false},
		{"a string", "case.replied", false},
		{"a kind of 64 characters", []any{strings.Repeat("a", 64)}, true},
		{"a kind of 65 characters", []any{strings.Repeat("a", 65)}, false},
	} {
		doc := changeDoc(t, eventExample, false, func(d map[string]any) {
			d["roles"].(map[string]any)["source"].(map[string]any)["event_kinds"] = c.kinds
		})
		if err := validate(schema, doc); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	// The kinds of the example are the ones that its events use, and the list is distinct.
	got := exampleEventKinds(t)
	seen := map[string]bool{}
	for _, k := range got {
		if seen[k] {
			t.Errorf("event_kinds of %s lists %q twice", path.Base(eventExample), k)
		}
		seen[k] = true
	}
}
