package i18ngen

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// MessagesJSON is the catalog's messages as JSON, keys in order.
func TestMessagesJSON(t *testing.T) {
	f := &File{
		Tag:      "de",
		Name:     "locales/de.json",
		Keys:     []string{"ok", "cancel", "mygo.cancel"},
		Messages: map[string]string{"ok": "OK", "cancel": "Abbrechen", "mygo.cancel": "Abbrechen"},
	}
	got := string(MessagesJSON(f))
	var decoded map[string]string
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	if !reflect.DeepEqual(decoded, f.Messages) {
		t.Errorf("decoded messages = %v, want %v", decoded, f.Messages)
	}
	for _, want := range []string{`"ok": "OK"`, `"cancel": "Abbrechen"`, `"mygo.cancel": "Abbrechen"`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	// The keys come in the file's order.
	if strings.Index(got, `"ok"`) > strings.Index(got, `"cancel"`) ||
		strings.Index(got, `"cancel"`) > strings.Index(got, `"mygo.cancel"`) {
		t.Errorf("keys out of order: %s", got)
	}
	// An empty catalog is an empty object.
	if got := string(MessagesJSON(&File{})); got != "{\n}\n" {
		t.Errorf("empty = %q", got)
	}
}
