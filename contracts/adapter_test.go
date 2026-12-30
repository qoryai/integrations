package contracts_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"crypto/hpke"
	"encoding/hex"

	"github.com/qoryai/forager/accesskey"
	foragercontracts "github.com/qoryai/forager/contracts"
	"github.com/qoryai/integrations/contracts"
	"github.com/qoryai/integrations/internal/rawjson"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// adapterSchemas are the schemas of the adapter's requests and answers, and the
// definitions they share.
var adapterSchemas = []string{
	"definitions.schema.json",
	"adapter.schema.json",
	"source-collections.schema.json",
	"source-items.schema.json",
	"source-item-comments.schema.json",
	"changes-seen.schema.json",
	"sources-disconnect.schema.json",
	"connections-disconnect.schema.json",
	"changes.schema.json",
	"changes-failed.schema.json",
	"changes-submitted.schema.json",
	"work-item-events.schema.json",
	"connect-pass.schema.json",
	"connect-return.schema.json",
	"setup-pass.schema.json",
	"refusal.schema.json",
	"adapter-secrets.schema.json",
	"adapter-secrets-answer.schema.json",
	"adapter-secrets-plaintext.schema.json",
	"connection-secrets.schema.json",
	"connection-secrets-answer.schema.json",
	"grant.schema.json",
	"grant-end.schema.json",
	"grants.schema.json",
	"resolve.schema.json",
	"resolve-answer.schema.json",
	"read.schema.json",
	"read-public.schema.json",
	"read-answer.schema.json",
	"run-credential.schema.json",
	"run-credential-answer.schema.json",
}

// compile compiles a schema of the contract, or fails the test.
func compile(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	s, err := contracts.Compile(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

// compileClosed compiles the closed copy of a schema of the contract, or fails the test.
func compileClosed(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	s, err := contracts.CompileClosed(name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return s
}

// read reads a file of the contract, or fails the test.
func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := fs.ReadFile(contracts.FS, name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// validate validates JSON bytes against a schema.
func validate(s *jsonschema.Schema, b []byte) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return err
	}
	return s.Validate(doc)
}

// TestAdapterFixturesValidate pins that each document under fixtures/adapter/<name>/ is
// accepted by <name>.schema.json, and that every schema of the adapter compiles.
func TestAdapterFixturesValidate(t *testing.T) {
	for _, name := range adapterSchemas {
		compile(t, name)
	}
	dirs, err := fs.ReadDir(contracts.FS, "fixtures/adapter")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "invalid" || d.Name() == "closed" || d.Name() == "signed" || d.Name() == "refused-by-apiary" {
			continue
		}
		schema := compile(t, d.Name()+".schema.json")
		for _, f := range files(t, path.Join("fixtures/adapter", d.Name())) {
			seen++
			doc, err := contracts.Document(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); err != nil {
				t.Errorf("%s: %v", f, err)
			}
		}
	}
	if seen == 0 {
		t.Fatal("fixtures/adapter holds no fixture")
	}
}

// TestInvalidAdapterFixturesAreRefused pins that each document under
// fixtures/adapter/invalid fails its schema for the reason in its name, and for no
// other: where, the keyword, and the property a required one misses.
func TestInvalidAdapterFixturesAreRefused(t *testing.T) {
	want := map[string]struct{ schema, reason string }{
		"adapter-sync-without-sends-changes.json":                               {"adapter", "/sync required sends_changes"},
		"adapter-without-description.json":                                      {"adapter", "/ required description"},
		"adapter-description-version-2.json":                                    {"adapter", "/description/version const"},
		"adapter-description-item-noun-upper-case.json":                         {"adapter", "/description/roles/source/item_noun/one pattern"},
		"adapter-description-string.json":                                       {"adapter", "/description type"},
		"adapter-description-without-roles.json":                                {"adapter", "/description required roles"},
		"changes-sync-interval-30.json":                                         {"changes", "/changes/0/interval minimum"},
		"changes-work-item-status-linked.json":                                  {"changes", "/changes/0/status enum"},
		"changes-work-item-url-http.json":                                       {"changes", "/changes/0/url pattern"},
		"changes-without-revision.json":                                         {"changes", "/ required revision"},
		"changes-comment-id-wrong-prefix.json":                                  {"changes", "/changes/0/comment_id pattern"},
		"changes-comment-body-empty.json":                                       {"changes", "/changes/0/body minLength"},
		"changes-comment-body-65001.json":                                       {"changes", "/changes/0/body maxLength"},
		"changes-comment-author-name-101.json":                                  {"changes", "/changes/0/author_name maxLength"},
		"changes-comment-author-name-line-feed.json":                            {"changes", "/changes/0/author_name pattern"},
		"changes-comment-author-name-next-line.json":                            {"changes", "/changes/0/author_name pattern"},
		"changes-comment-author-name-bidi-override.json":                        {"changes", "/changes/0/author_name pattern"},
		"changes-comment-author-name-spaces.json":                               {"changes", "/changes/0/author_name pattern"},
		"changes-comment-author-name-unicode-spaces.json":                       {"changes", "/changes/0/author_name pattern"},
		"changes-failed-unknown-reason.json":                                    {"changes-failed", "/reason enum"},
		"changes-failed-without-comment-id.json":                                {"changes-failed", "/ required comment_id"},
		"changes-change-request-change-kind-65-characters.json":                 {"changes", "/changes/0/change_kind maxLength"},
		"changes-change-request-change-kind-double-hyphen.json":                 {"changes", "/changes/0/change_kind pattern"},
		"changes-change-request-change-kind-not-a-string.json":                  {"changes", "/changes/0/change_kind type"},
		"changes-change-request-change-kind-trailing-hyphen.json":               {"changes", "/changes/0/change_kind pattern"},
		"changes-change-request-change-kind-underscore.json":                    {"changes", "/changes/0/change_kind pattern"},
		"changes-change-request-change-kind-upper-case.json":                    {"changes", "/changes/0/change_kind pattern"},
		"changes-change-request-data-array.json":                                {"changes", "/changes/0/data type"},
		"changes-change-request-data-nul-character.json":                        {"changes", "/changes/0/data/note pattern"},
		"changes-change-request-data-null.json":                                 {"changes", "/changes/0/data type"},
		"changes-change-request-data-string.json":                               {"changes", "/changes/0/data type"},
		"changes-change-request-id-wrong-prefix.json":                           {"changes", "/changes/0/change_request_id pattern"},
		"changes-change-request-previous-address-without-url.json":              {"changes", "/changes/0/previous/address required url"},
		"changes-change-request-previous-empty.json":                            {"changes", "/changes/0/previous minProperties"},
		"changes-change-request-previous-title-empty.json":                      {"changes", "/changes/0/previous/title minLength; /changes/0/previous/title pattern; /changes/0/previous/title pattern"},
		"changes-change-request-previous-title-null.json":                       {"changes", "/changes/0/previous/title type"},
		"changes-change-request-target-address-system-upper-case.json":          {"changes", "/changes/0/target/address/system pattern"},
		"changes-change-request-target-address-path-braces.json":                {"changes", "/changes/0/target/address/path pattern"},
		"changes-change-request-target-system-and-path-without-collection.json": {"changes", "/changes/0/target required collection"},
		"changes-change-request-target-without-collection.json":                 {"changes", "/changes/0/target required collection"},
		"changes-change-request-text-20001.json":                                {"changes", "/changes/0/text maxLength"},
		"changes-change-request-title-257-characters.json":                      {"changes", "/changes/0/title maxLength"},
		"changes-change-request-title-empty.json":                               {"changes", "/changes/0/title minLength; /changes/0/title pattern; /changes/0/title pattern"},
		"changes-change-request-title-line-feed.json":                           {"changes", "/changes/0/title pattern"},
		"changes-change-request-without-change-kind.json":                       {"changes", "/changes/0 required change_kind"},
		"changes-change-request-without-data.json":                              {"changes", "/changes/0 required data"},
		"changes-change-request-without-handed-over.json":                       {"changes", "/changes/0 required handed_over"},
		"changes-change-request-handed-over-string.json":                        {"changes", "/changes/0/handed_over type"},
		"changes-change-request-handed-over-null.json":                          {"changes", "/changes/0/handed_over type"},
		"changes-change-request-verification-null.json":                         {"changes", "/changes/0/verification type"},
		"changes-change-request-verification-without-version.json":              {"changes", "/changes/0/verification required version"},
		"changes-change-request-verification-version-space.json":                {"changes", "/changes/0/verification/version pattern"},
		"changes-change-request-verification-version-256-characters.json":       {"changes", "/changes/0/verification/version pattern"},
		"changes-change-request-verification-without-url.json":                  {"changes", "/changes/0/verification required url"},
		"changes-change-request-verification-url-http.json":                     {"changes", "/changes/0/verification/url pattern"},
		"changes-change-request-verification-without-criteria.json":             {"changes", "/changes/0/verification required criteria"},
		"changes-change-request-verification-criteria-empty.json":               {"changes", "/changes/0/verification/criteria minItems"},
		"changes-change-request-verification-criterion-without-text.json":       {"changes", "/changes/0/verification/criteria/0 required text"},
		"changes-change-request-verification-criterion-text-empty.json":         {"changes", "/changes/0/verification/criteria/0/text minLength"},
		"changes-change-request-verification-criterion-text-2001.json":          {"changes", "/changes/0/verification/criteria/0/text maxLength"},
		"changes-change-request-verification-criterion-without-state.json":      {"changes", "/changes/0/verification/criteria/0 required state"},
		"changes-change-request-verification-criterion-state-person.json":       {"changes", "/changes/0/verification/criteria/0/state enum"},
		"changes-change-request-verification-criterion-without-proof.json":      {"changes", "/changes/0/verification/criteria/0 required proof"},
		"changes-change-request-verification-proof-without-url.json":            {"changes", "/changes/0/verification/criteria/0/proof/0 required url"},
		"changes-change-request-verification-proof-without-kind.json":           {"changes", "/changes/0/verification/criteria/0/proof/0 required kind"},
		"changes-change-request-verification-proof-kind-file.json":              {"changes", "/changes/0/verification/criteria/0/proof/0/kind enum"},
		"changes-change-request-verification-look-at-7-items.json":              {"changes", "/changes/0/verification/look_at maxItems"},
		"changes-change-request-verification-look-at-item-empty.json":           {"changes", "/changes/0/verification/look_at/0 minLength; /changes/0/verification/look_at/0 pattern"},
		"changes-change-request-verification-look-at-item-2001.json":            {"changes", "/changes/0/verification/look_at/0 maxLength"},
		"changes-change-request-verification-look-at-item-line-feed.json":       {"changes", "/changes/0/verification/look_at/0 pattern; /changes/0/verification/look_at/0 "},
		"changes-change-request-must-understand-handed.json":                    {"changes", "/changes/0/must_understand/0 pattern"},
		"changes-change-request-without-target.json":                            {"changes", "/changes/0 required target"},
		"changes-change-request-without-text.json":                              {"changes", "/changes/0 required text"},
		"changes-change-request-without-title.json":                             {"changes", "/changes/0 required title"},
		"changes-failed-change-request-and-comment-id.json":                     {"changes-failed", "/ "},
		"changes-failed-change-request-branch-gone.json":                        {"changes-failed", "/reason enum"},
		"changes-failed-change-request-detail-1001.json":                        {"changes-failed", "/detail maxLength"},
		"changes-failed-change-request-detail-empty.json":                       {"changes-failed", "/detail minLength; /detail pattern"},
		"changes-failed-change-request-detail-line-break.json":                  {"changes-failed", "/detail pattern"},
		"changes-failed-change-request-forge-refused.json":                      {"changes-failed", "/reason enum"},
		"changes-failed-change-request-id-wrong-prefix.json":                    {"changes-failed", "/change_request_id pattern"},
		"changes-failed-change-request-item-gone.json":                          {"changes-failed", "/reason enum"},
		"changes-failed-change-request-target-without-collection.json":          {"changes-failed", "/target required collection"},
		"changes-failed-change-request-unknown-reason.json":                     {"changes-failed", "/reason enum"},
		"changes-failed-change-request-without-target.json":                     {"changes-failed", "/ required target"},
		"changes-failed-comment-refused.json":                                   {"changes-failed", "/reason enum"},
		"changes-failed-comment-target-gone.json":                               {"changes-failed", "/reason enum"},
		"changes-failed-comment-with-target.json":                               {"changes-failed", "/target "},
		"changes-submitted-action-closed.json":                                  {"changes-submitted", "/action enum"},
		"changes-submitted-action-without-address.json":                         {"changes-submitted", "/ dependentRequired/action"},
		"changes-submitted-address-url-http.json":                               {"changes-submitted", "/address/url pattern"},
		"changes-submitted-address-without-action.json":                         {"changes-submitted", "/ dependentRequired/address"},
		"changes-submitted-address-without-url.json":                            {"changes-submitted", "/address required url"},
		"changes-submitted-applied-101-items.json":                              {"changes-submitted", "/applied maxItems"},
		"changes-submitted-applied-currency-and-unit.json":                      {"changes-submitted", "/applied/0/now oneOf"},
		"changes-submitted-applied-number-value.json":                           {"changes-submitted", "/applied/0/now type"},
		"changes-submitted-applied-without-item.json":                           {"changes-submitted", "/applied/0 required item"},
		"changes-submitted-applied-without-action.json":                         {"changes-submitted", "/ dependentRequired/applied"},
		"changes-submitted-applied-kept.json":                                   {"changes-submitted", "/action enum"},
		"changes-submitted-applied-value-minus-zero.json":                       {"changes-submitted", "/applied/0/now/value "},
		"changes-submitted-applied-value-leading-zero.json":                     {"changes-submitted", "/applied/0/now/value pattern"},
		"changes-submitted-applied-line-spaces.json":                            {"changes-submitted", "/applied/0/now pattern"},
		"changes-submitted-applied-unit-spaces.json":                            {"changes-submitted", "/applied/0/now/unit pattern"},
		"changes-submitted-data-array.json":                                     {"changes-submitted", "/data type"},
		"changes-submitted-data-nul-character.json":                             {"changes-submitted", "/data/note pattern"},
		"changes-submitted-target-without-collection.json":                      {"changes-submitted", "/target required collection"},
		"changes-submitted-without-change-request-id.json":                      {"changes-submitted", "/ required change_request_id"},
		"changes-submitted-without-target.json":                                 {"changes-submitted", "/ required target"},
		"work-item-events-change-request-id-without-target.json":                {"work-item-events", "/ dependentRequired/change_request_id"},
		"work-item-events-collection-ref-empty.json":                            {"work-item-events", "/collection_ref minLength"},
		"work-item-events-comment-author-name-101-characters.json":              {"work-item-events", "/comment/author_name maxLength"},
		"work-item-events-comment-author-name-empty.json":                       {"work-item-events", "/comment/author_name minLength; /comment/author_name pattern; /comment/author_name pattern"},
		"work-item-events-comment-author-name-line-feed.json":                   {"work-item-events", "/comment/author_name pattern"},
		"work-item-events-comment-author-name-spaces.json":                      {"work-item-events", "/comment/author_name pattern"},
		"work-item-events-comment-text-nul.json":                                {"work-item-events", "/comment/text pattern"},
		"work-item-events-comment-url-http.json":                                {"work-item-events", "/comment/url pattern"},
		"work-item-events-comment-with-other-kind.json":                         {"work-item-events", "/comment "},
		"work-item-events-comment-without-author-name.json":                     {"work-item-events", "/comment required author_name"},
		"work-item-events-comment-without-text.json":                            {"work-item-events", "/comment required text"},
		"work-item-events-comment-without-url.json":                             {"work-item-events", "/comment required url"},
		"work-item-events-key-257-characters.json":                              {"work-item-events", "/key maxLength"},
		"work-item-events-key-empty.json":                                       {"work-item-events", "/key minLength"},
		"work-item-events-key-nul.json":                                         {"work-item-events", "/key pattern"},
		"work-item-events-kind-65-characters.json":                              {"work-item-events", "/kind maxLength"},
		"work-item-events-kind-double-dot.json":                                 {"work-item-events", "/kind pattern"},
		"work-item-events-kind-hyphen.json":                                     {"work-item-events", "/kind pattern"},
		"work-item-events-kind-leading-digit.json":                              {"work-item-events", "/kind pattern"},
		"work-item-events-kind-trailing-dot.json":                               {"work-item-events", "/kind pattern"},
		"work-item-events-kind-upper-case.json":                                 {"work-item-events", "/kind pattern"},
		"work-item-events-review-commented-cleared.json":                        {"work-item-events", "/state const"},
		"work-item-events-review-commented-without-comment.json":                {"work-item-events", "/ required comment"},
		"work-item-events-state-closed.json":                                    {"work-item-events", "/state enum"},
		"work-item-events-summary-301-characters.json":                          {"work-item-events", "/summary maxLength; /summary maxLength"},
		"work-item-events-summary-empty.json":                                   {"work-item-events", "/summary minLength; /summary pattern; /summary pattern"},
		"work-item-events-summary-line-feed.json":                               {"work-item-events", "/summary pattern"},
		"work-item-events-summary-spaces.json":                                  {"work-item-events", "/summary pattern"},
		"work-item-events-target-without-change-request-id.json":                {"work-item-events", "/ dependentRequired/target"},
		"work-item-events-two-subjects-change-request-and-collection.json":      {"work-item-events", "/ oneOf"},
		"work-item-events-two-subjects-change-request-and-work-item.json":       {"work-item-events", "/ oneOf"},
		"work-item-events-two-subjects-work-item-and-collection.json":           {"work-item-events", "/ oneOf"},
		"work-item-events-version-2.json":                                       {"work-item-events", "/version const"},
		"work-item-events-without-key.json":                                     {"work-item-events", "/ required key"},
		"work-item-events-without-kind.json":                                    {"work-item-events", "/ required kind"},
		"work-item-events-without-state.json":                                   {"work-item-events", "/ required state"},
		"work-item-events-without-subject.json":                                 {"work-item-events", "/ required change_request_id; / required change_ref; / required work_item_id; / required collection_ref"},
		"work-item-events-without-summary.json":                                 {"work-item-events", "/ required summary"},
		"work-item-events-work-item-id-wrong-prefix.json":                       {"work-item-events", "/work_item_id pattern"},
		"work-item-events-base-failed-with-change-request.json":                 {"work-item-events", "/ required collection_ref"},
		"work-item-events-base-failed-with-work-item.json":                      {"work-item-events", "/ required collection_ref"},
		"work-item-events-change-request-id-wrong-prefix.json":                  {"work-item-events", "/change_request_id pattern"},
		"work-item-events-checks-failed-with-collection.json":                   {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-checks-failed-with-work-item.json":                    {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-comment-null.json":                                    {"work-item-events", "/comment type"},
		"work-item-events-comment-string.json":                                  {"work-item-events", "/comment type"},
		"work-item-events-comment-text-65537-characters.json":                   {"work-item-events", "/comment/text maxLength"},
		"work-item-events-comment-url-user-information.json":                    {"work-item-events", "/comment/url pattern"},
		"work-item-events-conflicted-with-collection.json":                      {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-conflicted-with-work-item.json":                       {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-kind-empty.json":                                      {"work-item-events", "/kind pattern"},
		"work-item-events-kind-first-group-leading-digit.json":                  {"work-item-events", "/kind pattern"},
		"work-item-events-kind-leading-dot.json":                                {"work-item-events", "/kind pattern"},
		"work-item-events-out-of-date-with-collection.json":                     {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-out-of-date-with-work-item.json":                      {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-review-commented-cleared-without-comment.json":        {"work-item-events", "/state const; / required comment"},
		"work-item-events-review-commented-with-collection.json":                {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-review-commented-with-work-item.json":                 {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-target-without-collection.json":                       {"work-item-events", "/target required collection"},
		"work-item-events-three-subjects.json":                                  {"work-item-events", "/ oneOf"},
		"work-item-events-time-fraction.json":                                   {"work-item-events", "/time pattern"},
		"work-item-events-time-leap-second.json":                                {"work-item-events", "/time pattern"},
		"work-item-events-without-time.json":                                    {"work-item-events", "/ required time"},
		"work-item-events-checks-running-with-work-item.json":                   {"work-item-events", "/ required change_request_id; / required change_ref"},
		"work-item-events-checks-running-with-two-subjects.json":                {"work-item-events", "/ oneOf"},
		"work-item-events-accepted-cleared.json":                                {"work-item-events", "/state const"},
		"work-item-events-base-failed-with-change-ref.json":                     {"work-item-events", "/ required collection_ref"},
		"work-item-events-change-ref-ref-empty.json":                            {"work-item-events", "/change_ref/ref minLength"},
		"work-item-events-change-ref-with-change-request-id.json":               {"work-item-events", "/ oneOf"},
		"work-item-events-change-ref-without-collection.json":                   {"work-item-events", "/change_ref required collection"},
		"work-item-events-change-ref-without-ref.json":                          {"work-item-events", "/change_ref required ref"},
		"work-item-events-closed-with-work-item-id-and-change-ref.json":         {"work-item-events", "/ oneOf"},
		"changes-failed-comment-detail.json":                                    {"changes-failed", "/detail "},
		"source-item-comments-comment-id-upper-case.json":                       {"source-item-comments", "/comments/0/comment_id pattern"},
		"source-collections-no-listing.json":                                    {"source-collections", "/ required listing"},
		"source-item-comments-person-kind-app.json":                             {"source-item-comments", "/comments/0/author/kind enum"},
		"source-items-101-items.json":                                           {"source-items", "/items maxItems"},
		"source-items-body-too-long.json":                                       {"source-items", "/items/0/body maxLength"},
		"source-items-empty-label.json":                                         {"source-items", "/items/0/labels/1 minLength"},
		"source-items-state-reason-too-long.json":                               {"source-items", "/items/0/state_reason maxLength"},
		"source-items-time-fraction.json":                                       {"source-items", "/time pattern"},
		"source-items-time-offset.json":                                         {"source-items", "/time pattern"},
		"source-items-url-http.json":                                            {"source-items", "/items/0/url pattern"},
		"source-items-key-too-long.json":                                        {"source-items", "/items/0/key maxLength"},
		"source-items-event-empty.json":                                         {"source-items", "/items minItems"},
		"changes-seen-101-changes.json":                                         {"changes-seen", "/changes maxItems"},
		"changes-seen-33-links.json":                                            {"changes-seen", "/changes/0/links maxItems"},
		"changes-seen-33-urls.json":                                             {"changes-seen", "/changes/0/urls maxItems"},
		"changes-seen-65-texts.json":                                            {"changes-seen", "/changes/0/texts maxItems"},
		"changes-seen-change-kind-upper-case.json":                              {"changes-seen", "/changes/0/change_kind pattern"},
		"changes-seen-event-empty.json":                                         {"changes-seen", "/changes minItems"},
		"changes-seen-link-http.json":                                           {"changes-seen", "/changes/0/links/0 pattern"},
		"changes-seen-ref-empty.json":                                           {"changes-seen", "/changes/0/ref minLength"},
		"changes-seen-text-301-characters.json":                                 {"changes-seen", "/changes/0/texts/0 maxLength"},
		"changes-seen-text-empty.json":                                          {"changes-seen", "/changes/0/texts/1 minLength"},
		"changes-seen-time-fraction.json":                                       {"changes-seen", "/time pattern"},
		"changes-seen-title-257-characters.json":                                {"changes-seen", "/changes/0/title maxLength"},
		"changes-seen-title-empty.json":                                         {"changes-seen", "/changes/0/title minLength; /changes/0/title pattern; /changes/0/title pattern"},
		"changes-seen-url-http.json":                                            {"changes-seen", "/changes/0/url pattern"},
		"changes-seen-version-2.json":                                           {"changes-seen", "/version const"},
		"changes-seen-without-change-kind.json":                                 {"changes-seen", "/changes/0 required change_kind"},
		"changes-seen-without-links.json":                                       {"changes-seen", "/changes/0 required links"},
		"changes-seen-without-texts.json":                                       {"changes-seen", "/changes/0 required texts"},
		"changes-seen-without-urls.json":                                        {"changes-seen", "/changes/0 required urls"},
		"changes-seen-write-path-empty.json":                                    {"changes-seen", "/changes/0/write_path minLength; /changes/0/write_path pattern"},
		"changes-seen-write-path-256-characters.json":                           {"changes-seen", "/changes/0/write_path maxLength"},
		"changes-seen-write-path-line-feed.json":                                {"changes-seen", "/changes/0/write_path pattern; /changes/0/write_path "},
		"changes-seen-write-path-next-line.json":                                {"changes-seen", "/changes/0/write_path pattern"},
		"changes-seen-write-path-line-separator.json":                           {"changes-seen", "/changes/0/write_path pattern"},
		"changes-seen-write-path-trailing-line-feed.json":                       {"changes-seen", "/changes/0/write_path pattern; /changes/0/write_path "},
		"changes-seen-base-ref-empty.json":                                      {"changes-seen", "/changes/0/base_ref minLength; /changes/0/base_ref pattern"},
		"changes-seen-base-ref-256-characters.json":                             {"changes-seen", "/changes/0/base_ref maxLength"},
		"changes-seen-base-ref-line-feed.json":                                  {"changes-seen", "/changes/0/base_ref pattern; /changes/0/base_ref "},
		"changes-seen-base-ref-next-line.json":                                  {"changes-seen", "/changes/0/base_ref pattern"},
		"changes-seen-base-ref-line-separator.json":                             {"changes-seen", "/changes/0/base_ref pattern"},
		"changes-seen-base-ref-trailing-line-feed.json":                         {"changes-seen", "/changes/0/base_ref pattern; /changes/0/base_ref "},
		"changes-seen-base-ref-true.json":                                       {"changes-seen", "/changes/0/base_ref type"},
		"changes-seen-author-name-101-characters.json":                          {"changes-seen", "/changes/0/author_name maxLength"},
		"changes-seen-author-name-line-feed.json":                               {"changes-seen", "/changes/0/author_name pattern"},
		"changes-seen-author-name-spaces.json":                                  {"changes-seen", "/changes/0/author_name pattern"},
		"changes-seen-created-at-offset.json":                                   {"changes-seen", "/changes/0/created_at pattern"},
		"changes-seen-body-65537-characters.json":                               {"changes-seen", "/changes/0/body maxLength"},
		"changes-seen-body-nul.json":                                            {"changes-seen", "/changes/0/body pattern"},
		"changes-seen-body-without-body-format.json":                            {"changes-seen", "/changes/0 dependentRequired/body"},
		"changes-seen-body-format-without-body.json":                            {"changes-seen", "/changes/0 dependentRequired/body_format"},
		"changes-seen-body-format-upper-case.json":                              {"changes-seen", "/changes/0/body_format pattern"},
		"work-item-events-failed-checks-with-other-kind.json":                   {"work-item-events", "/failed_checks "},
		"work-item-events-failed-checks-cleared.json":                           {"work-item-events", "/failed_checks "},
		"work-item-events-failed-checks-null.json":                              {"work-item-events", "/failed_checks type"},
		"work-item-events-failed-checks-empty.json":                             {"work-item-events", "/failed_checks minItems"},
		"work-item-events-failed-checks-6-items.json":                           {"work-item-events", "/failed_checks maxItems"},
		"work-item-events-failed-checks-without-name.json":                      {"work-item-events", "/failed_checks/0 required name"},
		"work-item-events-failed-checks-name-empty.json":                        {"work-item-events", "/failed_checks/0/name minLength; /failed_checks/0/name pattern"},
		"work-item-events-failed-checks-name-301-characters.json":               {"work-item-events", "/failed_checks/0/name maxLength"},
		"work-item-events-failed-checks-name-line-feed.json":                    {"work-item-events", "/failed_checks/0/name pattern"},
		"work-item-events-failed-checks-log-null.json":                          {"work-item-events", "/failed_checks/0/log type"},
		"work-item-events-failed-checks-log-nul.json":                           {"work-item-events", "/failed_checks/0/log pattern"},
		"work-item-events-failed-checks-log-65537-characters.json":              {"work-item-events", "/failed_checks/0/log maxLength"},
		"work-item-events-checks-passed-without-checks.json":                    {"work-item-events", "/ required checks"},
		"work-item-events-checks-passed-checks-empty.json":                      {"work-item-events", "/checks minItems"},
		"work-item-events-checks-passed-checks-unknown-state.json":              {"work-item-events", "/checks/0/state enum"},
		"work-item-events-checks-passed-checks-without-name.json":               {"work-item-events", "/checks/0 required name"},
		"work-item-events-checks-passed-cleared-with-checks.json":               {"work-item-events", "/checks "},
		"work-item-events-checks-with-other-kind.json":                          {"work-item-events", "/checks "},
		"work-item-events-case-replied-with-url.json":                           {"work-item-events", "/url "},
		"work-item-events-closed-with-url.json":                                 {"work-item-events", "/url "},
		"work-item-events-ticket-change-linked-url-2049-characters.json":        {"work-item-events", "/url maxLength"},
		"work-item-events-ticket-change-linked-key-upper-case.json":             {"work-item-events", "/key pattern"},
		"work-item-events-ticket-change-linked-key-63-characters.json":          {"work-item-events", "/key pattern"},
		"work-item-events-ticket-change-linked-key-the-url.json":                {"work-item-events", "/key pattern"},
		"work-item-events-ticket-change-linked-url-http.json":                   {"work-item-events", "/url pattern"},
		"work-item-events-ticket-change-linked-with-change-ref.json":            {"work-item-events", "/ required work_item_id"},
		"work-item-events-ticket-change-linked-with-collection.json":            {"work-item-events", "/ required work_item_id"},
		"work-item-events-ticket-change-linked-with-two-subjects.json":          {"work-item-events", "/ oneOf"},
		"work-item-events-ticket-change-linked-without-url.json":                {"work-item-events", "/ required url"},
		"source-item-comments-empty-without-complete.json":                      {"source-item-comments", "/comments minItems"},
		"source-items-truncated-labels-twice.json":                              {"source-items", "/items/0/truncated uniqueItems"},
		"source-items-truncated-state-reason.json":                              {"source-items", "/items/0/truncated/0 enum"},
		"source-items-truncated-unknown-field.json":                             {"source-items", "/items/0/truncated/0 enum"},
		"sources-disconnect-without-connection-id.json":                         {"sources-disconnect", "/ required connection_id"},
		"connect-return-refused-without-reason.json":                            {"connect-return", "/ required reason"},
		"connect-return-linked-with-reason.json":                                {"connect-return", "/reason "},
		"connect-return-unknown-outcome.json":                                   {"connect-return", "/outcome enum"},
		"connect-pass-without-connection-id.json":                               {"connect-pass", "/ required connection_id"},
		"connections-disconnect-connection-id-adapter-id.json":                  {"connections-disconnect", "/connection_id pattern"},
		"source-collections-part-10001.json":                                    {"source-collections", "/listing/part maximum"},
		"source-collections-environment-ref-empty.json":                         {"source-collections", "/collections/0/environment_ref minLength"},
		"source-collections-environment-ref-201.json":                           {"source-collections", "/collections/0/environment_ref maxLength"},
		"source-collections-environment-ref-nul.json":                           {"source-collections", "/collections/0/environment_ref pattern"},
		"source-collections-default-ref-empty.json":                             {"source-collections", "/collections/0/default_ref minLength; /collections/0/default_ref pattern"},
		"source-collections-default-ref-256.json":                               {"source-collections", "/collections/0/default_ref maxLength"},
		"source-collections-default-ref-line-feed.json":                         {"source-collections", "/collections/0/default_ref pattern; /collections/0/default_ref "},
		"source-collections-default-ref-nul.json":                               {"source-collections", "/collections/0/default_ref pattern"},
		"source-collections-items-true.json":                                    {"source-collections", "/collections/1/items const"},
		"source-collections-items-string.json":                                  {"source-collections", "/collections/1/items const"},
		"source-collections-items-null.json":                                    {"source-collections", "/collections/1/items const"},
		"source-items-comment-count-above-maximum.json":                         {"source-items", "/items/0/comment_count maximum"},
		"source-items-title-nul.json":                                           {"source-items", "/items/0/title pattern"},
		"source-items-created-at-leap-second.json":                              {"source-items", "/items/0/created_at pattern"},
		"source-items-created-at-hour-24.json":                                  {"source-items", "/items/0/created_at format"},
		"source-items-created-at-minute-60.json":                                {"source-items", "/items/0/created_at format"},
		"source-items-url-user-information.json":                                {"source-items", "/items/0/url pattern"},
		"source-items-url-host-percent-41.json":                                 {"source-items", "/items/0/url format"},
		"source-items-url-host-percent-7f.json":                                 {"source-items", "/items/0/url format"},
		"source-items-url-after-bracket-letters.json":                           {"source-items", "/items/0/url format"},
		"source-items-url-after-bracket-dot-digit.json":                         {"source-items", "/items/0/url format"},
		"source-items-url-bad-percent-escape.json":                              {"source-items", "/items/0/url format"},
		"source-items-url-port-0.json":                                          {"source-items", "/items/0/url pattern"},
		"source-items-url-port-65536.json":                                      {"source-items", "/items/0/url pattern"},
		"connect-pass-organisation-name-empty.json":                             {"connect-pass", "/organisation_name minLength; /organisation_name pattern"},
		"connect-pass-organisation-name-121-characters.json":                    {"connect-pass", "/organisation_name maxLength"},
		"connect-pass-organisation-name-line-feed.json":                         {"connect-pass", "/organisation_name pattern"},
		"connection-secrets-value-in-clear.json":                                {"connection-secrets", "/sealed/values "},
		"connection-secrets-answer-value-in-clear.json":                         {"connection-secrets-answer", "/sealed/values "},
		"grants-without-organisation-id.json":                                   {"grants", "/grants/1 required organisation_id"},
		"grants-organisation-id-upper-case.json":                                {"grants", "/grants/0/organisation_id pattern"},
		"setup-pass-without-nonce.json":                                         {"setup-pass", "/ required nonce"},
		"setup-pass-version-2.json":                                             {"setup-pass", "/version const"},
		"setup-pass-adapter-id-connection-id.json":                              {"setup-pass", "/adapter_id pattern"},
		"setup-pass-organisation-slug-upper-case.json":                          {"setup-pass", "/organisation_slug pattern"},
		"setup-pass-organisation-slug-underscore.json":                          {"setup-pass", "/organisation_slug pattern"},
		"setup-pass-organisation-slug-leading-hyphen.json":                      {"setup-pass", "/organisation_slug pattern"},
		"setup-pass-organisation-slug-trailing-hyphen.json":                     {"setup-pass", "/organisation_slug pattern"},
		"setup-pass-organisation-slug-41-characters.json":                       {"setup-pass", "/organisation_slug maxLength"},
		"setup-pass-organisation-slug-empty.json":                               {"setup-pass", "/organisation_slug pattern"},
		"adapter-setup-url-fragment.json":                                       {"adapter", "/setup_url "},
		"adapter-setup-url-state.json":                                          {"adapter", "/setup_url "},
		"adapter-setup-url-and-state.json":                                      {"adapter", "/setup_url "},
		"adapter-setup-url-http.json":                                           {"adapter", "/setup_url pattern"},
		"adapter-setup-url-bare-state.json":                                     {"adapter", "/setup_url "},
		"adapter-setup-url-state-first.json":                                    {"adapter", "/setup_url "},
		"adapter-setup-url-state-percent-encoded.json":                          {"adapter", "/setup_url "},
		"adapter-call-url-http.json":                                            {"adapter", "/call_url pattern"},
		"adapter-call-url-query.json":                                           {"adapter", "/call_url pattern"},
		"adapter-call-url-without-final-slash.json":                             {"adapter", "/call_url pattern"},
		"adapter-description-secrets-twice.json":                                {"adapter", "/description/roles/source/secrets uniqueItems"},
		"grant-without-pass-nonce.json":                                         {"grant", "/ required pass_nonce"},
		"grant-without-account.json":                                            {"grant", "/ required account"},
		"grant-end-without-grant-ref.json":                                      {"grant-end", "/ required grant_ref"},
		"grant-account-without-ref.json":                                        {"grant", "/account required ref"},
		"grant-account-title-line-feed.json":                                    {"grant", "/account/title pattern"},
		"source-collections-without-grant-ref.json":                             {"source-collections", "/collections/0 required grant_ref"},
		"grant-pass-nonce-21-characters.json":                                   {"grant", "/pass_nonce pattern"},
		"grants-without-revision.json":                                          {"grants", "/ required revision"},
		"changes-grant-status-taken-in.json":                                    {"changes", "/changes/0/status enum"},
		"changes-grant-without-connection-id.json":                              {"changes", "/changes/0 required connection_id"},
		"adapter-secrets-value-in-clear.json":                                   {"adapter-secrets", "/sealed/values "},
		"adapter-secrets-answer-value-in-clear.json":                            {"adapter-secrets-answer", "/sealed/values "},
		"adapter-secrets-without-server-key.json":                               {"adapter-secrets", "/sealed required server_key"},
		"adapter-secrets-answer-suite-chacha20.json":                            {"adapter-secrets-answer", "/sealed/suite const"},
		"adapter-secrets-answer-enc-31-bytes.json":                              {"adapter-secrets-answer", "/sealed/enc pattern"},
		"adapter-secrets-plaintext-17-secrets.json":                             {"adapter-secrets-plaintext", "/secrets maxItems"},
		"adapter-secrets-plaintext-name-upper-case.json":                        {"adapter-secrets-plaintext", "/secrets/0/name pattern"},
		"adapter-secrets-plaintext-empty-value.json":                            {"adapter-secrets-plaintext", "/secrets/0/value minLength"},
		"resolve-65-addresses.json":                                             {"resolve", "/addresses maxItems"},
		"resolve-without-addresses.json":                                        {"resolve", "/addresses minItems"},
		"resolve-address-space.json":                                            {"resolve", "/addresses/0 pattern"},
		"resolve-address-twice.json":                                            {"resolve", "/addresses uniqueItems"},
		"resolve-answer-covered-true.json":                                      {"resolve-answer", "/results/1/covered const"},
		"resolve-answer-not-covered-with-grant-ref.json":                        {"resolve-answer", "/results/1/grant_ref "},
		"resolve-answer-without-resource-ref.json":                              {"resolve-answer", "/results/0 required resource_ref"},
		"resolve-answer-without-revision.json":                                  {"resolve-answer", "/ required revision"},
		"resolve-answer-public-false.json":                                      {"resolve-answer", "/results/0/public const"},
		"resolve-answer-public-without-resource-ref.json":                       {"resolve-answer", "/results/0 required resource_ref"},
		"resolve-answer-not-covered-public.json":                                {"resolve-answer", "/results/0/public "},
		"resolve-answer-public-without-public-ref.json":                         {"resolve-answer", "/results/0 required public_ref"},
		"resolve-answer-public-ref-without-public.json":                         {"resolve-answer", "/results/0/public_ref "},
		"resolve-answer-not-covered-path.json":                                  {"resolve-answer", "/results/0/path "},
		"resolve-answer-path-empty.json":                                        {"resolve-answer", "/results/0/path minLength; /results/0/path pattern"},
		"resolve-answer-path-brace.json":                                        {"resolve-answer", "/results/0/path pattern"},
		"resolve-answer-path-201.json":                                          {"resolve-answer", "/results/0/path maxLength"},
		"read-public-without-path.json":                                         {"read-public", "/ required path"},
		"read-path-leading-slash.json":                                          {"read", "/path pattern"},
		"read-path-dot-dot.json":                                                {"read", "/path pattern"},
		"read-path-empty-part.json":                                             {"read", "/path pattern"},
		"read-at-space.json":                                                    {"read", "/at pattern"},
		"read-without-at.json":                                                  {"read", "/ required at"},
		"read-answer-content-nul.json":                                          {"read-answer", "/content pattern"},
		"read-answer-without-resolved-at.json":                                  {"read-answer", "/ required resolved_at"},
		"read-answer-content-and-not-found.json":                                {"read-answer", "/content "},
		"read-answer-without-content-or-found.json":                             {"read-answer", "/ required content"},
		"run-credential-access-admin.json":                                      {"run-credential", "/access enum"},
		"run-credential-access-write-no-push.json":                              {"run-credential", "/access enum"},
		"run-credential-purpose-other.json":                                     {"run-credential", "/purpose enum"},
		"run-credential-without-resources.json":                                 {"run-credential", "/resources minItems"},
		"run-credential-work-write-two-resources.json":                          {"run-credential", "/resources maxItems"},
		"run-credential-work-read-251-resources.json":                           {"run-credential", "/resources maxItems"},
		"run-credential-harness-65-resources.json":                              {"run-credential", "/resources maxItems"},
		"run-credential-without-purpose.json":                                   {"run-credential", "/ required purpose"},
		"run-credential-work-with-grant-ref.json":                               {"run-credential", "/ "},
		"run-credential-harness-without-grant-ref.json":                         {"run-credential", "/ required grant_ref"},
		"run-credential-work-without-connection-id.json":                        {"run-credential", "/ required connection_id"},
		"run-credential-harness-with-connection-id.json":                        {"run-credential", "/ "},
		"run-credential-harness-write.json":                                     {"run-credential", "/access const"},
		"run-credential-answer-without-token.json":                              {"run-credential-answer", "/credential required token"},
		"run-credential-answer-without-nested-version.json":                     {"run-credential-answer", "/credential required version"},
		"run-credential-answer-apply-token.json":                                {"run-credential-answer", "/credential/apply/0/token "},
		"run-credential-answer-host-star-dot.json":                              {"run-credential-answer", "/credential/apply/0/hosts/0 "},
		"run-credential-answer-placeholders.json":                               {"run-credential-answer", "/credential/placeholders "},
		"run-credential-answer-token-line-feed.json":                            {"run-credential-answer", "/credential/token pattern"},
		"run-credential-answer-token-carriage-return.json":                      {"run-credential-answer", "/credential/token pattern"},
		"run-credential-answer-token-nul.json":                                  {"run-credential-answer", "/credential/token pattern"},
		"run-credential-answer-token-leading-space.json":                        {"run-credential-answer", "/credential/token pattern"},
		"run-credential-answer-token-trailing-tab.json":                         {"run-credential-answer", "/credential/token pattern"},
		"run-credential-answer-token-16385.json":                                {"run-credential-answer", "/credential/token maxLength"},
		"run-credential-answer-expires-at-without-zone.json":                    {"run-credential-answer", "/credential/expires_at format"},
		"run-credential-answer-methods-empty.json":                              {"run-credential-answer", "/credential/apply/0/methods minItems; /credential/apply/0/methods minItems"},
		"run-credential-answer-methods-duplicate.json":                          {"run-credential-answer", "/credential/apply/0/methods uniqueItems; /credential/apply/0/methods uniqueItems"},
		"run-credential-answer-methods-lower-case.json":                         {"run-credential-answer", "/credential/apply/0/methods/0 enum; /credential/apply/0/methods/0 enum"},
		"run-credential-answer-methods-unknown.json":                            {"run-credential-answer", "/credential/apply/0/methods/0 enum; /credential/apply/0/methods/0 enum"},
		"run-credential-answer-methods-string.json":                             {"run-credential-answer", "/credential/apply/0/methods type; /credential/apply/0/methods type"},
	}
	got := files(t, "fixtures/adapter/invalid")
	if len(got) != len(want) {
		t.Errorf("fixtures/adapter/invalid holds %d documents, and the test expects %d", len(got), len(want))
	}
	for _, f := range got {
		w, ok := want[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected reason", f)
			continue
		}
		doc, err := contracts.Document(f)
		if err != nil {
			t.Fatal(err)
		}
		v, ok := compile(t, w.schema+".schema.json").Validate(doc).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s was accepted", f)
			continue
		}
		if r := strings.Join(leaves(v), "; "); r != w.reason {
			t.Errorf("%s is refused for %q, want %q", f, r, w.reason)
		}
	}
}

// node walks a JSON pointer, "/a/b", from a schema document of the contract, or fails
// the test.
func node(t *testing.T, name, pointer string) map[string]any {
	t.Helper()
	doc, err := contracts.Document(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		m, ok := doc.(map[string]any)
		if !ok {
			t.Fatalf("%s#%s: %q is not in an object", name, pointer, k)
		}
		doc = m[k]
	}
	m, ok := doc.(map[string]any)
	if !ok {
		t.Fatalf("%s#%s is not a schema", name, pointer)
	}
	return m
}

// TestTheItemPatternsRefuseTheFormatFixtures pins that the pattern of an item's
// created_at and url, as source-items.schema.json refers to it, refuses the value of
// each invalid fixture that the format keyword refuses first, and accepts that value
// with the one fault fixed. TestInvalidAdapterFixturesAreRefused checks only the first
// reason, so without this test a pattern could stop refusing these values unnoticed.
func TestTheItemPatternsRefuseTheFormatFixtures(t *testing.T) {
	for name, c := range map[string]struct{ member, bad, good string }{
		"source-items-created-at-hour-24.json":          {"created_at", "2026-10-01T24:00:00Z", "2026-10-01T23:00:00Z"},
		"source-items-created-at-minute-60.json":        {"created_at", "2026-10-01T09:60:00Z", "2026-10-01T09:59:00Z"},
		"source-items-url-bad-percent-escape.json":      {"url", "https://tracker.acme.example/TRK/TRK%2G1", "https://tracker.acme.example/TRK/TRK%2D1"},
		"source-items-url-host-percent-41.json":         {"url", "https://tracker.ex%41mple.example/TRK/TRK-1", "https://tracker.ex%C3%A9mple.example/TRK/TRK-1"},
		"source-items-url-host-percent-7f.json":         {"url", "https://tracker.ex%7Fmple.example/TRK/TRK-1", "https://tracker.ex%FFmple.example/TRK/TRK-1"},
		"source-items-url-after-bracket-letters.json":   {"url", "https://[2001:db8::1]ab/TRK/TRK-1", "https://[2001:db8::1]:8443/TRK/TRK-1"},
		"source-items-url-after-bracket-dot-digit.json": {"url", "https://[2001:db8::1].5/TRK/TRK-1", "https://[2001:db8::1]/TRK/TRK-1"},
	} {
		if b := read(t, "fixtures/adapter/invalid/"+name); !bytes.Contains(b, []byte(`"`+c.member+`": "`+c.bad+`"`)) {
			t.Errorf("%s contains no %s %q", name, c.member, c.bad)
		}
		member := node(t, "source-items.schema.json", "/$defs/item/properties/"+c.member)
		ref, _ := member["$ref"].(string)
		file, pointer, ok := strings.Cut(ref, "#")
		if !ok {
			t.Fatalf("source-items.schema.json: the item's %s refers to %q, not to a definition", c.member, ref)
		}
		pattern, ok := node(t, file, pointer)["pattern"].(string)
		if !ok {
			t.Fatalf("%s: the item's %s has no pattern", ref, c.member)
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			t.Fatalf("%s: the pattern of the item's %s does not compile: %v", ref, c.member, err)
		}
		if re.MatchString(c.bad) {
			t.Errorf("%s: the pattern of the item's %s accepts %q", name, c.member, c.bad)
		}
		if !re.MatchString(c.good) {
			t.Errorf("%s: the pattern of the item's %s refuses %q", name, c.member, c.good)
		}
	}
}

// TestATargetIsACollectionWithAnOptionalAddress pins definitions.schema.json,
// $defs.target: a collection ref is required, the address is optional and has a system
// and a path, and a target with a system and a path and no collection is refused. It
// also pins that each schema that refers to a target refuses that shape.
func TestATargetIsACollectionWithAnOptionalAddress(t *testing.T) {
	const address = `{"system":"code.example.com","path":"acme/shop"}`
	schema := compile(t, "definitions.schema.json#/$defs/target")
	for _, c := range []struct {
		name, doc string
		ok        bool
	}{
		{"a collection and no address", `{"collection":"AP_1234"}`, true},
		{"a collection and an address", `{"collection":"R_1001","address":` + address + `}`, true},
		{"a collection of 200 characters", `{"collection":"` + strings.Repeat("a", 200) + `"}`, true},
		{"no collection", `{"address":` + address + `}`, false},
		{"an empty object", `{}`, false},
		{"system and path with no collection", address, false},
		{"system and path beside the collection, which a reader ignores", `{"collection":"R_1001","system":"code.example.com","path":"acme/shop"}`, true},
		{"an empty collection", `{"collection":""}`, false},
		{"a collection of 201 characters", `{"collection":"` + strings.Repeat("a", 201) + `"}`, false},
		{"a collection that is a number", `{"collection":1001}`, false},
		{"an address that is null", `{"collection":"R_1001","address":null}`, false},
		{"an address with no path", `{"collection":"R_1001","address":{"system":"code.example.com"}}`, false},
		{"an address with no system", `{"collection":"R_1001","address":{"path":"acme/shop"}}`, false},
		{"an address with an empty path", `{"collection":"R_1001","address":{"system":"code.example.com","path":""}}`, false},
		{"an address with a path of 200 characters", `{"collection":"R_1001","address":{"system":"code.example.com","path":"` + strings.Repeat("a", 200) + `"}}`, true},
		{"an address with a path of 201 characters", `{"collection":"R_1001","address":{"system":"code.example.com","path":"` + strings.Repeat("a", 201) + `"}}`, false},
		{"an address with a path with a line feed", `{"collection":"R_1001","address":{"system":"code.example.com","path":"acme/\nshop"}}`, false},
		{"an address with a path with a tab", `{"collection":"R_1001","address":{"system":"code.example.com","path":"acme/\tshop"}}`, false},
		{"an address with a path with U+007F", `{"collection":"R_1001","address":{"system":"code.example.com","path":"acme/\u007fshop"}}`, false},
		{"an address with a system in upper case", `{"collection":"R_1001","address":{"system":"Code.example.com","path":"acme/shop"}}`, false},
		{"an address with a system and a port", `{"collection":"R_1001","address":{"system":"code.example.com:8443","path":"acme/shop"}}`, false},
		{"an address with another member, which a reader ignores", `{"collection":"R_1001","address":{"system":"code.example.com","path":"acme/shop","port":1}}`, true},
	} {
		if err := validate(schema, []byte(c.doc)); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	// Each schema that refers to a target refuses, in place of the target, a system and
	// a path with no collection, and an address path with a control character.
	withPath := func(p string) map[string]any {
		return map[string]any{"collection": "R_1001", "address": map[string]any{"system": "code.example.com", "path": p}}
	}
	refused := []struct {
		name   string
		target map[string]any
	}{
		{"a system and a path and no collection", map[string]any{"system": "code.example.com", "path": "acme/shop"}},
		{"an address path with a line feed", withPath("acme/\nshop")},
		{"an address path with a tab", withPath("acme/\tshop")},
		{"an address path with U+007F", withPath("acme/\x7fshop")},
		{"an address path with U+0000", withPath("acme/\x00shop")},
	}
	for _, f := range []struct {
		file   string
		schema *jsonschema.Schema
		where  func(doc map[string]any) map[string]any
	}{
		{"fixtures/adapter/source-collections/code-host.json", compile(t, "source-collections.schema.json"),
			func(d map[string]any) map[string]any { return d["collections"].([]any)[0].(map[string]any) }},
		{"fixtures/adapter/source-items/code-host-event.json", compile(t, "source-items.schema.json"),
			func(d map[string]any) map[string]any { return d["items"].([]any)[0].(map[string]any) }},
		{"fixtures/adapter/changes/change-request-pull-request.json", compile(t, "changes.schema.json"),
			func(d map[string]any) map[string]any { return d["changes"].([]any)[0].(map[string]any) }},
		{"fixtures/adapter/changes-submitted/pull-request-created.json", compile(t, "changes-submitted.schema.json"),
			func(d map[string]any) map[string]any { return d }},
		{"fixtures/adapter/changes-failed/change-request-target-gone.json", compile(t, "changes-failed.schema.json"),
			func(d map[string]any) map[string]any { return d }},
	} {
		var doc map[string]any
		if err := json.Unmarshal(read(t, f.file), &doc); err != nil {
			t.Fatal(err)
		}
		holder := f.where(doc)
		if _, ok := holder["target"].(map[string]any)["collection"]; !ok {
			t.Errorf("%s: the target has no collection", f.file)
		}
		for _, r := range refused {
			holder["target"] = r.target
			b, _ := json.Marshal(doc)
			if err := validate(f.schema, b); err == nil {
				t.Errorf("%s: the target with %s is accepted", f.file, r.name)
			}
		}
	}
	for _, f := range []struct {
		fsys   fs.FS
		file   string
		schema *jsonschema.Schema
	}{
		{contracts.RunFS, "fixtures/documents/explore.json", func() *jsonschema.Schema {
			s, err := contracts.CompileRun("documents.schema.json")
			if err != nil {
				t.Fatal(err)
			}
			return s
		}()},
		{contracts.ExploreFS, "fixtures/inputs/first-attempt.json", func() *jsonschema.Schema {
			s, err := contracts.CompileExplore("inputs.schema.json")
			if err != nil {
				t.Fatal(err)
			}
			return s
		}()},
	} {
		raw, err := fs.ReadFile(f.fsys, f.file)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if err := validate(f.schema, raw); err != nil {
			t.Errorf("%s: %v", f.file, err)
		}
		for _, r := range refused {
			doc["target"] = r.target
			b, _ := json.Marshal(doc)
			if err := validate(f.schema, b); err == nil {
				t.Errorf("%s: the target with %s is accepted", f.file, r.name)
			}
		}
	}
}

// TestARunCredentialHasTheResourcesOfItsPurposeAndAccess pins how many resources a run
// credential call has: 1 to 64 for the purpose harness, 1 to 250 for the purpose work with
// the access read, and exactly 1 for the purpose work with the access write. A count past
// a bound is refused for maxItems alone, and none is refused for minItems alone.
func TestARunCredentialHasTheResourcesOfItsPurposeAndAccess(t *testing.T) {
	schema := compile(t, "run-credential.schema.json")
	call := func(purpose, access string, n int) map[string]any {
		doc := map[string]any{"version": json.Number("1"), "time": "2026-10-15T12:00:00Z", "access": access, "purpose": purpose}
		if purpose == "work" {
			doc["connection_id"] = "ac_0123456789abcdef"
		} else {
			doc["grant_ref"] = "G_1"
		}
		resources := []any{}
		for i := 1; i <= n; i++ {
			resources = append(resources, fmt.Sprintf("C_%d", 2000+i))
		}
		doc["resources"] = resources
		return doc
	}
	for _, c := range []struct {
		purpose, access string
		n               int
		want            string
	}{
		{"harness", "read", 0, "/resources minItems"},
		{"harness", "read", 1, ""},
		{"harness", "read", 64, ""},
		{"harness", "read", 65, "/resources maxItems"},
		{"work", "read", 0, "/resources minItems"},
		{"work", "read", 1, ""},
		{"work", "read", 2, ""},
		{"work", "read", 250, ""},
		{"work", "read", 251, "/resources maxItems"},
		{"work", "write", 0, "/resources minItems"},
		{"work", "write", 1, ""},
		{"work", "write", 2, "/resources maxItems"},
		{"work", "write", 250, "/resources maxItems"},
	} {
		got := ""
		if v, ok := schema.Validate(call(c.purpose, c.access, c.n)).(*jsonschema.ValidationError); ok {
			got = strings.Join(leaves(v), "; ")
		}
		if got != c.want {
			t.Errorf("a %s call with the access %s and %d resources is refused for %q, want %q", c.purpose, c.access, c.n, got, c.want)
		}
	}
}

// TestConnectionHeldIsListedBesideGrantTaken pins that connection_held is a reason of the
// connect return, after grant_taken. It pins that the adapter treats it as final, as
// grant_taken, and that Qory Apiary checks it after grant_taken. It pins that the
// descriptions of the grant report, of its refusals and of the connect return mention it,
// with the fix for the person. A reason that the connect return does not list is refused.
func TestConnectionHeldIsListedBesideGrantTaken(t *testing.T) {
	const fix = "Disconnect the account that is connected first, then connect again. A connection has one account."
	connectReturn := node(t, "connect-return.schema.json", "/properties/reason")
	var reasons []string
	for _, r := range connectReturn["enum"].([]any) {
		reasons = append(reasons, r.(string))
	}
	i := slices.Index(reasons, "grant_taken")
	if i < 0 || i+1 >= len(reasons) || reasons[i+1] != "connection_held" {
		t.Errorf("the reasons of the connect return are %v, want connection_held right after grant_taken", reasons)
	}
	description := func(schema string) string {
		doc, err := contracts.Document(schema)
		if err != nil {
			t.Fatal(err)
		}
		d, _ := doc.(map[string]any)["description"].(string)
		return d
	}
	for _, c := range []struct{ name, text string }{
		{"the reason of connect-return.schema.json", connectReturn["description"].(string)},
		{"grant.schema.json", description("grant.schema.json")},
	} {
		if !strings.Contains(c.text, "connection_held") || !strings.Contains(c.text, fix) {
			t.Errorf("%s: the description does not mention connection_held with %q", c.name, fix)
		}
	}
	for _, c := range []struct{ schema, want string }{
		{"grant.schema.json", "409 connection_held"},
		{"grant.schema.json", "On 409 grant_taken or 409 connection_held, to the first report or to one sent again, the adapter stops sending that report at once, drops the grant from its state"},
		{"grant.schema.json", "then 409 grant_taken, then 409 connection_held, for grant_ref"},
		{"refusal.schema.json", "pass_unknown, then grant_taken, and then connection_held"},
		{"refusal.schema.json", "409 connection_held, a grant report whose grant_ref differs"},
	} {
		if !strings.Contains(description(c.schema), c.want) {
			t.Errorf("%s: the description does not contain %q", c.schema, c.want)
		}
	}
	schema := compile(t, "connect-return.schema.json")
	var doc map[string]any
	if err := json.Unmarshal(read(t, "fixtures/adapter/connect-return/refused-connection-held.json"), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["reason"] != "connection_held" {
		t.Errorf("refused-connection-held.json has the reason %v", doc["reason"])
	}
	doc["reason"] = "connection_holding"
	b, _ := json.Marshal(doc)
	if err := validate(schema, b); err == nil {
		t.Error("a connect return with an unlisted reason is accepted")
	}
}

// TestTheAnswerPathLimitIsStatedAndMatchesForager pins that the Forager contract limits
// the apply of a sealed value, and an entry of the run configuration, to 16 items, and the
// paths of an item to 32, which makes 512 paths. It pins that run-credential.schema.json
// and run-credential-answer.schema.json state that limit and the refusal
// resource_not_covered, and that the refusal codes list the case.
func TestTheAnswerPathLimitIsStatedAndMatchesForager(t *testing.T) {
	read := func(name string) map[string]any {
		doc, err := foragercontracts.Document(name)
		if err != nil {
			t.Fatal(err)
		}
		return doc.(map[string]any)
	}
	at := func(doc map[string]any, keys ...string) map[string]any {
		for _, k := range keys {
			doc = doc[k].(map[string]any)
		}
		return doc
	}
	configuration := read("run-configuration.schema.json")
	sealed := read("sealed-plaintext.schema.json")
	for _, c := range []struct {
		where string
		got   any
		want  string
	}{
		{"the apply of an entry of the run configuration", at(configuration, "$defs", "host_credential", "properties", "apply")["maxItems"], "16"},
		{"the apply of a sealed value", at(sealed, "properties", "values", "items", "properties", "apply")["maxItems"], "16"},
		{"the paths of an apply item", at(configuration, "$defs", "credential_paths")["maxItems"], "32"},
	} {
		if fmt.Sprint(c.got) != c.want {
			t.Errorf("Forager limits %s to %v, and the contract states %s", c.where, c.got, c.want)
		}
	}
	if ref := at(configuration, "$defs", "apply", "properties", "paths")["$ref"]; ref != "#/$defs/credential_paths" {
		t.Errorf("the paths of an apply item are %v, want #/$defs/credential_paths", ref)
	}
	const limit = "An adapter covers N resources only when N × p + c ≤ 512. Here p is the number of path entries that one resource adds across all apply items. c is the number of paths that belong to no single resource, such as a template without {target.path}. It covers fewer when paths of different items cannot share one list of 32. It refuses a call over its limit with 403 resource_not_covered."
	for _, c := range []struct{ schema, want string }{
		{"run-credential.schema.json", "The answer has at most 512 paths (run-credential-answer.schema.json). " + limit},
		{"run-credential.schema.json", overlapRefusal + ";"},
		{"run-credential-answer.schema.json", "The answer has at most 16 apply items of 1 to 32 paths each, 512 paths together."},
		{"run-credential-answer.schema.json", limit},
		{"run-credential-answer.schema.json", "In the Forager contract, several host credentials may claim one host (run-configuration.schema.json, $defs.apply). They may do so when each item on the host has paths and no path of one overlaps a path of another. The Forager gateway checks each apply item of an entry that way."},
		{"refusal.schema.json", overlapRefusal + ";"},
	} {
		d, err := contracts.Document(c.schema)
		if err != nil {
			t.Fatal(err)
		}
		if text, _ := d.(map[string]any)["description"].(string); !strings.Contains(text, c.want) {
			t.Errorf("%s: the description does not contain %q", c.schema, c.want)
		}
	}
	// The CHANGELOG and the Go comment wrap the sentences, and the CHANGELOG sets code in
	// backticks, so the needle is compared with the words of each file alone.
	words := func(s string) string {
		s = strings.NewReplacer("`", "", "\n// ", " ", "\n//\n", " ").Replace(s)
		return strings.Join(strings.Fields(s), " ")
	}
	for _, file := range []string{"../CHANGELOG.md", "adapter.go"} {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(words(string(b)), limit) {
			t.Errorf("%s does not contain the limit %q", file, limit)
		}
	}
	const resources = "The paths of the answer limit how many resources one call covers (run-credential-answer.schema.json)."
	if text, _ := node(t, "run-credential.schema.json", "/properties/resources")["description"].(string); !strings.Contains(text, resources) {
		t.Errorf("run-credential.schema.json: the description of resources does not contain %q", resources)
	}
}

// The sentences of the source apply of description.schema.json about how Qory Apiary
// fills the templates for a run with no target. The source apply has the first and the
// last, and $defs.apply has all of them, with the sentences about a covered and an
// overlapping path between them.
const (
	exploreFill        = "For a run with no target, such as Explore, Qory Apiary fills the templates of an item one after another, each for every resource in the order of the call's resources."
	exploreSplit       = "It puts the filled paths into items of at most 32 paths, in that order."
	exploreSplitBy     = "Qory Apiary puts the filled paths into items of at most 32 paths, in the order in which it filled them."
	exploreFillItems   = "Each item has the hosts, scheme, username, header and methods of the description item it came from. Each such item is a valid Forager apply item."
	exploreDropGroup   = "Before Qory Apiary splits the filled paths into items, it drops a covered path only among paths that share host, scheme, username, header and methods."
	exploreMethods     = "Two items share methods when they list the same methods in any order, or when neither lists any; an item that lists all seven methods and an item that lists none do not share them."
	exploreEveryHost   = "A path of an item is dropped only when, on every host of the item, a path of the group of that host covers it."
	exploreSomeHosts   = "If it is covered on some hosts of the item and not on others, the adapter refuses the call with 403 resource_not_covered."
	exploreKeepFirst   = "Of two equal paths, Qory Apiary keeps the first: the one of the earlier item in the description, then the earlier path in one item."
	exploreExample     = "For example, an item on host a with the path /x, then an item on hosts a and b with the path /x: the adapter refuses the call, because the second item's path is covered on a and not on b."
	exploreSameAccess  = "Inside such a group the entry then grants the same access."
	exploreBetween     = "An equal or covered path between groups that differ in scheme, username or header on one host is refused: the adapter refuses it with 403 resource_not_covered."
	exploreMethodsOnly = "Items that differ only in methods are different groups, so an equal or covered path in them is not left out and is not refused."
	exploreNeither     = "The adapter also refuses with 403 resource_not_covered a call whose filled paths still overlap on one host after that step, where neither path covers the other."
	exploreChunk       = "A chunked item never has an empty path list."
	exploreCovers      = "A path covers another when every request path that matches the other also matches it. Forager's CoversPath (policy/policy.go) returns this, and /group/* covers /group/sub/repo/*."
	exploreOverlaps    = "Two paths overlap when one request path can match both. Forager's OverlapPaths (policy/policy.go) returns this, and it counts a pair it cannot decide as overlapping."
	// overlapRefusal is the clause of the refusal list of 403 resource_not_covered.
	overlapRefusal = "or the paths of the resources do not fit in the answer (run-credential-answer.schema.json), or the filled paths overlap on one host (description.schema.json, $defs.apply)"
)

// TestAConnectionHasAtMostOneGrantThatHasNotEnded pins the texts of one account for each
// connection: the description of the grant report and of its grant_ref, the description
// of the definitions, and the path that fills {target.path} for a run with no target.
func TestAConnectionHasAtMostOneGrantThatHasNotEnded(t *testing.T) {
	const one = "A connection has at most one grant that has not ended, for one external account at the source."
	for _, c := range []struct{ schema, pointer, want string }{
		{"grant.schema.json", "", one + " grant_ref is the adapter's ref to that grant, stable for that account."},
		{"grant.schema.json", "/properties/grant_ref", "While the connection has a grant that has not ended, a report with another grant_ref is refused with 409 connection_held."},
		{"definitions.schema.json", "", one + " The adapter reports that grant with POST /v1/grants"},
		{"description.schema.json", "/properties/roles/properties/source/properties/apply", exploreFill + " " + exploreSplit + " " + exploreFillItems},
	} {
		doc, err := contracts.Document(c.schema)
		if err != nil {
			t.Fatal(err)
		}
		holder := doc.(map[string]any)
		if c.pointer != "" {
			holder = node(t, c.schema, c.pointer)
		}
		if text, _ := holder["description"].(string); !strings.Contains(text, c.want) {
			t.Errorf("%s%s: the description does not contain %q", c.schema, c.pointer, c.want)
		}
	}
}

// TestOneAccountConnectsAndExploreFillsTemplatesForEachResource pins the texts of the
// connect pass and the connection id about one external account that connects to a
// connection, and the texts of the source apply about how Qory Apiary fills the templates
// for a run with no target.
func TestOneAccountConnectsAndExploreFillsTemplatesForEachResource(t *testing.T) {
	const apply = "/properties/roles/properties/source/properties/apply"
	for _, c := range []struct{ schema, pointer, want string }{
		{"description.schema.json", apply, exploreFill + " " + exploreSplit + " " + exploreFillItems},
		{"description.schema.json", "/$defs/apply", "so each item that Qory Apiary fills from this item is a valid Forager apply item. " + exploreFill + " " + exploreDropGroup + " " + exploreMethods + " " + exploreEveryHost + " " + exploreSameAccess + " " + exploreSomeHosts + " " + exploreKeepFirst + " " + exploreExample + " " + exploreBetween + " " + exploreMethodsOnly + " " + exploreNeither + " " + exploreSplitBy + " " + exploreChunk + " " + exploreCovers + " " + exploreOverlaps + " " + exploreFillItems},
		{"description.schema.json", "/$defs/apply/properties/paths", "For a run with no target, a template with {target.path} gives one path per resource. A template without it gives one path."},
		{"description.schema.json", "/$defs/apply/properties/paths", "A template has no space character and no { or } other than in the placeholder {target.path}, which it contains at most once. A space character is"},
		{"description.schema.json", "/$defs/apply/properties/paths", "Before it fills any template, Qory Apiary refuses a target path with a space character, {, }, .., //, *, ? or #. Qory Apiary also refuses a target path with a segment ., a backslash, a %, a first / or a final /. It refuses a target path with a segment that starts with ; or .; too. Forager's UnclearPath (policy/policy.go) refuses a filled path with a . segment, a backslash, //, or %2f, %5c, %2e or %25 in any case. UnclearPath also refuses a segment that is not empty when its part before the first ; or %3b, in any case, is empty. It refuses the segment too when that part is a single dot or two dots. The refusals of .. and % in Qory Apiary cover ..;x and %3b. So each filled path is in the grammar of credential_paths in Forager's run-configuration.schema.json ($defs.credential_paths). That grammar allows { and } only as the whole segment {}, which a target path cannot contain."},
		{"definitions.schema.json", "/$defs/address_path", "The path of a place in the address of a target, 1 to 200 characters. The path has no control character, U+0000 to U+001F or U+007F, and no { or }. A { or } is refused because Qory Apiary fills a path template with this path. credential_paths in Forager's run-configuration.schema.json ($defs.credential_paths) allows { and } only as the whole segment {}."},
		{"connect-pass.schema.json", "", "or of a live connection that the person connects one external account to. While the connection has a grant that has not ended, only the same external account connects again, and its grant is replaced. Another account ends in 409 connection_held."},
		{"connect-pass.schema.json", "/properties/connection_id", "the live connection that the person connects one external account to, as Qory Apiary issued it."},
		{"definitions.schema.json", "/$defs/connection_id", "connects one external account to it, or replaces the grant of the account that is connected (grant.schema.json)."},
	} {
		doc, err := contracts.Document(c.schema)
		if err != nil {
			t.Fatal(err)
		}
		holder := doc.(map[string]any)
		if c.pointer != "" {
			holder = node(t, c.schema, c.pointer)
		}
		if text, _ := holder["description"].(string); !strings.Contains(text, c.want) {
			t.Errorf("%s%s: the description does not contain %q", c.schema, c.pointer, c.want)
		}
	}
	changelog, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"connection, which connects one external account to a connection, or replaces the grant\n  of that account.",
		"A connect pass may be for a live connection, which connects\n  one external account to a connection, or replaces the grant of that account.",
	} {
		if !strings.Contains(string(changelog), want) {
			t.Errorf("CHANGELOG.md does not contain %q", want)
		}
	}
	flat := strings.Join(strings.Fields(strings.ReplaceAll(string(changelog), "`", "")), " ")
	for _, want := range []string{
		"Fill the source apply templates of a run with no target, such as Explore, for each resource of the run-credential call. Qory Apiary fills the templates of an item one after another, each for every resource.",
		"It splits the filled paths into items of at most 32 paths. Before that, it drops a covered path among paths that share host, scheme, username, header and methods.",
		"A path of an item is dropped only when, on every host of the item, a path of the group of that host covers it. If it is covered on some hosts of the item and not on others, the adapter refuses the call with 403 resource_not_covered. Of two equal paths, Qory Apiary keeps the first: the one of the earlier item in the description, then the earlier path in one item.",
		"Qory Apiary refuses a target path with a segment ., a backslash or a % before it fills a template. It refuses a first /, a final / and a segment that starts with ; or .; too. Before this release it refused only .., //, *, ?, # and a space character. Forager's UnclearPath refuses a filled path with a . segment, a backslash, //, or %2f, %5c, %2e or %25 in any case. It also refuses a segment that is not empty when its part before the first ; or %3b, in any case, is empty. It refuses the segment too when that part is a single dot or two dots. The refusals of .. and % cover ..;x and %3b.",
		"Two items on one host that differ in scheme, username or header may not have equal, covered or overlapping paths. The adapter refuses such a call with 403 resource_not_covered.",
		"The read access of the run covers every destination of the workspace from the start and does not grow during the session.",
		"The address_path definition of definitions.schema.json refuses { and } in the address.path of every target, and in run.target of diagnostics.schema.json. Before this release it accepted them.",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("CHANGELOG.md does not contain %q", want)
		}
	}
}

// TestADestinationIsAnIdAndATarget pins definitions.schema.json, $defs.destination: id and
// target are required, id is tg_ and 16 characters of Crockford base32 in lower case, and
// target is a $defs.target. It also pins that [contracts.Destination] decodes a destination.
func TestADestinationIsAnIdAndATarget(t *testing.T) {
	schema := compile(t, "definitions.schema.json#/$defs/destination")
	const target = `{"collection":"R_1001","address":{"system":"code.example.com","path":"acme/shop"}}`
	for _, c := range []struct {
		name, doc string
		ok        bool
	}{
		{"an id and a target", `{"id":"tg_0123456789abcdef","target":` + target + `}`, true},
		{"an id and a target with no address", `{"id":"tg_0123456789abcdef","target":{"collection":"R_1001"}}`, true},
		{"an id with every letter that the alphabet has", `{"id":"tg_abcdefghjkmnpqrs","target":{"collection":"R_1001"}}`, true},
		{"an id with the letters t to z", `{"id":"tg_tvwxyz0123456789","target":{"collection":"R_1001"}}`, true},
		{"no id", `{"target":` + target + `}`, false},
		{"no target", `{"id":"tg_0123456789abcdef"}`, false},
		{"an id with 15 characters", `{"id":"tg_0123456789abcde","target":` + target + `}`, false},
		{"an id with 17 characters", `{"id":"tg_0123456789abcdefg","target":` + target + `}`, false},
		{"an id with an upper-case letter", `{"id":"tg_0123456789ABCDEF","target":` + target + `}`, false},
		{"an id with the letter i", `{"id":"tg_0123456789abcdei","target":` + target + `}`, false},
		{"an id with the letter l", `{"id":"tg_0123456789abcdel","target":` + target + `}`, false},
		{"an id with the letter o", `{"id":"tg_0123456789abcdeo","target":` + target + `}`, false},
		{"an id with the letter u", `{"id":"tg_0123456789abcdeu","target":` + target + `}`, false},
		{"an id with another prefix", `{"id":"ac_0123456789abcdef","target":` + target + `}`, false},
		{"an id that is a number", `{"id":1,"target":` + target + `}`, false},
		{"a target with no collection", `{"id":"tg_0123456789abcdef","target":{"address":{"system":"code.example.com","path":"acme/shop"}}}`, false},
		{"a collection beside the id, which a reader ignores", `{"id":"tg_0123456789abcdef","collection":"R_1001","target":` + target + `}`, true},
	} {
		if err := validate(schema, []byte(c.doc)); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	var d contracts.Destination
	if err := json.Unmarshal([]byte(`{"id":"tg_0123456789abcdef","target":`+target+`}`), &d); err != nil {
		t.Fatal(err)
	}
	want := contracts.Destination{ID: "tg_0123456789abcdef", Target: contracts.Target{Collection: "R_1001",
		Address: &contracts.TargetAddress{System: "code.example.com", Path: "acme/shop"}}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("the destination decodes to %+v, want %+v", d, want)
	}
}

// TestTypesMarshalToTheirSchemas marshals one value of each request and answer type,
// with its optional members left out where it has them, and validates it against its
// schema, so the types and the schemas cannot drift apart.
func TestTypesMarshalToTheirSchemas(t *testing.T) {
	now := contracts.FormatTime(time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC))
	interval := 600
	reason := "Fixed"
	listing := contracts.Listing{ID: "items-1", Part: 1, StartedAt: now, Complete: true}
	person := contracts.Person{Name: "Ada Example", Kind: "person"}
	target := &contracts.Target{Collection: "SHOP", Address: &contracts.TargetAddress{System: "code.example.com", Path: "acme/shop"}}
	noItems := false
	const request = "av_7k2m9q4v1x8z3c5d"
	commitB := strings.Repeat("b", 40)
	place := contracts.Target{Collection: "SUPPORT"}
	values := []struct {
		schema string
		v      any
	}{
		{"adapter", contracts.Adapter{Version: contracts.Version, Time: now, ConnectURL: "https://adapter.example.com/connect",
			Sync:        contracts.Sync{DefaultInterval: 900, MinimumInterval: 60, SendsChanges: true},
			Description: read(t, "fixtures/example-tracker.json")}},
		{"source-collections", contracts.SourceCollections{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef",
			Listing: listing}},
		{"source-collections", contracts.SourceCollections{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef",
			Listing: listing,
			Collections: []contracts.Collection{
				{Ref: "TRK", URL: "https://tracker.acme.example/TRK", Title: "Tracker", GrantRef: "G_1"},
				{Ref: "SHOP", URL: "https://code.example.com/acme/shop", Title: "acme/shop", GrantRef: "G_1", Target: target, EnvironmentRef: "env-3f2a91c4", DefaultRef: "main"},
				{Ref: "DOCS", URL: "https://code.example.com/acme/docs", Title: "acme/docs", GrantRef: "G_2", Items: &noItems},
			}}},
		{"source-items", contracts.SourceItems{Version: contracts.Version, Time: now, CollectionRef: "TRK", Listing: &listing,
			Items: []contracts.Item{
				{Ref: "TRK-1", URL: "https://tracker.acme.example/TRK/TRK-1", Title: "Checkout fails", BodyFormat: "markdown",
					FiledBy: person, State: "open", CreatedAt: now, UpdatedAt: now},
				{Ref: "TRK-2", URL: "https://tracker.acme.example/TRK/TRK-2", Key: "TRK-2", Type: "bug", Title: "Prices without tax",
					Body: "Shown **without** tax.", BodyFormat: "markdown", FiledBy: person, Labels: []string{"bug"},
					State: "closed", StateReason: &reason, CommentCount: 3, CreatedAt: now, UpdatedAt: now, Target: target,
					Truncated: []string{"title", "body", "labels"}},
			}}},
		{"source-items", contracts.SourceItems{Version: contracts.Version, Time: now, CollectionRef: "TRK",
			Items: []contracts.Item{{Ref: "TRK-1", URL: "https://tracker.acme.example/TRK/TRK-1", Title: "Checkout fails",
				BodyFormat: "text", FiledBy: person, State: "open", CreatedAt: now, UpdatedAt: now}}}},
		{"changes-seen", contracts.ChangesSeen{Version: contracts.Version, Time: now, CollectionRef: "R_1001", Listing: &listing,
			Changes: []contracts.SeenChange{
				{Ref: "34", URL: "https://code.example.com/acme/shop/pull/34", ChangeKind: "pull-request", Title: "Delivery date on the order page",
					Links: []string{"https://code.example.com/acme/shop/issues/12"}, URLs: []string{"https://tracker.example.com/browse/SHOP-12"},
					Texts: []string{"shop-12-delivery-date", "Show the delivery date on the order page"}, WritePath: "shop-12-delivery-date", BaseRef: "main",
					AuthorName: "Dana Example", CreatedAt: now, Body: "Shows the **delivery date**.", BodyFormat: "markdown"},
				{Ref: "35", URL: "https://code.example.com/acme/shop/pull/35", ChangeKind: "pull-request", Title: "Fix the empty cart total"},
			}}},
		{"changes-seen", contracts.ChangesSeen{Version: contracts.Version, Time: now, CollectionRef: "R_1001",
			Changes: []contracts.SeenChange{{Ref: "34", URL: "https://code.example.com/acme/shop/pull/34", ChangeKind: "pull-request",
				Title: "Delivery date on the order page"}}}},
		{"source-item-comments", contracts.SourceItemComments{Version: contracts.Version, Time: now, ItemRef: "TRK-1",
			Complete: &contracts.CommentsComplete{Since: now},
			Comments: []contracts.Comment{
				{Ref: "C-1", URL: "https://tracker.acme.example/TRK/TRK-1#C-1", Author: person, Body: "Seen too.",
					BodyFormat: "text", CreatedAt: now, UpdatedAt: now},
				{Ref: "C-2", URL: "https://tracker.acme.example/TRK/TRK-1#C-2", Author: contracts.Person{Name: "Tracker bot", Kind: "automation"},
					BodyFormat: "text", CreatedAt: now, UpdatedAt: now, Deleted: true, Truncated: []string{"author.name"}},
			}}},
		{"source-item-comments", contracts.SourceItemComments{Version: contracts.Version, Time: now, ItemRef: "acme/shop#12",
			Comments: []contracts.Comment{
				{Ref: "C-31", URL: "https://code.example.com/acme/shop/items/12#C-31", CommentID: "sc_7k2m9q4v1x8z3c5d",
					Author: contracts.Person{Name: "Example integration", Kind: "automation"},
					Body:   "Dana Example wrote in Qory Apiary:\n\nSeen too.", BodyFormat: "markdown", CreatedAt: now, UpdatedAt: now},
			}}},
		{"sources-disconnect", contracts.SourcesDisconnect{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef", CollectionRef: "TRK"}},
		{"connections-disconnect", contracts.ConnectionsDisconnect{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef"}},
		{"changes", contracts.Changes{Version: contracts.Version, Revision: contracts.Revision, Cursor: "c_1"}},
		{"changes", contracts.Changes{Version: contracts.Version, Revision: contracts.Revision, Cursor: "c_2", Changes: []contracts.Change{
			{Kind: contracts.ChangeWorkItem, WorkItemID: "wi_1", Ref: "TRK-1", Status: "taken_in", URL: "https://control.example.com/work-items/wi_1"},
			{Kind: contracts.ChangeCollection, CollectionRef: "TRK", Status: "linked"},
			{Kind: contracts.ChangeSync},
			{Kind: contracts.ChangeSync, Interval: &interval},
			{Kind: contracts.ChangeComment, CommentID: "sc_7k2m9q4v1x8z3c5d", Ref: "TRK-1", AuthorName: "Dana Example", Body: "Seen too."},
			{Kind: contracts.ChangeRequest, ChangeRequestID: request, ChangeKind: "pull-request", Target: target,
				Title: "Show delivery dates", Data: json.RawMessage(`{"branch":"qory/wi_1","head":{"collection":"R_1001","address":{"system":"code.example.com","path":"` + commitB + `"}}}`)},
			{Kind: contracts.ChangeRequest, ChangeRequestID: request, ChangeKind: "pull-request", Target: target, Ref: "TRK-1",
				Title: "Show delivery dates", Text: "The page lists dates.", HandedOver: true,
				Previous: &contracts.ChangePrevious{Title: "Show dates",
					Address: &contracts.ChangeAddress{URL: "https://code.example.com/acme/shop/pull/34", Ref: "34"}},
				Data: json.RawMessage(`{"draft":true}`)},
			{Kind: contracts.ChangeRequest, ChangeRequestID: request, ChangeKind: "reply", Target: &place,
				Title: "Thanks for the report", Data: json.RawMessage(`{"bids":[{"bid":1.25}]}`)},
		}}},
		{"changes-failed", contracts.ChangesFailed{Version: contracts.Version, Time: now, CommentID: "sc_7k2m9q4v1x8z3c5d", Reason: "too_long"}},
		{"changes-failed", contracts.ChangesFailed{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: target, Reason: "target_gone"}},
		{"changes-failed", contracts.ChangesFailed{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: &place, Reason: "refused",
			Detail: "Shorten the title, then try again. The target returned 422: title is too long."}},
		{"changes-submitted", contracts.ChangesSubmitted{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: *target, Data: json.RawMessage(`{"commits":[{"commit":"` + commitB + `"}]}`)}},
		{"changes-submitted", contracts.ChangesSubmitted{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: *target, Action: contracts.ChangeCreated,
			Address: &contracts.ChangeAddress{URL: "https://code.example.com/acme/shop/pull/34", Ref: "34"},
			Data:    json.RawMessage(`{"draft":{"number":34,"state":"draft"}}`)}},
		{"changes-submitted", contracts.ChangesSubmitted{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: place, Action: contracts.ChangeKept,
			Address: &contracts.ChangeAddress{URL: "https://support.example.org/cases/CASE-1042"}}},
		{"changes-submitted", contracts.ChangesSubmitted{Version: contracts.Version, Time: now, ChangeRequestID: request,
			Target: contracts.Target{Collection: "CAMPAIGNS"}, Action: contracts.ChangeUpdated,
			Address: &contracts.ChangeAddress{URL: "https://ads.example.org/campaigns/spring-sale"}, Applied: []contracts.AppliedItem{
				{Item: contracts.Target{Collection: "CAMPAIGNS", Address: &contracts.TargetAddress{System: "ads.example.org", Path: "spring-sale"}},
					Before: &contracts.AppliedValue{Value: "1.50", Currency: "EUR"}, Now: &contracts.AppliedValue{Value: "1.25", Currency: "EUR"},
					URL: "https://ads.example.org/campaigns/spring-sale"},
				{Item: contracts.Target{Collection: "CAMPAIGNS"}, Before: &contracts.AppliedValue{Value: "120", Unit: "hours"},
					Now: &contracts.AppliedValue{Line: "paused"}},
			}}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeConflicted,
			Key: "3e2d1c0b9a8f/4c3b2a190807", State: contracts.EventOpen, Summary: "The change request conflicts with its base.",
			ChangeRequestID: request, Target: target}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeBaseFailed,
			Key: "9a8b7c6d5e4f", State: contracts.EventCleared, Summary: "The checks of the base pass again.",
			CollectionRef: "R_1001"}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: "case.replied",
			Key: "MSG-20481", State: contracts.EventOpen, Summary: "The customer replied to case CASE-1042.",
			WorkItemID: "wi_8Kq2mZ4vX1"}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeReviewCommented,
			Key: "C_4821", State: contracts.EventOpen, Summary: "Dana Example commented on the change request.",
			ChangeRequestID: request, Target: target, Comment: &contracts.EventComment{AuthorName: "Dana Example",
				Text: "Please keep the old name.", URL: "https://code.example.com/acme/shop/pull/34#comment-4821"}}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeChecksFailed,
			Key: "3e2d1c0b9a8f", State: contracts.EventOpen, Summary: "2 checks failed on the change request.",
			ChangeRequestID: request, Target: target, FailedChecks: []contracts.EventFailedCheck{
				{Name: "test", Log: "1 of 212 tests failed\n"}, {Name: "links"}}}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeAccepted,
			Key: "4c3b2a190807f6e5d4c3", State: contracts.EventOpen, Summary: "The change request was merged.",
			ChangeRequestID: request, Target: target}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeClosed,
			Key: "3e2d1c0b9a8f", State: contracts.EventCleared, Summary: "The change request was opened again.",
			ChangeRef: &contracts.EventChangeRef{Collection: "R_1001", Ref: "34"}}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeHandedOver,
			Key: "3e2d1c0b9a8f", State: contracts.EventOpen, Summary: "The change request is ready for review.",
			ChangeRef: &contracts.EventChangeRef{Collection: "R_1001", Ref: "34"}}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeChecksRunning,
			Key: "3e2d1c0b9a8f", State: contracts.EventCleared, Summary: "The checks on the change request ended.",
			ChangeRequestID: request, Target: target}},
		{"work-item-events", contracts.WorkItemEvent{Version: contracts.Version, Time: now, Kind: contracts.EventChangeChecksPassed,
			Key: "3e2d1c0b9a8f", State: contracts.EventOpen, Summary: "The checks of the change request ended, and none failed.",
			ChangeRequestID: request, Target: target, Checks: []contracts.EventCheck{
				{Name: "test", State: contracts.EventCheckPassed}, {Name: "deploy", State: contracts.EventCheckNoResult}}}},
		{"connect-pass", contracts.ConnectPass{Version: contracts.Version, AdapterID: "na_0123456789abcdef",
			ConnectionID: "ac_0123456789abcdef", Nonce: "AAECAwQFBgcICQoLDA0ODw", ExpiresAt: now}},
		{"connect-pass", contracts.ConnectPass{Version: contracts.Version, AdapterID: "na_0123456789abcdef",
			ConnectionID: "ac_0123456789abcdef", Nonce: "AAECAwQFBgcICQoLDA0ODw", ExpiresAt: now, OrganisationName: "Acme"}},
		{"connect-return", contracts.ConnectReturn{Version: contracts.Version, ConnectionID: "ac_0123456789abcdef",
			Nonce: "AAECAwQFBgcICQoLDA0ODw", Outcome: "linked", ExpiresAt: now}},
		{"connect-return", contracts.ConnectReturn{Version: contracts.Version, ConnectionID: "ac_0123456789abcdef",
			Nonce: "AAECAwQFBgcICQoLDA0ODw", Outcome: "refused", Reason: "permission_missing", ExpiresAt: now}},
		{"setup-pass", contracts.SetupPass{Version: contracts.Version, AdapterID: "na_0123456789abcdef",
			Nonce: "EBESExQVFhcYGRobHB0eHw", ExpiresAt: now}},
		{"setup-pass", contracts.SetupPass{Version: contracts.Version, AdapterID: "na_0123456789abcdef",
			Nonce: "EBESExQVFhcYGRobHB0eHw", ExpiresAt: now, OrganisationSlug: "acme-org"}},
		{"adapter", contracts.Adapter{Version: contracts.Version, Time: now, ConnectURL: "https://adapter.example.com/connect",
			SetupURL: "https://adapter.example.com/setup", Sync: contracts.Sync{DefaultInterval: 900, MinimumInterval: 60},
			Description: read(t, "fixtures/example-tracker.json")}},
		{"adapter", contracts.Adapter{Version: contracts.Version, Time: now, ConnectURL: "https://adapter.example.com/connect",
			CallURL: "https://adapter.example.com/calls/", Sync: contracts.Sync{DefaultInterval: 900, MinimumInterval: 60},
			Description: read(t, "fixtures/example-tracker.json")}},
		{"refusal", contracts.Refusal{Error: "collection_not_linked"}},
		{"refusal", contracts.Refusal{Error: "grant_taken"}},
		{"refusal", contracts.Refusal{Error: "connection_held"}},
		{"refusal", contracts.Refusal{Error: "pass_unknown"}},
		{"adapter-secrets", contracts.AdapterSecrets{Version: contracts.Version, Time: now, Sealed: contracts.SealedToServer{
			Suite: contracts.SealSuite, ServerKey: "rcFAEfgtHFbZVqpPnXPYhYNhpgYEhSXg0Ixjjcdd2Mc", Enc: strings.Repeat("A", 43), CT: strings.Repeat("A", 22)}}},
		{"adapter-secrets-answer", contracts.AdapterSecretsAnswer{Version: contracts.Version, Revision: contracts.Revision,
			Sealed: contracts.SealedToAccessKey{Suite: contracts.SealSuite, AccessKeyID: "ak_f1xt0re000000000", Enc: strings.Repeat("A", 43), CT: strings.Repeat("A", 22)}}},
		{"connection-secrets", contracts.ConnectionSecrets{Version: contracts.Version, Time: now, Sealed: contracts.SealedToServer{
			Suite: contracts.SealSuite, ServerKey: "rcFAEfgtHFbZVqpPnXPYhYNhpgYEhSXg0Ixjjcdd2Mc", Enc: strings.Repeat("A", 43), CT: strings.Repeat("A", 22)}}},
		{"connection-secrets-answer", contracts.ConnectionSecretsAnswer{Version: contracts.Version, Revision: contracts.Revision,
			Sealed: contracts.SealedToAccessKey{Suite: contracts.SealSuite, AccessKeyID: "ak_f1xt0re000000000", Enc: strings.Repeat("A", 43), CT: strings.Repeat("A", 22)}}},
		{"adapter-secrets-plaintext", contracts.AdapterSecretsPlaintext{Version: contracts.Version}},
		{"adapter-secrets-plaintext", contracts.AdapterSecretsPlaintext{Version: contracts.Version,
			Secrets: []contracts.SecretEntry{{Name: "signing-key", Value: "a value"}}}},
		{"grant", contracts.Grant{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef", GrantRef: "G_1",
			Account: contracts.Account{Ref: "1001", Title: "acme"}, PassNonce: "AAECAwQFBgcICQoLDA0ODw"}},
		{"grant-end", contracts.GrantEnd{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef", GrantRef: "G_1"}},
		{"refusal", contracts.Refusal{Error: "grant_unknown"}},
		{"grants", contracts.Grants{Version: contracts.Version, Revision: contracts.Revision}},
		{"grants", contracts.Grants{Version: contracts.Version, Revision: contracts.Revision,
			Grants: []contracts.GrantEntry{{ConnectionID: "ac_0123456789abcdef", GrantRef: "G_1",
				OrganisationID: "0198f3a2-5c1e-7b40-9d2a-3f6b8c0e1a01"}}}},
		{"resolve", contracts.Resolve{Version: contracts.Version, Time: now, Addresses: []string{"https://code.example.com/acme/harness"}}},
		{"resolve-answer", contracts.ResolveAnswer{Version: contracts.Version, Revision: contracts.Revision, Results: []contracts.Resolved{
			{Address: "https://code.example.com/acme/harness", GrantRef: "G_1", ResourceRef: "R_1001"},
			{Address: "reader@code.example.com:acme/tools", Covered: &noItems},
		}}},
		{"resolve-answer", contracts.ResolveAnswer{Version: contracts.Version, Revision: contracts.Revision, Results: []contracts.Resolved{
			{Address: "https://code.example.com/acme/public-stack", ResourceRef: "R_2001", Public: true, PublicRef: "example.com/team/project"},
			{Address: "https://code.example.com/acme/harness", GrantRef: "G_1", ResourceRef: "R_1001", Public: true,
				PublicRef: "example.com/team/harness"},
		}}},
		{"resolve-answer", contracts.ResolveAnswer{Version: contracts.Version, Revision: contracts.Revision, Results: []contracts.Resolved{
			{Address: "https://code.example.com/example-org/example-repo", GrantRef: "G_1", ResourceRef: "R_1001", Path: "example-org/example-repo"},
			{Address: "https://code.example.com/example-org/public-repo", ResourceRef: "R_2001", Path: "example-org/public-repo", Public: true,
				PublicRef: "code.example.com/example-org/public-repo"},
		}}},
		{"run-credential", contracts.RunCredential{Version: contracts.Version, Time: now, GrantRef: "G_1", Resources: []string{"R_1001"},
			Access: "read", Purpose: "harness"}},
		{"run-credential", contracts.RunCredential{Version: contracts.Version, Time: now, ConnectionID: "ac_0123456789abcdef",
			Resources: []string{"C_2001"}, Access: "write", Purpose: "work"}},
		{"run-credential-answer", contracts.RunCredentialAnswer{Version: contracts.Version, Revision: contracts.Revision,
			Credential: contracts.Credential{Version: 1, Token: "fixture-access-token",
				Apply: []contracts.CredentialApply{{Hosts: []string{"code.example.com"}, Scheme: "bearer"}}}}},
		{"run-credential-answer", contracts.RunCredentialAnswer{Version: contracts.Version, Revision: contracts.Revision,
			Credential: contracts.Credential{Version: 1, Token: "fixture-access-token", ExpiresAt: "2026-10-15T13:00:00Z",
				Apply: []contracts.CredentialApply{
					{Hosts: []string{"code.example.com"}, Scheme: "basic", Username: "x-access", Paths: []string{"/acme/*"}},
					{Hosts: []string{"api.code.example.com"}, Scheme: "header", Header: "X-Access"},
				}}}},
		{"read", contracts.Read{Version: contracts.Version, Time: now, GrantRef: "G_1", ResourceRef: "R_1001", Path: "qory.yaml", At: "main"}},
		{"read-public", contracts.ReadPublic{Version: contracts.Version, Time: now, ResourceRef: "R_2001", Path: "qory-stack.yaml", At: "main"}},
		{"refusal", contracts.Refusal{Error: "resource_not_public"}},
		{"read-answer", contracts.ReadAnswer{Version: contracts.Version, Revision: contracts.Revision, Content: "",
			ResolvedAt: "3f2a91c4d5e6f708192a3b4c5d6e7f8091a2b3c4"}},
		{"read-answer", contracts.ReadAnswer{Version: contracts.Version, Revision: contracts.Revision, Found: new(bool),
			ResolvedAt: "3f2a91c4d5e6f708192a3b4c5d6e7f8091a2b3c4"}},
		{"changes", contracts.Changes{Version: contracts.Version, Revision: contracts.Revision, Cursor: "c_3", Changes: []contracts.Change{
			{Kind: contracts.ChangeGrant, ConnectionID: "ac_0123456789abcdef", GrantRef: "G_1", Status: "linked"},
		}}},
	}
	for _, c := range values {
		b, err := json.Marshal(c.v)
		if err != nil {
			t.Errorf("%T: %v", c.v, err)
			continue
		}
		if err := validate(compile(t, c.schema+".schema.json"), b); err != nil {
			t.Errorf("%T marshals to %s, which %s.schema.json refuses: %v", c.v, b, c.schema, err)
		}
	}
	if _, err := json.Marshal(contracts.Change{Kind: "settings"}); err == nil {
		t.Error("a change of a kind the feed does not define marshals")
	}
}

// TestAnAppliedValueKeepsItsForm pins that an applied value built in Go is written as a
// line or as an amount and read back as built, and that the forms the schema refuses are
// not written: a line and an amount, the zero value, an amount with both or neither of a
// currency and a unit, and a currency or a unit with no value.
func TestAnAppliedValueKeepsItsForm(t *testing.T) {
	for _, c := range []struct {
		value contracts.AppliedValue
		want  string
	}{
		{contracts.AppliedValue{Line: "paused"}, `"paused"`},
		{contracts.AppliedValue{Value: "1.25", Currency: "EUR"}, `{"value":"1.25","currency":"EUR"}`},
		{contracts.AppliedValue{Value: "120", Unit: "hours"}, `{"value":"120","unit":"hours"}`},
		{contracts.AppliedValue{Line: "paused", Value: "1.25", Currency: "EUR"}, ""},
		{contracts.AppliedValue{}, ""},
		{contracts.AppliedValue{Value: "120", Currency: "EUR", Unit: "hours"}, ""},
		{contracts.AppliedValue{Value: "120"}, ""},
		{contracts.AppliedValue{Currency: "EUR"}, ""},
		{contracts.AppliedValue{Unit: "hours"}, ""},
	} {
		out, err := json.Marshal(c.value)
		if c.want == "" {
			if err == nil {
				t.Errorf("%+v is written as %s, want an error", c.value, out)
			}
			continue
		}
		if err != nil {
			t.Errorf("%+v: %v", c.value, err)
			continue
		}
		if string(out) != c.want {
			t.Errorf("%+v is written as %s, want %s", c.value, out, c.want)
		}
		var back contracts.AppliedValue
		if err := json.Unmarshal(out, &back); err != nil {
			t.Errorf("%s: %v", out, err)
			continue
		}
		if back != c.value {
			t.Errorf("%s is read back as %+v, want %+v", out, back, c.value)
		}
	}
}

// TestAppliedRoundTrips decodes the bid-changes reply into ChangesSubmitted, and pins that
// an amount reads into Value and Currency and a line into Line, and that the reply
// marshals back to the fixture's bytes, compacted.
func TestAppliedRoundTrips(t *testing.T) {
	b := read(t, "fixtures/adapter/changes-submitted/bid-changes.json")
	var s contracts.ChangesSubmitted
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Applied) != 2 || s.Applied[0].Now == nil || *s.Applied[0].Now != (contracts.AppliedValue{Value: "1.25", Currency: "EUR"}) ||
		s.Applied[1].Before == nil || *s.Applied[1].Before != (contracts.AppliedValue{Line: "active"}) {
		t.Fatalf("the reply decodes to %+v", s.Applied)
	}
	out, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, want.Bytes()) {
		t.Errorf("the reply marshals to\n%s\nwant\n%s", out, want.Bytes())
	}
}

// TestCollectionItemsRoundTrips decodes a listing whose second collection has items:
// false into SourceCollections, and pins that Items is nil where the listing leaves
// items out, points to false where the listing has false, and marshals back to a
// document that source-collections.schema.json accepts.
func TestCollectionItemsRoundTrips(t *testing.T) {
	var s contracts.SourceCollections
	if err := json.Unmarshal(read(t, "fixtures/adapter/source-collections/code-host-items-false.json"), &s); err != nil {
		t.Fatal(err)
	}
	if len(s.Collections) != 2 || s.Collections[0].Items != nil || s.Collections[1].Items == nil || *s.Collections[1].Items {
		t.Fatalf("the listing decodes to %+v", s.Collections)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"items":false`)) || bytes.Count(b, []byte(`"items"`)) != 1 {
		t.Errorf("the listing marshals to %s", b)
	}
	if err := validate(compile(t, "source-collections.schema.json"), b); err != nil {
		t.Errorf("the listing marshals to %s, which source-collections.schema.json refuses: %v", b, err)
	}
}

// TestAdapterDescriptionRoundTrips pins that an Adapter whose Description is the bytes
// of a description fixture marshals to a body adapter.schema.json accepts, whose
// description member is the fixture's document, and that an Adapter without a
// Description marshals the member as null, which adapter.schema.json refuses.
func TestAdapterDescriptionRoundTrips(t *testing.T) {
	description := read(t, "fixtures/example-tracker.json")
	a := contracts.Adapter{Version: contracts.Version, Time: contracts.FormatTime(time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)),
		ConnectURL: "https://adapter.example.com/connect", Sync: contracts.Sync{DefaultInterval: 900, MinimumInterval: 60},
		Description: description}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	schema := compile(t, "adapter.schema.json")
	if err := validate(schema, b); err != nil {
		t.Errorf("the adapter marshals to %s, which adapter.schema.json refuses: %v", b, err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, description); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(doc["description"], want.Bytes()) {
		t.Errorf("the adapter marshals its description as %s, want %s", doc["description"], want.Bytes())
	}
	if err := contracts.CheckDescription(doc["description"]); err != nil {
		t.Errorf("the marshalled description breaks a rule of description.schema.json: %v", err)
	}
	a.Description = nil
	if b, err = json.Marshal(a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["description"]) != "null" {
		t.Errorf("an adapter without a description marshals it as %q, want null", doc["description"])
	}
	if validate(schema, b) == nil {
		t.Errorf("an adapter without a description marshals to %s, which adapter.schema.json accepts", b)
	}
}

// TestAdapterSetupURLRoundTrips decodes the start-up fixture with a setup_url into
// Adapter, and pins that SetupURL is set to it and that it marshals back to a document
// adapter.schema.json accepts, with the same setup_url; and that an Adapter without a
// SetupURL marshals no setup_url member.
func TestAdapterSetupURLRoundTrips(t *testing.T) {
	const name = "fixtures/adapter/adapter/acme-tracker-setup.json"
	var a contracts.Adapter
	if err := json.Unmarshal(read(t, name), &a); err != nil {
		t.Fatal(err)
	}
	if a.SetupURL != "https://tracker-adapter.acme.example/setup?site=main" {
		t.Fatalf("%s decodes setup_url as %q", name, a.SetupURL)
	}
	schema := compile(t, "adapter.schema.json")
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(schema, b); err != nil {
		t.Errorf("%s marshals back to %s, which adapter.schema.json refuses: %v", name, b, err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["setup_url"]) != `"https://tracker-adapter.acme.example/setup?site=main"` {
		t.Errorf("%s marshals back setup_url as %s", name, doc["setup_url"])
	}
	a.SetupURL = ""
	if b, err = json.Marshal(a); err != nil {
		t.Fatal(err)
	}
	doc = nil
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["setup_url"]; ok {
		t.Errorf("an adapter without a setup URL marshals to %s, with a setup_url member", b)
	}
	if err := validate(schema, b); err != nil {
		t.Errorf("an adapter without a setup URL marshals to %s, which adapter.schema.json refuses: %v", b, err)
	}
}

// TestASetupURLIsRefusedForItsFragmentOrState pins the reason of each invalid start-up
// fixture whose setup_url breaks a "not" of adapter.schema.json, which the refusal
// itself does not contain: the same document is accepted once the fragment is taken
// out, or the query parameter state, written plainly or percent-encoded, bare or with a
// value, is named otherwise.
func TestASetupURLIsRefusedForItsFragmentOrState(t *testing.T) {
	schema := compile(t, "adapter.schema.json")
	for name, fix := range map[string][2]string{
		"adapter-setup-url-fragment.json":              {"/setup#start", "/setup"},
		"adapter-setup-url-state.json":                 {"?state=x", "?next=x"},
		"adapter-setup-url-and-state.json":             {"&state=x", "&next=x"},
		"adapter-setup-url-bare-state.json":            {"?state\"", "?next\""},
		"adapter-setup-url-state-first.json":           {"?state&x=1", "?next&x=1"},
		"adapter-setup-url-state-percent-encoded.json": {"?%73tate=1", "?next=1"},
	} {
		b := read(t, "fixtures/adapter/invalid/"+name)
		if validate(schema, b) == nil {
			t.Errorf("%s is accepted", name)
		}
		fixed := bytes.Replace(b, []byte(fix[0]), []byte(fix[1]), 1)
		if bytes.Equal(fixed, b) {
			t.Errorf("%s holds no %q", name, fix[0])
		}
		if err := validate(schema, fixed); err != nil {
			t.Errorf("%s with %q for %q is refused: %v", name, fix[1], fix[0], err)
		}
	}
}

// TestASetupURLsStateCheckReadsTheQueryAlone pins which setup URLs adapter.schema.json
// refuses for a query parameter named state: the name in any position of the query,
// plain or percent-encoded, bare or with a value, and no other name, no state inside a
// value, and no state= in the path.
func TestASetupURLsStateCheckReadsTheQueryAlone(t *testing.T) {
	schema := compile(t, "adapter.schema.json")
	body := read(t, "fixtures/adapter/adapter/acme-tracker-setup.json")
	const fixture = "https://tracker-adapter.acme.example/setup?site=main"
	if !bytes.Contains(body, []byte(fixture)) {
		t.Fatalf("acme-tracker-setup.json holds no %s", fixture)
	}
	for url, refused := range map[string]bool{
		"https://adapter.example.com/setup?state=1":         true,
		"https://adapter.example.com/setup?state":           true,
		"https://adapter.example.com/setup?state&x=1":       true,
		"https://adapter.example.com/setup?x=1&state":       true,
		"https://adapter.example.com/setup?x=1&state=":      true,
		"https://adapter.example.com/setup?x=1&&state=1":    true,
		"https://adapter.example.com/setup?%73tate=1":       true,
		"https://adapter.example.com/setup?st%61te=1":       true,
		"https://adapter.example.com/setup?%73%74%61%74%65": true,
		"https://adapter.example.com/setup?xstate=1":        false,
		"https://adapter.example.com/setup?State=1":         false,
		"https://adapter.example.com/setup?states=1":        false,
		"https://adapter.example.com/setup?x=a?state=1":     false,
		"https://adapter.example.com/setup?x=state":         false,
		"https://adapter.example.com/p&state=1/setup":       false,
		"https://adapter.example.com/p&state=1/setup?x=1":   false,
	} {
		err := validate(schema, bytes.Replace(body, []byte(fixture), []byte(url), 1))
		if refused && err == nil {
			t.Errorf("a start-up with the setup_url %s is accepted", url)
		}
		if !refused && err != nil {
			t.Errorf("a start-up with the setup_url %s is refused: %v", url, err)
		}
	}
}

// TestSetupPassRoundTrips decodes each setup pass payload fixture into SetupPass and pins
// that it marshals back to the same bytes, compact, which setup-pass.schema.json accepts,
// with OrganisationSlug set to the fixture's organisation_slug, or empty without one.
func TestSetupPassRoundTrips(t *testing.T) {
	for name, slug := range map[string]string{
		"fixtures/adapter/setup-pass/payload.json":                "",
		"fixtures/adapter/setup-pass/with-organisation-slug.json": "acme-org",
	} {
		var p contracts.SetupPass
		if err := json.Unmarshal(read(t, name), &p); err != nil {
			t.Fatal(err)
		}
		if p.OrganisationSlug != slug {
			t.Errorf("%s decodes organisation_slug as %q, want %q", name, p.OrganisationSlug, slug)
		}
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var want bytes.Buffer
		if err := json.Compact(&want, read(t, name)); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(b, want.Bytes()) {
			t.Errorf("%s marshals back to %s, want %s", name, b, want.Bytes())
		}
		if err := validate(compile(t, "setup-pass.schema.json"), b); err != nil {
			t.Errorf("%s marshals back to %s, which setup-pass.schema.json refuses: %v", name, b, err)
		}
	}
}

// TestASetupPassAcceptsTheOrganisationSlugAlone pins that setup-pass.schema.json accepts
// a payload with organisation_slug, and accepts one with organisation_slug and a member
// the schema does not define, which the closed copy refuses.
func TestASetupPassAcceptsTheOrganisationSlugAlone(t *testing.T) {
	schema := compile(t, "setup-pass.schema.json")
	b := read(t, "fixtures/adapter/setup-pass/with-organisation-slug.json")
	if err := validate(schema, b); err != nil {
		t.Errorf("a setup pass payload with organisation_slug is refused: %v", err)
	}
	extra := bytes.Replace(b, []byte(`"organisation_slug"`), []byte(`"organisation_name": "Acme", "organisation_slug"`), 1)
	if bytes.Equal(extra, b) {
		t.Fatal("with-organisation-slug.json contains no organisation_slug member")
	}
	if err := validate(schema, extra); err != nil {
		t.Errorf("a setup pass payload with organisation_slug and organisation_name is refused: %v", err)
	}
	err := validate(compileClosed(t, "setup-pass.schema.json"), extra)
	v, ok := err.(*jsonschema.ValidationError)
	if !ok || strings.Join(leaves(v), "; ") != "/ additionalProperties" || !strings.Contains(err.Error(), "'organisation_name'") {
		t.Errorf("the closed copy refuses a setup pass payload with organisation_slug and organisation_name for %v, want organisation_name alone", err)
	}
}

// TestADescriptionsNumbersFollowTheDescriptionContract pins that the numbers of an
// adapter start-up's description member follow description.schema.json, not the integer
// rule: fixtures/adapter/adapter/settings-numbers.json, whose description's settings
// schema contains 1e3 and 0.5, is accepted by adapter.schema.json and by the strict
// check, its description member is accepted by CheckDescription, and the integer rule
// over the whole body refuses it. It also pins that every start-up fixture's
// description member is accepted by CheckDescription.
func TestADescriptionsNumbersFollowTheDescriptionContract(t *testing.T) {
	const name = "fixtures/adapter/adapter/settings-numbers.json"
	b := read(t, name)
	if err := validate(compile(t, "adapter.schema.json"), b); err != nil {
		t.Errorf("%s is refused by adapter.schema.json: %v", name, err)
	}
	if err := strictJSON("adapter", b); err != nil {
		t.Errorf("%s is refused by the strict check: %v", name, err)
	}
	if rawjson.Check(b, rawjson.Rules{Integers: true}) == nil {
		t.Errorf("%s holds no number with a fraction or an exponent", name)
	}
	for _, f := range files(t, "fixtures/adapter/adapter") {
		var body map[string]json.RawMessage
		if err := json.Unmarshal(read(t, f), &body); err != nil {
			t.Fatal(err)
		}
		if err := contracts.CheckDescription(body["description"]); err != nil {
			t.Errorf("%s: CheckDescription refuses the description member: %v", f, err)
		}
	}
}

// externalWords are the words of an external system no member name, const or enum value
// of the adapter's schemas contains; app may not be a whole value.
var externalWords = []string{"github", "issue", "pull", "repositor", "installation", "webhook", "workspace"}

// TestTheAdapterSchemasNameNoExternalSystem walks every schema of the adapter, those of
// the provisioner and explore contracts and description.schema.json among them, and fails on a member name, a required name, a
// const or an enum value that contains an external system's word, or is app. The
// fixtures' data are not checked.
func TestTheAdapterSchemasNameNoExternalSystem(t *testing.T) {
	check := func(name, where, word string) {
		w := strings.ToLower(word)
		if w == "app" {
			t.Errorf("%s: %s is %q", name, where, word)
		}
		for _, x := range externalWords {
			if strings.Contains(w, x) {
				t.Errorf("%s: %s %q holds %q", name, where, word, x)
			}
		}
	}
	var walk func(name string, v any)
	walk = func(name string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, sub := range v {
				switch k {
				case "properties":
					if props, ok := sub.(map[string]any); ok {
						for p := range props {
							check(name, "the member", p)
						}
					}
				case "required":
					for _, r := range sub.([]any) {
						check(name, "the required member", r.(string))
					}
				case "const":
					if s, ok := sub.(string); ok {
						check(name, "the const", s)
					}
				case "enum":
					for _, e := range sub.([]any) {
						if s, ok := e.(string); ok {
							check(name, "the enum value", s)
						}
					}
				}
				walk(name, sub)
			}
		case []any:
			for _, sub := range v {
				walk(name, sub)
			}
		}
	}
	for _, name := range append(adapterSchemas, "description.schema.json") {
		doc, err := contracts.Document(name)
		if err != nil {
			t.Fatal(err)
		}
		walk(name, doc)
	}
	for _, name := range provisionerSchemas {
		doc, err := contracts.ProvisionerDocument(name)
		if err != nil {
			t.Fatal(err)
		}
		walk("provisioner/v1/"+name, doc)
	}
	for _, name := range exploreSchemas {
		doc, err := contracts.ExploreDocument(name)
		if err != nil {
			t.Fatal(err)
		}
		walk("explore/v1/"+name, doc)
	}
}

// fixtureKeys are the keys of fixtures/adapter/signed/keys.json: the access key that
// signs the requests and the answer to a call, and the server key that signs the answer,
// the connect pass, the setup pass and the call.
func fixtureKeys(t *testing.T) (access *accesskey.Key, id, instance string, server *accesskey.Key) {
	t.Helper()
	var doc struct {
		Note      string `json:"note"`
		AccessKey struct {
			Secret      string `json:"secret"`
			AccessKeyID string `json:"access_key_id"`
			InstanceID  string `json:"instance_id"`
			PublicKey   string `json:"public_key"`
		} `json:"access_key"`
		ServerKey struct {
			Seed        string `json:"seed"`
			PublicKey   string `json:"public_key"`
			Fingerprint string `json:"fingerprint"`
		} `json:"server_key"`
	}
	b := read(t, "fixtures/adapter/signed/keys.json")
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), "{\n  \"note\": \"For tests only. These keys grant nothing") {
		t.Error("keys.json does not say in its first field that it is for tests only and grants nothing")
	}
	access, err := accesskey.ParseSecret(doc.AccessKey.Secret)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := base64.RawURLEncoding.Strict().DecodeString(doc.ServerKey.Seed)
	if err != nil {
		t.Fatal(err)
	}
	server, err = accesskey.NewKey(seed)
	if err != nil {
		t.Fatal(err)
	}
	if access.PublicKey().String() != doc.AccessKey.PublicKey || server.PublicKey().String() != doc.ServerKey.PublicKey ||
		server.Fingerprint() != doc.ServerKey.Fingerprint {
		t.Fatal("keys.json's public keys are not its secrets'")
	}
	if !access.PublicKey().Fixture() || !server.PublicKey().Fixture() {
		t.Error("keys.json holds a key accesskey does not name a fixture key")
	}
	return access, doc.AccessKey.AccessKeyID, doc.AccessKey.InstanceID, server
}

// signedRequest is a signed request of fixtures/adapter/signed.
type signedRequest struct {
	Method  string            `json:"method"`
	Target  string            `json:"target"`
	Headers map[string]string `json:"headers"`
	Body    *string           `json:"body"`
}

// request reads a signed request of fixtures/adapter/signed as accesskey signs it.
func request(t *testing.T, name string) (accesskey.Request, signedRequest) {
	t.Helper()
	var s signedRequest
	if err := json.Unmarshal(read(t, name), &s); err != nil {
		t.Fatal(err)
	}
	r := accesskey.Request{
		AccessKeyID: s.Headers[accesskey.HeaderAccessKeyID],
		InstanceID:  s.Headers[accesskey.HeaderInstanceID],
		Method:      s.Method,
		Target:      s.Target,
		Timestamp:   s.Headers[accesskey.HeaderTimestamp],
	}
	if s.Body != nil {
		r.Body = []byte(*s.Body)
	}
	if s.Headers["X-Qory-Contract-Version"] != strconv.Itoa(contracts.Revision) {
		t.Errorf("%s: X-Qory-Contract-Version is %q", name, s.Headers["X-Qory-Contract-Version"])
	}
	return r, s
}

// TestTheSignedRequestsVerify pins the signed POST of a source-items body and the signed
// GET of the change feed: each verifies under the fixture access key with
// accesskey.PublicKey.VerifyRequest, as its id and instance, and fails with one byte of
// its body or its timestamp changed; the POST's body is a source-items document whose
// time is its timestamp.
func TestTheSignedRequestsVerify(t *testing.T) {
	access, id, instance, _ := fixtureKeys(t)
	when := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

	post, s := request(t, "fixtures/adapter/signed/post-source-items.json")
	if post.Method != "POST" || post.Target != "/v1/source-items" || post.AccessKeyID != id || post.InstanceID != instance ||
		s.Headers["Content-Type"] != "application/json" {
		t.Errorf("post-source-items.json is not a POST of /v1/source-items as the fixture key: %+v", s)
	}
	if !access.PublicKey().VerifyRequest(post, s.Headers[accesskey.HeaderSignature]) {
		t.Error("post-source-items.json: the signature does not verify")
	}
	if err := validate(compile(t, "source-items.schema.json"), post.Body); err != nil {
		t.Errorf("post-source-items.json: the body: %v", err)
	}
	var body contracts.SourceItems
	if err := json.Unmarshal(post.Body, &body); err != nil || body.Time != contracts.FormatTime(when) {
		t.Errorf("post-source-items.json: the body's time is %q, want %s", body.Time, contracts.FormatTime(when))
	}
	tampered := post
	tampered.Body = bytes.Replace(post.Body, []byte("without"), []byte("withouT"), 1)
	if access.PublicKey().VerifyRequest(tampered, s.Headers[accesskey.HeaderSignature]) {
		t.Error("post-source-items.json verifies with a byte of its body changed")
	}

	get, s := request(t, "fixtures/adapter/signed/get-changes.json")
	if get.Method != "GET" || !strings.HasPrefix(get.Target, "/v1/work-items/changes?after=") || get.AccessKeyID != id ||
		get.InstanceID != instance || get.Body != nil || get.Timestamp != accesskey.Timestamp(when) {
		t.Errorf("get-changes.json is not a GET of the change feed as the fixture key at %s: %+v", accesskey.Timestamp(when), s)
	}
	if !access.PublicKey().VerifyRequest(get, s.Headers[accesskey.HeaderSignature]) {
		t.Error("get-changes.json: the signature does not verify")
	}
	late := get
	late.Timestamp = accesskey.Timestamp(when.Add(time.Second))
	if access.PublicKey().VerifyRequest(late, s.Headers[accesskey.HeaderSignature]) {
		t.Error("get-changes.json verifies with another timestamp")
	}
}

// TestTheSignedAnswerVerifies pins the answer to the GET of the change feed: a 200
// bound to the request's signature, whose body changes.schema.json accepts, verifies
// under a pin of the fixture server key with accesskey.Pin.VerifyAnswer, and fails
// bound to another signature.
func TestTheSignedAnswerVerifies(t *testing.T) {
	_, _, _, server := fixtureKeys(t)
	_, get := request(t, "fixtures/adapter/signed/get-changes.json")
	var doc struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/answer-changes.json"), &doc); err != nil {
		t.Fatal(err)
	}
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	a := accesskey.Answer{Status: doc.Status, RequestSignature: get.Headers[accesskey.HeaderSignature], Body: []byte(doc.Body)}
	if doc.Status != 200 || !pin.VerifyAnswer(a, doc.Headers[accesskey.HeaderSignature]) {
		t.Error("answer-changes.json: the signature does not verify as a 200 to get-changes.json")
	}
	if err := validate(compile(t, "changes.schema.json"), a.Body); err != nil {
		t.Errorf("answer-changes.json: the body: %v", err)
	}
	a.RequestSignature = strings.Repeat("A", 86)
	if pin.VerifyAnswer(a, doc.Headers[accesskey.HeaderSignature]) {
		t.Error("answer-changes.json verifies bound to another request")
	}
}

// verifyConnectPass checks a connect pass's signature and its payload's schema, as
// verifySigned does over ConnectDomain and connect-pass.schema.json.
func verifyConnectPass(t *testing.T, pass string, pin accesskey.Pin) ([]byte, bool) {
	t.Helper()
	return verifySigned(t, pass, contracts.ConnectDomain, "connect-pass.schema.json", pin)
}

// verifySigned checks a signed value's signature and its payload's schema, and nothing
// else: at most ConnectPassMaxLength characters, the payload and the signature in strict
// base64url without padding split on the one dot, the signature verified under the pin
// over the domain line, a line feed and the payload bytes, and then the payload against
// the schema. It checks no id, no expiry and no nonce. It returns the payload's bytes.
func verifySigned(t *testing.T, signed, domain, schema string, pin accesskey.Pin) ([]byte, bool) {
	t.Helper()
	encoded, sig, ok := strings.Cut(signed, ".")
	if !ok || len(signed) > contracts.ConnectPassMaxLength || strings.Contains(sig, ".") {
		return nil, false
	}
	payload, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	if err != nil {
		return nil, false
	}
	if !pin.Verify(append([]byte(domain+"\n"), payload...), sig) {
		return nil, false
	}
	if err := validate(compile(t, schema), payload); err != nil {
		t.Errorf("the payload of %s: %v", schema, err)
		return nil, false
	}
	return payload, true
}

// TestTheConnectPassVerifies pins the connect pass of fixtures/adapter/signed: it
// verifies under a pin of the fixture server key, beside another key as after a
// rotation, its payload is the fixture's, with its adapter_id and connection_id, and
// connect-pass.schema.json accepts it, and the same pass with one byte of its
// connection_id changed is refused.
func TestTheConnectPassVerifies(t *testing.T) {
	access, _, _, server := fixtureKeys(t)
	var doc struct {
		Payload  string `json:"payload"`
		Pass     string `json:"pass"`
		Tampered string `json:"tampered"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/connect-pass.json"), &doc); err != nil {
		t.Fatal(err)
	}
	pin := accesskey.Pin{
		{Alg: "ed25519", PublicKey: access.PublicKey().String()},
		{Alg: "ed25519", PublicKey: server.PublicKey().String()},
	}
	payload, ok := verifyConnectPass(t, doc.Pass, pin)
	if !ok || string(payload) != doc.Payload {
		t.Errorf("the connect pass does not verify to its payload: %q", payload)
	}
	var fixture bytes.Buffer
	if err := json.Compact(&fixture, read(t, "fixtures/adapter/connect-pass/payload.json")); err != nil || fixture.String() != doc.Payload {
		t.Errorf("the connect pass's payload is not connect-pass/payload.json")
	}
	var p contracts.ConnectPass
	if err := json.Unmarshal(payload, &p); err != nil || p.Version != contracts.Version ||
		p.AdapterID != "na_f1xt0re000000000" || p.ConnectionID != "ac_f1xt0re000000000" {
		t.Errorf("the connect pass's payload: %+v, %v", p, err)
	}
	if _, ok := verifyConnectPass(t, doc.Tampered, pin); ok {
		t.Error("the connect pass with a payload byte changed verifies")
	}
	passPayload, passSig, _ := strings.Cut(doc.Pass, ".")
	tamperedPayload, tamperedSig, _ := strings.Cut(doc.Tampered, ".")
	a, errA := base64.RawURLEncoding.Strict().DecodeString(passPayload)
	b, errB := base64.RawURLEncoding.Strict().DecodeString(tamperedPayload)
	changed := 0
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			changed++
		}
	}
	if errA != nil || errB != nil || len(a) != len(b) || changed != 1 || tamperedSig != passSig {
		t.Error("tampered is not the pass with one payload byte changed")
	}
	var q contracts.ConnectPass
	if err := json.Unmarshal(b, &q); err != nil || q.AdapterID != p.AdapterID || q.ConnectionID == p.ConnectionID {
		t.Errorf("tampered does not change the pass's connection_id alone: %+v, %v", q, err)
	}
	if _, ok := verifyConnectPass(t, doc.Pass, accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}); ok {
		t.Error("the connect pass verifies under a pin without the server key")
	}
}

// verifySetupPass checks a setup pass's signature and its payload's schema, as
// verifySigned does over SetupDomain and setup-pass.schema.json, and that the pass has
// at most SetupPassMaxLength characters.
func verifySetupPass(t *testing.T, pass string, pin accesskey.Pin) ([]byte, bool) {
	t.Helper()
	if len(pass) > contracts.SetupPassMaxLength {
		return nil, false
	}
	return verifySigned(t, pass, contracts.SetupDomain, "setup-pass.schema.json", pin)
}

// signedPass is a signed pass of fixtures/adapter/signed: the payload, the pass, and
// the pass with one payload byte changed after signing.
type signedPass struct {
	Payload  string `json:"payload"`
	Pass     string `json:"pass"`
	Tampered string `json:"tampered"`
	Note     string `json:"note"`
}

// readSignedPass reads a signed pass of fixtures/adapter/signed.
func readSignedPass(t *testing.T, name string) signedPass {
	t.Helper()
	var doc signedPass
	if err := json.Unmarshal(read(t, name), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// TestTheSetupPassVerifies pins the setup pass of fixtures/adapter/signed: it verifies
// under a pin of the fixture server key, beside another key as after a rotation, its
// payload is setup-pass/payload.json, with its adapter_id, and setup-pass.schema.json
// accepts it; the same pass with one byte of its adapter_id changed is refused, and so
// is the pass under a pin without the server key.
func TestTheSetupPassVerifies(t *testing.T) {
	access, _, _, server := fixtureKeys(t)
	doc := readSignedPass(t, "fixtures/adapter/signed/setup-pass.json")
	pin := accesskey.Pin{
		{Alg: "ed25519", PublicKey: access.PublicKey().String()},
		{Alg: "ed25519", PublicKey: server.PublicKey().String()},
	}
	payload, ok := verifySetupPass(t, doc.Pass, pin)
	if !ok || string(payload) != doc.Payload {
		t.Errorf("the setup pass does not verify to its payload: %q", payload)
	}
	var fixture bytes.Buffer
	if err := json.Compact(&fixture, read(t, "fixtures/adapter/setup-pass/payload.json")); err != nil || fixture.String() != doc.Payload {
		t.Error("the setup pass's payload is not setup-pass/payload.json")
	}
	var p contracts.SetupPass
	if err := json.Unmarshal(payload, &p); err != nil || p.Version != contracts.Version || p.AdapterID != "na_f1xt0re000000000" {
		t.Errorf("the setup pass's payload: %+v, %v", p, err)
	}
	if _, ok := verifySetupPass(t, doc.Tampered, pin); ok {
		t.Error("the setup pass with a payload byte changed verifies")
	}
	passPayload, passSig, _ := strings.Cut(doc.Pass, ".")
	tamperedPayload, tamperedSig, _ := strings.Cut(doc.Tampered, ".")
	a, errA := base64.RawURLEncoding.Strict().DecodeString(passPayload)
	b, errB := base64.RawURLEncoding.Strict().DecodeString(tamperedPayload)
	changed := 0
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			changed++
		}
	}
	if errA != nil || errB != nil || len(a) != len(b) || changed != 1 || tamperedSig != passSig {
		t.Error("tampered is not the pass with one payload byte changed")
	}
	var q contracts.SetupPass
	if err := json.Unmarshal(b, &q); err != nil || q.AdapterID == p.AdapterID || q.Nonce != p.Nonce || q.ExpiresAt != p.ExpiresAt {
		t.Errorf("tampered does not change the pass's adapter_id alone: %+v, %v", q, err)
	}
	if _, ok := verifySetupPass(t, doc.Pass, accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}); ok {
		t.Error("the setup pass verifies under a pin without the server key")
	}
}

// TestTheSetupPassWithAnOrganisationSlugVerifies pins the setup pass with
// organisation_slug of fixtures/adapter/signed: it verifies under a pin of the fixture
// server key over SetupDomain, within SetupPassMaxLength, its payload is
// setup-pass/with-organisation-slug.json, compact, and decodes with its
// organisation_slug, and the same pass with one byte of its adapter_id changed is refused.
func TestTheSetupPassWithAnOrganisationSlugVerifies(t *testing.T) {
	_, _, _, server := fixtureKeys(t)
	doc := readSignedPass(t, "fixtures/adapter/signed/setup-pass-organisation-slug.json")
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	if len(doc.Pass) > contracts.SetupPassMaxLength {
		t.Errorf("the setup pass has %d characters, more than %d", len(doc.Pass), contracts.SetupPassMaxLength)
	}
	payload, ok := verifySetupPass(t, doc.Pass, pin)
	if !ok || string(payload) != doc.Payload {
		t.Errorf("the setup pass does not verify to its payload: %q", payload)
	}
	var fixture bytes.Buffer
	if err := json.Compact(&fixture, read(t, "fixtures/adapter/setup-pass/with-organisation-slug.json")); err != nil ||
		fixture.String() != doc.Payload {
		t.Error("the setup pass's payload is not setup-pass/with-organisation-slug.json")
	}
	var p contracts.SetupPass
	if err := json.Unmarshal(payload, &p); err != nil || p.AdapterID != "na_f1xt0re000000000" || p.OrganisationSlug != "acme-org" {
		t.Errorf("the setup pass's payload: %+v, %v", p, err)
	}
	if _, ok := verifySetupPass(t, doc.Tampered, pin); ok {
		t.Error("the setup pass with a payload byte changed verifies")
	}
	passPayload, passSig, _ := strings.Cut(doc.Pass, ".")
	tamperedPayload, tamperedSig, _ := strings.Cut(doc.Tampered, ".")
	a, errA := base64.RawURLEncoding.Strict().DecodeString(passPayload)
	b, errB := base64.RawURLEncoding.Strict().DecodeString(tamperedPayload)
	changed := 0
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			changed++
		}
	}
	var q contracts.SetupPass
	if errA != nil || errB != nil || len(a) != len(b) || changed != 1 || tamperedSig != passSig ||
		json.Unmarshal(b, &q) != nil || q.AdapterID == p.AdapterID || q.OrganisationSlug != p.OrganisationSlug {
		t.Error("tampered is not the pass with one byte of its adapter_id changed")
	}
	if _, ok := verifySigned(t, doc.Pass, contracts.ConnectDomain, "setup-pass.schema.json", pin); ok {
		t.Error("the setup pass verifies over the connect pass's domain")
	}
}

// TestAPassVerifiesOverItsDomainAlone pins that the signed setup pass does not verify
// over ConnectDomain, and the signed connect pass does not verify over SetupDomain, under
// the same pin of the fixture server key that verifies each over its domain.
func TestAPassVerifiesOverItsDomainAlone(t *testing.T) {
	_, _, _, server := fixtureKeys(t)
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	setup := readSignedPass(t, "fixtures/adapter/signed/setup-pass.json")
	connect := readSignedPass(t, "fixtures/adapter/signed/connect-pass.json")
	if _, ok := verifySetupPass(t, setup.Pass, pin); !ok {
		t.Error("the setup pass does not verify over SetupDomain")
	}
	if _, ok := verifyConnectPass(t, connect.Pass, pin); !ok {
		t.Error("the connect pass does not verify over ConnectDomain")
	}
	if _, ok := verifySigned(t, setup.Pass, contracts.ConnectDomain, "setup-pass.schema.json", pin); ok {
		t.Error("the setup pass verifies over the connect pass's domain")
	}
	if _, ok := verifySigned(t, connect.Pass, contracts.SetupDomain, "connect-pass.schema.json", pin); ok {
		t.Error("the connect pass verifies over the setup pass's domain")
	}
}

// TestTheConnectReturnVerifies pins the connect return of fixtures/adapter/signed:
// it verifies under the fixture access key's public half over ConnectReturnDomain, its
// payload is connect-return/linked.json and connect-return.schema.json accepts it, it
// verifies neither over ConnectDomain nor under the server key, and the same return with
// one byte of its connection_id changed is refused.
func TestTheConnectReturnVerifies(t *testing.T) {
	access, _, _, server := fixtureKeys(t)
	var doc struct {
		Payload  string `json:"payload"`
		Token    string `json:"token"`
		Tampered string `json:"tampered"`
		Note     string `json:"note"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/connect-return.json"), &doc); err != nil {
		t.Fatal(err)
	}
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}
	payload, ok := verifySigned(t, doc.Token, contracts.ConnectReturnDomain, "connect-return.schema.json", pin)
	if !ok || string(payload) != doc.Payload {
		t.Errorf("the connect return does not verify to its payload: %q", payload)
	}
	var fixture bytes.Buffer
	if err := json.Compact(&fixture, read(t, "fixtures/adapter/connect-return/linked.json")); err != nil || fixture.String() != doc.Payload {
		t.Error("the connect return's payload is not connect-return/linked.json")
	}
	var r contracts.ConnectReturn
	if err := json.Unmarshal(payload, &r); err != nil || r.ConnectionID != "ac_f1xt0re000000000" || r.Outcome != "linked" || r.Reason != "" {
		t.Errorf("the connect return's payload: %+v, %v", r, err)
	}
	if _, ok := verifySigned(t, doc.Token, contracts.ConnectDomain, "connect-return.schema.json", pin); ok {
		t.Error("the connect return verifies over the connect pass's domain")
	}
	if _, ok := verifySigned(t, doc.Token, contracts.ConnectReturnDomain, "connect-return.schema.json",
		accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}); ok {
		t.Error("the connect return verifies under the server key")
	}
	if _, ok := verifySigned(t, doc.Tampered, contracts.ConnectReturnDomain, "connect-return.schema.json", pin); ok {
		t.Error("the connect return with a payload byte changed verifies")
	}
	returnPayload, returnSig, _ := strings.Cut(doc.Token, ".")
	tamperedPayload, tamperedSig, _ := strings.Cut(doc.Tampered, ".")
	a, errA := base64.RawURLEncoding.Strict().DecodeString(returnPayload)
	b, errB := base64.RawURLEncoding.Strict().DecodeString(tamperedPayload)
	changed := 0
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			changed++
		}
	}
	var q contracts.ConnectReturn
	if errA != nil || errB != nil || len(a) != len(b) || changed != 1 || tamperedSig != returnSig ||
		json.Unmarshal(b, &q) != nil || q.ConnectionID == r.ConnectionID {
		t.Error("tampered is not the return with one byte of its connection_id changed")
	}
}

// TestEmptyListsMarshalAsEmptyLists pins that a listing part, or a comment answer with
// complete, with nil or no items or comments marshals the list as [], which its schema
// accepts, and never as null or absent.
func TestEmptyListsMarshalAsEmptyLists(t *testing.T) {
	now := contracts.FormatTime(time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC))
	listing := &contracts.Listing{ID: "items-1", Part: 1, StartedAt: now, Complete: true}
	values := []struct {
		schema, member string
		v              any
	}{
		{"source-items", "items", contracts.SourceItems{Version: contracts.Version, Time: now, CollectionRef: "OPS", Listing: listing}},
		{"source-items", "items", contracts.SourceItems{Version: contracts.Version, Time: now, CollectionRef: "OPS", Listing: listing, Items: []contracts.Item{}}},
		{"changes-seen", "changes", contracts.ChangesSeen{Version: contracts.Version, Time: now, CollectionRef: "OPS", Listing: listing}},
		{"changes-seen", "changes", contracts.ChangesSeen{Version: contracts.Version, Time: now, CollectionRef: "OPS", Listing: listing, Changes: []contracts.SeenChange{}}},
		{"source-item-comments", "comments", contracts.SourceItemComments{Version: contracts.Version, Time: now, ItemRef: "TRK-3",
			Complete: &contracts.CommentsComplete{Since: now}}},
		{"source-item-comments", "comments", contracts.SourceItemComments{Version: contracts.Version, Time: now, ItemRef: "TRK-3",
			Complete: &contracts.CommentsComplete{Since: now}, Comments: []contracts.Comment{}}},
	}
	for _, c := range values {
		b, err := json.Marshal(c.v)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		if string(doc[c.member]) != "[]" {
			t.Errorf("%T marshals %s as %q, want []", c.v, c.member, doc[c.member])
		}
		if err := validate(compile(t, c.schema+".schema.json"), b); err != nil {
			t.Errorf("%T marshals to %s, which %s.schema.json refuses: %v", c.v, b, c.schema, err)
		}
	}
}

// strictJSON reports the first member an object repeats, at any depth, and the first
// number written with a fraction or an exponent: the two rules of definitions.schema.json
// that Qory Apiary checks on a request's raw bytes, and that no schema can express, since
// a parsed document has 900.0 as the integer 900 and keeps one member of a name. Every
// number of a request of the schema is an integer, except inside the description member
// of an adapter start-up, and inside the data member of a change_request entry and of a
// changes-submitted reply, whose numbers follow another schema: for these, the integer
// rule is checked on the body without that member, and the repeated-member rule on the
// whole body.
func strictJSON(schema string, b []byte) error {
	if schema != "adapter" && schema != "changes" && schema != "changes-submitted" {
		return rawjson.Check(b, rawjson.Rules{Integers: true})
	}
	if err := rawjson.Check(b, rawjson.Rules{}); err != nil {
		return err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(b, &body); err != nil {
		return err
	}
	switch schema {
	case "adapter":
		delete(body, "description")
	case "changes-submitted":
		delete(body, "data")
	case "changes":
		var entries []map[string]json.RawMessage
		if err := json.Unmarshal(body["changes"], &entries); err != nil {
			return err
		}
		for _, e := range entries {
			delete(e, "data")
		}
		var err error
		if body["changes"], err = json.Marshal(entries); err != nil {
			return err
		}
	}
	rest, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return rawjson.Check(rest, rawjson.Rules{Integers: true})
}

// submittedAddressFault returns the first address of a changes-submitted reply that
// breaks the address rule of the contract, or nil. The rule is the one of a result line
// of a submit program, so the check is [contracts.ParseSubmitLines]: the address is
// recorded only when it is on the system of its target, with no user information, port,
// query or fragment, and with a path. A target without an address has no system, and
// only the rules that need no system apply. The schema checks the form of an address and
// not that rule, so Qory Apiary refuses such a reply, 400 invalid_request. Only
// address.url is checked: the addresses inside data are the part's.
func submittedAddressFault(b []byte) error {
	var reply struct {
		Target struct {
			Address *struct {
				System string `json:"system"`
			} `json:"address"`
		} `json:"target"`
		Address *struct {
			URL string `json:"url"`
		} `json:"address"`
	}
	if err := json.Unmarshal(b, &reply); err != nil {
		return err
	}
	if reply.Address == nil {
		return nil
	}
	system := ""
	if reply.Target.Address != nil {
		system = reply.Target.Address.System
	}
	r := contracts.ParseSubmitLines("commit_url "+commitMade+" "+reply.Address.URL+"\n", system, contracts.DraftOpen, given)
	if len(r.CommitURLs) != 1 {
		return fmt.Errorf("/address/url is %q, which breaks the address rule for the system %q: %+v", reply.Address.URL, system, r.Invalid)
	}
	return nil
}

// TestAnAddressOfAReplyHasTheRuleOfASubmitProgram pins, at the value on each side, that
// Qory Apiary applies the address rule of a submit program to the address of a
// changes-submitted reply: the schema accepts every address here, and the rule accepts
// only one on the system of the target, compared in lower case, with a path and no
// port, query or fragment. Where the target has no address, there is no system and
// another host passes; the addresses inside data are not checked.
func TestAnAddressOfAReplyHasTheRuleOfASubmitProgram(t *testing.T) {
	const reply = "fixtures/adapter/changes-submitted/pull-request-created.json"
	schema := compile(t, "changes-submitted.schema.json")
	for _, c := range []struct {
		name, address string
		ok            bool
	}{
		{"the system", "https://code.example.com/acme/shop/pull/34", true},
		{"the system in upper case", "https://Code.EXAMPLE.com/acme/shop/pull/34", true},
		{"another host", "https://code.example.org/acme/shop/pull/34", false},
		{"a subdomain of the system", "https://www.code.example.com/acme/shop/pull/34", false},
		{"a parent of the system", "https://example.com/acme/shop/pull/34", false},
		{"the system as a suffix", "https://evilcode.example.com/acme/shop/pull/34", false},
		{"the system with a trailing dot", "https://code.example.com./acme/shop/pull/34", false},
		{"a host with a percent-encoded character", "https://cod%C3%A9.example.com/acme/shop/pull/34", false},
		{"a host in brackets", "https://[::1]/acme/shop/pull/34", false},
		{"a port other than 443", "https://code.example.com:8443/acme/shop/pull/34", false},
		{"port 443", "https://code.example.com:443/acme/shop/pull/34", false},
		{"an empty port", "https://code.example.com:/acme/shop/pull/34", false},
		{"a query", "https://code.example.com/acme/shop/pull/34?tab=files", false},
		{"a fragment", "https://code.example.com/acme/shop/pull/34#files", false},
		{"no path", "https://code.example.com", false},
		{"the root path", "https://code.example.com/", false},
		{"a query and no path", "https://code.example.com?a=b", false},
	} {
		var doc map[string]any
		if err := json.Unmarshal(read(t, reply), &doc); err != nil {
			t.Fatal(err)
		}
		doc["address"].(map[string]any)["url"] = c.address
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(schema, b); err != nil {
			t.Errorf("%s: the schema refuses the address: %v", c.name, err)
		}
		if err := submittedAddressFault(b); (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	// Without an address in the target, the host is not compared; the other rules stay.
	for _, c := range []struct {
		name, address string
		ok            bool
	}{
		{"another host", "https://support.example.org/cases/CASE-1042", true},
		{"a port", "https://support.example.org:8443/cases/CASE-1042", false},
		{"a fragment", "https://support.example.org/cases/CASE-1042#reply-3", false},
		{"no path", "https://support.example.org", false},
	} {
		doc := map[string]any{"version": 1, "time": "2026-11-18T12:00:00Z", "change_request_id": "av_7k2m9q4v1x8z3c5d",
			"target": map[string]any{"collection": "SUPPORT"}, "action": "created", "address": map[string]any{"url": c.address}}
		b, _ := json.Marshal(doc)
		if err := validate(schema, b); err != nil {
			t.Errorf("a target without an address, %s: the schema refuses the address: %v", c.name, err)
		}
		if err := submittedAddressFault(b); (err == nil) != c.ok {
			t.Errorf("a target without an address, %s: %v, want accepted %v", c.name, err, c.ok)
		}
	}
	// The addresses inside data belong to the part: this contract does not check them.
	var doc map[string]any
	if err := json.Unmarshal(read(t, reply), &doc); err != nil {
		t.Fatal(err)
	}
	doc["data"].(map[string]any)["base"].(map[string]any)["commit_url"] = "https://code.example.org/acme/shop/commit/abc"
	b, _ := json.Marshal(doc)
	if err := submittedAddressFault(b); err != nil {
		t.Errorf("an address inside data is checked: %v", err)
	}
}

// TestQoryApiaryRefusesWhatTheSchemaCannotSee pins the rules that an integer has no
// fraction or exponent, that no object repeats a member, and that the address of a
// changes-submitted reply is on the system of its target. For the feed entry, the
// integer rule binds Qory Apiary as its writer. Inside the data of a change_request entry
// and of a reply, the integer rule does not apply, and the repeated-member rule does.
// Each document under fixtures/adapter/refused-by-apiary is accepted by its schema, since
// the rule is not expressible in one, and breaks the rule on its raw bytes, so
// Qory Apiary refuses it, 400 invalid_request; and every accepted request fixture keeps
// the rules, the address rule in every changes-submitted fixture.
func TestQoryApiaryRefusesWhatTheSchemaCannotSee(t *testing.T) {
	refused := map[string]string{
		"adapter-integer-with-fraction.json":               "adapter",
		"adapter-repeated-member.json":                     "adapter",
		"changes-change-request-data-repeated-member.json": "changes",
		"changes-submitted-data-repeated-member.json":      "changes-submitted",
		"changes-submitted-address-other-host.json":        "changes-submitted",
		"work-item-events-repeated-member.json":            "work-item-events",
		"work-item-events-kind-not-declared.json":          "work-item-events",
	}
	got := files(t, "fixtures/adapter/refused-by-apiary")
	if len(got) != len(refused) {
		t.Errorf("fixtures/adapter/refused-by-apiary holds %d documents, and the test expects %d", len(got), len(refused))
	}
	for _, f := range got {
		schema, ok := refused[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected schema", f)
			continue
		}
		b := read(t, f)
		if err := validate(compile(t, schema+".schema.json"), b); err != nil {
			t.Errorf("%s is refused by %s.schema.json, and the rule is Qory Apiary's alone: %v", f, schema, err)
		}
		switch name := path.Base(f); {
		case strings.HasSuffix(name, "-other-host.json"):
			if submittedAddressFault(b) == nil {
				t.Errorf("%s keeps the address rule", f)
			}
			if err := strictJSON(schema, b); err != nil {
				t.Errorf("%s breaks a raw rule beside the address rule: %v", f, err)
			}
		case name == "work-item-events-kind-not-declared.json":
			// The schema accepts any kind of the right form: Qory Apiary refuses the kind
			// because the sender's description does not list it.
			if err := strictJSON(schema, b); err != nil {
				t.Errorf("%s breaks a raw rule beside the kind rule: %v", f, err)
			}
			if kinds := exampleEventKinds(t); slices.Contains(kinds, workItemEventKind(t, b)) {
				t.Errorf("%s: the kind %q is the kind of an item of event_kinds in example-source-events.json, and this fixture needs a kind that no item has", f, workItemEventKind(t, b))
			}
		case strings.HasSuffix(name, "-repeated-member.json") && schema != "adapter":
			if err := strictJSON(schema, b); err == nil || !strings.Contains(err.Error(), "repeat") {
				t.Errorf("%s: the raw rules refuse it for %v, want a repeated member", f, err)
			}
		case strictJSON(schema, b) == nil:
			t.Errorf("%s keeps the rule on its raw bytes", f)
		}
	}
	for _, d := range []string{"adapter", "changes", "source-collections", "source-items", "source-item-comments", "changes-seen", "sources-disconnect",
		"connections-disconnect", "changes-failed", "changes-submitted", "work-item-events", "connect-pass", "connect-return", "setup-pass", "adapter-secrets", "connection-secrets", "grant", "resolve",
		"resolve-answer", "read", "read-public", "read-answer", "run-credential", "run-credential-answer"} {
		for _, f := range files(t, path.Join("fixtures/adapter", d)) {
			if err := strictJSON(d, read(t, f)); err != nil {
				t.Errorf("%s: %v", f, err)
			}
			if d == "changes-submitted" {
				if err := submittedAddressFault(read(t, f)); err != nil {
					t.Errorf("%s: %v", f, err)
				}
			}
		}
	}
}

// TestThePartOfAChangeMayHaveFractions pins that a number inside the data of a
// change_request entry and of a changes-submitted reply may have a fraction, as a bid of
// 1.25 does, while a fraction anywhere else in the same document is refused: the
// integer rule of definitions.schema.json does not reach a part, and reaches the rest.
func TestThePartOfAChangeMayHaveFractions(t *testing.T) {
	for _, c := range []struct{ schema, file, integer string }{
		{"changes", "fixtures/adapter/changes/change-request-bid-changes.json", `"revision": 1`},
		{"changes-submitted", "fixtures/adapter/changes-submitted/bid-changes.json", `"version": 1`},
	} {
		b := read(t, c.file)
		if !bytes.Contains(b, []byte("1.25")) {
			t.Fatalf("%s has no number with a fraction", c.file)
		}
		if err := strictJSON(c.schema, b); err != nil {
			t.Errorf("%s: a fraction inside data is refused: %v", c.file, err)
		}
		if !bytes.Contains(b, []byte(c.integer)) {
			t.Fatalf("%s has no %s", c.file, c.integer)
		}
		fraction := bytes.Replace(b, []byte(c.integer), []byte(c.integer+".5"), 1)
		if err := strictJSON(c.schema, fraction); err == nil {
			t.Errorf("%s: a fraction outside data is accepted", c.file)
		}
	}
}

// TestACallURLIsRefusedForItsOneFault pins the reason of each invalid start-up fixture
// whose call_url breaks one of its two patterns, with the same refusal for both:
// the same document is accepted once the one fault is fixed. It also pins that the
// start-up fixture with a call_url decodes into Adapter with CallURL set, and that an
// Adapter without a CallURL marshals no call_url member.
func TestACallURLIsRefusedForItsOneFault(t *testing.T) {
	schema := compile(t, "adapter.schema.json")
	for name, fix := range map[string][2]string{
		"adapter-call-url-http.json":                {"http://", "https://"},
		"adapter-call-url-query.json":               {"/calls/?site=main/", "/calls/"},
		"adapter-call-url-without-final-slash.json": {"/calls\"", "/calls/\""},
	} {
		b := read(t, "fixtures/adapter/invalid/"+name)
		if validate(schema, b) == nil {
			t.Errorf("%s is accepted", name)
		}
		fixed := bytes.Replace(b, []byte(fix[0]), []byte(fix[1]), 1)
		if bytes.Equal(fixed, b) {
			t.Errorf("%s holds no %q", name, fix[0])
		}
		if err := validate(schema, fixed); err != nil {
			t.Errorf("%s with %q for %q is refused: %v", name, fix[1], fix[0], err)
		}
	}
	var a contracts.Adapter
	if err := json.Unmarshal(read(t, "fixtures/adapter/adapter/code-host-call.json"), &a); err != nil {
		t.Fatal(err)
	}
	if a.CallURL != "https://code-adapter.example.com/calls/" {
		t.Errorf("code-host-call.json decodes call_url as %q", a.CallURL)
	}
	a.CallURL = ""
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte(`"call_url"`)) {
		t.Errorf("an adapter without a call URL marshals to %s, with a call_url member", b)
	}
}

// signedCall is the signed call of fixtures/adapter/signed/call.json.
type signedCall struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// readCall reads the signed call of fixtures/adapter/signed/call.json as Call, and its
// signature.
func readCall(t *testing.T) (contracts.Call, string, signedCall) {
	t.Helper()
	var s signedCall
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/call.json"), &s); err != nil {
		t.Fatal(err)
	}
	c := contracts.Call{AdapterID: s.Headers[contracts.HeaderAdapterID], InstanceID: s.Headers[accesskey.HeaderInstanceID],
		Method: s.Method, Path: s.Path, Body: []byte(s.Body)}
	return c, s.Headers[accesskey.HeaderSignature], s
}

// callMessage returns the message of a call, or fails the test.
func callMessage(t *testing.T, c contracts.Call) []byte {
	t.Helper()
	m, err := c.Message()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestTheSignedCallVerifies pins the signed call of fixtures/adapter/signed: a POST to
// the call_url of code-host-call.json followed by its path, for the adapter id and the
// instance id of the fixtures, whose body's time is its moment, verifies under a pin of
// the fixture server key, beside another key as after a rotation, and fails with one
// byte of its body, its adapter id, its instance id or its path changed, under a pin
// without the server key, and as a GET.
func TestTheSignedCallVerifies(t *testing.T) {
	access, _, instance, server := fixtureKeys(t)
	c, sig, s := readCall(t)
	var startup contracts.Adapter
	if err := json.Unmarshal(read(t, "fixtures/adapter/adapter/code-host-call.json"), &startup); err != nil {
		t.Fatal(err)
	}
	if c.Method != "POST" || s.URL != startup.CallURL+c.Path || c.AdapterID != "na_f1xt0re000000000" || c.InstanceID != instance ||
		s.Headers["Content-Type"] != "application/json" || s.Headers["X-Qory-Contract-Version"] != strconv.Itoa(contracts.Revision) {
		t.Errorf("call.json is not a POST to the call_url of code-host-call.json for the fixture adapter: %+v", s)
	}
	var body struct {
		Time string `json:"time"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil || body.Time != "2026-10-15T12:00:00Z" {
		t.Errorf("call.json: the body's time is %q, %v", body.Time, err)
	}
	pin := accesskey.Pin{
		{Alg: "ed25519", PublicKey: access.PublicKey().String()},
		{Alg: "ed25519", PublicKey: server.PublicKey().String()},
	}
	if !pin.Verify(callMessage(t, c), sig) {
		t.Error("call.json: the signature does not verify under the server key")
	}
	for what, changed := range map[string]contracts.Call{
		"a byte of its body":  {AdapterID: c.AdapterID, InstanceID: c.InstanceID, Method: c.Method, Path: c.Path, Body: bytes.Replace(c.Body, []byte("acme"), []byte("acmE"), 1)},
		"its adapter id":      {AdapterID: "na_f1xt0re000000001", InstanceID: c.InstanceID, Method: c.Method, Path: c.Path, Body: c.Body},
		"its instance id":     {AdapterID: c.AdapterID, InstanceID: "i_another", Method: c.Method, Path: c.Path, Body: c.Body},
		"its path":            {AdapterID: c.AdapterID, InstanceID: c.InstanceID, Method: c.Method, Path: "read", Body: c.Body},
		"its address as path": {AdapterID: c.AdapterID, InstanceID: c.InstanceID, Method: c.Method, Path: "/calls/resolve", Body: c.Body},
	} {
		if pin.Verify(callMessage(t, changed), sig) {
			t.Errorf("call.json verifies with %s changed", what)
		}
	}
	if (accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}).Verify(callMessage(t, c), sig) {
		t.Error("call.json verifies under a pin without the server key")
	}
	get := c
	get.Method = "GET"
	if _, err := get.Message(); err != contracts.ErrCallMethod {
		t.Errorf("a GET call has a message, %v", err)
	}
}

// TestTheSignedCallAnswerVerifies pins the answer of fixtures/adapter/signed to the
// signed call: a 200 bound to the call's signature verifies under the fixture access
// key's public half over CallAnswerDomain, and fails bound to another call, with another
// status, with one byte of its body changed, and under the server key.
func TestTheSignedCallAnswerVerifies(t *testing.T) {
	access, _, _, server := fixtureKeys(t)
	_, callSig, _ := readCall(t)
	var doc struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/call-answer.json"), &doc); err != nil {
		t.Fatal(err)
	}
	sig := doc.Headers[accesskey.HeaderSignature]
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}
	a := contracts.CallAnswer{Status: doc.Status, CallSignature: callSig, Body: []byte(doc.Body)}
	if doc.Status != 200 || !pin.Verify(a.Message(), sig) {
		t.Error("call-answer.json: the signature does not verify as a 200 to call.json")
	}
	for what, changed := range map[string]contracts.CallAnswer{
		"bound to another call": {Status: a.Status, CallSignature: strings.Repeat("A", 86), Body: a.Body},
		"with another status":   {Status: 201, CallSignature: a.CallSignature, Body: a.Body},
		"with a byte changed":   {Status: a.Status, CallSignature: a.CallSignature, Body: bytes.Replace(a.Body, []byte("G_1"), []byte("G_2"), 1)},
	} {
		if pin.Verify(changed.Message(), sig) {
			t.Errorf("call-answer.json verifies %s", what)
		}
	}
	if (accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}).Verify(a.Message(), sig) {
		t.Error("call-answer.json verifies under the server key")
	}
}

// TestACallVerifiesOverItsDomainAlone pins that a call's signature verifies only as a
// call, and an answer to a call only as such an answer: the signed call does not verify
// as a request of the same fields, as an answer bound to it, or as a pass or a connect
// return of its body; the signed answer to it does not verify as accesskey's Answer; and
// neither the signed GET of the change feed nor its signed answer verifies as a call or
// as an answer to a call.
func TestACallVerifiesOverItsDomainAlone(t *testing.T) {
	access, _, _, server := fixtureKeys(t)
	serverPin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	accessPin := accesskey.Pin{{Alg: "ed25519", PublicKey: access.PublicKey().String()}}
	c, sig, _ := readCall(t)
	asRequest, err := accesskey.Request{AccessKeyID: c.AdapterID, InstanceID: c.InstanceID, Method: c.Method, Target: c.Path, Body: c.Body}.Message()
	if err != nil {
		t.Fatal(err)
	}
	for what, m := range map[string][]byte{
		"a request":        asRequest,
		"an answer":        accesskey.Answer{Status: 200, RequestSignature: sig, Body: c.Body}.Message(),
		"a connect pass":   append([]byte(contracts.ConnectDomain+"\n"), c.Body...),
		"a setup pass":     append([]byte(contracts.SetupDomain+"\n"), c.Body...),
		"a connect return": append([]byte(contracts.ConnectReturnDomain+"\n"), c.Body...),
	} {
		if serverPin.Verify(m, sig) {
			t.Errorf("the signed call verifies as %s", what)
		}
	}
	var answer struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/call-answer.json"), &answer); err != nil {
		t.Fatal(err)
	}
	if accessPin.Verify(accesskey.Answer{Status: answer.Status, RequestSignature: sig, Body: []byte(answer.Body)}.Message(),
		answer.Headers[accesskey.HeaderSignature]) {
		t.Error("the signed answer to the call verifies as accesskey's Answer")
	}
	get, s := request(t, "fixtures/adapter/signed/get-changes.json")
	asCall := contracts.Call{AdapterID: get.AccessKeyID, InstanceID: get.InstanceID, Method: "POST", Path: get.Target, Body: []byte(get.Timestamp)}
	if accessPin.Verify(callMessage(t, asCall), s.Headers[accesskey.HeaderSignature]) {
		t.Error("the signed GET of the change feed verifies as a call")
	}
	var changes struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/answer-changes.json"), &changes); err != nil {
		t.Fatal(err)
	}
	if serverPin.Verify(contracts.CallAnswer{Status: changes.Status, CallSignature: s.Headers[accesskey.HeaderSignature],
		Body: []byte(changes.Body)}.Message(), changes.Headers[accesskey.HeaderSignature]) {
		t.Error("the signed answer of the change feed verifies as an answer to a call")
	}
}

// openSealed opens a sealed value of the fixtures with the X25519 key of an access key or
// a server key, under info and aad, as RFC 9180 base mode with the suite SealSuite.
func openSealed(t *testing.T, key *accesskey.Key, enc, ct string, info, aad []byte) ([]byte, error) {
	t.Helper()
	priv, err := hpke.NewDHKEMPrivateKey(key.X25519())
	if err != nil {
		t.Fatal(err)
	}
	e, errE := base64.RawURLEncoding.Strict().DecodeString(enc)
	c, errC := base64.RawURLEncoding.Strict().DecodeString(ct)
	if errE != nil || errC != nil {
		t.Fatalf("enc or ct is not strict base64url: %v, %v", errE, errC)
	}
	r, err := hpke.NewRecipient(e, priv, hpke.HKDFSHA256(), hpke.AES256GCM(), info)
	if err != nil {
		return nil, err
	}
	return r.Open(aad, c)
}

// TestTheSealedSecretsOpen pins the known answer of fixtures/adapter/signed/adapter-secrets.json:
// SecretsUploadInfo, SecretsInfo and SecretsAAD build its info and aad; the upload of
// adapter-secrets/upload.json opens with the fixture server key to its plaintext, and the
// delivery of adapter-secrets-answer/delivery.json with the fixture access key; the
// plaintext is adapter-secrets-plaintext/two-secrets.json and keeps every rule; and
// neither opens with the info of the other direction, with the aad of another adapter,
// or with the other recipient's key.
func TestTheSealedSecretsOpen(t *testing.T) {
	access, id, _, server := fixtureKeys(t)
	var kat struct {
		AdapterID    string `json:"adapter_id"`
		AccessKeyID  string `json:"access_key_id"`
		ServerKey    string `json:"server_key"`
		Plaintext    string `json:"plaintext"`
		UploadInfo   string `json:"upload_info"`
		DeliveryInfo string `json:"delivery_info"`
		AAD          string `json:"aad"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/adapter-secrets.json"), &kat); err != nil {
		t.Fatal(err)
	}
	if kat.AccessKeyID != id || kat.ServerKey != server.PublicKey().String() || kat.AdapterID != "na_f1xt0re000000000" {
		t.Fatalf("adapter-secrets.json is not for the keys of keys.json: %+v", kat)
	}
	uploadInfo := contracts.SecretsUploadInfo(kat.ServerKey)
	deliveryInfo := contracts.SecretsInfo(kat.AccessKeyID)
	aad := contracts.SecretsAAD(kat.AdapterID, kat.AccessKeyID)
	for name, c := range map[string]struct {
		got  []byte
		want string
	}{"upload_info": {uploadInfo, kat.UploadInfo}, "delivery_info": {deliveryInfo, kat.DeliveryInfo}, "aad": {aad, kat.AAD}} {
		if hex.EncodeToString(c.got) != c.want {
			t.Errorf("adapter-secrets.json: %s is %s, and the Go builder writes %x", name, c.want, c.got)
		}
	}
	var upload contracts.AdapterSecrets
	if err := json.Unmarshal(read(t, "fixtures/adapter/adapter-secrets/upload.json"), &upload); err != nil {
		t.Fatal(err)
	}
	var delivery contracts.AdapterSecretsAnswer
	if err := json.Unmarshal(read(t, "fixtures/adapter/adapter-secrets-answer/delivery.json"), &delivery); err != nil {
		t.Fatal(err)
	}
	if upload.Sealed.ServerKey != kat.ServerKey || delivery.Sealed.AccessKeyID != kat.AccessKeyID {
		t.Errorf("the envelopes are not sealed to the keys of keys.json: %+v, %+v", upload.Sealed, delivery.Sealed)
	}
	u, err := openSealed(t, server, upload.Sealed.Enc, upload.Sealed.CT, uploadInfo, aad)
	if err != nil || string(u) != kat.Plaintext {
		t.Errorf("the upload does not open with the server key to the plaintext: %q, %v", u, err)
	}
	d, err := openSealed(t, access, delivery.Sealed.Enc, delivery.Sealed.CT, deliveryInfo, aad)
	if err != nil || string(d) != kat.Plaintext {
		t.Errorf("the delivery does not open with the access key to the plaintext: %q, %v", d, err)
	}
	var fixture bytes.Buffer
	if err := json.Compact(&fixture, read(t, "fixtures/adapter/adapter-secrets-plaintext/two-secrets.json")); err != nil || fixture.String() != kat.Plaintext {
		t.Error("the plaintext is not adapter-secrets-plaintext/two-secrets.json")
	}
	if err := validate(compile(t, "adapter-secrets-plaintext.schema.json"), []byte(kat.Plaintext)); err != nil {
		t.Errorf("the plaintext: %v", err)
	}
	var p contracts.AdapterSecretsPlaintext
	if err := json.Unmarshal([]byte(kat.Plaintext), &p); err != nil || p.Check() != nil || len(p.Secrets) != 2 {
		t.Errorf("the plaintext breaks a rule: %v, %v", err, p.Check())
	}
	another := contracts.SecretsAAD("na_f1xt0re000000001", kat.AccessKeyID)
	for what, err := range map[string]error{
		"the upload with the delivery's info":   second(openSealed(t, server, upload.Sealed.Enc, upload.Sealed.CT, deliveryInfo, aad)),
		"the delivery with the upload's info":   second(openSealed(t, access, delivery.Sealed.Enc, delivery.Sealed.CT, uploadInfo, aad)),
		"the upload with another adapter id":    second(openSealed(t, server, upload.Sealed.Enc, upload.Sealed.CT, uploadInfo, another)),
		"the delivery with another adapter id":  second(openSealed(t, access, delivery.Sealed.Enc, delivery.Sealed.CT, deliveryInfo, another)),
		"the upload with the access key":        second(openSealed(t, access, upload.Sealed.Enc, upload.Sealed.CT, uploadInfo, aad)),
		"the delivery with the server key":      second(openSealed(t, server, delivery.Sealed.Enc, delivery.Sealed.CT, deliveryInfo, aad)),
		"the delivery's ct with the upload enc": second(openSealed(t, access, upload.Sealed.Enc, delivery.Sealed.CT, deliveryInfo, aad)),
	} {
		if err == nil {
			t.Errorf("%s opens", what)
		}
	}
}

// second returns the second of two values.
func second[A, B any](_ A, b B) B { return b }

// TestTheSignedSecretsAnswerVerifies pins the signed read of the adapter's secrets: the
// GET verifies under the fixture access key, and its 200 verifies under a pin of the
// fixture server key, bound to the GET's signature, with adapter-secrets-answer/delivery.json,
// compact, as its body.
func TestTheSignedSecretsAnswerVerifies(t *testing.T) {
	access, id, instance, server := fixtureKeys(t)
	get, s := request(t, "fixtures/adapter/signed/get-adapter-secrets.json")
	if get.Method != "GET" || get.Target != "/v1/adapter/secrets" || get.AccessKeyID != id || get.InstanceID != instance || get.Body != nil {
		t.Errorf("get-adapter-secrets.json is not a GET of /v1/adapter/secrets as the fixture key: %+v", s)
	}
	if !access.PublicKey().VerifyRequest(get, s.Headers[accesskey.HeaderSignature]) {
		t.Error("get-adapter-secrets.json: the signature does not verify")
	}
	var doc struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/answer-adapter-secrets.json"), &doc); err != nil {
		t.Fatal(err)
	}
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	a := accesskey.Answer{Status: doc.Status, RequestSignature: s.Headers[accesskey.HeaderSignature], Body: []byte(doc.Body)}
	if doc.Status != 200 || !pin.VerifyAnswer(a, doc.Headers[accesskey.HeaderSignature]) {
		t.Error("answer-adapter-secrets.json: the signature does not verify as a 200 to get-adapter-secrets.json")
	}
	var want bytes.Buffer
	if err := json.Compact(&want, read(t, "fixtures/adapter/adapter-secrets-answer/delivery.json")); err != nil || want.String() != doc.Body {
		t.Error("answer-adapter-secrets.json: the body is not adapter-secrets-answer/delivery.json")
	}
}

// TestASecretsPlaintextHoldsTheRulesTheSchemaCannotSee pins AdapterSecretsPlaintext.Check:
// it refuses a name twice, an empty value, a value of more than 16384 bytes of UTF-8,
// which the schema accepts when it has at most 16384 characters, and a value with a NUL,
// and accepts a value of exactly 16384 bytes; and no message contains a value.
func TestASecretsPlaintextHoldsTheRulesTheSchemaCannotSee(t *testing.T) {
	long := strings.Repeat("\u00e9", 8193)
	schema := compile(t, "adapter-secrets-plaintext.schema.json")
	b, err := json.Marshal(contracts.AdapterSecretsPlaintext{Version: contracts.Version, Secrets: []contracts.SecretEntry{{Name: "signing-key", Value: long}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(schema, b); err != nil {
		t.Errorf("a value of 8193 characters and 16386 bytes is refused by the schema: %v", err)
	}
	for what, c := range map[string]struct {
		secrets []contracts.SecretEntry
		refused bool
	}{
		"a name twice":       {[]contracts.SecretEntry{{Name: "a", Value: "value-one"}, {Name: "a", Value: "value-two"}}, true},
		"an empty value":     {[]contracts.SecretEntry{{Name: "a", Value: ""}}, true},
		"16386 bytes":        {[]contracts.SecretEntry{{Name: "a", Value: long}}, true},
		"a NUL":              {[]contracts.SecretEntry{{Name: "a", Value: "value-one\x00"}}, true},
		"16384 bytes":        {[]contracts.SecretEntry{{Name: "a", Value: strings.Repeat("x", contracts.SecretValueMaxBytes)}}, false},
		"two names, no NULs": {[]contracts.SecretEntry{{Name: "a", Value: "value-one"}, {Name: "b", Value: "value-two"}}, false},
	} {
		err := contracts.AdapterSecretsPlaintext{Version: contracts.Version, Secrets: c.secrets}.Check()
		if c.refused && err == nil {
			t.Errorf("a plaintext with %s is accepted", what)
		}
		if !c.refused && err != nil {
			t.Errorf("a plaintext with %s is refused: %v", what, err)
		}
		if err != nil && (strings.Contains(err.Error(), "value-") || strings.Contains(err.Error(), "\u00e9")) {
			t.Errorf("the refusal of %s quotes a value: %v", what, err)
		}
	}
}

// TestTheSignedCallIsAResolveCall pins that the signed call of fixtures/adapter/signed has
// the path ResolvePath and a body resolve.schema.json accepts, resolve/two-addresses.json
// compact, and that its signed answer has a body resolve-answer.schema.json accepts,
// resolve-answer/one-covered.json compact, with one result for each address of the
// call, in its order, which decodes into ResolveAnswer.
func TestTheSignedCallIsAResolveCall(t *testing.T) {
	c, _, _ := readCall(t)
	if c.Path != contracts.ResolvePath {
		t.Errorf("call.json has the path %q, want %q", c.Path, contracts.ResolvePath)
	}
	if err := validate(compile(t, "resolve.schema.json"), c.Body); err != nil {
		t.Errorf("call.json: the body: %v", err)
	}
	var doc struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/call-answer.json"), &doc); err != nil {
		t.Fatal(err)
	}
	if err := validate(compile(t, "resolve-answer.schema.json"), []byte(doc.Body)); err != nil {
		t.Errorf("call-answer.json: the body: %v", err)
	}
	for name, body := range map[string]string{"resolve/two-addresses.json": string(c.Body), "resolve-answer/one-covered.json": doc.Body} {
		var want bytes.Buffer
		if err := json.Compact(&want, read(t, "fixtures/adapter/"+name)); err != nil || want.String() != body {
			t.Errorf("the signed body is not %s", name)
		}
	}
	var call contracts.Resolve
	var answer contracts.ResolveAnswer
	if err := json.Unmarshal(c.Body, &call); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(doc.Body), &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Results) != len(call.Addresses) {
		t.Fatalf("the answer has %d results for %d addresses", len(answer.Results), len(call.Addresses))
	}
	for i, r := range answer.Results {
		if r.Address != call.Addresses[i] {
			t.Errorf("result %d is for %q, want %q", i, r.Address, call.Addresses[i])
		}
	}
	if answer.Results[0].Covered != nil || answer.Results[0].ResourceRef == "" || answer.Results[1].Covered == nil || *answer.Results[1].Covered ||
		answer.Results[1].GrantRef != "" {
		t.Errorf("the answer decodes to %+v", answer.Results)
	}
}

// TestAReadPathIsRelativeAndHasNoDotParts pins which paths read.schema.json accepts: one
// or more parts joined by /, with no / at the start or the end, no empty part, and no
// part that is . or .., while a part that starts with a dot, or has three dots, is a name.
func TestAReadPathIsRelativeAndHasNoDotParts(t *testing.T) {
	schema := compile(t, "read.schema.json")
	body := read(t, "fixtures/adapter/read/at-a-name.json")
	if !bytes.Contains(body, []byte(`"path": "qory.yaml"`)) {
		t.Fatal("read/at-a-name.json has no path qory.yaml")
	}
	for p, refused := range map[string]bool{
		"qory.yaml":          false,
		"docs/setup.md":      false,
		".config/qory.yaml":  false,
		"docs/.../notes.txt": false,
		"docs/..a/b":         false,
		"/qory.yaml":         true,
		"docs/":              true,
		"docs//setup.md":     true,
		".":                  true,
		"..":                 true,
		"docs/./setup.md":    true,
		"docs/../qory.yaml":  true,
		"docs/..":            true,
	} {
		err := validate(schema, bytes.Replace(body, []byte(`"path": "qory.yaml"`), []byte(`"path": "`+p+`"`), 1))
		if refused && err == nil {
			t.Errorf("a read of the path %q is accepted", p)
		}
		if !refused && err != nil {
			t.Errorf("a read of the path %q is refused: %v", p, err)
		}
	}
}

// TestAReadPublicIsAReadWithoutAGrant pins that ReadPublicPath is read-public, that
// read-public.schema.json defines and requires the members of read.schema.json but
// grant_ref, that its path accepts and refuses what the path of a read does, and that
// read-public/at-a-name.json decodes into ReadPublic and marshals back to the same
// document.
func TestAReadPublicIsAReadWithoutAGrant(t *testing.T) {
	if contracts.ReadPublicPath != "read-public" {
		t.Errorf("ReadPublicPath is %q", contracts.ReadPublicPath)
	}
	members := func(name string) (props, required []string) {
		root := node(t, name, "/properties")
		for k := range root {
			props = append(props, k)
		}
		doc, err := contracts.Document(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range doc.(map[string]any)["required"].([]any) {
			required = append(required, r.(string))
		}
		slices.Sort(props)
		slices.Sort(required)
		return props, required
	}
	readProps, readRequired := members("read.schema.json")
	publicProps, publicRequired := members("read-public.schema.json")
	without := func(l []string) []string {
		return slices.DeleteFunc(slices.Clone(l), func(s string) bool { return s == "grant_ref" })
	}
	if !slices.Equal(publicProps, without(readProps)) || !slices.Equal(publicRequired, without(readRequired)) {
		t.Errorf("read-public.schema.json defines %v and requires %v, want %v and %v", publicProps, publicRequired,
			without(readProps), without(readRequired))
	}
	schema := compile(t, "read-public.schema.json")
	body := read(t, "fixtures/adapter/read-public/at-a-name.json")
	for p, refused := range map[string]bool{"docs/setup.md": false, "/qory.yaml": true, "docs/../qory.yaml": true} {
		err := validate(schema, bytes.Replace(body, []byte(`"path": "qory-stack.yaml"`), []byte(`"path": "`+p+`"`), 1))
		if refused != (err != nil) {
			t.Errorf("a read-public of the path %q, refused %v, want %v", p, err != nil, refused)
		}
	}
	var r contracts.ReadPublic
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, body); err != nil || !bytes.Equal(got, want.Bytes()) {
		t.Errorf("read-public/at-a-name.json marshals back as %s, want %s", got, want.Bytes())
	}
}

// TestAReadAnswerHoldsItsByteLimit pins ReadAnswer.Check: content of more than 262144
// bytes of UTF-8 is refused, though the schema accepts it when it has at most 262144
// characters; content of exactly 262144 bytes is accepted; and so is the fixture answer,
// which read-answer.schema.json accepts.
func TestAReadAnswerHoldsItsByteLimit(t *testing.T) {
	schema := compile(t, "read-answer.schema.json")
	long := contracts.ReadAnswer{Version: contracts.Version, Revision: contracts.Revision, Content: strings.Repeat("\u00e9", 131073),
		ResolvedAt: "3f2a91c4d5e6f708192a3b4c5d6e7f8091a2b3c4"}
	b, err := json.Marshal(long)
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(schema, b); err != nil {
		t.Errorf("content of 131073 characters and 262146 bytes is refused by the schema: %v", err)
	}
	if long.Check() == nil {
		t.Error("content of 262146 bytes is accepted")
	}
	exact := long
	exact.Content = strings.Repeat("x", contracts.ReadContentMaxBytes)
	if err := exact.Check(); err != nil {
		t.Errorf("content of 262144 bytes is refused: %v", err)
	}
	var fixture contracts.ReadAnswer
	if err := json.Unmarshal(read(t, "fixtures/adapter/read-answer/at-a-fixed-version.json"), &fixture); err != nil || fixture.Check() != nil {
		t.Errorf("read-answer/at-a-fixed-version.json breaks a rule: %v, %v", err, fixture.Check())
	}
}

// TestAReadAnswerWithoutADocumentHasNoContent pins the answer with found: Check accepts
// found false without content, and the fixture read-answer/no-document.json, and refuses
// found true and content beside found; and the answer with found false marshals without
// the member content, to a body read-answer.schema.json accepts.
func TestAReadAnswerWithoutADocumentHasNoContent(t *testing.T) {
	absent := contracts.ReadAnswer{Version: contracts.Version, Revision: contracts.Revision, Found: new(bool),
		ResolvedAt: "3f2a91c4d5e6f708192a3b4c5d6e7f8091a2b3c4"}
	if err := absent.Check(); err != nil {
		t.Errorf("found false without content is refused: %v", err)
	}
	b, err := json.Marshal(absent)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte(`"content"`)) {
		t.Errorf("found false marshals to %s, with content", b)
	}
	if err := validate(compile(t, "read-answer.schema.json"), b); err != nil {
		t.Errorf("found false marshals to %s, which the schema refuses: %v", b, err)
	}
	withContent := absent
	withContent.Content = "harness:\n"
	if withContent.Check() == nil {
		t.Error("content beside found is accepted")
	}
	found := true
	foundTrue := absent
	foundTrue.Found = &found
	if foundTrue.Check() == nil {
		t.Error("found true is accepted")
	}
	var fixture contracts.ReadAnswer
	if err := json.Unmarshal(read(t, "fixtures/adapter/read-answer/no-document.json"), &fixture); err != nil ||
		fixture.Found == nil || fixture.Check() != nil {
		t.Errorf("read-answer/no-document.json does not decode to found false: %v, %v", err, fixture.Check())
	}
}

// TestARunCredentialAnswerIsForagersCredentialNarrowed pins that each accepted run
// credential answer's credential, version 1 included, is a document Forager's
// credential.schema.json accepts, so the narrowing only takes away; that the answer
// without the credential's version is refused, as Forager refuses it; and that the call
// fixtures have the path's members as RunCredential decodes them.
func TestARunCredentialAnswerIsForagersCredentialNarrowed(t *testing.T) {
	forager, err := foragercontracts.Compile("credential.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files(t, "fixtures/adapter/run-credential-answer") {
		var doc struct {
			Credential json.RawMessage `json:"credential"`
		}
		if err := json.Unmarshal(read(t, f), &doc); err != nil {
			t.Fatal(err)
		}
		if err := validate(forager, doc.Credential); err != nil {
			t.Errorf("%s: Forager's credential.schema.json refuses the credential: %v", f, err)
		}
		var a contracts.RunCredentialAnswer
		if err := json.Unmarshal(read(t, f), &a); err != nil || a.Credential.Version != 1 {
			t.Errorf("%s: the credential's version is %d, %v", f, a.Credential.Version, err)
		}
	}
	if validate(forager, []byte(`{"token":"x","apply":[{"hosts":["code.example.com"],"scheme":"bearer"}]}`)) == nil {
		t.Error("Forager's credential.schema.json accepts a credential without its version")
	}
	if contracts.RunCredentialPath != "run-credential" {
		t.Errorf("RunCredentialPath is %q", contracts.RunCredentialPath)
	}
}

// TestARunCredentialAnswerHoldsTheRulesTheSchemaCannotSee pins RunCredentialAnswer.Check:
// a token of more than 16384 bytes, which the schema accepts when it has at most 16384
// characters, is refused, and one of exactly 16384 bytes accepted; a token with a NUL, a
// carriage return or a line feed, or a space or a tab at an edge, is refused; expires_at
// is refused when it is not later than the call's time, and accepted when later or
// absent; and no message contains the token.
func TestARunCredentialAnswerHoldsTheRulesTheSchemaCannotSee(t *testing.T) {
	call := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)
	answer := func(token, expires string) contracts.RunCredentialAnswer {
		return contracts.RunCredentialAnswer{Version: contracts.Version, Revision: contracts.Revision,
			Credential: contracts.Credential{Version: 1, Token: token, ExpiresAt: expires,
				Apply: []contracts.CredentialApply{{Hosts: []string{"code.example.com"}, Scheme: "bearer"}}}}
	}
	long := strings.Repeat("\u00e9", 8193)
	b, err := json.Marshal(answer(long, ""))
	if err != nil {
		t.Fatal(err)
	}
	if err := validate(compile(t, "run-credential-answer.schema.json"), b); err != nil {
		t.Errorf("a token of 8193 characters and 16386 bytes is refused by the schema: %v", err)
	}
	for what, c := range map[string]struct {
		a       contracts.RunCredentialAnswer
		refused bool
	}{
		"a token of 16386 bytes":            {answer(long, ""), true},
		"a token of 16384 bytes":            {answer(strings.Repeat("x", contracts.RunCredentialTokenMaxBytes), ""), false},
		"an empty token":                    {answer("", ""), true},
		"a token with a NUL":                {answer("token-value\x00", ""), true},
		"a token with a carriage return":    {answer("token\rvalue", ""), true},
		"a token with a line feed":          {answer("token\nvalue", ""), true},
		"a token with a space at its start": {answer(" token-value", ""), true},
		"a token with a tab at its end":     {answer("token-value\t", ""), true},
		"a token with a space inside":       {answer("token value", ""), false},
		"expires_at at the call's time":     {answer("token-value", "2026-10-15T12:00:00Z"), true},
		"expires_at before the call's time": {answer("token-value", "2026-10-15T13:00:00+02:00"), true},
		"expires_at after the call's time":  {answer("token-value", "2026-10-15T12:00:01Z"), false},
		"expires_at in another zone, later": {answer("token-value", "2026-10-15T14:30:00+02:00"), false},
		"no expires_at":                     {answer("token-value", ""), false},
	} {
		err := c.a.Check(call)
		if c.refused && err == nil {
			t.Errorf("an answer with %s is accepted", what)
		}
		if !c.refused && err != nil {
			t.Errorf("an answer with %s is refused: %v", what, err)
		}
		if err != nil && strings.Contains(err.Error(), "token-value") {
			t.Errorf("the refusal of %s quotes the token: %v", what, err)
		}
	}
	for _, f := range files(t, "fixtures/adapter/run-credential-answer") {
		var a contracts.RunCredentialAnswer
		if err := json.Unmarshal(read(t, f), &a); err != nil || a.Check(call) != nil {
			t.Errorf("%s breaks a rule: %v, %v", f, err, a.Check(call))
		}
	}
}

// TestAConnectFlowOnALiveConnectionHasTheSameShape pins that a connect pass and a linked
// connect return for a live connection, after which a grant report adds or replaces the
// grant of one external account, are accepted by their schemas with the members of a
// pending connection's: connect-pass/payload-live-connection.json and
// connect-return/linked-live-connection.json, with the same connection_id and nonce.
// Whether the connection is pending or live, and whether the grant is already linked to
// another live connection, are Qory Apiary's and the adapter's checks, which
// connect-return.schema.json describes and no schema expresses.
func TestAConnectFlowOnALiveConnectionHasTheSameShape(t *testing.T) {
	var p contracts.ConnectPass
	var r contracts.ConnectReturn
	if err := json.Unmarshal(read(t, "fixtures/adapter/connect-pass/payload-live-connection.json"), &p); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/connect-return/linked-live-connection.json"), &r); err != nil {
		t.Fatal(err)
	}
	if r.ConnectionID != p.ConnectionID || r.Nonce != p.Nonce || r.Outcome != "linked" {
		t.Errorf("the live connection's return does not answer its pass: %+v, %+v", p, r)
	}
	for schema, f := range map[string]string{
		"connect-pass.schema.json":   "fixtures/adapter/connect-pass/payload-live-connection.json",
		"connect-return.schema.json": "fixtures/adapter/connect-return/linked-live-connection.json",
	} {
		if err := validate(compile(t, schema), read(t, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	whole, err := contracts.Document("connect-return.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	description, _ := whole.(map[string]any)["description"].(string)
	for _, want := range []string{"pending or live", "grant_taken"} {
		if !strings.Contains(description, want) {
			t.Errorf("connect-return.schema.json's description does not say %q", want)
		}
	}
}
