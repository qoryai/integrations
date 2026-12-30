package contracts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/qoryai/integrations/contracts"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"gopkg.in/yaml.v3"
)

// files are the fixtures directly under dir.
func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := fs.ReadDir(contracts.FS, dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, path.Join(dir, e.Name()))
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s contains no fixture", dir)
	}
	return out
}

// TestDescriptionFixturesValidate pins that each description under fixtures is
// accepted, one with a role the contract does not define among them.
func TestDescriptionFixturesValidate(t *testing.T) {
	schema, err := contracts.Compile("description.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files(t, "fixtures") {
		doc, err := contracts.Document(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Validate(doc); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

// TestInvalidFixturesAreRefused pins that each document under fixtures/invalid fails
// the schema for the reason in its name, and for no other: where, the keyword, and
// the property a required one misses.
func TestInvalidFixturesAreRefused(t *testing.T) {
	schema, err := contracts.Compile("description.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"fixtures/invalid/description-bad-name.json":                                          "/name pattern",
		"fixtures/invalid/description-name-with-dot.json":                                     "/name pattern",
		"fixtures/invalid/description-credential-no-hosts.json":                               "/roles/credential required hosts",
		"fixtures/invalid/description-credential-hosts-wildcard.json":                         "/roles/credential/hosts/0 pattern; /egress_hosts/0 pattern",
		"fixtures/invalid/description-domains-bad-name.json":                                  "/domains/0 pattern",
		"fixtures/invalid/description-domains-duplicate.json":                                 "/domains uniqueItems",
		"fixtures/invalid/description-domains-empty.json":                                     "/domains minItems",
		"fixtures/invalid/description-egress-hosts-port.json":                                 "/egress_hosts/0 pattern",
		"fixtures/invalid/description-egress-hosts-upper-case.json":                           "/egress_hosts/0 pattern",
		"fixtures/invalid/description-egress-hosts-bare-wildcard.json":                        "/egress_hosts/0 pattern",
		"fixtures/invalid/description-egress-hosts-repeated.json":                             "/egress_hosts uniqueItems",
		"fixtures/invalid/description-egress-hosts-single-label.json":                         "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-wildcard.json":                             "/egress_hosts/0 pattern",
		"fixtures/invalid/description-egress-hosts-wildcard-single-label.json":                "/egress_hosts/0 pattern",
		"fixtures/invalid/description-egress-hosts-localhost.json":                            "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-under-localhost.json":                      "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-loopback.json":                             "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-link-local.json":                           "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-zero-network.json":                         "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-localhost-localdomain.json":                "/egress_hosts/0 ",
		"fixtures/invalid/description-egress-hosts-number-form.json":                          "/egress_hosts/0 ",
		"fixtures/invalid/description-no-settings.json":                                       "/ required settings",
		"fixtures/invalid/description-settings-not-object.json":                               "/settings/type const",
		"fixtures/invalid/description-version-2.json":                                         "/version const",
		"fixtures/invalid/description-product-empty.json":                                     "/product minLength; /product pattern",
		"fixtures/invalid/description-model-provider-key-help-no-text.json":                   "/roles/model_provider/key_help required text",
		"fixtures/invalid/description-model-provider-key-help-text-line-feed.json":            "/roles/model_provider/key_help/text pattern",
		"fixtures/invalid/description-model-provider-key-help-command-not-ascii.json":         "/roles/model_provider/key_help/command pattern",
		"fixtures/invalid/description-model-provider-key-help-after-empty.json":               "/roles/model_provider/key_help/after minLength; /roles/model_provider/key_help/after pattern",
		"fixtures/invalid/description-model-provider-oauth-device-setting-empty.json":         "/roles/model_provider/apis/0/oauth_device/setting minLength; /roles/model_provider/apis/0/oauth_device/setting pattern",
		"fixtures/invalid/description-vendor-41-characters.json":                              "/vendor maxLength",
		"fixtures/invalid/description-vendor-empty.json":                                      "/vendor minLength; /vendor pattern",
		"fixtures/invalid/description-vendor-line-feed.json":                                  "/vendor pattern",
		"fixtures/invalid/description-vendor-not-string.json":                                 "/vendor type",
		"fixtures/invalid/description-application-adapter-without-disconnect.json":            "/roles/application_adapter required disconnect",
		"fixtures/invalid/description-application-adapter-connection-secrets-empty.json":      "/roles/application_adapter/connection_secrets minItems",
		"fixtures/invalid/description-application-adapter-connection-secrets-17-names.json":   "/roles/application_adapter/connection_secrets maxItems",
		"fixtures/invalid/description-application-adapter-connection-secrets-twice.json":      "/roles/application_adapter/connection_secrets uniqueItems",
		"fixtures/invalid/description-application-adapter-connection-secrets-upper-case.json": "/roles/application_adapter/connection_secrets/0 pattern",
		"fixtures/invalid/description-source-line-feed.json":                                  "/roles/source/connect pattern",
		"fixtures/invalid/description-source-line-too-long.json":                              "/roles/source/access maxLength",
		"fixtures/invalid/description-source-command-non-ascii.json":                          "/roles/source/start pattern",
		"fixtures/invalid/description-source-program-upper-case.json":                         "/roles/source/program pattern",
		"fixtures/invalid/description-source-setup-no-help.json":                              "/roles/source/setup required help",
		"fixtures/invalid/description-source-line-separator.json":                             "/roles/source/disconnect pattern",
		"fixtures/invalid/description-source-bidi-override.json":                              "/roles/source/connect pattern",
		"fixtures/invalid/description-source-arabic-letter-mark.json":                         "/roles/source/access pattern",
		"fixtures/invalid/description-source-zero-width-space.json":                           "/roles/source/description pattern",
		"fixtures/invalid/description-source-byte-order-mark.json":                            "/roles/source/setup/help pattern",
		"fixtures/invalid/description-source-guide-steps-11.json":                             "/roles/source/guide/connect/steps maxItems",
		"fixtures/invalid/description-source-guide-steps-empty.json":                          "/roles/source/guide/connect/steps minItems",
		"fixtures/invalid/description-source-guide-no-steps.json":                             "/roles/source/guide/connect required steps",
		"fixtures/invalid/description-source-guide-line-feed.json":                            "/roles/source/guide/setup/after pattern",
		"fixtures/invalid/description-source-guide-301-characters.json":                       "/roles/source/guide/setup/steps/0 maxLength",
		"fixtures/invalid/description-source-guide-undefined-member.json":                     "/roles/source/guide/setup additionalProperties",
		"fixtures/invalid/description-source-item-noun-upper-case.json":                       "/roles/source/item_noun/one pattern",
		"fixtures/invalid/description-source-item-noun-work-item.json":                        "/roles/source/item_noun/one ",
		"fixtures/invalid/description-source-item-noun-work-items-hyphen.json":                "/roles/source/item_noun/other ",
		"fixtures/invalid/description-source-item-noun-double-space.json":                     "/roles/source/item_noun/one pattern",
		"fixtures/invalid/description-source-item-noun-leading-hyphen.json":                   "/roles/source/item_noun/one pattern",
		"fixtures/invalid/description-source-item-noun-33-characters.json":                    "/roles/source/item_noun/one maxLength",
		"fixtures/invalid/description-source-item-noun-empty.json":                            "/roles/source/item_noun/other minLength; /roles/source/item_noun/other pattern",
		"fixtures/invalid/description-source-item-noun-no-other.json":                         "/roles/source/item_noun required other",
		"fixtures/invalid/description-source-item-noun-undefined-member.json":                 "/roles/source/item_noun additionalProperties",
		"fixtures/invalid/description-source-item-noun-non-ascii.json":                        "/roles/source/item_noun/one pattern",
		"fixtures/invalid/description-source-collection-noun-upper-case.json":                 "/roles/source/collection_noun/one pattern",
		"fixtures/invalid/description-source-collection-noun-double-space.json":               "/roles/source/collection_noun/one pattern",
		"fixtures/invalid/description-source-collection-noun-leading-hyphen.json":             "/roles/source/collection_noun/one pattern",
		"fixtures/invalid/description-source-collection-noun-33-characters.json":              "/roles/source/collection_noun/one maxLength",
		"fixtures/invalid/description-source-collection-noun-empty.json":                      "/roles/source/collection_noun/other minLength; /roles/source/collection_noun/other pattern",
		"fixtures/invalid/description-source-collection-noun-no-other.json":                   "/roles/source/collection_noun required other",
		"fixtures/invalid/description-source-collection-noun-undefined-member.json":           "/roles/source/collection_noun additionalProperties",
		"fixtures/invalid/description-source-collection-noun-non-ascii.json":                  "/roles/source/collection_noun/one pattern",
		"fixtures/invalid/description-source-collection-noun-work-item.json":                  "/roles/source/collection_noun/one ",
		"fixtures/invalid/description-source-collection-noun-work-items-hyphen.json":          "/roles/source/collection_noun/other ",
		"fixtures/invalid/description-source-change-nouns-upper-case.json":                    "/roles/source/change_nouns/pull-request/one pattern",
		"fixtures/invalid/description-source-change-nouns-double-space.json":                  "/roles/source/change_nouns/pull-request/one pattern",
		"fixtures/invalid/description-source-change-nouns-leading-hyphen.json":                "/roles/source/change_nouns/pull-request/one pattern",
		"fixtures/invalid/description-source-change-nouns-33-characters.json":                 "/roles/source/change_nouns/pull-request/one maxLength",
		"fixtures/invalid/description-source-change-nouns-empty.json":                         "/roles/source/change_nouns/pull-request/other minLength; /roles/source/change_nouns/pull-request/other pattern",
		"fixtures/invalid/description-source-change-nouns-no-other.json":                      "/roles/source/change_nouns/pull-request required other",
		"fixtures/invalid/description-source-change-nouns-work-item.json":                     "/roles/source/change_nouns/pull-request/one ",
		"fixtures/invalid/description-source-change-nouns-work-items-hyphen.json":             "/roles/source/change_nouns/pull-request/other ",
		"fixtures/invalid/description-source-change-nouns-kind-upper-case.json":               "/ pattern",
		"fixtures/invalid/description-source-change-nouns-kind-65-characters.json":            "/ maxLength",
		"fixtures/invalid/description-source-change-nouns-17-kinds.json":                      "/roles/source/change_nouns maxProperties",
		"fixtures/invalid/description-source-change-nouns-no-members.json":                    "/roles/source/change_nouns minProperties",
		"fixtures/invalid/description-source-change-nouns-without-change-kinds.json":          "/roles/source dependentRequired/change_nouns",
		"fixtures/invalid/description-source-items-true.json":                                 "/roles/source/items const",
		"fixtures/invalid/description-source-items-false-with-item-noun.json":                 "/roles/source ",
		"fixtures/invalid/description-source-keys-unique-string.json":                         "/roles/source/keys_unique type",
		"fixtures/invalid/description-source-targets-false.json":                              "/roles/source/targets const",
		"fixtures/invalid/description-source-comments-false.json":                             "/roles/source/comments const",
		"fixtures/invalid/description-source-items-false-with-comments.json":                  "/roles/source ",
		"fixtures/invalid/description-source-targets-string.json":                             "/roles/source/targets const",
		"fixtures/invalid/description-source-change-kinds-empty.json":                         "/roles/source/change_kinds minItems",
		"fixtures/invalid/description-source-change-kinds-string.json":                        "/roles/source/change_kinds type",
		"fixtures/invalid/description-source-change-kinds-without-targets.json":               "/roles/source dependentRequired/change_kinds",
		"fixtures/invalid/description-source-change-kinds-duplicate.json":                     "/roles/source/change_kinds uniqueItems",
		"fixtures/invalid/description-source-change-kinds-upper-case.json":                    "/roles/source/change_kinds/0 pattern",
		"fixtures/invalid/description-source-change-kinds-65-characters.json":                 "/roles/source/change_kinds/0 maxLength",
		"fixtures/invalid/description-source-change-kinds-17-kinds.json":                      "/roles/source/change_kinds maxItems",
		"fixtures/invalid/description-source-event-kinds-33-items.json":                       "/roles/source/event_kinds maxItems",
		"fixtures/invalid/description-source-event-kinds-65-characters.json":                  "/roles/source/event_kinds/0/kind maxLength",
		"fixtures/invalid/description-source-event-kinds-empty.json":                          "/roles/source/event_kinds minItems",
		"fixtures/invalid/description-source-event-kinds-item-string.json":                    "/roles/source/event_kinds/0 type",
		"fixtures/invalid/description-source-event-kinds-label-101-characters.json":           "/roles/source/event_kinds/0/label maxLength",
		"fixtures/invalid/description-source-event-kinds-label-bidirectional-control.json":    "/roles/source/event_kinds/0/label pattern",
		"fixtures/invalid/description-source-event-kinds-label-empty.json":                    "/roles/source/event_kinds/0/label minLength; /roles/source/event_kinds/0/label pattern; /roles/source/event_kinds/0/label pattern",
		"fixtures/invalid/description-source-event-kinds-label-line-break.json":               "/roles/source/event_kinds/0/label pattern",
		"fixtures/invalid/description-source-event-kinds-label-number.json":                   "/roles/source/event_kinds/0/label type",
		"fixtures/invalid/description-source-event-kinds-label-spaces.json":                   "/roles/source/event_kinds/0/label pattern",
		"fixtures/invalid/description-source-event-kinds-string.json":                         "/roles/source/event_kinds type",
		"fixtures/invalid/description-source-event-kinds-trailing-dot.json":                   "/roles/source/event_kinds/0/kind pattern",
		"fixtures/invalid/description-source-event-kinds-upper-case.json":                     "/roles/source/event_kinds/0/kind pattern",
		"fixtures/invalid/description-source-event-kinds-without-kind.json":                   "/roles/source/event_kinds/0 required kind",
		"fixtures/invalid/description-source-event-kinds-without-label.json":                  "/roles/source/event_kinds/0 required label",
		"fixtures/invalid/description-source-applied-titles-61-characters.json":               "/roles/source/applied_titles/reply maxLength",
		"fixtures/invalid/description-source-applied-titles-without-change-kinds.json":        "/roles/source dependentRequired/applied_titles",
		"fixtures/invalid/description-source-applied-titles-empty.json":                       "/roles/source/applied_titles minProperties",
		"fixtures/invalid/description-source-applied-titles-17-kinds.json":                    "/roles/source/applied_titles maxProperties",
		"fixtures/invalid/description-source-applied-titles-kind-upper-case.json":             "/ pattern",
		"fixtures/invalid/description-source-applied-titles-kind-65-characters.json":          "/ maxLength",
		"fixtures/invalid/description-source-applied-titles-title-line-feed.json":             "/roles/source/applied_titles/reply pattern",
		"fixtures/invalid/description-source-applied-titles-title-empty.json":                 "/roles/source/applied_titles/reply minLength; /roles/source/applied_titles/reply pattern; /roles/source/applied_titles/reply pattern",
		"fixtures/invalid/description-source-applied-titles-title-spaces.json":                "/roles/source/applied_titles/reply pattern",
		"fixtures/invalid/description-source-apply-host-wildcard.json":                        "/roles/source/apply/0/hosts/0 pattern; /roles/source/apply/0/hosts/0 pattern; /roles/source/apply/0/hosts/0 pattern",
		"fixtures/invalid/description-source-apply-header-without-header.json":                "/roles/source/apply/0 required header",
		"fixtures/invalid/description-source-apply-username-with-bearer.json":                 "/roles/source/apply/0 ",
		"fixtures/invalid/description-source-apply-path-two-placeholders.json":                "/roles/source/apply/0/paths/0 pattern",
		"fixtures/invalid/description-source-apply-path-star-before-placeholder.json":         "/roles/source/apply/0/paths/0 pattern",
		"fixtures/invalid/description-source-apply-path-star-after-placeholder.json":          "/roles/source/apply/0/paths/0 pattern",
		"fixtures/invalid/description-source-apply-methods-empty.json":                        "/roles/source/apply/0/methods minItems",
		"fixtures/invalid/description-source-apply-methods-duplicate.json":                    "/roles/source/apply/0/methods uniqueItems",
		"fixtures/invalid/description-source-apply-methods-lower-case.json":                   "/roles/source/apply/0/methods/0 enum",
		"fixtures/invalid/description-source-apply-methods-unknown.json":                      "/roles/source/apply/0/methods/0 enum",
		"fixtures/invalid/description-source-apply-methods-string.json":                       "/roles/source/apply/0/methods type",
		"fixtures/invalid/description-settings-enum-1025-entries.json":                        "/settings/properties/level/enum maxItems",
		"fixtures/invalid/description-settings-properties-1025-members.json":                  "/settings/properties maxProperties",
		"fixtures/invalid/description-string-16385-characters.json":                           "/description maxLength",
		"fixtures/invalid/description-links-http.json":                                        "/links/0/template pattern",
		"fixtures/invalid/description-links-unknown-placeholder.json":                         "/links/0/template pattern",
		"fixtures/invalid/description-links-nested-placeholder.json":                          "/links/0/template pattern",
		"fixtures/invalid/description-links-template-2049-characters.json":                    "/links/0/template maxLength",
		"fixtures/invalid/description-links-empty.json":                                       "/links minItems",
		"fixtures/invalid/description-links-17-entries.json":                                  "/links maxItems",
		"fixtures/invalid/description-links-line-feed.json":                                   "/links/0/template pattern; /links/0/template ",
		"fixtures/invalid/description-links-host-placeholder-path.json":                       "/links/0/template pattern",
		"fixtures/invalid/description-links-host-placeholder-system.json":                     "/links/0/template pattern",
		"fixtures/invalid/description-links-host-placeholder-collection-path.json":            "/links/0/template pattern",
		"fixtures/invalid/description-links-no-path.json":                                     "/links/0/template pattern",
		"fixtures/invalid/description-links-port.json":                                        "/links/0/template pattern",
		"fixtures/invalid/description-links-query.json":                                       "/links/0/template pattern",
		"fixtures/invalid/description-links-fragment.json":                                    "/links/0/template pattern",
		"fixtures/invalid/description-links-host-upper-case.json":                             "/links/0/template pattern",
		"fixtures/invalid/description-links-user-information.json":                            "/links/0/template pattern",
		"fixtures/invalid/description-links-without-template.json":                            "/links/0 required template",
		"fixtures/invalid/description-links-without-system.json":                              "/links/0 required system",
		"fixtures/invalid/description-links-system-upper-case.json":                           "/links/0/system pattern",
		"fixtures/invalid/description-data-credential.json":                                   "/ const",
		"fixtures/invalid/description-data-source.json":                                       "/ const",
		"fixtures/invalid/description-data-unknown-role.json":                                 "/ const",
		"fixtures/invalid/description-data-no-role.json":                                      "/roles minProperties",
		"fixtures/invalid/description-data-secret-setting.json":                               "/settings/properties/key/writeOnly ",
		"fixtures/invalid/description-data-secret-in-all-of.json":                             "/settings/properties/url/allOf/0/writeOnly ",
		"fixtures/invalid/description-data-secret-nested.json":                                "/settings/properties/access/properties/key/writeOnly ",
		"fixtures/invalid/description-model-provider-api-undefined-member.json":               "/roles/model_provider/apis/0 additionalProperties",
		"fixtures/invalid/description-model-provider-apis-5.json":                             "/roles/model_provider/apis maxItems",
		"fixtures/invalid/description-model-provider-apis-empty.json":                         "/roles/model_provider/apis minItems",
		"fixtures/invalid/description-model-provider-account-claim-no-header.json":            "/roles/model_provider/apis/0/auth dependentRequired/account_claim",
		"fixtures/invalid/description-model-provider-account-header-no-claim.json":            "/roles/model_provider/apis/0/auth dependentRequired/account_header",
		"fixtures/invalid/description-model-provider-account-header-reserved.json":            "/roles/model_provider/apis/0/auth/account_header ",
		"fixtures/invalid/description-model-provider-account-no-oauth.json":                   "/roles/model_provider/apis/0/auth dependentRequired/account_header; /roles/model_provider/apis/0/auth dependentRequired/account_claim",
		"fixtures/invalid/description-model-provider-auth-oauth-false.json":                   "/roles/model_provider/apis/0/auth/oauth const",
		"fixtures/invalid/description-model-provider-auth-oauth-with-header.json":             "/roles/model_provider/apis/0/auth ",
		"fixtures/invalid/description-model-provider-effort-empty.json":                       "/roles/model_provider/models/0/effort minItems",
		"fixtures/invalid/description-model-provider-effort-upper-case.json":                  "/roles/model_provider/models/0/effort/1 pattern",
		"fixtures/invalid/description-model-provider-endpoint-bare-host.json":                 "/roles/model_provider/apis/0/endpoint pattern",
		"fixtures/invalid/description-model-provider-endpoint-fragment.json":                  "/roles/model_provider/apis/0/endpoint pattern",
		"fixtures/invalid/description-model-provider-endpoint-http.json":                      "/roles/model_provider/apis/0/endpoint pattern",
		"fixtures/invalid/description-model-provider-endpoint-object-without-setting.json":    "/roles/model_provider/apis/0/endpoint required setting",
		"fixtures/invalid/description-model-provider-endpoint-query.json":                     "/roles/model_provider/apis/0/endpoint pattern",
		"fixtures/invalid/description-model-provider-endpoint-setting-and-path.json":          "/roles/model_provider/apis/0/endpoint additionalProperties",
		"fixtures/invalid/description-model-provider-endpoint-user-information.json":          "/roles/model_provider/apis/0/endpoint pattern",
		"fixtures/invalid/description-model-provider-key-lifetime-days-0.json":                "/roles/model_provider/key_lifetime_days minimum",
		"fixtures/invalid/description-model-provider-key-lifetime-days-3651.json":             "/roles/model_provider/key_lifetime_days maximum",
		"fixtures/invalid/description-model-provider-key-lifetime-days-fraction.json":         "/roles/model_provider/key_lifetime_days type",
		"fixtures/invalid/description-model-provider-key-lifetime-days-string.json":           "/roles/model_provider/key_lifetime_days type",
		"fixtures/invalid/description-model-provider-key-prefixes-33-characters.json":         "/roles/model_provider/apis/0/key_prefixes/0 pattern",
		"fixtures/invalid/description-model-provider-key-prefixes-5-entries.json":             "/roles/model_provider/apis/0/key_prefixes maxItems",
		"fixtures/invalid/description-model-provider-key-prefixes-empty.json":                 "/roles/model_provider/apis/0/key_prefixes minItems",
		"fixtures/invalid/description-model-provider-key-prefixes-repeated.json":              "/roles/model_provider/apis/0/key_prefixes uniqueItems",
		"fixtures/invalid/description-model-provider-key-prefixes-space.json":                 "/roles/model_provider/apis/0/key_prefixes/0 pattern",
		"fixtures/invalid/description-model-provider-limit-windows-12-entries.json":           "/roles/model_provider/limit_windows maxItems",
		"fixtures/invalid/description-model-provider-limit-windows-65-characters.json":        "/roles/model_provider/limit_windows/0 pattern",
		"fixtures/invalid/description-model-provider-limit-windows-empty.json":                "/roles/model_provider/limit_windows minItems",
		"fixtures/invalid/description-model-provider-limit-windows-leading-digit.json":        "/roles/model_provider/limit_windows/0 pattern",
		"fixtures/invalid/description-model-provider-limit-windows-not-string.json":           "/roles/model_provider/limit_windows/0 type",
		"fixtures/invalid/description-model-provider-limit-windows-repeated.json":             "/roles/model_provider/limit_windows uniqueItems",
		"fixtures/invalid/description-model-provider-limit-windows-upper-case.json":           "/roles/model_provider/limit_windows/0 pattern",
		"fixtures/invalid/description-model-provider-model-id-space.json":                     "/roles/model_provider/models/0/id pattern",
		"fixtures/invalid/description-model-provider-model-undefined-member.json":             "/roles/model_provider/models/0 additionalProperties",
		"fixtures/invalid/description-model-provider-no-apis.json":                            "/roles/model_provider required apis",
		"fixtures/invalid/description-model-provider-oauth-device-empty.json":                 "/roles/model_provider/apis/0/oauth_device required usercode_url,poll_url,verification_url,redirect_uri",
		"fixtures/invalid/description-model-provider-oauth-device-no-usercode-url.json":       "/roles/model_provider/apis/0/oauth_device required usercode_url",
		"fixtures/invalid/description-model-provider-oauth-device-poll-url-http.json":         "/roles/model_provider/apis/0/oauth_device/poll_url pattern",
		"fixtures/invalid/description-model-provider-oauth-device-undefined-member.json":      "/roles/model_provider/apis/0/oauth_device additionalProperties",
		"fixtures/invalid/description-model-provider-oauth-device-without-oauth-refresh.json": "/roles/model_provider/apis/0 dependentRequired/oauth_device",
		"fixtures/invalid/description-model-provider-oauth-refresh-client-id-space.json":      "/roles/model_provider/apis/0/oauth_refresh/client_id pattern",
		"fixtures/invalid/description-model-provider-oauth-refresh-long-client-id.json":       "/roles/model_provider/apis/0/oauth_refresh/client_id maxLength",
		"fixtures/invalid/description-model-provider-oauth-refresh-no-client-id.json":         "/roles/model_provider/apis/0/oauth_refresh required client_id",
		"fixtures/invalid/description-model-provider-oauth-refresh-no-url.json":               "/roles/model_provider/apis/0/oauth_refresh required url",
		"fixtures/invalid/description-model-provider-oauth-refresh-scope-empty.json":          "/roles/model_provider/apis/0/oauth_refresh/scope minLength",
		"fixtures/invalid/description-model-provider-oauth-refresh-undefined-member.json":     "/roles/model_provider/apis/0/oauth_refresh additionalProperties",
		"fixtures/invalid/description-model-provider-oauth-refresh-url-http.json":             "/roles/model_provider/apis/0/oauth_refresh/url pattern",
		"fixtures/invalid/description-model-provider-oauth-refresh-without-oauth.json":        "/roles/model_provider/apis/0/auth required oauth",
		"fixtures/invalid/description-model-provider-paths-33-entries.json":                   "/roles/model_provider/apis/0/paths maxItems",
		"fixtures/invalid/description-model-provider-paths-empty.json":                        "/roles/model_provider/apis/0/paths minItems",
		"fixtures/invalid/description-model-provider-paths-no-leading-slash.json":             "/roles/model_provider/apis/0/paths/0 pattern",
		"fixtures/invalid/description-model-provider-paths-query.json":                        "/roles/model_provider/apis/0/paths/0 pattern",
		"fixtures/invalid/description-model-provider-paths-repeated.json":                     "/roles/model_provider/apis/0/paths uniqueItems",
		"fixtures/invalid/description-model-provider-paths-star-inside.json":                  "/roles/model_provider/apis/0/paths/0 pattern",
		"fixtures/invalid/description-model-provider-role-auth.json":                          "/roles/model_provider additionalProperties",
		"fixtures/invalid/description-model-provider-role-endpoint.json":                      "/roles/model_provider additionalProperties",
		"fixtures/invalid/description-model-provider-role-formats.json":                       "/roles/model_provider additionalProperties",
		"fixtures/invalid/description-model-provider-role-hosts.json":                         "/roles/model_provider additionalProperties",
		"fixtures/invalid/description-model-provider-role-key-variables.json":                 "/roles/model_provider additionalProperties",
		"fixtures/invalid/description-model-provider-runtimes-17-entries.json":                "/roles/model_provider/apis/0/runtimes maxItems",
		"fixtures/invalid/description-model-provider-runtimes-65-characters.json":             "/roles/model_provider/apis/0/runtimes/0 pattern",
		"fixtures/invalid/description-model-provider-runtimes-empty.json":                     "/roles/model_provider/apis/0/runtimes minItems",
		"fixtures/invalid/description-model-provider-runtimes-leading-digit.json":             "/roles/model_provider/apis/0/runtimes/0 pattern",
		"fixtures/invalid/description-model-provider-runtimes-repeated.json":                  "/roles/model_provider/apis/0/runtimes uniqueItems",
		"fixtures/invalid/description-model-provider-runtimes-upper-case.json":                "/roles/model_provider/apis/0/runtimes/0 pattern",
		"fixtures/invalid/description-model-provider-unknown-format.json":                     "/roles/model_provider/apis/1/format enum",
	}
	for _, f := range files(t, "fixtures/invalid") {
		doc, err := contracts.Document(f)
		if err != nil {
			t.Fatal(err)
		}
		v, ok := schema.Validate(doc).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s was accepted", f)
			continue
		}
		if got := strings.Join(leaves(v), "; "); unordered(got) != unordered(want[f]) {
			t.Errorf("%s is refused for %q, want %q", f, got, want[f])
		}
	}
}

// TestACollectionNounIsRefusedForWorkItem pins the reason of each invalid description
// whose collection_noun or change_nouns is work item or work items, which the refusal itself does not
// name: the same document is accepted once that word is project or projects.
func TestACollectionNounIsRefusedForWorkItem(t *testing.T) {
	schema, err := contracts.Compile("description.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, fix := range map[string][2]string{
		"fixtures/invalid/description-source-collection-noun-work-item.json":         {`"one": "work item"`, `"one": "project"`},
		"fixtures/invalid/description-source-collection-noun-work-items-hyphen.json": {`"other": "work-items"`, `"other": "projects"`},
		"fixtures/invalid/description-source-change-nouns-work-item.json":            {`"one": "work item"`, `"one": "pull request"`},
		"fixtures/invalid/description-source-change-nouns-work-items-hyphen.json":    {`"other": "work-items"`, `"other": "pull requests"`},
	} {
		b, err := fs.ReadFile(contracts.FS, name)
		if err != nil {
			t.Fatal(err)
		}
		fixed := bytes.Replace(b, []byte(fix[0]), []byte(fix[1]), 1)
		if bytes.Equal(fixed, b) {
			t.Errorf("%s holds no %s", name, fix[0])
		}
		for _, c := range []struct {
			b      []byte
			accept bool
		}{{b, false}, {fixed, true}} {
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(c.b))
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(doc); (err == nil) != c.accept {
				t.Errorf("%s, accepted %v, want %v: %v", name, err == nil, c.accept, err)
			}
		}
	}
}

// TestAGuideMarshalsToItsSchema pins that the guide of example-source-guide.json decodes
// into Guide and marshals back to the same document, and that a Guide with only
// Connect, one step and no Before or After marshals to a guide the schema accepts.
func TestAGuideMarshalsToItsSchema(t *testing.T) {
	schema := compile(t, "description.schema.json#/properties/roles/properties/source/properties/guide")
	var d struct {
		Roles struct {
			Source struct {
				Guide json.RawMessage `json:"guide"`
			} `json:"source"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(read(t, "fixtures/example-source-guide.json"), &d); err != nil {
		t.Fatal(err)
	}
	var g contracts.Guide
	if err := json.Unmarshal(d.Roles.Source.Guide, &g); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, d.Roles.Source.Guide); err != nil || !bytes.Equal(got, want.Bytes()) {
		t.Errorf("the guide marshals back as %s, want %s", got, want.Bytes())
	}
	small, err := json.Marshal(contracts.Guide{Connect: &contracts.GuidePart{Steps: []string{"Sign in to Example Tracker."}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range [][]byte{got, small} {
		if err := validate(schema, b); err != nil {
			t.Errorf("the schema refuses the guide %s: %v", b, err)
		}
	}
}

// unordered is leaves joined by "; ", sorted, so two refusals compare equal whatever
// the order of their leaves: leaves under different members come in no fixed order.
func unordered(joined string) string {
	l := strings.Split(joined, "; ")
	slices.Sort(l)
	return strings.Join(l, "; ")
}

// leaves are a refusal's reasons, each where, the keyword, and what a required one
// misses.
func leaves(v *jsonschema.ValidationError) []string {
	if len(v.Causes) == 0 {
		r := "/" + strings.Join(v.InstanceLocation, "/") + " " + strings.Join(v.ErrorKind.KeywordPath(), "/")
		if k, ok := v.ErrorKind.(*kind.Required); ok {
			r += " " + strings.Join(k.Missing, ",")
		}
		return []string{r}
	}
	var out []string
	for _, c := range v.Causes {
		out = append(out, leaves(c)...)
	}
	return out
}

// TestTheContractsExampleIsWhatAReaderExpands expands the declaration the contract's
// README shows and pins the definitions the README shows for it, whole: both
// integrations, their programs, settings words, arguments and hosts.
func TestTheContractsExampleIsWhatAReaderExpands(t *testing.T) {
	b, err := fs.ReadFile(contracts.FS, "README.md")
	if err != nil {
		t.Fatal(err)
	}
	contract := string(b)
	block := func(after string) string {
		t.Helper()
		_, rest, ok := strings.Cut(contract, after+"\n\n```yaml\n")
		body, _, closed := strings.Cut(rest, "```")
		if !ok || !closed {
			t.Fatalf("the contract's README has no yaml block after %q", after)
		}
		return body
	}
	declared, expanded := block("Declared:"), block("to the gateway's definitions:")
	if got := expand(t, declared); got != expanded {
		t.Errorf("the contract's README declares\n%s\nwhich expands to\n%s\nand the README shows\n%s", declared, got, expanded)
	}
	if !strings.Contains(expanded, `'{"project":"it''s \u0024X"}'`) {
		t.Errorf("the contract's example shows no $ written \\u0024 beside a doubled quote:\n%s", expanded)
	}
}

// described are the descriptions the programs of the contract's example answer, the
// contract's fixtures.
var described = map[string]string{
	"qory-github":                "fixtures/github.json",
	"/opt/acme/bin/acme-tracker": "fixtures/acme-tracker.json",
}

// expand is a declaration as the integration contract's reader expands it (§Declaring an
// integration, step 4), in the order declared: for each key under gateway.integrations,
// the credential of the same key under gateway.credentials, with the adapter
// [<program>, credential, --settings, <json>, --, "${argument}"],
// the program qory-<key> when none is declared, <json> the settings, {} when none are
// declared, as compact JSON with every $ written \u0024, in a single-quoted scalar, and
// the argument and the hosts of the description the program answers.
func expand(t *testing.T, integrations string) string {
	t.Helper()
	var doc struct {
		Gateway struct {
			Integrations yaml.Node `yaml:"integrations"`
		} `yaml:"gateway"`
	}
	if err := yaml.Unmarshal([]byte(integrations), &doc); err != nil || doc.Gateway.Integrations.Kind != yaml.MappingNode {
		t.Fatalf("%v\n%s", err, integrations)
	}
	var b strings.Builder
	b.WriteString("gateway:\n  credentials:\n")
	nodes := doc.Gateway.Integrations.Content
	for i := 0; i+1 < len(nodes); i += 2 {
		key := nodes[i].Value
		var decl struct {
			Program  string         `yaml:"program"`
			Settings map[string]any `yaml:"settings"`
		}
		if err := nodes[i+1].Decode(&decl); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if decl.Program == "" {
			decl.Program = "qory-" + key
		}
		if decl.Settings == nil {
			decl.Settings = map[string]any{}
		}
		var settings bytes.Buffer
		enc := json.NewEncoder(&settings)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(decl.Settings); err != nil {
			t.Fatal(err)
		}
		fixture, err := fs.ReadFile(contracts.FS, described[decl.Program])
		if err != nil {
			t.Fatalf("%s: no description for %s: %v", key, decl.Program, err)
		}
		var d struct {
			Roles struct {
				Credential struct {
					Argument string   `json:"argument"`
					Hosts    []string `json:"hosts"`
				} `json:"credential"`
			} `json:"roles"`
		}
		if err := json.Unmarshal(fixture, &d); err != nil {
			t.Fatal(err)
		}
		word := strings.ReplaceAll(strings.TrimSuffix(settings.String(), "\n"), "$", `\u0024`)
		fmt.Fprintf(&b, `    %s:
      adapter: [%s, credential, --settings, %s, --, "${argument}"]
      argument: %s
      hosts: [%s]
`, key, decl.Program, quote(word), quote(d.Roles.Credential.Argument), strings.Join(d.Roles.Credential.Hosts, ", "))
	}
	return b.String()
}

// quote is YAML's single-quoted scalar, in which nothing is an escape but the quote,
// doubled.
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// TestTheReaderRefusesWhatTheSchemaCannotSee pins the rules of description.schema.json
// that a reader checks on a description's raw bytes: each document under
// fixtures/refused-by-reader is accepted by the schema once parsed, since the rule is
// not expressible in one, and breaks the rule on its raw bytes; and every description
// under fixtures keeps the rules.
func TestTheReaderRefusesWhatTheSchemaCannotSee(t *testing.T) {
	want := map[string]string{
		"description-string-invalid-utf-8.json":                       "the document is not UTF-8",
		"description-string-lone-surrogate.json":                      `a string holds the \u escape \ud800 of a lone surrogate`,
		"description-member-repeated.json":                            `an object repeats the member "type"`,
		"description-source-event-kinds-same-kind.json":               `Remove event_kinds[1] of the source role: its kind "case.replied" is also that of event_kinds[0], and each kind is in one item only.`,
		"description-source-event-kinds-same-item.json":               `Remove event_kinds[1] of the source role: its kind "case.replied" is also that of event_kinds[0], and each kind is in one item only.`,
		"description-source-change-nouns-kind-not-listed.json":        `List the kind "pull-request" in change_kinds of the source role, or remove it from change_nouns: change_nouns has nouns only for kinds that change_kinds lists.`,
		"description-source-change-nouns-second-kind-not-listed.json": `List the kind "price-change" in change_kinds of the source role, or remove it from change_nouns: change_nouns has nouns only for kinds that change_kinds lists.`,
	}
	schema := compile(t, "description.schema.json")
	got := files(t, "fixtures/refused-by-reader")
	if len(got) != len(want) {
		t.Errorf("fixtures/refused-by-reader holds %d documents, and the test expects %d", len(got), len(want))
	}
	for _, f := range got {
		w, ok := want[path.Base(f)]
		if !ok {
			t.Errorf("%s: no expected reason", f)
			continue
		}
		b := read(t, f)
		if err := validate(schema, b); err != nil {
			t.Errorf("%s is refused by description.schema.json, and the rule is the reader's alone: %v", f, err)
		}
		if err := contracts.CheckDescription(b); err == nil || err.Error() != w {
			t.Errorf("%s is refused for %v, want %q", f, err, w)
		}
	}
	for _, f := range files(t, "fixtures") {
		if err := contracts.CheckDescription(read(t, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}

// TestAnAppliedTitleHasAtMost60Characters pins the upper bound of a title in
// applied_titles of the source role: a title of 60 characters is accepted, and one of 61
// is refused.
func TestAnAppliedTitleHasAtMost60Characters(t *testing.T) {
	schema := compile(t, "description.schema.json")
	for _, c := range []struct {
		length int
		ok     bool
	}{{60, true}, {61, false}} {
		var doc map[string]any
		if err := json.Unmarshal(read(t, "fixtures/example-source-change-kinds.json"), &doc); err != nil {
			t.Fatal(err)
		}
		source := doc["roles"].(map[string]any)["source"].(map[string]any)
		source["applied_titles"] = map[string]any{"reply": strings.Repeat("é", c.length)}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(schema, b); (err == nil) != c.ok {
			t.Errorf("a title of %d characters: %v, want accepted %v", c.length, err, c.ok)
		}
	}
}

// TestCheckDescriptionHoldsTheWordedLimits pins each limit that description.schema.json
// has only in words, at the limit and one past it: the raw bytes, a string's and a
// member name's bytes of UTF-8, counted in bytes and not characters, the values, and
// the levels of nesting.
func TestCheckDescriptionHoldsTheWordedLimits(t *testing.T) {
	e := "é"                       // two bytes of UTF-8
	values := func(n int) string { // the object, its member's array, and n-2 entries
		return `{"a":[` + strings.TrimSuffix(strings.Repeat("0,", n-2), ",") + `]}`
	}
	levels := func(n int) string { // the object and n-1 arrays inside it
		return `{"a":` + strings.Repeat("[", n-1) + strings.Repeat("]", n-1) + `}`
	}
	for _, tc := range []struct{ name, doc, want string }{
		{"262144 bytes", `{"a":1}` + strings.Repeat(" ", 262144-7), ""},
		{"262145 bytes", `{"a":1}` + strings.Repeat(" ", 262145-7), "the document is 262145 bytes, more than 262144 (256 KiB)"},
		{"a string of 16384 bytes", `{"a":"` + strings.Repeat(e, 8192) + `"}`, ""},
		{"a string of 16385 bytes in 8193 characters", `{"a":"` + strings.Repeat(e, 8192) + `x"}`, "a string or a member name is 16385 bytes of UTF-8, more than 16384"},
		{"a member name of 16385 bytes", `{"` + strings.Repeat(e, 8192) + `x":1}`, "a string or a member name is 16385 bytes of UTF-8, more than 16384"},
		{"4096 values", values(4096), ""},
		{"4097 values", values(4097), "the document holds more than 4096 JSON values"},
		{"64 levels", levels(64), ""},
		{"65 levels", levels(65), "the document nests arrays and objects more than 64 levels deep"},
	} {
		err := contracts.CheckDescription([]byte(tc.doc))
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestAURIIsCheckedForItsFormat pins that the compiler asserts format: the work item
// url of changes.schema.json, whose pattern accepts any path, refuses a path with an
// invalid percent-encoding for its format alone.
func TestAURIIsCheckedForItsFormat(t *testing.T) {
	schema := compile(t, "changes.schema.json#/$defs/work_item/properties/url")
	v, ok := schema.Validate("https://qory.example/work/a%zz").(*jsonschema.ValidationError)
	if !ok {
		t.Fatal("https://qory.example/work/a%zz is accepted")
	}
	if r := strings.Join(leaves(v), "; "); r != "/ format" {
		t.Errorf("https://qory.example/work/a%%zz is refused for %q, want %q", r, "/ format")
	}
}

// TestAURLHostTakesThePercentEncodingsItsTextNames pins the host rule of the url of
// definitions.schema.json: a host accepts the percent-encodings %80 to %FF in either
// case, and %25, and its format refuses any other percent-encoding, such as %41 or
// %7F, and characters after an IPv6 address's closing bracket that are not a port.
func TestAURLHostTakesThePercentEncodingsItsTextNames(t *testing.T) {
	schema := compile(t, "definitions.schema.json#/$defs/url")
	for _, url := range []string{
		"https://ex%c3%a9mple.com/",
		"https://ex%C3%A9mple.com/",
		"https://ex%80mple.com/",
		"https://ex%FFmple.com/",
		"https://ex%25mple.com/",
		"https://[::1]:8080/x",
	} {
		if err := schema.Validate(url); err != nil {
			t.Errorf("%s is refused: %v", url, err)
		}
	}
	for _, url := range []string{
		"https://ex%41mple.com/",
		"https://ex%7Fmple.com/",
		"https://ex%00mple.com/",
		"https://ex%2fmple.com/",
		"https://[::1]ab/x",
	} {
		v, ok := schema.Validate(url).(*jsonschema.ValidationError)
		if !ok {
			t.Errorf("%s is accepted", url)
			continue
		}
		if r := strings.Join(leaves(v), "; "); r != "/ format" {
			t.Errorf("%s is refused for %q, want %q", url, r, "/ format")
		}
	}
}

// TestTheURLPatternFollowsItsText pins the pattern of the url of definitions.schema.json
// alone, without the format keyword: a host takes %25 and %80 to %FF in either
// case and no other percent-encoding, and only the end, a colon, a slash, a question
// mark or a number sign follows the closing bracket of an IPv6 host. A percent-encoding
// in the path, the query and the fragment is unchanged.
func TestTheURLPatternFollowsItsText(t *testing.T) {
	pattern, ok := node(t, "definitions.schema.json", "/$defs/url")["pattern"].(string)
	if !ok {
		t.Fatal("definitions.schema.json: the url has no pattern")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{
		"https://ex%C3%A9mple.com/",
		"https://ex%c3%a9mple.com/",
		"https://ex%80mple.com/",
		"https://ex%FFmple.com/",
		"https://ex%25mple.com/",
		"https://example.com/a%41b?q=%41#f%41",
		"https://[::1]",
		"https://[::1]:",
		"https://example.com:/x",
		"https://ex%a5mple.com/",
		"https://[::1]:443",
		"https://[::1]/path",
		"https://[::1]?q",
		"https://[::1]#f",
		"https://[2001:db8::1]:8443/a",
	} {
		if !re.MatchString(url) {
			t.Errorf("the pattern refuses %s", url)
		}
	}
	for _, url := range []string{
		"https://ex%41mple.com/",
		"https://ex%7Fmple.com/",
		"https://ex%00mple.com/",
		"https://ex%2fmple.com/",
		"https://ex%7fmple.com/",
		"https://ex%2mple.com/",
		"https://ex%8mple.com/",
		"https://ex%mple.com/",
		"https://[::1]ab/x",
		"https://[::1].5/x",
		"https://[::1]5",
		"https://[::1]%41",
	} {
		if re.MatchString(url) {
			t.Errorf("the pattern accepts %s", url)
		}
	}
}
