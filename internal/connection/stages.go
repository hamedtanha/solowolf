package connection

type Evidence string

const (
	Unknown Evidence = "unknown"
	OK      Evidence = "ok"
	Idle    Evidence = "idle"
	Failed  Evidence = "failed"
)

type Stages struct {
	Process, Proxy, Upstream, Session Evidence
	ProxyRequired                     bool
}

type Result struct {
	Status Evidence
	Stage  string
}

// Assess checks required stages in order; an active process alone proves no session.
func Assess(s Stages) Result {
	if s.Process == Idle {
		return Result{Idle, "process"}
	}
	stages := []struct {
		name  string
		state Evidence
	}{{"process", s.Process}}
	if s.ProxyRequired {
		stages = append(stages, struct {
			name  string
			state Evidence
		}{"proxy", s.Proxy})
	}
	for _, stage := range append(stages, struct {
		name  string
		state Evidence
	}{"upstream", s.Upstream}, struct {
		name  string
		state Evidence
	}{"session", s.Session}) {
		switch stage.state {
		case OK:
			continue
		case Failed:
			return Result{Failed, stage.name}
		default:
			return Result{Unknown, stage.name}
		}
	}
	return Result{OK, "session"}
}
