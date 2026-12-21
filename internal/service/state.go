package service

type Ownership uint8

const (
	OwnershipUnknown Ownership = iota
	Unmanaged
	Managed
)

type Runtime uint8

const (
	RuntimeUnknown Runtime = iota
	Stopped
	Running
	Failed
)

type State struct {
	Ownership Ownership
	Runtime   Runtime
}

// CanManage reports whether explicit management
// authority has been established.
func (s State) CanManage() bool {
	return s.Ownership == Managed
}
