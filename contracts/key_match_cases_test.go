package contracts_test

import (
	"encoding/json"
	"testing"
	"unicode"
)

// keyMatchCase is one case of fixtures/key-match/key-match-cases.json.
type keyMatchCase struct {
	Name            string   `json:"name"`
	Key             string   `json:"key"`
	KeysUnique      bool     `json:"keys_unique"`
	Title           string   `json:"title"`
	Texts           []string `json:"texts"`
	OtherCandidates []struct {
		Key   string `json:"key"`
		State string `json:"state"`
	} `json:"other_candidates"`
	TicketState string `json:"ticket_state"`
	Match       bool   `json:"match"`
}

// sameFold reports whether two code points are equal after Unicode simple case folding:
// they are in the same unicode.SimpleFold orbit.
func sameFold(a, b rune) bool {
	for r := unicode.SimpleFold(a); ; r = unicode.SimpleFold(r) {
		if r == b || a == b {
			return true
		}
		if r == a {
			return false
		}
	}
}

// foldsAt reports whether key, folded, is at text[i:] code point by code point.
func foldsAt(text, key []rune, i int) bool {
	if i+len(key) > len(text) {
		return false
	}
	for j, k := range key {
		if !sameFold(text[i+j], k) {
			return false
		}
	}
	return true
}

// inText is step 3 of the README on one text: the key is in the text with no letter and
// no digit (category Nd) directly before or after it. Occurrences may overlap. The start
// and the end of the text have neither.
func inText(text, key string) bool {
	t, k := []rune(text), []rune(key)
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := range t {
		if !foldsAt(t, k, i) || (i > 0 && word(t[i-1])) || (i+len(k) < len(t) && word(t[i+len(k)])) {
			continue
		}
		return true
	}
	return false
}

// keyStepMatches is step 3 of the README for one ticket: the source declares keys_unique,
// the ticket's work item is open, no other open work item has the key, and the key is in
// the title or in one of the texts, searched apart.
func keyStepMatches(c keyMatchCase) bool {
	if !c.KeysUnique || c.TicketState != "open" {
		return false
	}
	for _, o := range c.OtherCandidates {
		if o.State == "open" {
			return false
		}
	}
	for _, text := range append([]string{c.Title}, c.Texts...) {
		if inText(text, c.Key) {
			return true
		}
	}
	return false
}

// TestTheKeyMatchCasesAreWhatTheReferenceMatcherSays pins that key-match-cases.json
// validates against its schema, that its cases have different names, that it has 35 or more
// cases with a match and a no match among them, and that the match of each case is what a
// small reference matcher of step 3 of the README, written in this file, answers.
func TestTheKeyMatchCasesAreWhatTheReferenceMatcherSays(t *testing.T) {
	schema := compile(t, "key-match-cases.schema.json")
	b := read(t, "fixtures/key-match/key-match-cases.json")
	if err := validate(schema, b); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []keyMatchCase `json:"cases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if n := len(doc.Cases); n < 35 {
		t.Errorf("the file has %d cases, want 35 or more", n)
	}
	names := map[string]bool{}
	matches := 0
	for _, c := range doc.Cases {
		if names[c.Name] {
			t.Errorf("the name %q is on two cases", c.Name)
		}
		names[c.Name] = true
		if c.Match {
			matches++
		}
		if got := keyStepMatches(c); got != c.Match {
			t.Errorf("case %q: the reference matcher answers %v, the file says %v", c.Name, got, c.Match)
		}
	}
	if matches == 0 || matches == len(doc.Cases) {
		t.Errorf("%d of %d cases match, want some of each", matches, len(doc.Cases))
	}
}
