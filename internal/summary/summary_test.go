package summary

import "testing"

func TestCount(t *testing.T) {
	input := []Task{{1, "new"}, {2, "done"}, {3, "new"}, {4, "unknown"}}
	want := Counts{New: 2, Done: 1, Other: 1}
	for _, workers := range []int{-1, 0, 1, 2, 12} {
		if got := Count(input, workers); got != want {
			t.Errorf("workers=%d: got %+v; want %+v", workers, got, want)
		}
	}
	if got := Count(nil, 3); got != (Counts{}) {
		t.Errorf("empty input: %+v", got)
	}
}
