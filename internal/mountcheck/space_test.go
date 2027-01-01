package mountcheck

import "testing"

func TestSpaceNeeded(t *testing.T) {
	for _, c := range []struct {
		total, avail uint64
		want         string
	}{
		{100, 10, "0.00"}, {101, 10, "0.01"}, {929446912000, 78205034496, "13.73"}, {10 << 30, 0, "1.00"}, {^uint64(0), 0, "1717986918.41"},
	} {
		if got := spaceNeeded(c.total, c.avail); got != c.want {
			t.Errorf("%v: %s", c, got)
		}
	}
}
