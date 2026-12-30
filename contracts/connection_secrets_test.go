package contracts_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/qoryai/forager/accesskey"
	"github.com/qoryai/integrations/contracts"
)

// TestTheSealedKeysOfAConnectionOpen pins the known answer of
// fixtures/adapter/signed/connection-secrets.json: the Go builders write its info and aad,
// and the upload and the delivery open to its plaintext. Neither opens for another
// connection, in the other direction, or with the info or the aad of the adapter's
// secrets, and the adapter's secrets do not open with those of a connection.
func TestTheSealedKeysOfAConnectionOpen(t *testing.T) {
	access, id, _, server := fixtureKeys(t)
	var kat struct {
		AdapterID    string `json:"adapter_id"`
		AccessKeyID  string `json:"access_key_id"`
		ConnectionID string `json:"connection_id"`
		ServerKey    string `json:"server_key"`
		Plaintext    string `json:"plaintext"`
		UploadInfo   string `json:"upload_info"`
		DeliveryInfo string `json:"delivery_info"`
		AAD          string `json:"aad"`
	}
	var upload contracts.ConnectionSecrets
	var delivery contracts.ConnectionSecretsAnswer
	var adapterUpload contracts.AdapterSecrets
	var adapterDelivery contracts.AdapterSecretsAnswer
	for name, v := range map[string]any{
		"signed/connection-secrets.json":          &kat,
		"connection-secrets/upload.json":          &upload,
		"connection-secrets-answer/delivery.json": &delivery,
		"adapter-secrets/upload.json":             &adapterUpload,
		"adapter-secrets-answer/delivery.json":    &adapterDelivery,
	} {
		if err := json.Unmarshal(read(t, "fixtures/adapter/"+name), v); err != nil {
			t.Fatal(err)
		}
	}
	if kat.AccessKeyID != id || kat.ServerKey != server.PublicKey().String() ||
		upload.Sealed.ServerKey != kat.ServerKey || delivery.Sealed.AccessKeyID != id {
		t.Fatalf("the fixtures are not for the keys of keys.json: %+v", kat)
	}
	uploadInfo := contracts.ConnectionSecretsUploadInfo(kat.ServerKey)
	deliveryInfo := contracts.ConnectionSecretsInfo(kat.AccessKeyID)
	aad := contracts.ConnectionSecretsAAD(kat.AdapterID, kat.AccessKeyID, kat.ConnectionID)
	for name, c := range map[string]struct {
		got  []byte
		want string
	}{"upload_info": {uploadInfo, kat.UploadInfo}, "delivery_info": {deliveryInfo, kat.DeliveryInfo}, "aad": {aad, kat.AAD}} {
		if hex.EncodeToString(c.got) != c.want {
			t.Errorf("connection-secrets.json: %s is %s, and the Go builder writes %x", name, c.want, c.got)
		}
	}
	openUpload := func(s contracts.SealedToServer, info, aad []byte) ([]byte, error) {
		return openSealed(t, server, s.Enc, s.CT, info, aad)
	}
	openDelivery := func(s contracts.SealedToAccessKey, info, aad []byte) ([]byte, error) {
		return openSealed(t, access, s.Enc, s.CT, info, aad)
	}
	if u, err := openUpload(upload.Sealed, uploadInfo, aad); err != nil || string(u) != kat.Plaintext {
		t.Errorf("the upload does not open with the server key to the plaintext: %q, %v", u, err)
	}
	if d, err := openDelivery(delivery.Sealed, deliveryInfo, aad); err != nil || string(d) != kat.Plaintext {
		t.Errorf("the delivery does not open with the access key to the plaintext: %q, %v", d, err)
	}
	if err := validate(compile(t, "adapter-secrets-plaintext.schema.json"), []byte(kat.Plaintext)); err != nil {
		t.Errorf("the plaintext: %v", err)
	}

	another := contracts.ConnectionSecretsAAD(kat.AdapterID, kat.AccessKeyID, "ac_f1xt0re000000001")
	adapterAAD := contracts.SecretsAAD(kat.AdapterID, kat.AccessKeyID)
	adapterUploadInfo, adapterDeliveryInfo := contracts.SecretsUploadInfo(kat.ServerKey), contracts.SecretsInfo(kat.AccessKeyID)
	for what, err := range map[string]error{
		"the upload for another connection":                     second(openUpload(upload.Sealed, uploadInfo, another)),
		"the delivery for another connection":                   second(openDelivery(delivery.Sealed, deliveryInfo, another)),
		"the upload as a delivery":                              second(openUpload(upload.Sealed, deliveryInfo, aad)),
		"the delivery as an upload":                             second(openDelivery(delivery.Sealed, uploadInfo, aad)),
		"the upload as the adapter's secrets":                   second(openUpload(upload.Sealed, adapterUploadInfo, adapterAAD)),
		"the upload with the info of the adapter's secrets":     second(openUpload(upload.Sealed, adapterUploadInfo, aad)),
		"the upload with the aad of the adapter's secrets":      second(openUpload(upload.Sealed, uploadInfo, adapterAAD)),
		"the delivery as the adapter's secrets":                 second(openDelivery(delivery.Sealed, adapterDeliveryInfo, adapterAAD)),
		"the delivery with the info of the adapter's secrets":   second(openDelivery(delivery.Sealed, adapterDeliveryInfo, aad)),
		"the upload of the adapter's secrets as a connection's": second(openUpload(adapterUpload.Sealed, uploadInfo, aad)),
		"the adapter's secrets as a connection's":               second(openDelivery(adapterDelivery.Sealed, deliveryInfo, aad)),
	} {
		if err == nil {
			t.Errorf("%s opens", what)
		}
	}
}

// TestTheSignedKeysOfAConnectionVerify pins the signed read of the keys of a connection:
// the GET verifies under the fixture access key, and not with the path of another
// connection, and its 200 verifies under the fixture server key, with
// connection-secrets-answer/delivery.json, compact, as its body.
func TestTheSignedKeysOfAConnectionVerify(t *testing.T) {
	access, id, instance, server := fixtureKeys(t)
	get, s := request(t, "fixtures/adapter/signed/get-connection-secrets.json")
	sig := s.Headers[accesskey.HeaderSignature]
	if get.Method != "GET" || get.Target != "/v1/connections/ac_f1xt0re000000000/secrets" ||
		get.AccessKeyID != id || get.InstanceID != instance || get.Body != nil {
		t.Errorf("get-connection-secrets.json is not a GET of the keys of a connection as the fixture key: %+v", s)
	}
	if !access.PublicKey().VerifyRequest(get, sig) {
		t.Error("get-connection-secrets.json: the signature does not verify")
	}
	another := get
	another.Target = "/v1/connections/ac_f1xt0re000000001/secrets"
	if access.PublicKey().VerifyRequest(another, sig) {
		t.Error("get-connection-secrets.json verifies with the path of another connection")
	}
	var doc struct {
		Status  int               `json:"status"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	}
	if err := json.Unmarshal(read(t, "fixtures/adapter/signed/answer-connection-secrets.json"), &doc); err != nil {
		t.Fatal(err)
	}
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	a := accesskey.Answer{Status: doc.Status, RequestSignature: sig, Body: []byte(doc.Body)}
	if doc.Status != 200 || !pin.VerifyAnswer(a, doc.Headers[accesskey.HeaderSignature]) {
		t.Error("answer-connection-secrets.json: the signature does not verify as a 200 to get-connection-secrets.json")
	}
	var want bytes.Buffer
	if err := json.Compact(&want, read(t, "fixtures/adapter/connection-secrets-answer/delivery.json")); err != nil || want.String() != doc.Body {
		t.Error("answer-connection-secrets.json: the body is not connection-secrets-answer/delivery.json")
	}
}

// TestAnApplicationAdapterMayLeaveOutItsOptionalMembers pins the members of the role
// application_adapter: setup, guide, secrets and connection_secrets are optional, and each
// other one is required.
func TestAnApplicationAdapterMayLeaveOutItsOptionalMembers(t *testing.T) {
	schema := compileClosed(t, "description.schema.json")
	b := read(t, "fixtures/example-application-adapter.json")
	for _, c := range []struct {
		members  []string
		accepted bool
	}{
		{nil, true},
		{[]string{"setup"}, true},
		{[]string{"guide"}, true},
		{[]string{"secrets"}, true},
		{[]string{"connection_secrets"}, true},
		{[]string{"secrets", "connection_secrets"}, true},
		{[]string{"description"}, false},
		{[]string{"program"}, false},
		{[]string{"start"}, false},
		{[]string{"connect"}, false},
		{[]string{"disconnect"}, false},
	} {
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		role := doc["roles"].(map[string]any)["application_adapter"].(map[string]any)
		for _, m := range c.members {
			delete(role, m)
		}
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := validate(schema, out); (err == nil) != c.accepted {
			t.Errorf("the role without %q: %v, want accepted %v", c.members, err, c.accepted)
		}
	}
}

// TestAConnectPassFitsTheLongestOrganisationName pins that a connect pass whose
// organisation_name has 120 characters of four bytes, written as UTF-8, stays within
// ConnectPassMaxLength and verifies to that name, and that the same name written as \u
// escapes does not fit.
func TestAConnectPassFitsTheLongestOrganisationName(t *testing.T) {
	_, _, _, server := fixtureKeys(t)
	name := strings.Repeat("\U0001F41D", 120)
	payload, err := json.Marshal(contracts.ConnectPass{Version: contracts.Version, AdapterID: "na_f1xt0re000000000",
		ConnectionID: "ac_f1xt0re000000000", Nonce: "AAECAwQFBgcICQoLDA0ODw", ExpiresAt: "2026-10-15T12:15:00Z", OrganisationName: name})
	if err != nil {
		t.Fatal(err)
	}
	pass := func(payload []byte) string {
		sig := server.Sign(append([]byte(contracts.ConnectDomain+"\n"), payload...))
		return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
	}
	pin := accesskey.Pin{{Alg: "ed25519", PublicKey: server.PublicKey().String()}}
	got, ok := verifyConnectPass(t, pass(payload), pin)
	if !ok {
		t.Fatalf("a connect pass of %d characters is refused, and the most is %d", len(pass(payload)), contracts.ConnectPassMaxLength)
	}
	var p contracts.ConnectPass
	if err := json.Unmarshal(got, &p); err != nil || p.OrganisationName != name {
		t.Errorf("the connect pass has the organisation_name %q, %v", p.OrganisationName, err)
	}
	var escaped strings.Builder
	for _, u := range utf16.Encode([]rune(name)) {
		escaped.WriteString("\\u" + strconv.FormatUint(uint64(u), 16))
	}
	if n := len(pass(bytes.Replace(payload, []byte(name), []byte(escaped.String()), 1))); n <= contracts.ConnectPassMaxLength {
		t.Errorf("a connect pass with the name written as escapes has %d characters, and fits", n)
	}
}
