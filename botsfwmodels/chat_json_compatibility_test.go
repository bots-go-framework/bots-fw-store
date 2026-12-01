package botsfwmodels

import (
	"encoding/json"
	"testing"
	"time"
)

func TestJSONVarPreservesLegacyWire(t *testing.T) {
	chat := &ChatBaseData{}
	value := struct {
		Items   []string          `json:"items"`
		Labels  map[string]string `json:"labels"`
		Enabled bool              `json:"enabled,omitempty"`
		At      time.Time         `json:"at,omitempty"`
		Raw     json.RawMessage   `json:"raw"`
	}{Raw: json.RawMessage(`{"html":"<value>"}`)}
	want, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetJSONVar(chat, "compatibility", value); err != nil {
		t.Fatal(err)
	}
	if got := chat.GetVar("compatibility"); got != string(want) {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}

func TestGetJSONVarPreservesLegacyMemberMatching(t *testing.T) {
	chat := &ChatBaseData{}
	chat.SetVar("compatibility", `{"NAME":"first","name":"last"}`)
	var value struct {
		Name string `json:"name"`
	}
	if err := GetJSONVar(chat, "compatibility", &value); err != nil {
		t.Fatal(err)
	}
	if value.Name != "last" {
		t.Fatalf("Name = %q, want last", value.Name)
	}
}
