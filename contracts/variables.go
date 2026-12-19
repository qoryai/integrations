package contracts

import "encoding/json"

// VariablesQueryScope is the query parameter of GET /v1/variables, of the set, POST
// /v1/variables/<name>, and of the unset, POST /v1/variables/<name>/unset: the scope,
// required and given once, as diagnostics/v1 variables.schema.json describes it. The
// number of slashes sets the level: example-org is an organisation, example-org/example
// a workspace, and example-org/example/tg_0123456789abcdef a target, by the id that Qory
// Apiary gives the target and shows in the address of its page. A scope that is missing,
// given twice or outside its form is refused with 400 and a [VariableRefusal] whose
// Error is [VariableInvalidRequest] and whose Parameter is scope.
const VariablesQueryScope = "scope"

// The values of [VariableEntry] Scope: the scope that sets the value in force.
const (
	VariableScopeOrganisation = "organisation"
	VariableScopeWorkspace    = "workspace"
	VariableScopeTarget       = "target"
)

// The codes of a [VariableRefusal] that have a Go constant.
const (
	// VariableInvalidRequest is the Error, with status 400, for a query parameter that is
	// not scope or a scope outside its rule, with Parameter, and for a <name> outside its
	// rule or a body that breaks its schema, without Parameter.
	VariableInvalidRequest = "invalid_request"
	// VariableNotSaved is the Error, with status 422, for a set or an unset that Qory
	// Apiary does not save, with Field and Message.
	VariableNotSaved = "not_saved"
	// VariableInUse is the Error, with status 409, for an unset of a secret that is in
	// use.
	VariableInUse = "in_use"
)

// VariableList is the body of the 200 answer to GET /v1/variables, diagnostics/v1
// variables.schema.json: the variables and secrets in force at one scope, each name once,
// ordered by name compared without case. The request is signed with a diagnostics key.
// A nil Variables is written as the empty list.
type VariableList struct {
	Variables []VariableEntry `json:"variables,case:strict"`
}

// MarshalJSON writes l, with a nil Variables as the empty list, which the schema
// accepts, in place of null, which fails the schema.
func (l VariableList) MarshalJSON() ([]byte, error) {
	type plain VariableList
	if l.Variables == nil {
		l.Variables = []VariableEntry{}
	}
	return json.Marshal(plain(l))
}

// VariableEntry is one variable or secret of a [VariableList]. Scope is the scope that
// sets the value in force, one of [VariableScopeOrganisation], [VariableScopeWorkspace]
// and [VariableScopeTarget]; a scope above the requested one means that the name is
// inherited. Locked is true when Scope locks the name against the scopes below it.
// Value is non-nil exactly when Secret is false; a variable's value may be empty.
type VariableEntry struct {
	Name   string  `json:"name,case:strict"`
	Scope  string  `json:"scope,case:strict"`
	Secret bool    `json:"secret,case:strict"`
	Locked bool    `json:"locked,case:strict"`
	Value  *string `json:"value,omitempty,case:strict"`
}

// VariableSet is the body of the set, the signed POST /v1/variables/<name>?scope=<scope>,
// diagnostics/v1 variable-set.schema.json, signed with a member key. It sets the name at
// the scope, as a secret when Secret is true and as a variable otherwise. Success is a
// signed 204 with no body.
type VariableSet struct {
	Version int    `json:"version,case:strict"`
	Time    string `json:"time,case:strict"`
	Secret  bool   `json:"secret,case:strict"`
	Value   string `json:"value,case:strict"`
}

// VariableUnset is the body of the unset, the signed POST
// /v1/variables/<name>/unset?scope=<scope>, diagnostics/v1 variable-unset.schema.json,
// signed with a member key. It removes the variable or secret that the scope sets with
// that name. Success is a signed 204 with no body.
type VariableUnset struct {
	Version int    `json:"version,case:strict"`
	Time    string `json:"time,case:strict"`
}

// VariableRefusal is the body of a refusal of GET /v1/variables, of the set and of the
// unset, diagnostics/v1 variables-refusal.schema.json. Parameter is non-nil only when
// Error is [VariableInvalidRequest] for a query parameter. Field and Message are set
// exactly when Error is [VariableNotSaved]: Field is name or value, and Message is
// Qory Apiary's sentence for that field, untrusted text to show as data.
type VariableRefusal struct {
	Error     string  `json:"error,case:strict"`
	Parameter *string `json:"parameter,omitempty,case:strict"`
	Field     string  `json:"field,omitempty,case:strict"`
	Message   string  `json:"message,omitempty,case:strict"`
}
