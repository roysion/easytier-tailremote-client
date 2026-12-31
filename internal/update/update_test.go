package update

import "testing"

func TestIsNewer(t *testing.T) {
	cases := []struct {
		cur, latest string
		want        bool
	}{
		{"0.3.0-dev", "v0.3.0", true},
		{"0.3.0-dev", "v0.3.1", true},
		{"0.3.0", "v0.3.0", false},
		{"0.3.0", "v0.2.9", false},
		{"v0.2.1", "v0.2.2", true},
		{"0.3.0", "v0.3.0-beta", false},
		{"dev", "v0.3.0", true},
	}
	for _, c := range cases {
		if got := IsNewer(c.cur, c.latest); got != c.want {
			t.Errorf("IsNewer(%q, %q) = %v, want %v", c.cur, c.latest, got, c.want)
		}
	}
}
