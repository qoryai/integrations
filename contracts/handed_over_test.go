package contracts_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// TestAChangeRequestEntryWritesHandedOverAlways pins that a change_request entry has
// handed_over whether it is false or true, since the schema requires it, and that the
// entry that Change writes validates against the closed copy of changes.schema.json.
func TestAChangeRequestEntryWritesHandedOverAlways(t *testing.T) {
	closed, err := contracts.CompileClosed("changes.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, handed := range []bool{false, true} {
		feed := contracts.Changes{Version: contracts.Version, Revision: contracts.Revision, Cursor: "c_1", Changes: []contracts.Change{
			{Kind: contracts.ChangeRequest, ChangeRequestID: "av_7k2m9q4v1x8z3c5d", ChangeKind: "pull-request",
				Target: &contracts.Target{Collection: "R_1001"}, Title: "Show delivery dates", HandedOver: handed},
		}}
		b, err := json.Marshal(feed)
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Changes []map[string]any `json:"changes"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		if got, ok := out.Changes[0]["handed_over"]; !ok || got != handed {
			t.Errorf("an entry with HandedOver %v is written as %s, want handed_over %v", handed, b, handed)
		}
		if err := validate(closed, b); err != nil {
			t.Errorf("an entry with HandedOver %v: %v", handed, err)
		}
	}
	// The other kinds have no handed_over, whatever the field holds.
	b, err := json.Marshal(contracts.Change{Kind: contracts.ChangeSync, HandedOver: true})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["handed_over"]; ok {
		t.Errorf("a sync entry is written as %s, and has handed_over", b)
	}
}

// TestAnEntryWrittenAgainChangesOnlyHandedOverAndPrevious pins the fixture of an entry
// written again: it has the change_request_id, target, title, text and data of the entry
// before it, its handed_over is true where the entry before it had false, and its previous
// has the title of that entry and the newest address that the adapter reported for the
// change request.
func TestAnEntryWrittenAgainChangesOnlyHandedOverAndPrevious(t *testing.T) {
	var feed struct {
		Changes []map[string]any `json:"changes"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/changes/change-request-handed-over-written-again.json"), &feed); err != nil {
		t.Fatal(err)
	}
	if len(feed.Changes) != 2 {
		t.Fatalf("the fixture has %d entries, want 2", len(feed.Changes))
	}
	first, again := feed.Changes[0], feed.Changes[1]
	if first["handed_over"] != false || again["handed_over"] != true {
		t.Errorf("handed_over is %v then %v, want false then true", first["handed_over"], again["handed_over"])
	}
	if _, ok := first["previous"]; ok {
		t.Errorf("the first entry has a previous")
	}
	for _, member := range []string{"change_request_id", "target", "title", "text", "data"} {
		if !reflect.DeepEqual(first[member], again[member]) {
			t.Errorf("the entry written again has another %s than the entry before it", member)
		}
	}
	previous, ok := again["previous"].(map[string]any)
	if !ok {
		t.Fatalf("the entry written again has no previous")
	}
	if previous["title"] != first["title"] {
		t.Errorf("previous.title is %v, and the entry before it has the title %v", previous["title"], first["title"])
	}
	if address, ok := previous["address"].(map[string]any); !ok || address["url"] == nil {
		t.Errorf("previous has no address with a url")
	}
	for _, name := range []string{"pull-request-handed-over-updated", "pull-request-handed-over-kept"} {
		if err := validate(compile(t, "changes-submitted.schema.json"), read(t, "fixtures/adapter/changes-submitted/"+name+".json")); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
