package contracts_test

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// TestStartedByFollowsTheTrigger pins the rules of started_by in documents.schema.json:
// trigger event needs started_by with event, trigger process needs started_by with run
// and process, and started_by needs a trigger. The schema refuses no started_by with
// take_in or feedback, although Qory Apiary sets none there.
// A trigger that the contract does not list takes started_by with any member, and a
// member that the schema does not define is accepted, so a later start fits as a new
// value and a new member. A subject of another kind takes process and started_by.
func TestStartedByFollowsTheTrigger(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	const run, process = "0192f0c1-7d4e-7a2b-8c3d-4e5f6a7b8c9d", "pr_3h7d2n5r9s"
	for _, c := range []struct {
		name      string
		trigger   any
		startedBy any
		ok        bool
	}{
		{"event with event", "event", map[string]any{"event": "case.replied"}, true},
		{"event with event, run and process", "event", map[string]any{"event": "case.replied", "run": run, "process": process}, true},
		{"event with no started_by", "event", nil, false},
		{"event with only run and process", "event", map[string]any{"run": run, "process": process}, false},
		{"process with run and process", "process", map[string]any{"run": run, "process": process}, true},
		{"process with no started_by", "process", nil, false},
		{"process with only run", "process", map[string]any{"run": run}, false},
		{"take_in with no started_by", "take_in", nil, true},
		{"take_in with event is not refused", "take_in", map[string]any{"event": "case.replied"}, true},
		{"feedback with no started_by", "feedback", nil, true},
		{"feedback with event is not refused", "feedback", map[string]any{"event": "case.replied"}, true},
		{"member with no started_by", "member", nil, true},
		{"started_by with no trigger", nil, map[string]any{"event": "case.replied"}, false},
		{"a trigger not listed with a member not defined", "schedule", map[string]any{"schedule": "nightly"}, true},
		{"a trigger not listed with no started_by", "schedule", nil, true},
		{"a run that is not a UUID", "process", map[string]any{"run": "1001", "process": process}, false},
	} {
		doc := fixture(t, "documents/explore-write-place.json")
		delete(doc, "trigger")
		if c.trigger != nil {
			doc["trigger"] = c.trigger
		}
		if c.startedBy != nil {
			doc["started_by"] = c.startedBy
		}
		if err := schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	doc := fixture(t, "documents/started-by-event.json")
	doc["subject"] = map[string]any{"kind": "campaign", "id": "spring-sale"}
	if err := schema.Validate(doc); err != nil {
		t.Errorf("a subject of the kind campaign with process and started_by is refused: %v", err)
	}
}

// TestAProcessAndAStageHaveTheirIDs pins the ids of process: pr_ or st_ and 10 characters
// of 0-9 and a-z but i, l, o and u.
func TestAProcessAndAStageHaveTheirIDs(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	for _, c := range []struct {
		member, value string
		ok            bool
	}{
		{"id", "pr_0123456789", true},
		{"id", "pr_abcdefghjk", true},
		{"id", "pr_mnpqrstvwx", true},
		{"id", "pr_yz01234567", true},
		{"id", "pr_012345678", false},
		{"id", "pr_0123456789a", false},
		{"id", "pr_012345678i", false},
		{"id", "pr_012345678o", false},
		{"id", "pr_012345678u", false},
		{"id", "st_0123456789", false},
		{"stage", "st_0123456789", true},
		{"stage", "st_01234567l9", false},
		{"stage", "pr_0123456789", false},
		{"stage", "build", false},
	} {
		doc := fixture(t, "documents/explore-write-place.json")
		doc["process"].(map[string]any)[c.member] = c.value
		if err := schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("a process %s of %q: %v, want accepted %v", c.member, c.value, err, c.ok)
		}
	}
}

// TestTheProcessMembersReadIntoTheirGoTypes pins that the fixtures with process,
// started_by and write_place read into [contracts.Documents] with each member, that each
// fixture with write_place lists /write_place in must_understand, and that the trigger
// constants have the values that the schema lists.
func TestTheProcessMembersReadIntoTheirGoTypes(t *testing.T) {
	places := 0
	for _, f := range runFiles(t, "fixtures/documents") {
		doc := fixture(t, strings.TrimPrefix(f, "fixtures/"))
		if doc["write_place"] == nil {
			continue
		}
		places++
		if list, _ := doc["must_understand"].([]any); !slices.Contains(list, any("/write_place")) {
			t.Errorf("%s has write_place and its must_understand does not list /write_place", f)
		}
	}
	if places < 4 {
		t.Errorf("fixtures/documents has %d documents with write_place, want 4 or more", places)
	}
	for got, want := range map[string]string{
		contracts.TriggerTakeIn:        "take_in",
		contracts.TriggerEvent:         "event",
		contracts.TriggerFeedback:      "feedback",
		contracts.TriggerProcess:       "process",
		contracts.TriggerMember:        "member",
		contracts.TriggerApplication:   "application",
		contracts.ChangeRequestGrouped: "grouped",
	} {
		if got != want {
			t.Errorf("a constant is %q, want %q", got, want)
		}
	}
	read := func(name string) contracts.Documents {
		b, err := fs.ReadFile(contracts.RunFS, "fixtures/documents/"+name)
		if err != nil {
			t.Fatal(err)
		}
		var d contracts.Documents
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return d
	}
	d := read("started-by-process.json")
	if d.Trigger != contracts.TriggerProcess || d.Process == nil || d.Process.ID != "pr_6t2m9k4v0q" || d.Process.Stage != "st_8w3k0q9t2v" ||
		d.StartedBy == nil || d.StartedBy.Run != "0192f0c1-7d4e-7a2b-8c3d-4e5f6a7b8c9d" || d.StartedBy.Process != "pr_3h7d2n5r9s" || d.StartedBy.Event != "" {
		t.Errorf("started-by-process.json reads as trigger %q, process %+v and started_by %+v", d.Trigger, d.Process, d.StartedBy)
	}
	d = read("explore-write-place.json")
	if d.Access != "read" || d.WritePlace == nil || *d.WritePlace != (contracts.WritePlace{Collection: "R_1001", Kind: "work_branch", Ref: "qory/wi_8Kx2mQ4vT9"}) {
		t.Errorf("explore-write-place.json reads as access %q and write_place %+v", d.Access, d.WritePlace)
	}
	d = read("change-requests-grouped.json")
	if len(d.ChangeRequests) != 2 || d.ChangeRequests[0].Ref != "" || d.ChangeRequests[0].Why != contracts.ChangeRequestGrouped {
		t.Errorf("change-requests-grouped.json reads as change_requests %+v", d.ChangeRequests)
	}
}

// TestCheckKeepsThePlacesOfChangeRequestsApart pins the rules of Documents.Check for an
// item of change_requests with no ref: it may not have the collection and write_path of
// another item, with or without a ref. Items with a ref keep the rule on collection and
// ref, and two items with a ref may share a write_path. It also pins that Check accepts a
// write_place in a collection other than that of target.
func TestCheckKeepsThePlacesOfChangeRequestsApart(t *testing.T) {
	item := func(collection, ref, writePath string) contracts.RunChangeRequest {
		return contracts.RunChangeRequest{Collection: collection, Ref: ref, WritePath: writePath, Why: contracts.ChangeRequestGrouped}
	}
	for _, c := range []struct {
		name  string
		items []contracts.RunChangeRequest
		want  string
	}{
		{"one item with no ref", []contracts.RunChangeRequest{item("R_1", "", "qory/wi_2")}, ""},
		{"two items with no ref and other paths", []contracts.RunChangeRequest{item("R_1", "", "qory/wi_2"), item("R_1", "", "qory/wi_3")}, ""},
		{"the same path in another collection", []contracts.RunChangeRequest{item("R_1", "", "qory/wi_2"), item("R_2", "", "qory/wi_2")}, ""},
		{"two items with no ref and the same path", []contracts.RunChangeRequest{item("R_1", "", "qory/wi_2"), item("R_1", "", "qory/wi_2")},
			`List each place of change_requests once: collection "R_1" and write_path "qory/wi_2" appear twice.`},
		{"an item with no ref after one with a ref and the same path", []contracts.RunChangeRequest{item("R_1", "#1", "shop-1"), item("R_1", "", "shop-1")},
			`List each place of change_requests once: collection "R_1" and write_path "shop-1" appear twice.`},
		{"an item with no ref before one with a ref and the same path", []contracts.RunChangeRequest{item("R_1", "", "shop-1"), item("R_1", "#1", "shop-1")},
			`List each place of change_requests once: collection "R_1" and write_path "shop-1" appear twice.`},
		{"two items with refs and the same path", []contracts.RunChangeRequest{item("R_1", "#1", "shop-1"), item("R_1", "#2", "shop-1")}, ""},
		{"two items with the same ref", []contracts.RunChangeRequest{item("R_1", "#1", "shop-1"), item("R_1", "#1", "shop-2")},
			`List each change request once: collection "R_1" and ref "#1" appear twice.`},
	} {
		got := ""
		if err := (contracts.Documents{ChangeRequests: c.items}).Check(); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: Check returns %q, want %q", c.name, got, c.want)
		}
	}
	target := &contracts.Target{Collection: "R_1"}
	for _, c := range []struct {
		name string
		d    contracts.Documents
		want string
	}{
		{"the collection of target", contracts.Documents{Target: target, WritePlace: &contracts.WritePlace{Collection: "R_1", Kind: "work_branch", Ref: "qory/wi_1"}}, ""},
		{"another collection", contracts.Documents{Target: target, WritePlace: &contracts.WritePlace{Collection: "R_2", Kind: "work_branch", Ref: "qory/wi_1"}}, ""},
		{"no target", contracts.Documents{WritePlace: &contracts.WritePlace{Collection: "R_2", Kind: "work_branch", Ref: "qory/wi_1"}}, ""},
	} {
		got := ""
		if err := c.d.Check(); err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: Check returns %q, want %q", c.name, got, c.want)
		}
	}
}
