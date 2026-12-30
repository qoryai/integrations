package contracts_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
)

// seenEvent is the valid event of changes-seen.schema.json, and seenListing the valid
// part of a listing.
const (
	seenEvent   = "fixtures/adapter/changes-seen/code-host-event.json"
	seenListing = "fixtures/adapter/changes-seen/code-host-listing-empty.json"
)

// inSeenChange returns a change that sets one member of the first change.
func inSeenChange(member string, v any) func(d map[string]any) {
	return func(d map[string]any) { d["changes"].([]any)[0].(map[string]any)[member] = v }
}

// withSeenBody returns a change that sets body and body_format of the first change.
func withSeenBody(body, format any) func(d map[string]any) {
	return func(d map[string]any) {
		inSeenChange("body", body)(d)
		inSeenChange("body_format", format)(d)
	}
}

// seenChanges returns n changes, each with a different ref and address.
func seenChanges(n int) []any {
	return repeat(n, func(i int) any {
		return map[string]any{"ref": fmt.Sprint(i + 1), "url": fmt.Sprintf("https://code.example.com/acme/shop/pull/%d", i+1),
			"change_kind": "pull-request", "title": "Change " + fmt.Sprint(i+1), "links": []any{}, "urls": []any{}, "texts": []any{}}
	})
}

// TestAChangesSeenBodyHasItsLimits pins each bound of POST /v1/changes-seen: 1 to 100
// changes on an event and 0 to 100 on a listing part, and in each change the ref, the
// title, 0 to 32 links, 0 to 32 urls, and 0 to 64 texts of 1 to 300 characters, all of
// which are required, and an optional write_path and an optional base_ref, each of 1 to
// 255 characters, an optional author_name of 1 to 100, an optional created_at, and an
// optional body of up to 65536 with its body_format.
func TestAChangesSeenBodyHasItsLimits(t *testing.T) {
	schema := compile(t, "changes-seen.schema.json")
	httpsURL := func(i int) any { return fmt.Sprintf("https://tracker.example.com/browse/SHOP-%d", i+1) }
	for _, c := range []struct {
		name    string
		fixture string
		change  func(d map[string]any)
		ok      bool
	}{
		{"an event of one change", seenEvent, func(d map[string]any) {}, true},
		{"an event of 100 changes", seenEvent, set("changes", seenChanges(100)), true},
		{"an event of 101 changes", seenEvent, set("changes", seenChanges(101)), false},
		{"an event of no change", seenEvent, set("changes", []any{}), false},
		{"an event with no changes member", seenEvent, func(d map[string]any) { delete(d, "changes") }, false},
		{"a listing part of no change", seenListing, func(d map[string]any) {}, true},
		{"a listing part of 100 changes", seenListing, set("changes", seenChanges(100)), true},
		{"a listing part of 101 changes", seenListing, set("changes", seenChanges(101)), false},
		{"changes that are an object", seenEvent, set("changes", map[string]any{}), false},
		{"no collection_ref", seenEvent, func(d map[string]any) { delete(d, "collection_ref") }, false},
		{"an empty collection_ref", seenEvent, set("collection_ref", ""), false},
		{"version 2", seenEvent, set("version", 2), false},
		{"a time with a fraction", seenEvent, set("time", "2026-12-08T09:00:00.5Z"), false},
		{"a time with an offset", seenEvent, set("time", "2026-12-08T09:00:00+01:00"), false},
		{"a ref of 200 characters", seenEvent, inSeenChange("ref", strings.Repeat("r", 200)), true},
		{"a ref of 201 characters", seenEvent, inSeenChange("ref", strings.Repeat("r", 201)), false},
		{"an empty ref", seenEvent, inSeenChange("ref", ""), false},
		{"a ref that is a number", seenEvent, inSeenChange("ref", 34), false},
		{"an http url", seenEvent, inSeenChange("url", "http://code.example.com/acme/shop/pull/34"), false},
		{"a url with user information", seenEvent, inSeenChange("url", "https://user@code.example.com/acme/shop/pull/34"), false},
		{"a kind with a hyphen", seenEvent, inSeenChange("change_kind", "bid-changes"), true},
		{"a kind in upper case", seenEvent, inSeenChange("change_kind", "Pull-Request"), false},
		{"a kind of 65 characters", seenEvent, inSeenChange("change_kind", strings.Repeat("a", 65)), false},
		{"an empty kind", seenEvent, inSeenChange("change_kind", ""), false},
		{"a title of 256 characters", seenEvent, inSeenChange("title", strings.Repeat("é", 256)), true},
		{"a title of 257 characters", seenEvent, inSeenChange("title", strings.Repeat("é", 257)), false},
		{"an empty title", seenEvent, inSeenChange("title", ""), false},
		{"a title of spaces", seenEvent, inSeenChange("title", "   "), false},
		{"a title with a line feed", seenEvent, inSeenChange("title", "Delivery date\non the order page"), false},
		{"32 links", seenEvent, inSeenChange("links", repeat(32, httpsURL)), true},
		{"33 links", seenEvent, inSeenChange("links", repeat(33, httpsURL)), false},
		{"no link", seenEvent, inSeenChange("links", []any{}), true},
		{"a link that is http", seenEvent, inSeenChange("links", []any{"http://tracker.example.com/browse/SHOP-12"}), false},
		{"links that are a string", seenEvent, inSeenChange("links", "https://tracker.example.com/browse/SHOP-12"), false},
		{"no links member", seenEvent, func(d map[string]any) { delete(d["changes"].([]any)[0].(map[string]any), "links") }, false},
		{"32 urls", seenEvent, inSeenChange("urls", repeat(32, httpsURL)), true},
		{"33 urls", seenEvent, inSeenChange("urls", repeat(33, httpsURL)), false},
		{"a url that is a mailto address", seenEvent, inSeenChange("urls", []any{"mailto:dana@example.com"}), false},
		{"no urls member", seenEvent, func(d map[string]any) { delete(d["changes"].([]any)[0].(map[string]any), "urls") }, false},
		{"64 texts", seenEvent, inSeenChange("texts", repeat(64, func(i int) any { return fmt.Sprintf("text %d", i) })), true},
		{"65 texts", seenEvent, inSeenChange("texts", repeat(65, func(i int) any { return fmt.Sprintf("text %d", i) })), false},
		{"no text", seenEvent, inSeenChange("texts", []any{}), true},
		{"a text of 300 characters", seenEvent, inSeenChange("texts", []any{strings.Repeat("é", 300)}), true},
		{"a text of 301 characters", seenEvent, inSeenChange("texts", []any{strings.Repeat("é", 301)}), false},
		{"an empty text", seenEvent, inSeenChange("texts", []any{""}), false},
		{"a text of one space", seenEvent, inSeenChange("texts", []any{" "}), true},
		{"a text with a NUL", seenEvent, inSeenChange("texts", []any{"a\u0000b"}), false},
		{"a text that is a number", seenEvent, inSeenChange("texts", []any{1}), false},
		{"the same text twice", seenEvent, inSeenChange("texts", []any{"Fix the total", "Fix the total"}), true},
		{"no texts member", seenEvent, func(d map[string]any) { delete(d["changes"].([]any)[0].(map[string]any), "texts") }, false},
		{"no write_path member", seenEvent, func(d map[string]any) {}, true},
		{"a write_path of a branch", seenEvent, inSeenChange("write_path", "shop-12-delivery-date"), true},
		{"a write_path of a branch with a slash and braces", seenEvent, inSeenChange("write_path", "feature/{shop-12}"), true},
		{"a write_path of one character", seenEvent, inSeenChange("write_path", "a"), true},
		{"a write_path of 255 characters", seenEvent, inSeenChange("write_path", strings.Repeat("é", 255)), true},
		{"a write_path of 256 characters", seenEvent, inSeenChange("write_path", strings.Repeat("é", 256)), false},
		{"an empty write_path", seenEvent, inSeenChange("write_path", ""), false},
		{"a write_path with a line feed", seenEvent, inSeenChange("write_path", "shop-12\ndelivery-date"), false},
		{"a write_path with a next line", seenEvent, inSeenChange("write_path", "shop-12\u0085delivery"), false},
		{"a write_path with a line separator", seenEvent, inSeenChange("write_path", "shop-12\u2028delivery"), false},
		{"a write_path with a paragraph separator", seenEvent, inSeenChange("write_path", "shop-12\u2029delivery"), false},
		{"a write_path with a trailing line feed", seenEvent, inSeenChange("write_path", "shop-12-delivery-date\n"), false},
		{"a write_path with a zero-width space", seenEvent, inSeenChange("write_path", "shop\u200b12"), false},
		{"a write_path with a zero-width joiner", seenEvent, inSeenChange("write_path", "shop\u200d12"), true},
		{"a write_path of spaces", seenEvent, inSeenChange("write_path", "   "), true},
		{"a write_path with a tab", seenEvent, inSeenChange("write_path", "shop-12\tdelivery-date"), false},
		{"a write_path with a NUL", seenEvent, inSeenChange("write_path", "shop\u0000-12"), false},
		{"a write_path with a DEL", seenEvent, inSeenChange("write_path", "shop\u007f-12"), false},
		{"a write_path that is null", seenEvent, inSeenChange("write_path", nil), false},
		{"a write_path that is a number", seenEvent, inSeenChange("write_path", 12), false},
		{"a base_ref of a branch", seenEvent, inSeenChange("base_ref", "main"), true},
		{"a base_ref of a branch with a slash and braces", seenEvent, inSeenChange("base_ref", "release/{2}"), true},
		{"a base_ref of one character", seenEvent, inSeenChange("base_ref", "a"), true},
		{"a base_ref of 255 characters", seenEvent, inSeenChange("base_ref", strings.Repeat("é", 255)), true},
		{"a base_ref of 256 characters", seenEvent, inSeenChange("base_ref", strings.Repeat("é", 256)), false},
		{"an empty base_ref", seenEvent, inSeenChange("base_ref", ""), false},
		{"a base_ref with a line feed", seenEvent, inSeenChange("base_ref", "release\n2"), false},
		{"a base_ref with a next line", seenEvent, inSeenChange("base_ref", "release\u00852"), false},
		{"a base_ref with a line separator", seenEvent, inSeenChange("base_ref", "release\u20282"), false},
		{"a base_ref with a paragraph separator", seenEvent, inSeenChange("base_ref", "release\u20292"), false},
		{"a base_ref with a trailing line feed", seenEvent, inSeenChange("base_ref", "release-2\n"), false},
		{"a base_ref with a zero-width space", seenEvent, inSeenChange("base_ref", "release\u200b2"), false},
		{"a base_ref with a zero-width joiner", seenEvent, inSeenChange("base_ref", "release\u200d2"), true},
		{"a base_ref of spaces", seenEvent, inSeenChange("base_ref", "   "), true},
		{"a base_ref with a tab", seenEvent, inSeenChange("base_ref", "release\t2"), false},
		{"a base_ref with a NUL", seenEvent, inSeenChange("base_ref", "release\u00002"), false},
		{"a base_ref with a DEL", seenEvent, inSeenChange("base_ref", "release\u007f2"), false},
		{"a base_ref that is null", seenEvent, inSeenChange("base_ref", nil), false},
		{"a base_ref that is a number", seenEvent, inSeenChange("base_ref", 2), false},
		{"a base_ref and a write_path", seenEvent, func(d map[string]any) {
			inSeenChange("write_path", "shop-12-delivery-date")(d)
			inSeenChange("base_ref", "main")(d)
		}, true},
		{"an author_name of 100 characters", seenEvent, inSeenChange("author_name", strings.Repeat("é", 100)), true},
		{"an author_name of 101 characters", seenEvent, inSeenChange("author_name", strings.Repeat("é", 101)), false},
		{"an author_name with markup, which is plain text", seenEvent, inSeenChange("author_name", "@dana [x](https://a.example)"), true},
		{"an empty author_name", seenEvent, inSeenChange("author_name", ""), false},
		{"an author_name of no-break spaces and a zero-width joiner", seenEvent, inSeenChange("author_name", "\u00a0\u200d"), false},
		{"an author_name with a line separator", seenEvent, inSeenChange("author_name", "Dana\u2028Example"), false},
		{"an author_name with a bidirectional override", seenEvent, inSeenChange("author_name", "Dana \u202eExample"), false},
		{"an author_name that is null", seenEvent, inSeenChange("author_name", nil), false},
		{"a created_at", seenEvent, inSeenChange("created_at", "2026-12-08T08:30:00Z"), true},
		{"a created_at with a fraction", seenEvent, inSeenChange("created_at", "2026-12-08T08:30:00.5Z"), false},
		{"an empty created_at", seenEvent, inSeenChange("created_at", ""), false},
		{"a created_at that is a number", seenEvent, inSeenChange("created_at", 1), false},
		{"a body of 65536 characters", seenEvent, withSeenBody(strings.Repeat("é", 65536), "markdown"), true},
		{"a body of 65537 characters", seenEvent, withSeenBody(strings.Repeat("é", 65537), "markdown"), false},
		{"an empty body", seenEvent, withSeenBody("", "text"), true},
		{"a body with a body_format that no reader knows", seenEvent, withSeenBody("Delivery date", "wiki"), true},
		{"an empty body without a body_format", seenEvent, inSeenChange("body", ""), false},
		{"a body_format without a body", seenEvent, inSeenChange("body_format", "text"), false},
		{"a body that is null", seenEvent, withSeenBody(nil, "text"), false},
		{"a body_format that is null", seenEvent, withSeenBody("Delivery date", nil), false},
		{"a listing on an event", seenEvent, set("listing", map[string]any{"id": "changes-1", "part": 1, "started_at": "2026-12-08T08:59:00Z", "complete": true}), true},
		{"a listing without complete", seenListing, func(d map[string]any) { delete(d["listing"].(map[string]any), "complete") }, false},
		{"a listing part 0", seenListing, func(d map[string]any) { d["listing"].(map[string]any)["part"] = 0 }, false},
	} {
		b := changeDoc(t, c.fixture, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
}

// TestTheMustUnderstandOfAChangesSeenBodyTakesItsMembers pins that must_understand may
// list each member that changes-seen.schema.json defines, and refuses a pointer to one it
// does not define.
func TestTheMustUnderstandOfAChangesSeenBodyTakesItsMembers(t *testing.T) {
	schema := compile(t, "changes-seen.schema.json")
	for _, c := range []struct {
		pointers []string
		ok       bool
	}{
		{[]string{"/changes", "/collection_ref", "/listing", "/time", "/version"}, true},
		{[]string{"/changes/0", "/changes/0/ref", "/changes/0/url", "/changes/0/change_kind", "/changes/0/title"}, true},
		{[]string{"/changes/0/links", "/changes/0/links/0", "/changes/0/urls", "/changes/0/urls/12", "/changes/0/texts", "/changes/0/texts/63"}, true},
		{[]string{"/listing/id", "/listing/part", "/listing/started_at", "/listing/complete"}, true},
		{[]string{"/changes/0/write_path", "/changes/99/write_path"}, true},
		{[]string{"/changes/0/write_path/0"}, false},
		{[]string{"/changes/0/write_paths"}, false},
		{[]string{"/changes/0/base_ref", "/changes/99/base_ref"}, true},
		{[]string{"/changes/0/base_ref/0"}, false},
		{[]string{"/changes/0/base_refs"}, false},
		{[]string{"/changes/01"}, false},
		{[]string{"/changes/0/author_name", "/changes/0/created_at", "/changes/0/body", "/changes/99/body_format"}, true},
		{[]string{"/changes/0/author"}, false},
		{[]string{"/changes/0/body/0"}, false},
		{[]string{"/changes/0/state"}, false},
		{[]string{"/items"}, false},
		{[]string{"/changes/"}, false},
	} {
		b := changeDoc(t, seenEvent, false, func(d map[string]any) { d["must_understand"] = c.pointers })
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%v: %v, want accepted %v", c.pointers, err, c.ok)
		}
	}
}

// TestAChangesSeenFixtureReadsIntoItsType pins that each valid fixture of changes-seen
// reads into contracts.ChangesSeen with no member left over, and writes back to a body that
// the schema accepts.
func TestAChangesSeenFixtureReadsIntoItsType(t *testing.T) {
	schema := compile(t, "changes-seen.schema.json")
	for _, f := range files(t, "fixtures/adapter/changes-seen") {
		var body contracts.ChangesSeen
		dec := json.NewDecoder(bytes.NewReader(read(t, f)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		out, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(schema, out); err != nil {
			t.Errorf("%s writes back to a body that the schema refuses: %v", f, err)
		}
	}
}

// TestASeenChangeReadsAndWritesItsBaseRef pins that the fixtures of changes-seen with a
// base_ref read it into SeenChange.BaseRef and write it back, that a change without one
// has an empty BaseRef and writes no base_ref member, and that the fixtures have both.
func TestASeenChangeReadsAndWritesItsBaseRef(t *testing.T) {
	with, without := 0, 0
	for _, f := range files(t, "fixtures/adapter/changes-seen") {
		var raw struct {
			Changes []map[string]json.RawMessage `json:"changes"`
		}
		if err := json.Unmarshal(read(t, f), &raw); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		var body contracts.ChangesSeen
		if err := json.Unmarshal(read(t, f), &body); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		var written struct {
			Changes []map[string]json.RawMessage `json:"changes"`
		}
		if err := json.Unmarshal(out, &written); err != nil {
			t.Fatal(err)
		}
		for i, c := range raw.Changes {
			want, has := c["base_ref"]
			if !has {
				without++
				if body.Changes[i].BaseRef != "" {
					t.Errorf("%s: change %d has BaseRef %q, want empty", f, i, body.Changes[i].BaseRef)
				}
				if _, ok := written.Changes[i]["base_ref"]; ok {
					t.Errorf("%s: change %d writes base_ref, want none", f, i)
				}
				continue
			}
			with++
			var v string
			if err := json.Unmarshal(want, &v); err != nil {
				t.Fatal(err)
			}
			if body.Changes[i].BaseRef != v {
				t.Errorf("%s: change %d has BaseRef %q, want %q", f, i, body.Changes[i].BaseRef, v)
			}
			if string(written.Changes[i]["base_ref"]) != string(want) {
				t.Errorf("%s: change %d writes base_ref %s, want %s", f, i, written.Changes[i]["base_ref"], want)
			}
		}
	}
	if with == 0 || without == 0 {
		t.Errorf("the fixtures have %d changes with base_ref and %d without, want 1 or more of each", with, without)
	}
}

// TestASeenChangeReadsAndWritesItsAuthorTimeAndBody pins that the fixtures of changes-seen
// with an author_name, a created_at, a body and a body_format read them into SeenChange and
// write them back, that a change without one has an empty field and writes no such member,
// and that the fixtures have both.
func TestASeenChangeReadsAndWritesItsAuthorTimeAndBody(t *testing.T) {
	fields := map[string]func(contracts.SeenChange) string{
		"author_name": func(c contracts.SeenChange) string { return c.AuthorName },
		"created_at":  func(c contracts.SeenChange) string { return c.CreatedAt },
		"body":        func(c contracts.SeenChange) string { return c.Body },
		"body_format": func(c contracts.SeenChange) string { return c.BodyFormat },
	}
	with, without := map[string]int{}, map[string]int{}
	for _, f := range files(t, "fixtures/adapter/changes-seen") {
		var raw, written struct {
			Changes []map[string]any `json:"changes"`
		}
		if err := json.Unmarshal(read(t, f), &raw); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		var body contracts.ChangesSeen
		if err := json.Unmarshal(read(t, f), &body); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		out, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(out, &written); err != nil {
			t.Fatal(err)
		}
		for i, c := range raw.Changes {
			for member, field := range fields {
				want, has := c[member].(string)
				if has {
					with[member]++
				} else {
					without[member]++
				}
				if got := field(body.Changes[i]); got != want {
					t.Errorf("%s: change %d reads %s %q, want %q", f, i, member, got, want)
				}
				if got, ok := written.Changes[i][member].(string); got != want || ok != has {
					t.Errorf("%s: change %d writes %s %q (present %v), want %q (present %v)", f, i, member, got, ok, want, has)
				}
			}
		}
	}
	for member := range fields {
		if with[member] == 0 || without[member] == 0 {
			t.Errorf("the fixtures have %d changes with %s and %d without, want 1 or more of each", with[member], member, without[member])
		}
	}
}

// TestASeenChangeWithNoBodyWritesNoBodyFormat pins that a SeenChange with an empty Body
// writes neither body nor body_format.
func TestASeenChangeWithNoBodyWritesNoBodyFormat(t *testing.T) {
	out, err := json.Marshal(contracts.SeenChange{Ref: "#34", BodyFormat: "markdown"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte(`"body`)) {
		t.Errorf("writes %s, want no body and no body_format", out)
	}
}

// TestKeysUniqueIsABooleanOfTheSourceRole pins that keys_unique is true or false in the
// source role, that the schema refuses any other type, and that must_understand may list
// it.
func TestKeysUniqueIsABooleanOfTheSourceRole(t *testing.T) {
	schema := compile(t, "description.schema.json")
	const unique = "fixtures/example-source-keys-unique.json"
	inSource := func(member string, v any) func(d map[string]any) {
		return func(d map[string]any) { d["roles"].(map[string]any)["source"].(map[string]any)[member] = v }
	}
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"true", func(d map[string]any) {}, true},
		{"false", inSource("keys_unique", false), true},
		{"absent", func(d map[string]any) { delete(d["roles"].(map[string]any)["source"].(map[string]any), "keys_unique") }, true},
		{"a string", inSource("keys_unique", "true"), false},
		{"a number", inSource("keys_unique", 1), false},
		{"null", inSource("keys_unique", nil), false},
		{"a must_understand with the pointer", set("must_understand", []any{"/roles/source/keys_unique"}), true},
		{"a must_understand with a pointer below it", set("must_understand", []any{"/roles/source/keys_unique/x"}), false},
	} {
		b := changeDoc(t, unique, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
		if err := contracts.CheckDescription(b); c.ok && err != nil {
			t.Errorf("%s: CheckDescription: %v", c.name, err)
		}
	}
}

// linkKey returns the key of a ticket.change_linked event for a url: the SHA-256 of its UTF-8
// bytes, in lower-case hexadecimal.
func linkKey(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:])
}

// TestTheKeyOfATicketChangeLinkedFixtureIsTheHashOfItsUrl pins that each valid event of the
// kind has a key that is the SHA-256 of its url, and that open and cleared have the same key.
func TestTheKeyOfATicketChangeLinkedFixtureIsTheHashOfItsUrl(t *testing.T) {
	var keys []string
	for _, f := range []string{"ticket-change-linked.json", "ticket-change-linked-cleared.json"} {
		var e contracts.WorkItemEvent
		if err := json.Unmarshal(read(t, "fixtures/adapter/work-item-events/"+f), &e); err != nil {
			t.Fatal(err)
		}
		if e.Key != linkKey(e.URL) {
			t.Errorf("%s: key is %q, want the SHA-256 of its url, %q", f, e.Key, linkKey(e.URL))
		}
		keys = append(keys, e.Key)
	}
	if keys[0] != keys[1] {
		t.Errorf("the open and the cleared event have the keys %q and %q, want one", keys[0], keys[1])
	}
}

// TestTheUrlOfATicketChangeLinkedEventHasItsRules pins that url is required for
// ticket.change_linked and refused for every other kind, that the kind has the subject
// work_item_id alone, both states, that its url has the limit of $defs.url, and that its key
// is 64 lower-case hexadecimal characters.
func TestTheUrlOfATicketChangeLinkedEventHasItsRules(t *testing.T) {
	schema := compile(t, "work-item-events.schema.json")
	const open = "fixtures/adapter/work-item-events/ticket-change-linked.json"
	const address = "https://code.example.com/"
	long := func(n int) string { return address + strings.Repeat("a", n-len(address)) }
	withURL := func(u string) func(d map[string]any) {
		return func(d map[string]any) { d["url"], d["key"] = u, linkKey(u) }
	}
	for _, c := range []struct {
		name   string
		change func(d map[string]any)
		ok     bool
	}{
		{"open", func(d map[string]any) {}, true},
		{"cleared", set("state", "cleared"), true},
		{"a url of 2048 characters", withURL(long(2048)), true},
		{"a url of 2049 characters", withURL(long(2049)), false},
		{"a key that is the hash of another url, which only the reader can see", set("key", linkKey("https://code.example.com/acme/shop/pull/35")), true},
		{"a key in upper case", set("key", strings.ToUpper(linkKey("https://code.example.com/acme/shop/pull/34"))), false},
		{"a key of 63 characters", set("key", linkKey("x")[:63]), false},
		{"a key of 65 characters", set("key", linkKey("x")+"0"), false},
		{"a key that is not hexadecimal", set("key", strings.Repeat("g", 64)), false},
		{"the url as key", set("key", "https://code.example.com/acme/shop/pull/34"), false},
		{"no url", func(d map[string]any) { delete(d, "url") }, false},
		{"an http url", withURL("http://code.example.com/acme/shop/pull/34"), false},
		{"a url that is not a string", set("url", 34), false},
		{"no work_item_id", func(d map[string]any) { delete(d, "work_item_id"); d["collection_ref"] = "R_1001" }, false},
		{"a work_item_id and a change_ref", set("change_ref", map[string]any{"collection": "R_1001", "ref": "34"}), false},
		{"a change_ref alone", func(d map[string]any) {
			delete(d, "work_item_id")
			d["change_ref"] = map[string]any{"collection": "R_1001", "ref": "34"}
		}, false},
		{"a change_request_id and a target alone", func(d map[string]any) {
			delete(d, "work_item_id")
			d["change_request_id"] = "av_7k2m9q4v1x8z3c5d"
			d["target"] = map[string]any{"collection": "R_1001"}
		}, false},
	} {
		b := changeDoc(t, open, false, c.change)
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	// Every other kind refuses url, whatever its subject.
	for _, kind := range []string{contracts.EventChangeConflicted, contracts.EventChangeClosed, contracts.EventChangeHandedOver,
		contracts.EventChangeChecksRunning, contracts.EventChangeChecksPassed, contracts.EventChangeAccepted, "case.replied", "ticket.change_unlinked"} {
		b := changeDoc(t, eventPlain, false, func(d map[string]any) {
			d["kind"] = kind
			d["url"] = "https://code.example.com/acme/shop/pull/34"
			if kind == contracts.EventChangeChecksPassed {
				d["checks"] = []any{map[string]any{"name": "test", "state": "passed"}}
			}
		})
		if err := validate(schema, b); err == nil {
			t.Errorf("%s with a url is accepted", kind)
		}
	}
}
