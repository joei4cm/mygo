package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/transfer"
)

func readOr(d transfer.Data, f transfer.Format) string {
	b, err := d.Read(f)
	if err != nil {
		return ""
	}
	return string(b)
}

// A view puts data with its representations on the clipboard with
// WriteClipboardData; the tester reads what it copied, its text alone,
// and the formats there. The tester puts data on the clipboard with
// SetClipboardData, and the view reads it back through the services.
func TestClipboardDataAPI(t *testing.T) {
	var formats []transfer.Format
	var pasted string
	wrote := false
	tt := NewTester(func(c *Context) {
		svc := c.Services()
		if !wrote {
			wrote = true
			item := transfer.NewItem(
				transfer.Bytes(transfer.HTML, []byte("<b>copied</b>")),
				transfer.Bytes(transfer.Text, []byte("copied")),
			)
			svc.WriteClipboardData(transfer.New(item))
		}
		formats = svc.ClipboardFormats()
		pasted = string(readOr(svc.ReadClipboardData(transfer.Text), transfer.Text))
	}, 200, 100)
	defer tt.rt.close()

	if got := string(readOr(tt.ClipboardData(), transfer.HTML)); got != "<b>copied</b>" {
		t.Errorf("the clipboard holds HTML %q", got)
	}
	if tt.Clipboard() != "copied" {
		t.Errorf("the clipboard's text is %q", tt.Clipboard())
	}
	if !slices.Contains(formats, transfer.HTML) || !slices.Contains(formats, transfer.Text) {
		t.Errorf("the formats are %v, want text and HTML", formats)
	}
	if pasted != "copied" {
		t.Errorf("the view pasted %q", pasted)
	}

	// Data the tester puts there, the view reads, with its representations.
	tt.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.HTML, []byte("<b>pasted</b>")),
		transfer.Bytes(transfer.Text, []byte("pasted")),
	)))
	if got := string(readOr(tt.ClipboardData(), transfer.HTML)); got != "<b>pasted</b>" {
		t.Errorf("the clipboard holds HTML %q", got)
	}
	if got := string(readOr(tt.ClipboardData(), transfer.Text)); got != "pasted" {
		t.Errorf("the clipboard holds %q", got)
	}
	if tt.Clipboard() != "pasted" {
		t.Errorf("the clipboard's text is %q", tt.Clipboard())
	}
}

// Services away from a window read and list nothing.
func TestClipboardDataAPINoWindow(t *testing.T) {
	var svc Services
	if got := svc.ClipboardFormats(); got != nil {
		t.Errorf("formats away from a window: %v", got)
	}
	if got := svc.ReadClipboardData(transfer.Text); len(got.Items()) != 0 {
		t.Errorf("data away from a window: %v", got)
	}
}

// Reading the formats the clipboard has keeps those, and one it does not
// have gives nothing; text the tester set alone reads as text data.
func TestClipboardDataAPIFormats(t *testing.T) {
	tt := NewTester(func(c *Context) {}, 200, 100)
	defer tt.rt.close()

	tt.SetClipboard("plain")
	if got := string(readOr(tt.ClipboardData(), transfer.Text)); got != "plain" {
		t.Errorf("a text clipboard holds %q", got)
	}
	tt.SetClipboardData(transfer.TextData("plain"))
	if got := readOr(tt.ClipboardData(), transfer.PNG); got != "" {
		t.Errorf("asking for PNG on a text clipboard gave %q", got)
	}
}
