package mobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A list row shows its title and subtitle, and reports a tap.
func TestListRow(t *testing.T) {
	for _, look := range []Look{Cupertino, Material} {
		SetLook(look)
		clicks := 0
		var height float32
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Children(func() {
				row := ListRow(c, RowOptions{
					Title:    "Settings",
					Subtitle: "Notifications",
					Leading: func() {
						ui.Text(c, "⚙")
					},
					Trailing: func() {
						ui.Text(c, "›")
					},
					Disclosure: true,
				})
				if row.Clicked() {
					clicks++
				}
				// A row of one line takes the minimum height.
				height = ListRow(c, RowOptions{Title: "Plain"}).Bounds().H
			})
		}, 400, 300)
		tt.Frame()
		if !tt.HasText("Settings") || !tt.HasText("Notifications") {
			t.Errorf("%v: the row lacks its texts", look)
		}
		// Screen readers read the row as one, title and subtitle.
		if info, ok := tt.Access("Settings, Notifications"); !ok || info.Name != "Settings, Notifications" {
			t.Errorf("%v: the row's accessible name is %+v, %v", look, info, ok)
		}
		want := float32(44)
		if look == Material {
			want = 56
		}
		if height != want {
			t.Errorf("%v: the row is %v high, want %v", look, height, want)
		}
		if err := tt.Click("Settings"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if clicks != 1 {
			t.Errorf("%v: %d clicks", look, clicks)
		}
	}
	SetLook(Automatic)
}

// A section shows its header over its rows.
func TestSection(t *testing.T) {
	for _, look := range []Look{Cupertino, Material} {
		SetLook(look)
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Children(func() {
				Section(c, "Account", func() {
					ListRow(c, RowOptions{Title: "Name"})
					ListRow(c, RowOptions{Title: "Email"})
				}).FillWidth()
			})
		}, 400, 300)
		tt.Frame()
		for _, s := range []string{"Account", "Name", "Email"} {
			if !tt.HasText(s) {
				t.Errorf("%v: no %q", look, s)
			}
		}
	}
	SetLook(Automatic)
}

// PageDots shows one dot a page, the page's darker.
func TestPageDots(t *testing.T) {
	for _, page := range []int{0, 2} {
		tt := ui.NewTester(func(c *ui.Context) {
			PageDots(c, page, 4)
		}, 200, 60)
		tt.Frame()
		img := tt.Image()
		// The dots are 7 wide, 8 apart, centered in the row's padding:
		// four of them take 60, centered in 200, first at x 70+8.
		// The page's dot is dark, the others faint.
		dark := func(x, y int) bool {
			col := img.RGBAAt(x, y)
			return int(col.R)+int(col.G)+int(col.B) < 450
		}
		// The row is its 8 padding, 4 dots of 7 and 3 gaps of 8: 68,
		// centered in 200, first dot's center at x 77, its y at 11.
		cx := func(i int) int { return 77 + i*15 }
		cy := 11
		if !dark(cx(page), cy) {
			t.Errorf("page %d: its dot is not dark (%v)", page, img.RGBAAt(cx(page), cy))
		}
		for i := range 4 {
			if i != page && dark(cx(i), cy) {
				t.Errorf("page %d: dot %d is dark too", page, i)
			}
		}
	}
}

// separator is the theme's border color.
func TestSeparator(t *testing.T) {
	var got, want ui.Color
	tt := ui.NewTester(func(c *ui.Context) {
		want = c.Theme().Border
		got = separator(c.Theme())
	}, 100, 100)
	tt.Frame()
	if got != want {
		t.Fatalf("separator %v, want %v", got, want)
	}
}
