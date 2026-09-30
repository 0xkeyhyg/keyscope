package evm

import "testing"

func TestSumSkipsRevoked(t *testing.T) {
	if got := Sum(fixture()); got != 3 {
		t.Fatalf("sum = %d, want 3", got)
	}
}

func TestOneKeySlack(t *testing.T) {
	m := fixture()
	if total := Sum(m); total-m.Threshold != 1 {
		t.Fatalf("slack = %d, want 1", total-m.Threshold)
	}
}
