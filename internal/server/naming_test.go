package server

import "testing"

func TestBuildName(t *testing.T) {
	cases := []struct {
		tpl  string
		n, N int
		want string
	}{
		{"", 3, 9, "scan_03"},
		{"{name}-{n}", 3, 9, "scan-3"},
		{"photo_{N:4}", 3, 9, "photo_0009"},
		{"{date}_{N:3}", 1, 12, "2026-01-02_012"},
		{"a/b:{n}", 2, 1, "a_b_2"},
		{"...", 2, 1, "scan_02"},
	}
	for _, c := range cases {
		if got := buildName(c.tpl, "scan", c.n, c.N, "2026-01-02"); got != c.want {
			t.Errorf("%q: got %q want %q", c.tpl, got, c.want)
		}
	}
}
