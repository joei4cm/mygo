package i18ngen

import (
	"encoding/json"
	"testing"
)

// The messages of the source language without its metadata: its keys in
// their order, escaped as JSON, and no metadata of the catalog in it.
func TestMessagesJSON(t *testing.T) {
	f := &File{
		Tag:      "en",
		Name:     "locales/en.json",
		Keys:     []string{"greeting", "farewell", "quoted"},
		Messages: map[string]string{"greeting": "Hello", "farewell": "Bye", "quoted": "a \"quoted\"\nmessage"},
	}
	want := "{\n" +
		"  \"greeting\": \"Hello\",\n" +
		"  \"farewell\": \"Bye\",\n" +
		"  \"quoted\": \"a \\\"quoted\\\"\\nmessage\"\n" +
		"}\n"
	if got := string(MessagesJSON(f)); got != want {
		t.Errorf("MessagesJSON:\n%s\nwant:\n%s", got, want)
	}
	var m map[string]string
	if err := json.Unmarshal(MessagesJSON(f), &m); err != nil {
		t.Fatalf("the output is not JSON: %v", err)
	}
	if len(m) != 3 || m["greeting"] != "Hello" || m["quoted"] != "a \"quoted\"\nmessage" {
		t.Errorf("the messages came out as %v", m)
	}

	// One message: no trailing comma.
	f = &File{Keys: []string{"only"}, Messages: map[string]string{"only": "1"}}
	if got, want := string(MessagesJSON(f)), "{\n  \"only\": \"1\"\n}\n"; got != want {
		t.Errorf("one message: %q, want %q", got, want)
	}

	// No messages at all.
	f = &File{}
	if got := string(MessagesJSON(f)); got != "{\n}\n" {
		t.Errorf("no messages: %q", got)
	}
}
