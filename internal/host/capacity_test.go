package host

import "testing"

func TestEffectiveCPUs(t *testing.T) {
	tests := []struct {
		name string
		in   Capacity
		want float64
	}{
		{"unrestricted", Capacity{8, 8, 0}, 8},
		{"affinity", Capacity{8, 2, 0}, 2},
		{"quota", Capacity{8, 8, 1}, 1},
		{"fractional", Capacity{8, 4, 1.5}, 1.5},
		{"combined", Capacity{8, 2, 4}, 2},
		{"unknown", Capacity{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.EffectiveCPUs(); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBudgetCPUs(t *testing.T) {
	c := Capacity{8, 8, 1}

	if got := c.EffectiveCPUs(); got != 1 {
		t.Fatalf("capacity = %v, want 1", got)
	}

	got, ok := c.BudgetCPUs(95)
	if !ok || got != 0.95 {
		t.Fatalf("budget = %v, valid = %v", got, ok)
	}

	for _, ceiling := range []float64{-1, 0, 101} {
		if _, ok := c.BudgetCPUs(ceiling); ok {
			t.Fatalf("invalid ceiling accepted: %v", ceiling)
		}
	}

	if _, ok := (Capacity{}).BudgetCPUs(95); ok {
		t.Fatal("unknown capacity accepted")
	}
}
