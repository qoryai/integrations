package contracts_test

import (
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// eventFixture is the valid event of a kind that has a comment, eventPlain a valid event of
// a kind that has none, eventFailedChecks a valid event with failed_checks, and
// eventChecksPassed a valid event with checks.
const (
	eventFixture      = "fixtures/adapter/work-item-events/change-review-commented.json"
	eventPlain        = "fixtures/adapter/work-item-events/change-conflicted.json"
	eventFailedChecks = "fixtures/adapter/work-item-events/change-checks-failed-with-failed-checks.json"
	eventChecksPassed = "fixtures/adapter/work-item-events/change-checks-passed.json"
	eventExample      = "fixtures/example-source-events.json"
)

// exampleEventItems returns the event_kinds of the source role of the example
// description, example-source-events.json: each item has a kind and a label.
func exampleEventItems(t *testing.T) []struct{ Kind, Label string } {
	t.Helper()
	var d struct {
		Roles struct {
			Source struct {
				EventKinds []struct {
					Kind  string `json:"kind"`
					Label string `json:"label"`
				} `json:"event_kinds"`
			} `json:"source"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(read(t, eventExample), &d); err != nil {
		t.Fatal(err)
	}
	items := make([]struct{ Kind, Label string }, len(d.Roles.Source.EventKinds))
	for i, it := range d.Roles.Source.EventKinds {
		items[i] = struct{ Kind, Label string }{it.Kind, it.Label}
	}
	return items
}

// exampleEventKinds returns the kinds of the items of the example description.
func exampleEventKinds(t *testing.T) []string {
	t.Helper()
	var kinds []string
	for _, it := range exampleEventItems(t) {
		kinds = append(kinds, it.Kind)
	}
	return kinds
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
// a kind of an item of event_kinds in example-source-events.json, since an adapter sends
// only the kinds that its description has, that the example has the eleven kinds that the
// contract uses and one other, each with a label, and that each of them has a fixture.
func TestTheKindOfEachWorkItemEventFixtureIsDeclared(t *testing.T) {
	declared := exampleEventKinds(t)
	used := map[string]bool{}
	for _, f := range files(t, "fixtures/adapter/work-item-events") {
		kind := workItemEventKind(t, read(t, f))
		used[kind] = true
		if !slices.Contains(declared, kind) {
			t.Errorf("%s has the kind %q, which no item of event_kinds in %s has", f, kind, eventExample)
		}
	}
	for _, kind := range []string{contracts.EventChangeConflicted, contracts.EventChangeOutOfDate, contracts.EventChangeChecksFailed,
		contracts.EventChangeBaseFailed, contracts.EventChangeReviewCommented, contracts.EventChangeAccepted,
		contracts.EventChangeClosed, contracts.EventChangeHandedOver, contracts.EventChangeChecksRunning, contracts.EventChangeChecksPassed,
		contracts.EventTicketChangeLinked, "case.replied"} {
		if !slices.Contains(declared, kind) {
			t.Errorf("no item of event_kinds in %s has the kind %q", eventExample, kind)
		}
		if !used[kind] {
			t.Errorf("no valid fixture has the kind %q", kind)
		}
	}
	for got, want := range map[string]string{
		contracts.EventChangeReviewCommented: "change.review_commented",
		contracts.EventChangeAccepted:        "change.accepted",
		contracts.EventChangeClosed:          "change.closed",
		contracts.EventChangeHandedOver:      "change.handed_over",
		contracts.EventChangeChecksRunning:   "change.checks_running",
		contracts.EventChangeChecksPassed:    "change.checks_passed",
		contracts.EventTicketChangeLinked:    "ticket.change_linked",
	} {
		if got != want {
			t.Errorf("a kind constant is %q, want %q", got, want)
		}
	}
}

// TestAWorkItemEventHasExactlyOneSubject pins that the schema accepts an event of a kind
// that the contract does not use with a change_request_id and its target, with a
// change_ref, with a work_item_id, or with a collection_ref, and refuses an event with none
// of them, with two, or with a target and no change_request_id.
func TestAWorkItemEventHasExactlyOneSubject(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	target := map[string]any{"collection": "R_1001"}
	changeRef := map[string]any{"collection": "R_1001", "ref": "34"}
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
		{"a change_ref", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["change_ref"] = changeRef
		}, true},
		{"a change_ref and a change_request_id with a target", func(d map[string]any) { d["change_ref"] = changeRef }, false},
		{"a change_ref and a change_request_id with no target", func(d map[string]any) {
			delete(d, "target")
			d["change_ref"] = changeRef
		}, false},
		{"a change_ref and a work_item_id", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["change_ref"] = changeRef
			d["work_item_id"] = "wi_8Kq2mZ4vX1"
		}, false},
		{"a change_ref and a collection_ref", func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["change_ref"] = changeRef
			d["collection_ref"] = "R_1001"
		}, false},
		{"a change_ref and a target with no change_request_id", func(d map[string]any) {
			delete(d, "change_request_id")
			d["change_ref"] = changeRef
		}, false},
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
// collection_ref and no other subject, that the kinds that take a change request have a
// change_request_id with a target, or a change_ref, and no other subject, that
// ticket.change_linked has a work_item_id and no other subject, and that a kind that the
// contract does not use may have any one of the four.
func TestTheKindsOfTheContractHaveTheirSubject(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	subjects := map[string]func(d map[string]any){
		"change_request_id": func(d map[string]any) {},
		"change_ref": func(d map[string]any) {
			delete(d, "change_request_id")
			delete(d, "target")
			d["change_ref"] = map[string]any{"collection": "R_1001", "ref": "34"}
		},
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
	change := []string{"change_request_id", "change_ref"}
	for kind, allowed := range map[string][]string{
		contracts.EventChangeConflicted:      change,
		contracts.EventChangeOutOfDate:       change,
		contracts.EventChangeChecksFailed:    change,
		contracts.EventChangeReviewCommented: change,
		contracts.EventChangeAccepted:        change,
		contracts.EventChangeClosed:          change,
		contracts.EventChangeHandedOver:      change,
		contracts.EventChangeChecksRunning:   change,
		contracts.EventChangeChecksPassed:    change,
		contracts.EventChangeBaseFailed:      {"collection_ref"},
		contracts.EventTicketChangeLinked:    {"work_item_id"},
		"case.replied":                       {"change_request_id", "change_ref", "work_item_id", "collection_ref"},
		"change.review_commented_elsewhere":  {"change_request_id", "change_ref", "work_item_id", "collection_ref"},
		"changes.conflicted":                 {"change_request_id", "change_ref", "work_item_id", "collection_ref"},
	} {
		for name, set := range subjects {
			b := changeDoc(t, eventPlain, false, func(d map[string]any) {
				d["kind"] = kind
				if kind == contracts.EventChangeReviewCommented {
					d["comment"] = comment
				}
				if kind == contracts.EventChangeAccepted {
					d["state"] = "open"
				}
				if kind == contracts.EventChangeChecksPassed {
					d["checks"] = []any{map[string]any{"name": "test", "state": "passed"}}
				}
				if kind == contracts.EventTicketChangeLinked {
					d["key"] = linkKey("https://code.example.com/acme/shop/pull/34")
					d["url"] = "https://code.example.com/acme/shop/pull/34"
				}
				set(d)
			})
			want := slices.Contains(allowed, name)
			if err := validate(schema, b); (err == nil) != want {
				t.Errorf("%s with %s: %v, want accepted %v", kind, name, err, want)
			}
		}
	}
}

// TestTheStateOfTheNewKinds pins that change.accepted has the state open alone, and that
// change.closed, change.handed_over and change.checks_running have both states.
func TestTheStateOfTheNewKinds(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	for _, c := range []struct {
		fixture string
		kind    string
		cleared bool
	}{
		{"fixtures/adapter/work-item-events/change-accepted.json", contracts.EventChangeAccepted, false},
		{"fixtures/adapter/work-item-events/change-closed.json", contracts.EventChangeClosed, true},
		{"fixtures/adapter/work-item-events/change-handed-over.json", contracts.EventChangeHandedOver, true},
		{"fixtures/adapter/work-item-events/change-checks-running.json", contracts.EventChangeChecksRunning, true},
		{"fixtures/adapter/work-item-events/change-checks-running-change-request-id.json", contracts.EventChangeChecksRunning, true},
	} {
		for _, state := range []string{"open", "cleared"} {
			b := changeDoc(t, c.fixture, false, set("state", state))
			want := state == "open" || c.cleared
			if err := validate(schema, b); (err == nil) != want {
				t.Errorf("%s, %s: %v, want accepted %v", c.kind, state, err, want)
			}
		}
		b := changeDoc(t, c.fixture, false, func(d map[string]any) {})
		if got := workItemEventKind(t, b); got != c.kind {
			t.Errorf("%s has the kind %q, want %q", c.fixture, got, c.kind)
		}
	}
}

// TestAChangeRefHasItsLimits pins the members of a change_ref: a collection and a ref,
// both required, the ref of 1 to 200 characters by the rule of the ref of a change
// address, and no other member that the schema defines.
func TestAChangeRefHasItsLimits(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	const fixture = "fixtures/adapter/work-item-events/change-closed.json"
	in := func(member string, v any) func(d map[string]any) {
		return func(d map[string]any) { d["change_ref"].(map[string]any)[member] = v }
	}
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"a collection and a ref", func(d map[string]any) {}, true},
		{"no collection", func(d map[string]any) { delete(d["change_ref"].(map[string]any), "collection") }, false},
		{"no ref", func(d map[string]any) { delete(d["change_ref"].(map[string]any), "ref") }, false},
		{"an empty ref", in("ref", ""), false},
		{"a ref of 200 characters", in("ref", strings.Repeat("r", 200)), true},
		{"a ref of 201 characters", in("ref", strings.Repeat("r", 201)), false},
		{"a ref with a NUL", in("ref", "a\u0000b"), false},
		{"a ref that is a number", in("ref", 34), false},
		{"an empty collection", in("collection", ""), false},
		{"a collection that is a number", in("collection", 1001), false},
		{"a change_ref that is a string", set("change_ref", "34"), false},
		{"a change_ref that is null", set("change_ref", nil), false},
	} {
		b := changeDoc(t, fixture, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheMustUnderstandOfAWorkItemEventTakesTheChangeRef pins that the must_understand of
// an event may list the members of a change_ref, of failed_checks and of checks, and refuses a
// member of any of them that the schema does not define.
func TestTheMustUnderstandOfAWorkItemEventTakesTheChangeRef(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	for _, c := range []struct {
		pointers []string
		ok       bool
	}{
		{[]string{"/change_ref"}, true},
		{[]string{"/change_ref/collection", "/change_ref/ref"}, true},
		{[]string{"/work_item_id"}, true},
		{[]string{"/change_ref/extra"}, false},
		{[]string{"/change_ref/"}, false},
		{[]string{"/url"}, true},
		{[]string{"/comment/extra"}, false},
		{[]string{"/failed_checks", "/failed_checks/0", "/failed_checks/0/name", "/failed_checks/4/log"}, true},
		{[]string{"/failed_checks/0/extra"}, false},
		{[]string{"/checks", "/checks/0", "/checks/0/name", "/checks/999/state"}, true},
		{[]string{"/checks/0/extra"}, false},
	} {
		b := changeDoc(t, "fixtures/adapter/work-item-events/change-closed.json", false, func(d map[string]any) {
			d["must_understand"] = c.pointers
		})
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%v: %v, want accepted %v", c.pointers, err, c.ok)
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

// TestOnlyAnOpenChecksFailedEventHasFailedChecks pins that failed_checks is present only
// for the kind change.checks_failed with the state open, that the event is valid without
// it, and the limits of the list and of its items.
func TestOnlyAnOpenChecksFailedEventHasFailedChecks(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	checks := func(n int) []any {
		return repeat(n, func(i int) any { return map[string]any{"name": fmt.Sprintf("test %d", i)} })
	}
	one := func(name, log string) []any { return []any{map[string]any{"name": name, "log": log}} }
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"the kind, open", func(d map[string]any) {}, true},
		{"the kind, open, with no list", func(d map[string]any) { delete(d, "failed_checks") }, true},
		{"the kind, cleared", set("state", "cleared"), false},
		{"the kind, cleared, with no list", func(d map[string]any) { d["state"] = "cleared"; delete(d, "failed_checks") }, true},
		{"another kind", set("kind", contracts.EventChangeChecksRunning), false},
		{"a kind that the contract does not list", set("kind", "case.replied"), false},
		{"5 checks", set("failed_checks", checks(5)), true},
		{"6 checks", set("failed_checks", checks(6)), false},
		{"no check", set("failed_checks", []any{}), false},
		{"a name of 300 characters", set("failed_checks", one(strings.Repeat("é", 300), "")), true},
		{"a name of 301 characters", set("failed_checks", one(strings.Repeat("é", 301), "")), false},
		{"a log of 65536 characters", set("failed_checks", one("test", strings.Repeat("l", 65536))), true},
		{"a log of 65537 characters", set("failed_checks", one("test", strings.Repeat("l", 65537))), false},
	} {
		b := changeDoc(t, eventFailedChecks, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestExactlyAnOpenChecksPassedEventHasChecks pins that checks is present exactly for the
// kind change.checks_passed with the state open, and the limits of the list and of its items.
func TestExactlyAnOpenChecksPassedEventHasChecks(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	checks := func(n int) []any {
		return repeat(n, func(i int) any { return map[string]any{"name": fmt.Sprintf("test %d", i), "state": "passed"} })
	}
	one := func(name string) []any { return []any{map[string]any{"name": name, "state": "passed"}} }
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"the kind, open", func(d map[string]any) {}, true},
		{"the kind, open, with no list", func(d map[string]any) { delete(d, "checks") }, false},
		{"the kind, cleared", set("state", "cleared"), false},
		{"the kind, cleared, with no list", func(d map[string]any) { d["state"] = "cleared"; delete(d, "checks") }, true},
		{"another kind", set("kind", contracts.EventChangeChecksFailed), false},
		{"a kind that the contract does not list", set("kind", "case.replied"), false},
		{"1000 checks", set("checks", checks(1000)), true},
		{"1001 checks", set("checks", checks(1001)), false},
		{"no check", set("checks", []any{}), false},
		{"two checks with one name", set("checks", append(one("test"), one("test")...)), true},
		{"a check without a state", set("checks", []any{map[string]any{"name": "test"}}), false},
		{"a check with an unknown state", set("checks", []any{map[string]any{"name": "test", "state": "failed"}}), false},
		{"a name of 300 characters", set("checks", one(strings.Repeat("é", 300))), true},
		{"a name of 301 characters", set("checks", one(strings.Repeat("é", 301))), false},
	} {
		b := changeDoc(t, eventChecksPassed, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheChecksOfAnEventReadAndWriteBack pins that WorkItemEvent writes failed_checks and
// checks as it read them: an event without a list gets none, and a failed check without a log
// gets none.
func TestTheChecksOfAnEventReadAndWriteBack(t *testing.T) {
	for _, fixture := range []string{eventFailedChecks, "fixtures/adapter/work-item-events/change-checks-failed.json",
		eventChecksPassed, "fixtures/adapter/work-item-events/change-checks-passed-cleared.json"} {
		b := read(t, fixture)
		var event contracts.WorkItemEvent
		if err := json.Unmarshal(b, &event); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		var got, want map[string]any
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s is written as %s, want %s", fixture, out, b)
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
// 32 items, each with a kind of the form of a kind and a label of 1 to 100 characters on
// one line, each kind once.
func TestTheEventKindsOfASourceRoleHaveTheirLimits(t *testing.T) {
	schema := compile(t, "description.schema.json")
	item := func(kind, label any) map[string]any { return map[string]any{"kind": kind, "label": label} }
	items := func(n int) []any {
		return repeat(n, func(i int) any { return item(fmt.Sprintf("case.kind_%d", i), fmt.Sprintf("When kind %d happens", i)) })
	}
	one := func(label any) []any { return []any{item("case.replied", label)} }
	for _, c := range []struct {
		name   string
		kinds  any
		ok     bool
		reader bool // the reader refuses it too: a kind twice
	}{
		{"one item", one("When a customer replies"), true, false},
		{"32 items", items(32), true, false},
		{"33 items", items(33), false, false},
		{"no item", []any{}, false, false},
		{"a kind twice, which only the reader refuses", []any{item("case.replied", "When a customer replies"), item("case.replied", "When a customer answers")}, true, true},
		{"a kind in upper case", []any{item("Case.replied", "When a customer replies")}, false, false},
		{"a kind with a hyphen", []any{item("case.re-plied", "When a customer replies")}, false, false},
		{"a kind that is not a string", []any{item(1, "When a customer replies")}, false, false},
		{"an item that is a string", []any{"case.replied"}, false, false},
		{"a list that is a string", "case.replied", false, false},
		{"a kind of 64 characters", []any{item(strings.Repeat("a", 64), "When a customer replies")}, true, false},
		{"a kind of 65 characters", []any{item(strings.Repeat("a", 65), "When a customer replies")}, false, false},
		{"an item without a label", []any{map[string]any{"kind": "case.replied"}}, false, false},
		{"an item without a kind", []any{map[string]any{"label": "When a customer replies"}}, false, false},
		{"a label of 100 characters", one(strings.Repeat("é", 100)), true, false},
		{"a label of 101 characters", one(strings.Repeat("é", 101)), false, false},
		{"an empty label", one(""), false, false},
		{"a label of spaces", one("   "), false, false},
		{"a label of no-break spaces", one("\u00a0\u00a0"), false, false},
		{"a label with a line feed", one("When a customer\nreplies"), false, false},
		{"a label with U+2028", one("When a customer\u2028replies"), false, false},
		{"a label with U+202E", one("When a customer \u202ereplies"), false, false},
		{"a label with U+200D", one("When a customer\u200dreplies"), true, false},
		{"a label that is a number", one(1), false, false},
		{"a label with markup, which is plain text", one("When <b>a</b> customer replies"), true, false},
		{"an item with a member that the schema does not define", []any{map[string]any{"kind": "case.replied", "label": "When a customer replies", "icon": "x"}}, true, false},
	} {
		doc := changeDoc(t, eventExample, false, func(d map[string]any) {
			d["roles"].(map[string]any)["source"].(map[string]any)["event_kinds"] = c.kinds
		})
		if err := validate(schema, doc); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
		if c.ok {
			if err := contracts.CheckDescription(doc); (err != nil) != c.reader {
				t.Errorf("%s: CheckDescription returns %v, want a refusal %v", c.name, err, c.reader)
			}
		}
	}
	// The items of the example have a kind once each and a label each.
	seen := map[string]bool{}
	for _, it := range exampleEventItems(t) {
		if seen[it.Kind] {
			t.Errorf("event_kinds of %s has the kind %q twice", path.Base(eventExample), it.Kind)
		}
		seen[it.Kind] = true
		if it.Label == "" {
			t.Errorf("the item of %q in %s has no label", it.Kind, path.Base(eventExample))
		}
	}
}

// TestCheckDescriptionRefusesTheLaterItemOfARepeatedKind pins the message for a kind that
// is in more than one item of event_kinds: it names the first item whose kind an earlier
// item has, and that earlier item, and it starts with the fix.
func TestCheckDescriptionRefusesTheLaterItemOfARepeatedKind(t *testing.T) {
	item := func(kind, label string) map[string]any { return map[string]any{"kind": kind, "label": label} }
	schema := compile(t, "description.schema.json")
	for _, c := range []struct {
		name  string
		items []any
		want  string
	}{
		{"item 2 repeats item 0", []any{item("case.replied", "When a customer replies"), item("case.reopened", "When a case reopens"), item("case.replied", "When a customer answers")},
			`Remove event_kinds[2] of the source role: its kind "case.replied" is also that of event_kinds[0], and each kind is in one item only.`},
		{"a kind three times", []any{item("case.replied", "When a customer replies"), item("case.replied", "When a customer answers"), item("case.replied", "When a customer writes")},
			`Remove event_kinds[1] of the source role: its kind "case.replied" is also that of event_kinds[0], and each kind is in one item only.`},
		{"two kinds, each twice", []any{item("case.a", "When a"), item("case.b", "When b"), item("case.b", "When b again"), item("case.a", "When a again")},
			`Remove event_kinds[2] of the source role: its kind "case.b" is also that of event_kinds[1], and each kind is in one item only.`},
		{"three different kinds", []any{item("case.a", "When a"), item("case.b", "When b"), item("case.c", "When c")}, ""},
	} {
		doc := changeDoc(t, eventExample, false, func(d map[string]any) {
			d["roles"].(map[string]any)["source"].(map[string]any)["event_kinds"] = c.items
		})
		if err := validate(schema, doc); err != nil {
			t.Errorf("%s: the schema refuses it, and the rule is the reader's alone: %v", c.name, err)
		}
		err := contracts.CheckDescription(doc)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != "" && (err == nil || err.Error() != c.want):
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}
