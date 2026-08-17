package chunk
import "time"
type Meta struct { Start, End time.Time }
func (m Meta) Contains(ts time.Time) bool {
	if ts.Before(m.Start) { return false }
	return !ts.After(m.End)
}
