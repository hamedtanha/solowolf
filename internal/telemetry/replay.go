package telemetry

// EventID identifies a normalized journal observation.
type EventID struct {
	Source, Boot, Cursor string
	Ordinal              uint32
}

type SubmissionID struct {
	Session, Request string
}

type Kind string

const (
	Submit   Kind = "submit"
	Accepted Kind = "accepted"
	Rejected Kind = "rejected"
	Stale    Kind = "stale"
	Height   Kind = "height"
	Gap      Kind = "gap"
)

type Event struct {
	ID         EventID
	Kind       Kind
	Submission SubmissionID
	Interval   string
	Solved     bool
}

type Counts struct {
	Accepted, Rejected, Stale, Solved uint64
}

func (c Counts) Resolved() uint64 {
	return c.Accepted + c.Rejected + c.Stale
}

// State retains correlation and deduplication across replay batches.
// A durable adapter must persist this state atomically with its checkpoint.
type State struct {
	Seen       map[EventID]bool
	Pending    map[SubmissionID]string
	Resolved   map[SubmissionID]bool
	Intervals  map[string]Counts
	Total      Counts
	Unresolved uint64
	Gaps       uint64
}

func NewState() *State {
	return &State{
		Seen: make(map[EventID]bool), Pending: make(map[SubmissionID]string),
		Resolved: make(map[SubmissionID]bool), Intervals: make(map[string]Counts),
	}
}

// Apply consumes ordered, normalized observations from a trusted decoder.
func (s *State) Apply(events []Event) {
	for _, e := range events {
		if s.Seen[e.ID] {
			continue
		}
		s.Seen[e.ID] = true
		key := e.Submission
		valid := key.Session != "" && key.Request != ""
		switch e.Kind {
		case Submit:
			if valid && e.Interval != "" && !s.Resolved[key] {
				if _, exists := s.Pending[key]; !exists {
					s.Pending[key] = e.Interval
				}
			}
		case Gap:
			s.Gaps++
		case Accepted, Rejected, Stale:
			if valid && s.Resolved[key] {
				continue
			}
			interval, ok := s.Pending[key]
			if !valid || !ok {
				s.Unresolved++
				continue
			}
			s.Resolved[key] = true
			delete(s.Pending, key)
			c := s.Intervals[interval]
			increment(&c, e)
			s.Intervals[interval] = c
			increment(&s.Total, e)
		}
	}
}

func increment(c *Counts, e Event) {
	switch e.Kind {
	case Accepted:
		c.Accepted++
		if e.Solved {
			c.Solved++
		}
	case Rejected:
		c.Rejected++
	case Stale:
		c.Stale++
	}
}
