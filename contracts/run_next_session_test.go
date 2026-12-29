package contracts_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// fixture reads a JSON fixture of the run contract as a map, or fails the test.
func fixture(t *testing.T, name string) map[string]any {
	t.Helper()
	doc, err := contracts.RunDocument(path.Join("fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	m, ok := doc.(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object", name)
	}
	return m
}

// TestAnAnswerIsOneOfTwoShapes pins the check of the next-session answer: an answer
// for a next session and an end pass, and an answer with the members of both shapes,
// or with the members of one shape and the next of the other, fails.
func TestAnAnswerIsOneOfTwoShapes(t *testing.T) {
	schema := compileRun(t, runSchema("next-session-answer"))
	session := fixture(t, "next-session-answer/session.json")
	end := fixture(t, "next-session-answer/end.json")
	for name, doc := range map[string]map[string]any{"session": session, "end": end} {
		if err := schema.Validate(doc); err != nil {
			t.Errorf("the answer %s is refused: %v", name, err)
		}
	}
	both := maps.Clone(session)
	both["next"] = "end"
	other := maps.Clone(end)
	other["next"] = "session"
	merged := maps.Clone(session)
	maps.Copy(merged, end)
	for name, doc := range map[string]map[string]any{
		"the session members with next end":     both,
		"the end with next session":             other,
		"the session members with next as end":  merged,
		"the end with one session member":       {"next": "end", "type_settings": map[string]any{}},
		"the session shape with no next member": withoutKey(session, "next"),
	} {
		if schema.Validate(doc) == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

// entry returns the first entry of the change_requests of the next-session request m.
func entry(m map[string]any) map[string]any {
	return m["change_requests"].([]any)[0].(map[string]any)
}

// withoutKey returns a copy of m without key.
func withoutKey(m map[string]any, key string) map[string]any {
	c := maps.Clone(m)
	delete(c, key)
	return c
}

// TestAnInvalidNextSessionFixtureIsRefusedForOneDefectAlone pins that each invalid
// next-session fixture is refused for its defect alone: the same document with the
// defect repaired is accepted.
func TestAnInvalidNextSessionFixtureIsRefusedForOneDefectAlone(t *testing.T) {
	session := fixture(t, "next-session-answer/session.json")
	repairs := map[string]func(m map[string]any){
		"next-session-answer-end-with-workflow.json":  func(m map[string]any) { delete(m, "workflow") },
		"next-session-answer-end-with-process.json":   func(m map[string]any) { delete(m, "process") },
		"next-session-answer-process-stage-name.json": func(m map[string]any) { m["process"].(map[string]any)["stage"] = "st_8w3k0q9t2v" },
		"next-session-answer-started-by-run-without-process.json": func(m map[string]any) {
			m["started_by"].(map[string]any)["process"] = "pr_3h7d2n5r9s"
		},
		"next-session-answer-subject-without-id.json": func(m map[string]any) { m["subject"].(map[string]any)["id"] = "wi_8Kx2mQ4vT9" },
		"next-session-answer-both-shapes.json": func(m map[string]any) {
			for k := range m {
				if k != "next" {
					delete(m, k)
				}
			}
		},
		"next-session-answer-session-without-workflow.json":                  func(m map[string]any) { m["workflow"] = "review-implementation" },
		"next-session-answer-session-without-inputs.json":                    func(m map[string]any) { m["inputs"] = session["inputs"] },
		"next-session-answer-session-0.json":                                 func(m map[string]any) { m["session"] = json.Number("2") },
		"next-session-answer-base-held-string.json":                          func(m map[string]any) { m["base_held"] = true },
		"next-session-answer-base-held-null.json":                            func(m map[string]any) { m["base_held"] = false },
		"next-session-answer-end-with-base-held.json":                        func(m map[string]any) { delete(m, "base_held") },
		"next-session-answer-must-understand-base-hel.json":                  func(m map[string]any) { m["must_understand"] = []any{"/base_held"} },
		"next-session-answer-session-access-write.json":                      func(m map[string]any) { m["session_access"] = "read" },
		"next-session-answer-end-with-session-access.json":                   func(m map[string]any) { delete(m, "session_access") },
		"next-session-answer-time-limit-minutes-0.json":                      func(m map[string]any) { m["time_limit_minutes"] = json.Number("1") },
		"next-session-answer-time-limit-minutes-string.json":                 func(m map[string]any) { m["time_limit_minutes"] = json.Number("30") },
		"next-session-answer-time-limit-minutes-1441.json":                   func(m map[string]any) { m["time_limit_minutes"] = json.Number("1440") },
		"next-session-answer-model-provider-credential-name-upper-case.json": func(m map[string]any) { m["model_provider_credential_name"] = "example-provider-1" },
		"next-session-answer-inputs-without-version.json":                    func(m map[string]any) { m["inputs"] = session["inputs"] },
		"next-session-answer-next-unknown.json":                              func(m map[string]any) { m["next"] = "session" },
		"next-session-answer-without-next.json":                              func(m map[string]any) { m["next"] = "session" },
		"next-session-answer-model-choice-runtime-number.json":               func(m map[string]any) { m["model_choice"].(map[string]any)["runtime"] = "claude" },
		"next-session-answer-model-choice-runtime-upper-case.json":           func(m map[string]any) { m["model_choice"].(map[string]any)["runtime"] = "claude" },
		"next-session-answer-model-choice-runtime-effort-only.json": func(m map[string]any) {
			m["model_choice"].(map[string]any)["model"] = "example-large"
			m["model_choice"].(map[string]any)["provider_models"] = session["model_choice"].(map[string]any)["provider_models"]
		},
		"next-session-answer-model-choice-effort-without-model.json":    func(m map[string]any) { m["model_choice"] = session["model_choice"] },
		"next-session-request-session-minus-1.json":                     func(m map[string]any) { m["session"] = json.Number("1") },
		"next-session-request-session-0-with-state.json":                func(m map[string]any) { m["state"] = nil },
		"next-session-request-session-0-with-reason.json":               func(m map[string]any) { m["reason"] = nil },
		"next-session-request-session-1-without-state.json":             func(m map[string]any) { m["session"] = json.Number("0") },
		"next-session-request-base-rebased.json":                        func(m map[string]any) { m["base"] = "merged" },
		"next-session-request-draft-version-empty.json":                 func(m map[string]any) { m["draft_version"] = "0123456789abcdef" },
		"next-session-request-draft-version-257-characters.json":        func(m map[string]any) { m["draft_version"] = strings.Repeat("a", 256) },
		"next-session-request-draft-version-line-feed.json":             func(m map[string]any) { m["draft_version"] = "ab" },
		"next-session-request-base-version-empty.json":                  func(m map[string]any) { m["base_version"] = "0123456789abcdef" },
		"next-session-request-must-understand-draft.json":               func(m map[string]any) { m["must_understand"] = []any{"/draft_version"} },
		"next-session-request-session-string.json":                      func(m map[string]any) { m["session"] = json.Number("1") },
		"next-session-request-state-paused.json":                        func(m map[string]any) { m["state"] = "failed" },
		"next-session-request-state-unknown.json":                       func(m map[string]any) { m["state"] = "succeeded" },
		"next-session-request-without-reason.json":                      func(m map[string]any) { m["reason"] = nil },
		"next-session-request-reason-upper-case.json":                   func(m map[string]any) { m["reason"] = nil },
		"next-session-request-cancelled-without-reason.json":            func(m map[string]any) { m["reason"] = "stopped" },
		"next-session-request-reason-timeout-state-failed.json":         func(m map[string]any) { m["state"] = "cancelled" },
		"next-session-request-reason-interrupted-state-succeeded.json":  func(m map[string]any) { m["state"] = "cancelled" },
		"next-session-request-reason-gateway-lost-state-cancelled.json": func(m map[string]any) { m["state"] = "failed" },
		"next-session-request-without-session.json":                     func(m map[string]any) { m["session"] = json.Number("1") },
		"next-session-request-change-requests-empty.json":               func(m map[string]any) { delete(m, "change_requests") },
		"next-session-request-change-requests-17-entries.json": func(m map[string]any) {
			m["change_requests"] = m["change_requests"].([]any)[:16]
		},
		"next-session-request-change-requests-entry-without-name.json": func(m map[string]any) { entry(m)["name"] = "r-1001-34-5d41402a" },
		"next-session-request-change-requests-name-empty.json":         func(m map[string]any) { entry(m)["name"] = "r-1001-34-5d41402a" },
		"next-session-request-change-requests-name-65-characters.json": func(m map[string]any) { entry(m)["name"] = strings.Repeat("a", 64) },
		"next-session-request-change-requests-name-upper-case.json":    func(m map[string]any) { entry(m)["name"] = "r-1001-34-5d41402a" },
		"next-session-request-change-requests-name-slash.json":         func(m map[string]any) { entry(m)["name"] = "r-1001-34-5d41402a" },
		"next-session-request-change-requests-name-leading-hyphen.json": func(m map[string]any) {
			entry(m)["name"] = "r-1001-34-5d41402a"
		},
		"next-session-request-change-requests-base-rebased.json":            func(m map[string]any) { entry(m)["base"] = "merged" },
		"next-session-request-change-requests-draft-version-line-feed.json": func(m map[string]any) { entry(m)["draft_version"] = "ab" },
		"next-session-request-change-requests-base-version-empty.json":      func(m map[string]any) { entry(m)["base_version"] = "89abcdef" },
		"next-session-request-change-requests-entry-string.json": func(m map[string]any) {
			m["change_requests"] = []any{map[string]any{"name": "r-1001-34-5d41402a"}}
		},
		"next-session-request-must-understand-change-requests-names.json": func(m map[string]any) {
			m["must_understand"] = []any{"/change_requests/0/name"}
		},
		"next-session-refusal-unknown-code.json":               func(m map[string]any) { m["error"] = "run_ended" },
		"next-session-refusal-from-gateway.json":               func(m map[string]any) { m["from"] = "apiary" },
		"next-session-refusal-message-empty-without-from.json": func(m map[string]any) { delete(m, "message") },
	}
	n := 0
	for _, f := range runFiles(t, "fixtures/invalid") {
		name := path.Base(f)
		var schema string
		switch {
		case strings.HasPrefix(name, "next-session-answer-"):
			schema = "next-session-answer"
		case strings.HasPrefix(name, "next-session-request-"):
			schema = "next-session-request"
		case strings.HasPrefix(name, "next-session-refusal-"):
			schema = "next-session-refusal"
		default:
			continue
		}
		n++
		repair, ok := repairs[name]
		if !ok {
			t.Errorf("%s has no repair", name)
			continue
		}
		doc := fixture(t, "invalid/"+name)
		compiled := compileRun(t, runSchema(schema))
		if compiled.Validate(doc) == nil {
			t.Errorf("%s is accepted", name)
		}
		repair(doc)
		if err := compiled.Validate(doc); err != nil {
			t.Errorf("%s with its defect repaired is refused: %v", name, err)
		}
	}
	if n != len(repairs) {
		t.Errorf("fixtures/invalid has %d next-session documents, and the test repairs %d", n, len(repairs))
	}
}

// TestTheNextSessionTypesMarshalToTheirSchemas pins that [contracts.NextSessionRequest],
// [contracts.NextSessionAnswer] and [contracts.ModelChoice] marshal to documents that
// their schemas accept, that an answer with next end is written as {"next":"end"}
// alone, that an answer for a session writes type_settings only when it is set, and that
// each valid fixture reads into its Go type and is written back as the same JSON value.
func TestTheNextSessionTypesMarshalToTheirSchemas(t *testing.T) {
	reason, succeeded, cancelled := "timeout", "succeeded", "cancelled"
	inputs := json.RawMessage(`{"version":1}`)
	values := []struct {
		schema string
		v      any
		want   string
	}{
		{"next-session-request", contracts.NextSessionRequest{},
			`{"session":0,"state":null,"reason":null}`},
		{"next-session-request", contracts.NextSessionRequest{Base: contracts.NextSessionBaseMerged, BaseVersion: "89abcdef"},
			`{"session":0,"state":null,"reason":null,"base":"merged","base_version":"89abcdef"}`},
		{"next-session-request", contracts.NextSessionRequest{Session: 1, State: &succeeded},
			`{"session":1,"state":"succeeded","reason":null}`},
		{"next-session-request", contracts.NextSessionRequest{Session: 2, State: &cancelled, Reason: &reason,
			DraftVersion: "0123456789abcdef", Base: contracts.NextSessionBaseConflicted, BaseVersion: "89abcdef"},
			`{"session":2,"state":"cancelled","reason":"timeout","draft_version":"0123456789abcdef","base":"conflicted","base_version":"89abcdef"}`},
		{"next-session-request", contracts.NextSessionRequest{Session: 2, State: &succeeded, Base: contracts.NextSessionBaseCurrent},
			`{"session":2,"state":"succeeded","reason":null,"base":"current"}`},
		{"next-session-request", contracts.NextSessionRequest{Session: 2, State: &succeeded, ChangeRequests: []contracts.NextSessionChangeRequest{
			{Name: "r-1001-34-5d41402a", DraftVersion: "0123456789abcdef", Base: contracts.NextSessionBaseMerged, BaseVersion: "89abcdef"},
			{Name: "r-1001-35-7c6a180b"}}, MustUnderstand: []string{"/change_requests"}},
			`{"session":2,"state":"succeeded","reason":null,"change_requests":[{"name":"r-1001-34-5d41402a","draft_version":"0123456789abcdef","base":"merged","base_version":"89abcdef"},{"name":"r-1001-35-7c6a180b"}],"must_understand":["/change_requests"]}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd}, `{"next":"end"}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd, Workflow: "build", Session: 3},
			`{"next":"end"}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindSession, Session: 2,
			Workflow: "build", TimeLimitMinutes: 15, Inputs: inputs},
			`{"next":"session","session":2,"workflow":"build","time_limit_minutes":15,"inputs":{"version":1}}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindSession, Session: 2,
			Workflow: "build", TimeLimitMinutes: 15, TypeSettings: json.RawMessage(`{}`), Inputs: inputs},
			`{"next":"session","session":2,"workflow":"build","time_limit_minutes":15,"type_settings":{},"inputs":{"version":1}}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindSession, Session: 3,
			Workflow: "review", ModelProviderCredentialName: "example-provider-2", TimeLimitMinutes: 1440, Inputs: inputs,
			TypeSettings: json.RawMessage(`{"full_suite":true,"threshold":1.50}`),
			ModelChoice: &contracts.ModelChoice{Model: "example-large", Effort: "high",
				ProviderModels: []contracts.ProviderModel{{ID: "example-large", Effort: []string{"low", "high"}}},
				Tiers:          &contracts.Tiers{Thinking: &contracts.Tier{Model: "example-large"}}}},
			`{"next":"session","session":3,"workflow":"review","model_choice":{"model":"example-large","effort":"high",` +
				`"provider_models":[{"id":"example-large","effort":["low","high"]}],"tiers":{"thinking":"example-large"}},` +
				`"model_provider_credential_name":"example-provider-2","time_limit_minutes":1440,"type_settings":{"full_suite":true,"threshold":1.50},"inputs":{"version":1}}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindSession, Session: 2,
			Workflow: "build", TimeLimitMinutes: 15, Inputs: inputs, BaseHeld: true},
			`{"next":"session","session":2,"workflow":"build","time_limit_minutes":15,"inputs":{"version":1},"base_held":true}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd, BaseHeld: true}, `{"next":"end"}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd, SessionAccess: "read"}, `{"next":"end"}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindSession, Session: 2,
			Workflow: "build", TimeLimitMinutes: 15, Inputs: inputs,
			Process:   &contracts.RunProcess{ID: "pr_6t2m9k4v0q", Stage: "st_8w3k0q9t2v"},
			Subject:   &contracts.Subject{Kind: "work_item", ID: "wi_1"},
			Trigger:   contracts.TriggerEvent,
			StartedBy: &contracts.StartedBy{Event: "case.replied"}},
			`{"next":"session","session":2,"workflow":"build","time_limit_minutes":15,"inputs":{"version":1},` +
				`"process":{"id":"pr_6t2m9k4v0q","stage":"st_8w3k0q9t2v"},"subject":{"kind":"work_item","id":"wi_1"},` +
				`"trigger":"event","started_by":{"event":"case.replied"}}`},
		{"next-session-answer", contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd,
			Process: &contracts.RunProcess{ID: "pr_6t2m9k4v0q", Stage: "st_8w3k0q9t2v"}, Trigger: contracts.TriggerEvent}, `{"next":"end"}`},
		{"documents/model_choice", contracts.ModelChoice{}, `{}`},
		{"documents/model_choice", contracts.ModelChoice{Runtime: "codex"}, `{"runtime":"codex"}`},
		{"documents/model_choice", contracts.ModelChoice{Runtime: "codex", Model: "example-large",
			ProviderModels: []contracts.ProviderModel{{ID: "example-large"}}},
			`{"runtime":"codex","model":"example-large","provider_models":[{"id":"example-large"}]}`},
		{"documents/model_choice", contracts.ModelChoice{Model: "example-large",
			ProviderModels: []contracts.ProviderModel{{ID: "example-large"}}}, `{"model":"example-large","provider_models":[{"id":"example-large"}]}`},
	}
	for _, c := range values {
		b, err := json.Marshal(c.v)
		if err != nil {
			t.Errorf("%T: %v", c.v, err)
			continue
		}
		if string(b) != c.want {
			t.Errorf("%T marshals to %s, want %s", c.v, b, c.want)
		}
		if err := validate(compileRun(t, runSchema(c.schema)), b); err != nil {
			t.Errorf("%T marshals to %s, which %s refuses: %v", c.v, b, runSchema(c.schema), err)
		}
	}
	for name, v := range map[string]func() any{
		"next-session-request": func() any { return &contracts.NextSessionRequest{} },
		"next-session-answer":  func() any { return &contracts.NextSessionAnswer{} },
	} {
		for _, f := range runFiles(t, "fixtures/"+name) {
			b, err := fs.ReadFile(contracts.RunFS, f)
			if err != nil {
				t.Fatal(err)
			}
			x := v()
			if err := json.Unmarshal(b, x); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			out, err := json.Marshal(x)
			if err != nil {
				t.Fatal(err)
			}
			var want, back any
			if err := json.Unmarshal(b, &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(out, &back); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(back, want) {
				t.Errorf("%s is written back as %s", f, out)
			}
		}
	}
}

// TestAnAnswerWithNoShapeIsNotWritten pins that [contracts.NextSessionAnswer] returns an
// error, and writes nothing, for a Next that is neither "session" nor "end", the empty
// Next included, and for a session answer with no Inputs, which the schema refuses
// as null.
func TestAnAnswerWithNoShapeIsNotWritten(t *testing.T) {
	inputs := json.RawMessage(`{"version":1}`)
	for name, a := range map[string]contracts.NextSessionAnswer{
		"no Next":                  {Session: 2, Workflow: "build", TimeLimitMinutes: 60, Inputs: inputs},
		"an unknown Next":          {Next: "pause"},
		"a session without Inputs": {Next: contracts.NextSessionKindSession, Session: 2, Workflow: "build", TimeLimitMinutes: 60},
	} {
		if b, err := json.Marshal(a); err == nil {
			t.Errorf("%s is written as %s", name, b)
		}
	}
	if _, err := json.Marshal(contracts.NextSessionAnswer{Next: contracts.NextSessionKindEnd}); err != nil {
		t.Errorf("an end is refused: %v", err)
	}
}

// TestTheNextSessionStateAndReasonRules pins the rules of the request that
// dev.qory.session.exited sets and that do not depend on its exit_code: a cancelled
// session has a reason, timeout and interrupted are for a cancelled session only, and
// gateway_lost is for a failed session only. The rules that depend on the exit_code, a
// succeeded or failed session with no reason, are not in the schema, because the request
// has no exit_code: a failed session with the reason of a refused join is accepted.
func TestTheNextSessionStateAndReasonRules(t *testing.T) {
	schema := compileRun(t, runSchema("next-session-request"))
	str := func(s string) *string { return &s }
	for _, c := range []struct {
		state  string
		reason *string
		ok     bool
	}{
		{"cancelled", str("timeout"), true}, {"cancelled", str("interrupted"), true},
		{"cancelled", str("stopped"), true}, {"cancelled", nil, false},
		{"failed", str("timeout"), false}, {"succeeded", str("interrupted"), false},
		{"failed", str("gateway_lost"), true}, {"succeeded", str("gateway_lost"), false},
		{"cancelled", str("gateway_lost"), false},
		{"failed", str("image_user_root"), true}, {"failed", nil, true}, {"succeeded", nil, true},
	} {
		b, err := json.Marshal(contracts.NextSessionRequest{Session: 1, State: &c.state, Reason: c.reason})
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", b, err, c.ok)
		}
	}
}

// TestTheNextSessionRequestAtSessionZero pins that state and reason are null exactly when
// session is 0, that session 1 and up need a state, and that the three optional members
// accept 1 and 256 characters and the three values of base.
func TestTheNextSessionRequestAtSessionZero(t *testing.T) {
	schema := compileRun(t, runSchema("next-session-request"))
	for _, c := range []struct {
		doc string
		ok  bool
	}{
		{`{"session":0,"state":null,"reason":null}`, true},
		{`{"session":0,"state":"failed","reason":null}`, false},
		{`{"session":0,"state":null,"reason":"timeout"}`, false},
		{`{"session":0,"state":null}`, false},
		{`{"session":1,"state":null,"reason":null}`, false},
		{`{"session":1,"state":"succeeded","reason":null}`, true},
		{`{"session":-1,"state":null,"reason":null}`, false},
		{`{"session":2,"state":"succeeded","reason":null,"draft_version":"a"}`, true},
		{`{"session":2,"state":"succeeded","reason":null,"draft_version":"` + strings.Repeat("a", 256) + `"}`, true},
		{`{"session":2,"state":"succeeded","reason":null,"base_version":"` + strings.Repeat("a", 257) + `"}`, false},
		{`{"session":2,"state":"succeeded","reason":null,"base":"current"}`, true},
		{`{"session":2,"state":"succeeded","reason":null,"base":"merged"}`, true},
		{`{"session":2,"state":"succeeded","reason":null,"base":"conflicted"}`, true},
		{`{"session":2,"state":"succeeded","reason":null,"base":null}`, false},
		{`{"session":2,"state":"succeeded","reason":null,"must_understand":["/base","/base_version","/draft_version"]}`, true},
	} {
		if err := validate(schema, []byte(c.doc)); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.doc, err, c.ok)
		}
	}
}

// TestTheNextSessionRequestChangeRequests pins the rules of change_requests: 1 to 16
// entries, each an object with a name of 1 to 64 lower-case letters, digits and hyphens
// that does not start with a hyphen, and the optional members draft_version, base and
// base_version with the rules of the members of the request that have the same names; and
// that must_understand accepts /change_requests, an index and the four members of an entry,
// and refuses another member, a sign or a leading zero in the index. The schema leaves a
// name that two entries have to the reader.
func TestTheNextSessionRequestChangeRequests(t *testing.T) {
	schema := compileRun(t, runSchema("next-session-request"))
	head := `{"session":2,"state":"succeeded","reason":null,`
	entries := func(n int) string {
		var e []string
		for i := range n {
			e = append(e, fmt.Sprintf(`{"name":"folder-%d"}`, i))
		}
		return strings.Join(e, ",")
	}
	for _, c := range []struct {
		doc string
		ok  bool
	}{
		{head + `"change_requests":[{"name":"a"}]}`, true},
		{head + `"change_requests":[` + entries(16) + `]}`, true},
		{head + `"change_requests":[` + entries(17) + `]}`, false},
		{head + `"change_requests":[]}`, false},
		{head + `"change_requests":null}`, false},
		{head + `"change_requests":{}}`, false},
		{head + `"change_requests":["a"]}`, false},
		{head + `"change_requests":[{}]}`, false},
		{head + `"change_requests":[{"name":null}]}`, false},
		{head + `"change_requests":[{"name":7}]}`, false},
		{head + `"change_requests":[{"name":"` + strings.Repeat("a", 64) + `"}]}`, true},
		{head + `"change_requests":[{"name":"` + strings.Repeat("a", 65) + `"}]}`, false},
		{head + `"change_requests":[{"name":"7-up"}]}`, true},
		{head + `"change_requests":[{"name":"a-"}]}`, true},
		{head + `"change_requests":[{"name":"-a"}]}`, false},
		{head + `"change_requests":[{"name":"a b"}]}`, false},
		{head + `"change_requests":[{"name":"a_b"}]}`, false},
		{head + `"change_requests":[{"name":"a.b"}]}`, false},
		{head + `"change_requests":[{"name":"a\nb"}]}`, false},
		{head + `"change_requests":[{"name":"a\n"}]}`, false},
		{head + `"change_requests":[{"name":"\u00e4"}]}`, false},
		{head + `"change_requests":[{"name":"a","draft_version":"` + strings.Repeat("a", 256) + `"}]}`, true},
		{head + `"change_requests":[{"name":"a","draft_version":"` + strings.Repeat("a", 257) + `"}]}`, false},
		{head + `"change_requests":[{"name":"a","draft_version":""}]}`, false},
		{head + `"change_requests":[{"name":"a","draft_version":null}]}`, false},
		{head + `"change_requests":[{"name":"a","base_version":"` + strings.Repeat("a", 257) + `"}]}`, false},
		{head + `"change_requests":[{"name":"a","base":"current"}]}`, true},
		{head + `"change_requests":[{"name":"a","base":"merged","base_version":"89abcdef"}]}`, true},
		{head + `"change_requests":[{"name":"a","base":"conflicted"}]}`, true},
		{head + `"change_requests":[{"name":"a","base":null}]}`, false},
		{head + `"change_requests":[{"name":"a","base":"Merged"}]}`, false},
		{head + `"change_requests":[{"name":"a","extra":1}]}`, true},
		{`{"session":0,"state":null,"reason":null,"change_requests":[{"name":"a","base":"merged"}]}`, true},
		{head + `"change_requests":[{"name":"a"}],"must_understand":["/change_requests"]}`, true},
		{head + `"must_understand":["/change_requests/0"]}`, true},
		{head + `"must_understand":["/change_requests/16"]}`, true},
		{head + `"must_understand":["/change_requests/0/name","/change_requests/0/draft_version","/change_requests/0/base","/change_requests/0/base_version"]}`, true},
		{head + `"must_understand":["/change_requests/0/names"]}`, false},
		{head + `"must_understand":["/change_requests/0/"]}`, false},
		{head + `"must_understand":["/change_requests/-1"]}`, false},
		{head + `"must_understand":["/change_requests/01"]}`, false},
		{head + `"must_understand":["/change_requests/x"]}`, false},
		{head + `"must_understand":["/change_requests/"]}`, false},
		{head + `"must_understand":["/change_requests/0/base_held"]}`, false},
	} {
		if err := validate(schema, []byte(c.doc)); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.doc, err, c.ok)
		}
	}
	for _, p := range []string{"/change_requests", "/change_requests/0", "/change_requests/0/name", "/change_requests/0/draft_version", "/change_requests/0/base", "/change_requests/0/base_version"} {
		doc := []byte(`{"session":0,"state":null,"reason":null,"must_understand":["` + p + `"]}`)
		if err := contracts.CheckMustUnderstand(doc, contracts.NextSessionRequest{}); err != nil {
			t.Errorf("the Go type does not define %s: %v", p, err)
		}
	}
	for _, p := range []string{"/change_requests/0/names", "/change_requests/0/base_held"} {
		doc := []byte(`{"session":0,"state":null,"reason":null,"must_understand":["` + p + `"]}`)
		if err := contracts.CheckMustUnderstand(doc, contracts.NextSessionRequest{}); err == nil {
			t.Errorf("the Go type defines %s", p)
		}
	}
}

// TestTheDocumentsMembersOfTheSessions pins that the run documents of the step workflow
// contain time_limit_minutes, shared_run and type_settings and read them into
// [contracts.Documents], that false for shared_run is accepted and reads as the member
// left out, that type_settings takes any object, {} included, and refuses a value that is
// not an object, and that time_limit_minutes accepts 1, 14, 15 and 1440 and refuses 0,
// 1.5 and 1441, in the run documents and in the next-session answer.
func TestTheDocumentsMembersOfTheSessions(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	var d contracts.Documents
	b, err := fs.ReadFile(contracts.RunFS, "fixtures/documents/explore-shared-run.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if d.TimeLimitMinutes != 15 || !d.SharedRun || !strings.Contains(string(d.TypeSettings), `"full_suite": true`) {
		t.Errorf("explore-shared-run.json reads as time_limit_minutes %d, shared_run %v, type_settings %s", d.TimeLimitMinutes, d.SharedRun, d.TypeSettings)
	}
	answer := compileRun(t, runSchema("next-session-answer"))
	for _, limit := range []json.Number{"1", "14", "15", "1440", "0", "1441", "1.5"} {
		valid := limit != "0" && limit != "1441" && limit != "1.5"
		doc := fixture(t, "documents/explore-shared-run.json")
		doc["time_limit_minutes"] = limit
		if err := schema.Validate(doc); (err == nil) != valid {
			t.Errorf("the documents with time_limit_minutes %s: accepted %v, want %v: %v", limit, err == nil, valid, err)
		}
		next := fixture(t, "next-session-answer/session.json")
		next["time_limit_minutes"] = limit
		if err := answer.Validate(next); (err == nil) != valid {
			t.Errorf("the answer with time_limit_minutes %s: accepted %v, want %v: %v", limit, err == nil, valid, err)
		}
	}
	doc := fixture(t, "documents/explore-shared-run.json")
	doc["shared_run"] = false
	if err := schema.Validate(doc); err != nil {
		t.Errorf("shared_run false is refused: %v", err)
	}
	for name, settings := range map[string]any{"{}": map[string]any{}, "a member of any name": map[string]any{"extra": []any{1, "x"}}} {
		doc := fixture(t, "documents/explore-shared-run.json")
		doc["type_settings"] = settings
		if err := schema.Validate(doc); err != nil {
			t.Errorf("the documents with type_settings %s are refused: %v", name, err)
		}
	}
	for name, settings := range map[string]any{"a string": "true", "null": nil, "an array": []any{}, "a number": json.Number("1")} {
		doc := fixture(t, "documents/explore-shared-run.json")
		doc["type_settings"] = settings
		if schema.Validate(doc) == nil {
			t.Errorf("the documents with type_settings as %s are accepted", name)
		}
	}
	doc = fixture(t, "documents/explore-shared-run.json")
	delete(doc, "type_settings")
	if err := schema.Validate(doc); err != nil {
		t.Errorf("the documents without type_settings are refused: %v", err)
	}
	doc["full_suite"] = true
	if err := schema.Validate(doc); err != nil {
		t.Errorf("the documents with full_suite outside type_settings are refused, and a reader ignores it: %v", err)
	}
	closed, err := contracts.CompileRunClosed("documents.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Validate(doc); runRefusal(err) != "/ additionalProperties" {
		t.Errorf("the closed copy refuses the documents with full_suite outside type_settings for %q, want %q", runRefusal(err), "/ additionalProperties")
	}
	doc["must_understand"] = []any{"/full_suite"}
	if err := schema.Validate(doc); err == nil {
		t.Error("the documents that list /full_suite in must_understand are accepted")
	}
	if err := contracts.CheckMustUnderstand([]byte(`{"must_understand":["/full_suite"]}`), contracts.Documents{}); err == nil {
		t.Error("CheckMustUnderstand accepts /full_suite for the documents")
	}
	doc = fixture(t, "documents/explore-shared-run.json")
	doc["must_understand"] = []any{"/type_settings", "/type_settings/full_suite", "/type_settings/a/0/b"}
	if err := schema.Validate(doc); err != nil {
		t.Errorf("the documents that list pointers below type_settings in must_understand are refused: %v", err)
	}
	if err := contracts.CheckMustUnderstand([]byte(`{"must_understand":["/type_settings/a/0/b"]}`), contracts.Documents{}); err != nil {
		t.Errorf("CheckMustUnderstand refuses a pointer below type_settings: %v", err)
	}
	out, err := json.Marshal(contracts.Documents{})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"time_limit_minutes", "shared_run", "base_held", "type_settings"} {
		if strings.Contains(string(out), m) {
			t.Errorf("an empty Documents is written with %s: %s", m, out)
		}
	}
}

// TestTypeSettingsAreOptionalInAnAnswerAndFullSuiteOutsideIsUndefined pins that the
// next-session answer for a session accepts type_settings as {}, as an object with
// full_suite, and as an object with any other member, and accepts no type_settings; that
// it refuses type_settings that is not an object, and type_settings in the end shape;
// and that full_suite outside type_settings is an undefined member: the schema accepts
// it, the closed copy refuses it, and a must_understand that lists it is refused.
func TestTypeSettingsAreOptionalInAnAnswerAndFullSuiteOutsideIsUndefined(t *testing.T) {
	schema := compileRun(t, runSchema("next-session-answer"))
	closed, err := contracts.CompileRunClosed("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string]map[string]any{
		"no type_settings":              fixture(t, "next-session-answer/session-without-type-settings.json"),
		"type_settings {}":              fixture(t, "next-session-answer/session-type-settings-empty.json"),
		"type_settings with full_suite": fixture(t, "next-session-answer/session.json"),
	} {
		if err := schema.Validate(doc); err != nil {
			t.Errorf("the answer with %s is refused: %v", name, err)
		}
		if err := closed.Validate(doc); err != nil {
			t.Errorf("the closed copy refuses the answer with %s: %v", name, err)
		}
	}
	session := fixture(t, "next-session-answer/session.json")
	session["type_settings"] = map[string]any{"threshold": json.Number("2"), "full_suite": false}
	if err := schema.Validate(session); err != nil {
		t.Errorf("the answer with type_settings of two members is refused: %v", err)
	}
	for name, v := range map[string]any{"a string": "true", "null": nil, "an array": []any{}, "a boolean": true} {
		doc := fixture(t, "next-session-answer/session.json")
		doc["type_settings"] = v
		if schema.Validate(doc) == nil {
			t.Errorf("the answer with type_settings as %s is accepted", name)
		}
	}
	if schema.Validate(map[string]any{"next": "end", "type_settings": map[string]any{}}) == nil {
		t.Error("the end with type_settings is accepted")
	}
	for name, doc := range map[string]map[string]any{
		"the session with full_suite beside type_settings": func() map[string]any {
			d := fixture(t, "next-session-answer/session.json")
			d["full_suite"] = true
			return d
		}(),
		"the session with full_suite and no type_settings": func() map[string]any {
			d := fixture(t, "next-session-answer/session-without-type-settings.json")
			d["full_suite"] = true
			return d
		}(),
		"the end with full_suite": {"next": "end", "full_suite": true},
	} {
		if err := schema.Validate(doc); err != nil {
			t.Errorf("%s is refused, and a reader ignores full_suite: %v", name, err)
		}
		if closed.Validate(doc) == nil {
			t.Errorf("the closed copy accepts %s", name)
		}
		doc["must_understand"] = []any{"/full_suite"}
		if schema.Validate(doc) == nil {
			t.Errorf("%s, with /full_suite in must_understand, is accepted", name)
		}
	}
	if err := contracts.CheckMustUnderstand([]byte(`{"must_understand":["/full_suite"]}`), contracts.NextSessionAnswer{}); err == nil {
		t.Error("CheckMustUnderstand accepts /full_suite for the answer")
	}
	for _, p := range []string{"/type_settings", "/type_settings/full_suite", "/type_settings/a/0/b"} {
		doc := fixture(t, "next-session-answer/session.json")
		doc["must_understand"] = []any{p}
		if err := schema.Validate(doc); err != nil {
			t.Errorf("the answer that lists %s in must_understand is refused: %v", p, err)
		}
		if err := contracts.CheckMustUnderstand([]byte(`{"must_understand":["`+p+`"]}`), contracts.NextSessionAnswer{}); err != nil {
			t.Errorf("CheckMustUnderstand refuses %s for the answer: %v", p, err)
		}
	}
	raw, err := contracts.RunDocument("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	shape := raw.(map[string]any)["oneOf"].([]any)[0].(map[string]any)
	if slices.Contains(shape["required"].([]any), any("full_suite")) || slices.Contains(shape["required"].([]any), any("type_settings")) {
		t.Errorf("the session shape requires %v", shape["required"])
	}
	if _, ok := shape["properties"].(map[string]any)["full_suite"]; ok {
		t.Error("the session shape defines full_suite")
	}
	ref := shape["properties"].(map[string]any)["type_settings"].(map[string]any)["$ref"]
	if want := "https://qory.dev/contracts/run/v1/documents.schema.json#/$defs/type_settings"; ref != want {
		t.Errorf("type_settings of the answer refers to %v, want %s", ref, want)
	}
}

// TestTypeSettingsKeepTheirBytes pins that TypeSettings of [contracts.Documents] and of
// [contracts.NextSessionAnswer] is read and written with the bytes of the JSON member:
// no member is dropped, reordered or rewritten, such as 1.50 as 1.5.
func TestTypeSettingsKeepTheirBytes(t *testing.T) {
	const settings = `{"z":[1,{"a":null}],"threshold":1.50,"full_suite":true}`
	for name, v := range map[string]any{"documents": &contracts.Documents{}, "answer": &contracts.NextSessionAnswer{}} {
		in := `{"next":"session","type_settings":` + settings + `}`
		if err := json.Unmarshal([]byte(in), v); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if a, ok := v.(*contracts.NextSessionAnswer); ok {
			a.Session, a.Workflow, a.TimeLimitMinutes, a.Inputs = 2, "build", 15, json.RawMessage(`{"version":1}`)
		}
		out, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var members map[string]json.RawMessage
		if err := json.Unmarshal(out, &members); err != nil {
			t.Fatal(err)
		}
		if got := string(members["type_settings"]); got != settings {
			t.Errorf("the %s write type_settings as %s, want %s", name, got, settings)
		}
	}
}

// TestTheModelChoiceIsTheModelMembersOfRunSettings pins that model_choice has the
// members runtime, model, effort, provider_models and tiers of run_settings by
// reference, the same dependentRequired, and no required member, and that the
// next-session answer takes workflow, time_limit_minutes and inputs from
// documents.schema.json by reference.
func TestTheModelChoiceIsTheModelMembersOfRunSettings(t *testing.T) {
	doc, err := contracts.RunDocument("documents.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	defs := doc.(map[string]any)["$defs"].(map[string]any)
	settings := defs["run_settings"].(map[string]any)
	choice := defs["model_choice"].(map[string]any)
	props := choice["properties"].(map[string]any)
	if got := slices.Sorted(maps.Keys(props)); !slices.Equal(got, []string{"effort", "model", "provider_models", "runtime", "tiers"}) {
		t.Errorf("model_choice has the members %v", got)
	}
	for k, v := range props {
		if want := "#/$defs/run_settings/properties/" + k; v.(map[string]any)["$ref"] != want {
			t.Errorf("model_choice.%s refers to %v, want %s", k, v.(map[string]any)["$ref"], want)
		}
		if _, ok := settings["properties"].(map[string]any)[k]; !ok {
			t.Errorf("run_settings has no %s", k)
		}
	}
	if !reflect.DeepEqual(choice["dependentRequired"], settings["dependentRequired"]) {
		t.Errorf("model_choice has the dependentRequired %v, run_settings has %v", choice["dependentRequired"], settings["dependentRequired"])
	}
	if _, ok := choice["required"]; ok {
		t.Error("model_choice requires a member")
	}
	if _, ok := choice["additionalProperties"]; ok {
		t.Error("model_choice sets additionalProperties: a reader ignores a member it does not define")
	}
	if _, ok := settings["properties"].(map[string]any)["time_limit_minutes"]; ok {
		t.Error("run_settings has time_limit_minutes")
	}
	answer, err := contracts.RunDocument("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	branch := answer.(map[string]any)["oneOf"].([]any)[0].(map[string]any)["properties"].(map[string]any)
	for member, def := range map[string]string{"workflow": "workflow", "model_choice": "model_choice",
		"time_limit_minutes": "time_limit_minutes", "inputs": "inputs"} {
		if got, want := branch[member].(map[string]any)["$ref"], contracts.RunBase+"/documents.schema.json#/$defs/"+def; got != want {
			t.Errorf("%s of the next-session answer refers to %v, want %s", member, got, want)
		}
	}
}

// TestTheNextSessionSchemasNameTheLink pins that the description of each next-session
// schema says once that the request goes through Forager's link, and contains no path,
// method or status.
func TestTheNextSessionSchemasNameTheLink(t *testing.T) {
	sentences := map[string]string{
		"next-session-request": "qory sends the request through Forager's link, and the gateway forwards it to Qory Apiary. A container cannot send it.",
		"next-session-answer":  "It answers a request that qory sends through Forager's link, which the gateway forwards to Qory Apiary.",
	}
	for name, sentence := range sentences {
		doc, err := contracts.RunDocument(name + ".schema.json")
		if err != nil {
			t.Fatal(err)
		}
		d := doc.(map[string]any)["description"].(string)
		if strings.Count(d, sentence) != 1 {
			t.Errorf("%s has a description that states %q %d times", name, sentence, strings.Count(d, sentence))
		}
		for _, banned := range []string{"/v1/", "POST", "GET", "HTTP", "status", "200"} {
			if strings.Contains(d, banned) {
				t.Errorf("the description of %s contains %q", name, banned)
			}
		}
	}
}

// TestTheRuntimeOfAModelChoiceNamesTheCredentialRule pins that the descriptions of
// model_choice and of the model_provider_credential_name of the next-session answer say that, for a
// session with a runtime, the credential's API lists that runtime in runtimes when it
// has any.
func TestTheRuntimeOfAModelChoiceNamesTheCredentialRule(t *testing.T) {
	rule := "only for a credential of an API whose runtimes, when present, list that runtime and whose format that runtime sends"
	documents, err := contracts.RunDocument("documents.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	choice := documents.(map[string]any)["$defs"].(map[string]any)["model_choice"].(map[string]any)["description"].(string)
	answer, err := contracts.RunDocument("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	credential := answer.(map[string]any)["oneOf"].([]any)[0].(map[string]any)["properties"].(map[string]any)["model_provider_credential_name"].(map[string]any)["description"].(string)
	for name, d := range map[string]string{"model_choice": choice, "model_provider_credential_name": credential} {
		if !strings.Contains(d, rule) {
			t.Errorf("the description of %s does not contain %q", name, rule)
		}
	}
}

// TestAnAbsentModelProviderCredentialNameJoinsWithTheDefaultModelProviderCredential
// pins that the descriptions of model_choice and of the model_provider_credential_name
// of the next-session answer, the doc comments in run.go and the CHANGELOG say that a
// session without a model_provider_credential_name joins with the run's default model
// provider credential, with the active key of its group when it has a group, and that
// the model_provider_credential_name description says when Qory Apiary sets one. It pins
// too that none of them calls the local model provider credential the gateway's key or
// the gateway's configured key, or says that the session joins with "the group of the
// run's default" credential: a local default credential has no group.
func TestAnAbsentModelProviderCredentialNameJoinsWithTheDefaultModelProviderCredential(t *testing.T) {
	documents, err := contracts.RunDocument("documents.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	choice := documents.(map[string]any)["$defs"].(map[string]any)["model_choice"].(map[string]any)["description"].(string)
	answer, err := contracts.RunDocument("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	properties := answer.(map[string]any)["oneOf"].([]any)[0].(map[string]any)["properties"].(map[string]any)
	answerChoice := properties["model_choice"].(map[string]any)["description"].(string)
	credential := properties["model_provider_credential_name"].(map[string]any)["description"].(string)
	settings := documents.(map[string]any)["$defs"].(map[string]any)["run_settings"].(map[string]any)
	runSettings := settings["description"].(string)
	providerModels := settings["properties"].(map[string]any)["provider_models"].(map[string]any)["description"].(string)
	// prose returns the text of a Go or Markdown file without comment markers, backticks
	// and line breaks, so that a sentence matches however the file wraps it.
	prose := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			line = strings.TrimSpace(strings.TrimPrefix(line, "//"))
			lines = append(lines, line)
		}
		return strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(lines, " "), "`", "")), " ")
	}
	goDoc := prose("run.go")
	changelog := prose("../CHANGELOG.md")
	const group = "with the active key of its group when it has a group. Qory Apiary sets "
	const outside = " for every later session whose key is a credential of the run configuration other than the run's default model provider credential and the active key of its group."
	for name, c := range map[string]struct{ text, want string }{
		"model_choice of the documents":                 {choice, "joins with the run's default model provider credential (the active key of its group when it has a group), which that runtime must be able to use"},
		"model_choice of the documents (no provider)":   {choice, "or, without one, the key of the run's default model provider credential (the active key of its group when it has a group)"},
		"model_choice of the next-session answer":       {answerChoice, "or, without one, the key of the run's default model provider credential (the active key of its group when it has a group)"},
		"model_provider_credential_name of the answer":  {credential, "When absent, the session joins with the run's default model provider credential, " + group + "model_provider_credential_name" + outside},
		"ModelChoice of run.go":                         {goDoc, "joins with the run's default model provider credential (the active key of its group when it has a group), which that runtime must be able to use"},
		"ModelChoice of run.go (no provider)":           {goDoc, "or, without one, the key of the run's default model provider credential (the active key of its group when it has a group)"},
		"ModelProviderCredentialName of run.go":         {goDoc, "When empty, the session joins with the run's default model provider credential, " + group + "it" + outside},
		"the CHANGELOG, model_provider_credential_name": {changelog, "Without model_provider_credential_name, the session joins with the run's default model provider credential, " + group + "model_provider_credential_name" + outside},
		"run_settings of the documents":                 {runSettings, "With no provider chosen, model, effort, provider_models and tiers are absent: the run uses the run's default model provider credential, a local model provider credential when the run configuration has none, and the runtime's default model."},
		"provider_models of the documents":              {providerModels, "When provider_models is absent, the agents run on the provider of the run's default model provider credential,"},
		"RunSettings of run.go":                         {goDoc, "With no provider chosen, Model, Effort, ProviderModels and Tiers are empty: the run uses the run's default model provider credential, a local model provider credential when the run configuration has none, and the runtime's default model."},
		"ProviderModels of run.go":                      {goDoc, "When it is empty, the agents run on the provider of the run's default model provider credential,"},
		"the CHANGELOG, runtime without a provider":     {changelog, "the session runs on that runtime with the run's default model provider credential (the active key of its group when it has a group) and that runtime's default model"},
	} {
		if !strings.Contains(c.text, c.want) {
			t.Errorf("%s does not contain %q", name, c.want)
		}
	}
	for name, d := range map[string]string{"documents model_choice": choice, "answer model_choice": answerChoice, "model_provider_credential_name": credential, "run_settings": runSettings, "provider_models": providerModels, "run.go": goDoc, "the CHANGELOG": changelog} {
		for _, word := range []string{"configured key", "gateway's key", "group of the run's default", "uses the local model provider credential", "provider of the local model provider credential"} {
			if strings.Contains(d, word) {
				t.Errorf("%s says %q instead of the run's default model provider credential", name, word)
			}
		}
	}
}

// TestTheModelProviderCredentialNameIsAnyNameOfForagersRunConfiguration pins that the
// model_provider_credential_name of the next-session answer is a $ref to the credential_name of
// Forager's run-configuration.schema.json, that its description gives the form of a
// provider key's name and the grammar of a credential's name, and that the answer
// accepts the names of that grammar that do not end in a hyphen and a place, and
// refuses the others.
func TestTheModelProviderCredentialNameIsAnyNameOfForagersRunConfiguration(t *testing.T) {
	answer, err := contracts.RunDocument("next-session-answer.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	property := answer.(map[string]any)["oneOf"].([]any)[0].(map[string]any)["properties"].(map[string]any)["model_provider_credential_name"].(map[string]any)
	if got, want := property["$ref"], "https://qory.dev/contracts/forager/v1/run-configuration.schema.json#/$defs/credential_name"; got != want {
		t.Errorf("model_provider_credential_name refers to %v, want %s", got, want)
	}
	description := property["description"].(string)
	for _, sentence := range []string{
		"such as <the provider's public id>-<its place from 1>: example-provider-1.",
		"1 to 64 of a-z, 0-9, underscore, dot and dash, starting with a letter or a digit",
	} {
		if !strings.Contains(description, sentence) {
			t.Errorf("the description of model_provider_credential_name does not contain %q", sentence)
		}
	}
	schema := compileRun(t, runSchema("next-session-answer"))
	for name, ok := range map[string]bool{
		"key-a":                 true,
		"key":                   true,
		"0":                     true,
		"key.a_2":               true,
		strings.Repeat("a", 64): true,
		strings.Repeat("a", 65): false,
		"Key-a":                 false,
		"-key":                  false,
		"key a":                 false,
		"":                      false,
	} {
		m := fixture(t, "next-session-answer/session-runtime-with-model.json")
		m["model_provider_credential_name"] = name
		err := schema.Validate(m)
		if ok && err != nil {
			t.Errorf("the name %q is refused: %v", name, err)
		}
		if !ok && err == nil {
			t.Errorf("the name %q is accepted", name)
		}
	}
}

// TestEachNextSessionRefusalCodeHasAFixture pins that the documents under
// fixtures/next-session-refusal/ cover each code of error in
// next-session-refusal.schema.json, and no other code.
func TestEachNextSessionRefusalCodeHasAFixture(t *testing.T) {
	doc, err := contracts.RunDocument("next-session-refusal.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, c := range doc.(map[string]any)["properties"].(map[string]any)["error"].(map[string]any)["enum"].([]any) {
		codes = append(codes, c.(string))
	}
	var got []string
	for _, f := range runFiles(t, "fixtures/next-session-refusal") {
		got = append(got, fixture(t, strings.TrimPrefix(f, "fixtures/"))["error"].(string))
	}
	slices.Sort(codes)
	slices.Sort(got)
	if got = slices.Compact(got); !slices.Equal(got, codes) {
		t.Errorf("the refusal fixtures have the codes %v, want %v", got, codes)
	}
}

// TestBaseHeldIsOptionalInTheDocumentsAndInASessionAnswer pins that base_held is a boolean
// member of the run documents and of the next-session answer for a session: true and false
// are accepted, a string and null are refused, false reads as the member left out and is
// written without it, and the end answer has none. It pins too that /base_held is a pointer
// that must_understand accepts in both documents, in the schemas and in the Go types, and
// /base_hel is not.
func TestBaseHeldIsOptionalInTheDocumentsAndInASessionAnswer(t *testing.T) {
	documents := compileRun(t, runSchema("documents"))
	answer := compileRun(t, runSchema("next-session-answer"))
	for _, c := range []struct {
		name   string
		schema interface{ Validate(any) error }
		base   string
		value  any
		ok     bool
	}{
		{"the documents", documents, "documents/explore-shared-run.json", true, true},
		{"the documents", documents, "documents/explore-shared-run.json", false, true},
		{"the documents", documents, "documents/explore-shared-run.json", "true", false},
		{"the documents", documents, "documents/explore-shared-run.json", nil, false},
		{"the documents", documents, "documents/explore-shared-run.json", json.Number("1"), false},
		{"the answer", answer, "next-session-answer/session.json", true, true},
		{"the answer", answer, "next-session-answer/session.json", false, true},
		{"the answer", answer, "next-session-answer/session.json", "true", false},
		{"the answer", answer, "next-session-answer/session.json", nil, false},
		{"the answer", answer, "next-session-answer/session.json", json.Number("0"), false},
	} {
		doc := fixture(t, c.base)
		doc["base_held"] = c.value
		if err := c.schema.Validate(doc); (err == nil) != c.ok {
			t.Errorf("%s with base_held %v: accepted %v, want %v: %v", c.name, c.value, err == nil, c.ok, err)
		}
	}
	// The end has no base_held, whatever its value.
	for _, v := range []bool{true, false} {
		end := fixture(t, "next-session-answer/end.json")
		end["base_held"] = v
		if answer.Validate(end) == nil {
			t.Errorf("the end answer with base_held %v is accepted", v)
		}
	}

	// A false base_held reads as the member left out, and is written without it.
	var d contracts.Documents
	b, err := fs.ReadFile(contracts.RunFS, "fixtures/documents/shared-run-base-held.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if !d.BaseHeld {
		t.Error("shared-run-base-held.json reads with BaseHeld false")
	}
	var a contracts.NextSessionAnswer
	b, err = fs.ReadFile(contracts.RunFS, "fixtures/next-session-answer/session-base-held.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	if !a.BaseHeld {
		t.Error("session-base-held.json reads with BaseHeld false")
	}
	for name, doc := range map[string]string{"documents": "documents/explore-shared-run.json", "answer": "next-session-answer/session.json"} {
		m := fixture(t, doc)
		m["base_held"] = false
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var v any = &contracts.Documents{}
		if name == "answer" {
			v = &contracts.NextSessionAnswer{}
		}
		if err := json.Unmarshal(raw, v); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out), "base_held") {
			t.Errorf("the %s with base_held false are written as %s, with base_held", name, out)
		}
	}

	// must_understand takes /base_held in both documents and refuses /base_hel.
	for _, c := range []struct {
		name   string
		schema interface{ Validate(any) error }
		base   string
		goes   any
	}{
		{"the documents", documents, "documents/explore-shared-run.json", contracts.Documents{}},
		{"the answer", answer, "next-session-answer/session.json", contracts.NextSessionAnswer{}},
	} {
		for _, p := range []string{"/base_held", "/base_hel", "/base_held/x"} {
			ok := p == "/base_held"
			doc := fixture(t, c.base)
			doc["must_understand"] = []any{p}
			if err := c.schema.Validate(doc); (err == nil) != ok {
				t.Errorf("%s with %s in must_understand: accepted %v, want %v: %v", c.name, p, err == nil, ok, err)
			}
			err := contracts.CheckMustUnderstand([]byte(`{"must_understand":["`+p+`"]}`), c.goes)
			if (err == nil) != ok {
				t.Errorf("CheckMustUnderstand for %s with %s: %v, want accepted %v", c.name, p, err, ok)
			}
		}
	}
}

// TestUnfinishedHeldIsOptionalInTheDocuments pins that the run documents accept
// unfinished_held true, false and absent, that false is written as absent, and that
// must_understand accepts /unfinished_held.
func TestUnfinishedHeldIsOptionalInTheDocuments(t *testing.T) {
	schema := compileRun(t, runSchema("documents"))
	for _, c := range []struct {
		name  string
		value any
		want  bool
	}{
		{"true", true, true},
		{"false", false, false},
		{"absent", nil, false},
	} {
		doc := fixture(t, "documents/unfinished-held.json")
		doc["must_understand"] = []any{"/unfinished_held"}
		delete(doc, "unfinished_held")
		if c.value != nil {
			doc["unfinished_held"] = c.value
		}
		if err := schema.Validate(doc); err != nil {
			t.Errorf("unfinished_held %s is refused: %v", c.name, err)
		}
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := contracts.CheckMustUnderstand(raw, contracts.Documents{}); err != nil {
			t.Errorf("CheckMustUnderstand with unfinished_held %s: %v", c.name, err)
		}
		var d contracts.Documents
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		if d.UnfinishedHeld != c.want {
			t.Errorf("unfinished_held %s reads as %v, want %v", c.name, d.UnfinishedHeld, c.want)
		}
		out, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(out), `"unfinished_held":`); got != c.want {
			t.Errorf("unfinished_held %s is written as %s", c.name, out)
		}
	}
}
