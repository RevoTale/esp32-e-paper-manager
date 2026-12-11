package panelcatalog

import "testing"

func TestPublishedCatalog(t *testing.T) {
	seen := map[uint32]bool{}
	for _, p := range All() {
		checkProfile(t, p)
		if seen[p.ID] {
			t.Fatal(p)
		}
		seen[p.ID] = true
	}
	if !seen[1] || !seen[24] {
		t.Fatal("missing established model")
	}
	if _, ok := Lookup(0); ok {
		t.Fatal("accepted unconfigured panel")
	}
	if _, ok := Named(""); ok {
		t.Fatal("accepted missing panel name")
	}
}
func TestMalformedCatalog(t *testing.T) {
	for _, s := range []string{"unknown", `EP_PANEL(99999999999, "x", 10, 10, 1, entry, 1)`} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal(s)
				}
			}()
			parse(s)
		}()
	}
}
func checkProfile(t *testing.T, p Profile) {
	t.Helper()
	byID, ok := Lookup(p.ID)
	byName, named := Named(p.Name)
	if !ok || !named || byID != p || byName != p {
		t.Fatal(p)
	}
	if p.ID == 0 || p.Width < 48 || p.Height < 21 || p.MinimumFullMS == 0 {
		t.Fatal(p)
	}
}
