package service

import "testing"

func TestCanManage(t *testing.T) {
	for _, ownership := range []Ownership{
		OwnershipUnknown,
		Unmanaged,
		Managed,
	} {
		for _, runtime := range []Runtime{
			RuntimeUnknown,
			Stopped,
			Running,
			Failed,
		} {
			state := State{
				Ownership: ownership,
				Runtime:   runtime,
			}

			want := ownership == Managed

			if got := state.CanManage(); got != want {
				t.Errorf(
					"ownership=%d runtime=%d: got %t, want %t",
					ownership, runtime, got, want,
				)
			}
		}
	}
}

func TestZeroState(t *testing.T) {
	var state State

	if state.CanManage() {
		t.Fatal("unknown ownership must deny management")
	}
}
