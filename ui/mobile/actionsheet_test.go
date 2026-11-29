package mobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// An action sheet comes up with its title and message, a choice runs
// its OnTap and closes it, and going back closes it.
func TestActionSheet(t *testing.T) {
	for _, look := range []Look{Cupertino, Material} {
		SetLook(look)
		var tapped, tapped2 int
		tappedF := func() { tapped++ }
		tapped2F := func() { tapped2++ }
		open := true
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill()
			ActionSheet(c, &open, ActionSheetOptions{Title: "Photo", Message: "Share or delete"},
				Action{Label: "Share", OnTap: tappedF},
				Action{Label: "Delete", Destructive: true, OnTap: tapped2F},
				Action{Label: "Later", Disabled: true},
			)
		}, 400, 800)
		tt.Frame()
		for range 10 {
			advance(tt, 300*time.Millisecond)
			tt.Frame()
		}
		if !open {
			t.Fatalf("%v: closed before a choice", look)
		}
		texts := []string{"Share", "Delete", "Later"}
		if look == Cupertino {
			texts = append(texts, "Photo", "Share or delete", "Cancel")
		} else {
			texts = append(texts, "Photo")
		}
		for _, s := range texts {
			if !tt.HasText(s) {
				t.Errorf("%v: no %q", look, s)
			}
		}
		// A choice runs its action and closes the sheet.
		if err := tt.Click("Share"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		for range 10 {
			advance(tt, 300*time.Millisecond)
			tt.Frame()
		}
		if open || tapped != 1 {
			t.Errorf("%v: open %v, tapped %d", look, open, tapped)
		}
		if look == Cupertino {
			// Again, for the way back.
			tt.Frame()
			open = true
			for range 10 {
				advance(tt, 300*time.Millisecond)
				tt.Frame()
			}
			if err := tt.Click("Cancel"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			for range 10 {
				advance(tt, 300*time.Millisecond)
				tt.Frame()
			}
			if open || tapped2 != 0 {
				t.Errorf("%v: cancel left it open %v", look, open)
			}
		} else {
			// Material's way back is a tap outside.
			tt.Frame()
			open = true
			for range 10 {
				advance(tt, 300*time.Millisecond)
				tt.Frame()
			}
			tt.ClickAt(200, 50)
			tt.Frame()
			for range 10 {
				advance(tt, 300*time.Millisecond)
				tt.Frame()
			}
			if open {
				t.Errorf("%v: a tap outside left it open", look)
			}
			if tapped2 != 0 {
				t.Errorf("%v: tapped %d", look, tapped2)
			}
		}
	}
	SetLook(Automatic)
}

// A time picker shows the hours and minutes of its value, in the
// region's cycle, and a drag on a wheel changes the time.
func TestTimePicker(t *testing.T) {
	for _, c := range []struct {
		region i18n.Region
		name   string
	}{
		{i18n.Region{Locale: "en-GB", HourCycle: 24}, "en-GB"},
		{i18n.Region{Locale: "en-US", HourCycle: 12}, "en-US"},
	} {
		value := time.Date(2026, 3, 1, 14, 30, 0, 0, time.UTC)
		tt := ui.NewTester(func(ctx *ui.Context) {
			ui.Column(ctx).Fill().Children(func() {
				TimePicker(ctx, &value).FillWidth()
			})
		}, 400, 200)
		tt.SetRegion(c.region)
		tt.Frame()
		for range 5 {
			advance(tt, 100*time.Millisecond)
			tt.Frame()
		}
		if value.Hour() != 14 || value.Minute() != 30 {
			t.Errorf("%s: the time moved to %v", c.name, value)
		}
		// The hour wheel is the first of the row's children: drag it up
		// one item to move the time on an hour.
		// A wheel snaps to the item under the finger once it settles.
		tt.FingerDown(60, 100)
		advance(tt, 16*time.Millisecond)
		for y := float32(96); y >= -20; y -= 6 {
			tt.FingerMove(60, y)
			tt.Frame()
			advance(tt, 16*time.Millisecond)
		}
		tt.FingerUp(60, -20)
		for range 60 {
			advance(tt, 100*time.Millisecond)
			tt.Frame()
			if value.Hour() != 14 || value.Minute() != 30 {
				break
			}
		}
		if value.Hour() == 14 {
			t.Errorf("%s: dragging the hour wheel left %v", c.name, value.Hour())
		}
		if c.region.HourCycle == 12 {
			// The minute wheel, the second of the row.
			minute := value.Minute()
			tt.FingerDown(195, 100)
			advance(tt, 16*time.Millisecond)
			for y := float32(96); y >= -20; y -= 6 {
				tt.FingerMove(195, y)
				tt.Frame()
				advance(tt, 16*time.Millisecond)
			}
			tt.FingerUp(195, -20)
			for range 60 {
				advance(tt, 100*time.Millisecond)
				tt.Frame()
				if value.Minute() != minute {
					break
				}
			}
			if value.Minute() == minute {
				t.Errorf("%s: dragging the minute wheel left %v", c.name, value.Minute())
			}
			// And the AM/PM wheel, the last: from PM down to AM.
			hour := value.Hour()
			tt.FingerDown(330, 100)
			advance(tt, 16*time.Millisecond)
			for y := float32(96); y <= 176; y += 6 {
				tt.FingerMove(330, y)
				tt.Frame()
				advance(tt, 16*time.Millisecond)
			}
			tt.FingerUp(330, 176)
			for range 60 {
				advance(tt, 100*time.Millisecond)
				tt.Frame()
				if value.Hour() != hour {
					break
				}
			}
			if value.Hour() == hour {
				t.Errorf("%s: dragging the AM/PM wheel left %v", c.name, value.Hour())
			}
			// And back to PM: the hour is what it was.
			tt.FingerDown(330, 100)
			advance(tt, 16*time.Millisecond)
			for y := float32(96); y >= -20; y -= 6 {
				tt.FingerMove(330, y)
				tt.Frame()
				advance(tt, 16*time.Millisecond)
			}
			tt.FingerUp(330, -20)
			for range 60 {
				advance(tt, 100*time.Millisecond)
				tt.Frame()
				if value.Hour() == hour {
					break
				}
			}
			if value.Hour() != hour {
				t.Errorf("%s: back to PM the hour is %v, want %v", c.name, value.Hour(), hour)
			}
		}
	}
}
