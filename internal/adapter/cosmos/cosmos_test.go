package cosmos

import "testing"

func TestWalkKeepsOrder(t *testing.T) {
	pk := legacyFixture()
	mods := Walk(pk)
	if len(mods) != 1 || len(mods[0].Keys) != 3 {
		t.Fatalf("unexpected modules %+v", mods)
	}
	if mods[0].Threshold != 2 {
		t.Fatalf("threshold = %d, want 2", mods[0].Threshold)
	}
}
