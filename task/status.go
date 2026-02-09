package task

type Status int

const (
	Todo Status = iota
	Doing
	Done
)

func (s Status) String() string {
	switch s {
	case Todo:
		return "TODO"
	case Doing:
		return "Doing"
	case Done:
		return "Done"
	default:
		return "Unknown"
	}
}