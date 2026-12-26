package contracts_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// TestAVerificationReadsAndWritesBack pins that Change writes the verification of a
// change_request entry as it read it: an entry without one gets none, and look_at stays
// absent, empty or filled.
func TestAVerificationReadsAndWritesBack(t *testing.T) {
	closed := compileClosed(t, "changes.schema.json")
	for name, edit := range map[string]func(verification map[string]any){
		"look_at as the fixture has it": func(map[string]any) {},
		"look_at empty":                 func(v map[string]any) { v["look_at"] = []any{} },
		"look_at absent":                func(v map[string]any) { delete(v, "look_at") },
	} {
		var want map[string]any
		if err := json.Unmarshal(read(t, "fixtures/adapter/changes/change-request-verification-written-again.json"), &want); err != nil {
			t.Fatal(err)
		}
		entries := want["changes"].([]any)
		edit(entries[1].(map[string]any)["verification"].(map[string]any))
		b, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		var feed contracts.Changes
		if err := json.Unmarshal(b, &feed); err != nil {
			t.Fatal(err)
		}
		if feed.Changes[0].Verification != nil {
			t.Errorf("%s: an entry without verification is read as %+v", name, feed.Changes[0].Verification)
		}
		out, err := json.Marshal(feed)
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(closed, out); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		var got map[string]any
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: the feed is written as %s, want %s", name, out, b)
		}
	}
}

// TestANilProofIsWrittenAsAnEmptyList pins that a criterion with a nil Proof is written
// with proof as [], which the schema accepts, and not as null.
func TestANilProofIsWrittenAsAnEmptyList(t *testing.T) {
	b, err := json.Marshal(contracts.VerifiedCriterion{Text: "The page loads.", State: contracts.CriterionMet})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"text":"The page loads.","state":"met","proof":[]}`; string(b) != want {
		t.Errorf("the criterion is written as %s, want %s", b, want)
	}
}
