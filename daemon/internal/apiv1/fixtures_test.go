package apiv1

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

const protoDir = "../../../proto/satsuma/v1"

// registry maps the schema type names used in fixtures/index.json to Go types.
var registry = map[string]func() any{
	"Settings":             func() any { return new(Settings) },
	"SettingsUpdateParams": func() any { return new(SettingsUpdateParams) },
	"DaemonStatus":         func() any { return new(DaemonStatus) },
	"GuardStatus":          func() any { return new(GuardStatus) },
	"NetworkSnapshot":      func() any { return new(NetworkSnapshot) },
	"NetworkReport":        func() any { return new(NetworkReport) },
	"ProfileList":          func() any { return new(ProfileList) },
	"ProfileContent":       func() any { return new(ProfileContent) },
	"ProfilePutParams":     func() any { return new(ProfilePutParams) },
	"IdParams":             func() any { return new(IDParams) },
	"ValidateParams":       func() any { return new(ValidateParams) },
	"ValidationResult":     func() any { return new(ValidationResult) },
	"PackageList":          func() any { return new(PackageList) },
	"LogsTailParams":       func() any { return new(LogsTailParams) },
	"LogsTailResult":       func() any { return new(LogsTailResult) },
	"CitrusCredentials":    func() any { return new(CitrusCredentials) },
	"CoreUpdateParams":     func() any { return new(CoreUpdateParams) },
	"CoreUpdateResult":     func() any { return new(CoreUpdateResult) },
	"CoreUpdateProgress":   func() any { return new(CoreUpdateProgress) },
	"AgeKeyParams":         func() any { return new(AgeKeyParams) },
	"AgeKeyResult":         func() any { return new(AgeKeyResult) },
	"AuthIssueParams":      func() any { return new(AuthIssueParams) },
	"AuthGrant":            func() any { return new(AuthGrant) },
	"Ok":                   func() any { return new(Ok) },
	"Dropped":              func() any { return new(Dropped) },
	"CitrusEvent":          func() any { return new(CitrusEvent) },
	"DaemonEvent":          func() any { return new(Event) },
	"RpcRequest":           func() any { return new(Request) },
	"RpcResponse":          func() any { return new(Response) },
}

// eventPayloads maps x-events of the schema to Go payload types.
var eventPayloads = map[string]func() any{
	EventStatusChanged:   func() any { return new(DaemonStatus) },
	EventSettingsChanged: func() any { return new(Settings) },
	EventNetworkChanged:  func() any { return new(NetworkSnapshot) },
	EventGuardChanged:    func() any { return new(GuardStatus) },
	EventProfilesChanged: func() any { return new(ProfileList) },
	EventLog:             func() any { return new(LogLine) },
	EventCitrus:          func() any { return new(CitrusEvent) },
	EventCoreUpdate:      func() any { return new(CoreUpdateProgress) },
	EventDropped:         func() any { return new(Dropped) },
}

func TestFixturesRoundTrip(t *testing.T) {
	var index map[string]string
	readJSON(t, filepath.Join(protoDir, "fixtures", "index.json"), &index)
	if len(index) == 0 {
		t.Fatal("fixtures/index.json is empty")
	}
	for file, typeName := range index {
		t.Run(file, func(t *testing.T) {
			newValue, ok := registry[typeName]
			if !ok {
				t.Fatalf("no Go type registered for %s", typeName)
			}
			raw, err := os.ReadFile(filepath.Join(protoDir, "fixtures", file))
			if err != nil {
				t.Fatal(err)
			}
			value := roundTrip(t, raw, newValue())
			if event, ok := value.(*Event); ok {
				newPayload, known := eventPayloads[event.Type]
				if !known {
					t.Fatalf("event type %q is not in x-events", event.Type)
				}
				roundTrip(t, event.Data, newPayload())
			}
		})
	}
}

// roundTrip decodes raw strictly into value, encodes it again and requires
// the same JSON document.
func roundTrip(t *testing.T, raw []byte, value any) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		t.Fatalf("decode into %T: %v", value, err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode %T: %v", value, err)
	}
	if want, got := canonical(t, raw), canonical(t, encoded); !reflect.DeepEqual(want, got) {
		t.Fatalf("%T does not round-trip:\nwant %s\ngot  %s", value, raw, encoded)
	}
	return value
}

func canonical(t *testing.T, raw []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var v any
	if err := decoder.Decode(&v); err != nil {
		t.Fatalf("parse %s: %v", raw, err)
	}
	return v
}

func TestSchemaListsEveryMethodAndEvent(t *testing.T) {
	var schema struct {
		Methods map[string]json.RawMessage `json:"x-methods"`
		Events  map[string]json.RawMessage `json:"x-events"`
	}
	readJSON(t, filepath.Join(protoDir, "ipc_schema.json"), &schema)

	if got, want := sortedKeys(schema.Methods), sorted(Methods); !reflect.DeepEqual(got, want) {
		t.Fatalf("x-methods %v\napiv1.Methods %v", got, want)
	}
	events := make([]string, 0, len(eventPayloads))
	for name := range eventPayloads {
		events = append(events, name)
	}
	if got, want := sortedKeys(schema.Events), sorted(events); !reflect.DeepEqual(got, want) {
		t.Fatalf("x-events %v\napiv1 events %v", got, want)
	}
}

func TestListEncodesNilAsEmptyArray(t *testing.T) {
	encoded, err := json.Marshal(GuardStatus{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"locked", "active_tun_ifaces"} {
		if list, ok := decoded[field].([]any); !ok || len(list) != 0 {
			t.Errorf("%s = %#v, want []", field, decoded[field])
		}
	}
}

func TestDefaultSettingsAreComplete(t *testing.T) {
	encoded, err := json.Marshal(DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, encoded, new(Settings))
	if bytes.Contains(encoded, []byte("null")) {
		t.Fatalf("default settings contain null: %s", encoded)
	}
}

func TestAllowedOn(t *testing.T) {
	for _, method := range Methods {
		if !AllowedOn(method, ChannelAdmin) {
			t.Errorf("%s must be allowed on the admin channel", method)
		}
	}
	for _, method := range []string{MethodAuthIssue, MethodAuthRevokeAll} {
		if AllowedOn(method, ChannelApp) {
			t.Errorf("%s must be refused on the app channel", method)
		}
	}
	if !AllowedOn(MethodDaemonStatus, ChannelApp) {
		t.Error("daemon.status must be allowed on the app channel")
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func sorted(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}
