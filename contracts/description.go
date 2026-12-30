package contracts

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/qoryai/forager/policy"
	"github.com/qoryai/integrations/internal/rawjson"
)

// The limits of a description that description.schema.json has only in words, since a
// schema cannot express them.
const (
	// DescriptionMaxBytes is the most bytes a description's raw document takes, 256 KiB.
	DescriptionMaxBytes = 262144
	// DescriptionMaxStringBytes is the most bytes of UTF-8 in a string of a
	// description, a member name included.
	DescriptionMaxStringBytes = 16384
	// DescriptionMaxValues is the most JSON values a description contains in all: the
	// document itself, each array entry and each member's value count one each, and
	// member names none.
	DescriptionMaxValues = 4096
	// DescriptionMaxDepth is the most levels arrays and objects nest in a description,
	// the top-level object being level 1.
	DescriptionMaxDepth = 64
)

// Guide is the guide of a description's source role, roles.source.guide in
// description.schema.json, and of its application_adapter role: short step-by-step help for the set-up step, Setup, and for
// the connect step, Connect, each nil when absent. Qory Apiary shows each value verbatim
// as plain text, never as Markdown or HTML. For each part, it shows Before, then a first
// step that Qory Apiary writes, then the adapter's Steps, numbered after that first step,
// then After. The adapter's steps describe only the adapter's system.
type Guide struct {
	Setup   *GuidePart `json:"setup,omitempty,case:strict"`
	Connect *GuidePart `json:"connect,omitempty,case:strict"`
}

// GuidePart is the help for one step of a [Guide]: Before, a line shown above the
// steps, and After, a line shown below them, each empty when absent; and Steps, 1 to 10
// lines in the order a person takes them. Each value is a prose line of
// description.schema.json, $defs.line: 1 to 300 characters on one line.
type GuidePart struct {
	Before string   `json:"before,omitempty,case:strict"`
	Steps  []string `json:"steps,case:strict"`
	After  string   `json:"after,omitempty,case:strict"`
}

// CheckDescription reports the first rule of description.schema.json that a
// description's raw bytes break and that no schema can express: the bytes are at most
// [DescriptionMaxBytes] and are UTF-8; no string contains a \u escape of a lone
// surrogate; no object repeats a member, at any depth; no string, a member name
// included, has more than [DescriptionMaxStringBytes] bytes of UTF-8; the document
// contains at most [DescriptionMaxValues] JSON values; and it nests arrays and objects
// at most [DescriptionMaxDepth] levels deep. It checks b before any decoder reads it
// leniently, and leaves the schema's rules to the schema, with one exception: it also
// refuses an oauth_device that the schema refuses too, one without oauth_refresh and
// one with a URL that does not start with https://, so that the message starts with the
// fix and not with a schema path ([checkOAuthDevice]). It also refuses a description
// whose source role has the same kind in two items of event_kinds, which no schema can
// count ([checkEventKinds]), and one whose change_nouns has a key that change_kinds does
// not list, which no schema can compare ([checkChangeNouns]).
func CheckDescription(b []byte) error {
	if len(b) > DescriptionMaxBytes {
		return fmt.Errorf("the document is %d bytes, more than %d (256 KiB)", len(b), DescriptionMaxBytes)
	}
	if err := rawjson.Text(b); err != nil {
		return err
	}
	if err := rawjson.Check(b, rawjson.Rules{
		MaxStringBytes: DescriptionMaxStringBytes,
		MaxValues:      DescriptionMaxValues,
		MaxDepth:       DescriptionMaxDepth,
	}); err != nil {
		return err
	}
	var doc any
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	if err := checkOAuthDevice(doc); err != nil {
		return err
	}
	if err := checkEventKinds(doc); err != nil {
		return err
	}
	return checkChangeNouns(doc)
}

// checkChangeNouns refuses the first key of change_nouns of the source role, in the order
// of the keys, that change_kinds does not list, as the schema cannot compare the keys of
// one member with the entries of another. A source role without change_nouns, and one
// whose change_kinds is not a list, are left to the schema, which refuses change_nouns
// without change_kinds. doc is any decoded description: a value of another shape is left
// to the schema.
func checkChangeNouns(doc any) error {
	d, _ := doc.(map[string]any)
	roles, _ := d["roles"].(map[string]any)
	role, _ := roles["source"].(map[string]any)
	nouns, _ := role["change_nouns"].(map[string]any)
	kinds, ok := role["change_kinds"].([]any)
	if !ok {
		return nil
	}
	for _, kind := range slices.Sorted(maps.Keys(nouns)) {
		if !slices.Contains(kinds, any(kind)) {
			return fmt.Errorf("List the kind %q in change_kinds of the source role, or remove it from change_nouns: change_nouns has nouns only for kinds that change_kinds lists.", kind)
		}
	}
	return nil
}

// checkEventKinds refuses the first item of event_kinds of the source role whose kind an
// earlier item has, as the schema cannot count it. An item whose kind is missing or not a string is
// left to the schema. doc is any decoded description: a value of another shape is left
// to the schema.
func checkEventKinds(doc any) error {
	d, _ := doc.(map[string]any)
	roles, _ := d["roles"].(map[string]any)
	role, _ := roles["source"].(map[string]any)
	items, _ := role["event_kinds"].([]any)
	first := map[string]int{}
	for i, v := range items {
		item, _ := v.(map[string]any)
		kind, ok := item["kind"].(string)
		if !ok {
			continue
		}
		if j, ok := first[kind]; ok {
			return fmt.Errorf("Remove event_kinds[%d] of the source role: its kind %q is also that of event_kinds[%d], and each kind is in one item only.", i, kind, j)
		}
		first[kind] = i
	}
	return nil
}

// oauthDeviceURLs are the four URL members of oauth_device, in the order that
// checkOAuthDevice reads them.
var oauthDeviceURLs = []string{"usercode_url", "poll_url", "verification_url", "redirect_uri"}

// checkOAuthDevice refuses, in the first API that breaks either rule, an oauth_device
// without an oauth_refresh, and an oauth_device URL string that does not start with
// https://, in lower case as the schema's pattern has it: http://, HTTPS://, ftp://,
// //host/path, a bare host, a relative path and "". The schema refuses both too
// ("dependentRequired" and "pattern"), but its message contains a schema keyword; this
// one starts with the fix. A member that is missing
// or not a string, and any other rule of the URL, is left to the schema and to
// CheckModelProvider. doc is any decoded description: a value of another shape is left
// to the schema.
func checkOAuthDevice(doc any) error {
	d, _ := doc.(map[string]any)
	roles, _ := d["roles"].(map[string]any)
	role, _ := roles["model_provider"].(map[string]any)
	apis, _ := role["apis"].([]any)
	for i, a := range apis {
		api, _ := a.(map[string]any)
		device, ok := api["oauth_device"].(map[string]any)
		if !ok {
			continue
		}
		if _, ok := api["oauth_refresh"]; !ok {
			return fmt.Errorf("Add oauth_refresh to model_provider apis[%d]: oauth_device takes its client_id and url from it.", i)
		}
		for _, member := range oauthDeviceURLs {
			if u, ok := device[member].(string); ok && !strings.HasPrefix(u, "https://") {
				return fmt.Errorf("Change the oauth_device %s %q of model_provider apis[%d] to an https URL.", member, u, i)
			}
		}
	}
	return nil
}

// CheckModelProvider reports the first rule of the model_provider role of
// description.schema.json that a description breaks and that the schema does not
// express: no two entries of apis have the same format; an API endpoint that is a URL,
// the url of each oauth_refresh, and each of the four urls of each oauth_device, each
// have a host and port as [urlHost] reads them;
// each entry of an API's paths is a path that Forager's policy.ValidPath accepts and
// that policy.UnclearPath does not report, since the gateway denies a request path
// with such a part before it reads any credential's paths, so the entry would match
// nothing; an API endpoint that is a setting is the name of a property of settings
// whose type is string and that is not marked writeOnly; and no two entries of models
// have the same id. doc is the description as a schema validates it, after the schema
// accepts it. A description with no model_provider role keeps every rule.
func CheckModelProvider(doc any) error {
	d, _ := doc.(map[string]any)
	roles, _ := d["roles"].(map[string]any)
	role, ok := roles["model_provider"].(map[string]any)
	if !ok {
		return nil
	}
	apis, _ := role["apis"].([]any)
	formats := map[string]int{}
	for i, a := range apis {
		api, _ := a.(map[string]any)
		format, _ := api["format"].(string)
		if j, ok := formats[format]; ok {
			return fmt.Errorf("the model_provider apis %d and %d have the same format %q; no two APIs of a provider have the same format", j, i, format)
		}
		formats[format] = i
	}
	for i, a := range apis {
		api, _ := a.(map[string]any)
		if endpoint, ok := api["endpoint"].(string); ok {
			if _, err := endpointHost(endpoint, i); err != nil {
				return err
			}
		}
		refresh, _ := api["oauth_refresh"].(map[string]any)
		if u, ok := refresh["url"].(string); ok {
			if _, err := urlHost(u); err != nil {
				return fmt.Errorf("change the oauth_refresh url %q of model_provider apis[%d]: Qory Apiary cannot read its host or port: %w", u, i, err)
			}
		}
		device, _ := api["oauth_device"].(map[string]any)
		for _, member := range oauthDeviceURLs {
			if u, ok := device[member].(string); ok {
				if _, err := urlHost(u); err != nil {
					return fmt.Errorf("change the oauth_device %s %q of model_provider apis[%d]: Qory Apiary cannot read its host or port: %w", member, u, i, err)
				}
			}
		}
		paths, _ := api["paths"].([]any)
		for j, p := range paths {
			path, _ := p.(string)
			if !policy.ValidPath(path) {
				return fmt.Errorf("change the path %q of model_provider apis[%d] paths[%d]: a path has no *, ? or # except a final *, no space character, and a { or } only in a segment written exactly {}, as the gateway reads it", path, i, j)
			}
			if policy.UnclearPath(path) {
				return fmt.Errorf("change the path %q of model_provider apis[%d] paths[%d]: it has an empty, \".\" or \"..\" segment, a backslash, an encoded slash, backslash, dot or percent sign, or a control character, which the gateway denies in a request path, so the path matches no request", path, i, j)
			}
		}
	}
	settings, _ := d["settings"].(map[string]any)
	props, _ := settings["properties"].(map[string]any)
	for i, a := range apis {
		api, _ := a.(map[string]any)
		endpoint, ok := api["endpoint"].(map[string]any)
		if !ok {
			continue
		}
		name, _ := endpoint["setting"].(string)
		p, ok := props[name].(map[string]any)
		switch {
		case !ok:
			return fmt.Errorf("the endpoint of model_provider apis[%d] is the setting %q, and settings has no property %q", i, name, name)
		case p["type"] != "string":
			return fmt.Errorf("the endpoint of model_provider apis[%d] is the setting %q, whose type is not string", i, name)
		case p["writeOnly"] == true:
			return fmt.Errorf("the endpoint of model_provider apis[%d] is the setting %q, which is marked writeOnly; an endpoint setting is never a secret", i, name)
		}
	}
	models, _ := role["models"].([]any)
	first := map[string]int{}
	for i, m := range models {
		entry, _ := m.(map[string]any)
		id, _ := entry["id"].(string)
		if j, ok := first[id]; ok {
			return fmt.Errorf("the model_provider models %d and %d have the same id %q; no two models have the same id", j, i, id)
		}
		first[id] = i
	}
	return nil
}

// CheckEgressHosts reports the first rule of egress_hosts of description.schema.json
// that a description breaks and that the schema does not express: the setting of each
// setting entry is a property of settings whose type is string and that is not marked
// writeOnly; each host in roles.credential.hosts, each host of the items of
// roles.source.apply, and the host of each roles.model_provider.apis endpoint that is a
// URL, has an equal entry; and an API endpoint that is a setting has an entry with the
// same setting. doc is the description as a schema validates it, after the schema
// accepts it. A description with no credential hosts, no source apply items and no
// model_provider APIs keeps every rule without egress_hosts.
func CheckEgressHosts(doc any) error {
	d, _ := doc.(map[string]any)
	entries, _ := d["egress_hosts"].([]any)
	settings, _ := d["settings"].(map[string]any)
	props, _ := settings["properties"].(map[string]any)
	var hosts []string
	fromSetting := map[string]bool{}
	for _, e := range entries {
		switch e := e.(type) {
		case string:
			hosts = append(hosts, e)
		case map[string]any:
			name, _ := e["setting"].(string)
			p, ok := props[name].(map[string]any)
			switch {
			case !ok:
				return fmt.Errorf("the setting %q of an egress_hosts entry is not a property of settings", name)
			case p["type"] != "string":
				return fmt.Errorf("the setting %q of an egress_hosts entry is not of type string", name)
			case p["writeOnly"] == true:
				return fmt.Errorf("the setting %q of an egress_hosts entry is marked writeOnly; the setting of an egress_hosts entry is never a secret", name)
			}
			fromSetting[name] = true
		}
	}
	roles, _ := d["roles"].(map[string]any)
	credential, _ := roles["credential"].(map[string]any)
	listed, _ := credential["hosts"].([]any)
	for _, h := range listed {
		host, _ := h.(string)
		if !slices.Contains(hosts, host) {
			return fmt.Errorf("add %q to egress_hosts: the credential host %q has no equal entry there, and each host in a role's hosts needs one", host, host)
		}
	}
	source, _ := roles["source"].(map[string]any)
	apply, _ := source["apply"].([]any)
	for i, a := range apply {
		item, _ := a.(map[string]any)
		itemHosts, _ := item["hosts"].([]any)
		for _, h := range itemHosts {
			host, _ := h.(string)
			if !slices.Contains(hosts, host) {
				return fmt.Errorf("add %q to egress_hosts: the host %q of source apply[%d] has no equal entry there, and each host of an apply item needs one", host, host, i)
			}
		}
	}
	provider, _ := roles["model_provider"].(map[string]any)
	apis, _ := provider["apis"].([]any)
	for i, a := range apis {
		api, _ := a.(map[string]any)
		switch endpoint := api["endpoint"].(type) {
		case string:
			host, err := endpointHost(endpoint, i)
			if err != nil {
				return err
			}
			if !slices.Contains(hosts, host) {
				return fmt.Errorf("add %q to egress_hosts: the host %q of the endpoint of model_provider apis[%d] has no equal entry there, and each API endpoint host needs one", host, host, i)
			}
		case map[string]any:
			name, _ := endpoint["setting"].(string)
			if !fromSetting[name] {
				return fmt.Errorf(`the endpoint of model_provider apis[%d] is the setting %q, and egress_hosts has no entry {"setting": %q}; an API endpoint that is a setting has an egress_hosts entry with the same setting`, i, name, name)
			}
		}
	}
	return nil
}

// exactHost matches $defs/host of description.schema.json: lower-case labels joined by
// dots, each 1 to 63 letters, digits and hyphens that starts and ends with a letter or a
// digit.
var exactHost = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)*[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// numberLabel is a last label that makes a host a number, as the WHATWG URL Standard
// tests it: all digits, or 0x followed by hex digits or none.
var numberLabel = regexp.MustCompile(`(^|\.)([0-9]+|0x[0-9a-f]*)$`)

// endpointHost returns the host of endpoint, the URL endpoint of model_provider
// apis[i], as [urlHost] reads it, or an error that shows why. These hosts are a
// subset of the hosts Forager's policy.EndpointHost reads, so a gateway reads the host
// of every endpoint this accepts.
func endpointHost(endpoint string, i int) (string, error) {
	host, err := urlHost(endpoint)
	if err != nil {
		return "", fmt.Errorf("the endpoint %q of model_provider apis[%d] has no host a gateway can read: %w", endpoint, i, err)
	}
	return host, nil
}

// urlHost returns the host of raw, a URL as $defs/endpoint of description.schema.json
// defines it, or an error that shows why. The host is in exactHost's form, and a host
// whose last label is a number is a canonical IPv4 address, four decimal parts from 0
// to 255 with no leading zero; a port, when one is written, is from 1 to 65535.
func urlHost(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	host := u.Hostname()
	if !exactHost.MatchString(host) {
		return "", fmt.Errorf("the host %q is not labels joined by dots, each 1 to 63 lower-case letters, digits and hyphens that starts and ends with a letter or a digit", host)
	}
	if numberLabel.MatchString(host) {
		if a, err := netip.ParseAddr(host); err != nil || !a.Is4() {
			return "", fmt.Errorf("the host %q ends in a number and is not an IPv4 address of four decimal parts from 0 to 255, each with no leading zero", host)
		}
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", fmt.Errorf("the port %q is not a number from 1 to 65535", port)
		}
	}
	return host, nil
}
