package chunk_test
import ("testing"; "time"; "github.com/LYH2263/go-tschunk/internal/chunk")
func TestContainsInclusiveEnd(t *testing.T) {
	start := time.Unix(100,0); end := time.Unix(200,0)
	m := chunk.Meta{Start: start, End: end}
	if !m.Contains(end) { t.Fatal("end inclusive") }
	if m.Contains(end.Add(time.Second)) { t.Fatal("past end") }
}
