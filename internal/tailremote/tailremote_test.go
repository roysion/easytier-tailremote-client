package tailremote

import "testing"

func TestTokenFromURL(t *testing.T) {
	cases := map[string]string{
		"http://10.0.0.2:7444/?token=abc": "abc",
		"http://10.0.0.2:7444/t/ABCDEFGH": "ABCDEFGH",
		"http://10.0.0.2:7444/":           "",
		"http://10.0.0.2:7444/?token=":    "",
		"http://10.0.0.2:7444/t/":         "",
	}
	for in, want := range cases {
		if got := tokenFromURL(in); got != want {
			t.Errorf("tokenFromURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestURLFor(t *testing.T) {
	m := &Manager{DirectPort: 7444}
	st := &Status{}
	st.Direct.Enabled = true
	st.Direct.Port = 7444
	st.Direct.Token = "abc"
	if got, want := m.URLFor(st, "10.0.0.2"), "http://10.0.0.2:7444/?token=abc"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	st.Direct.Token = "ABCDEFGH"
	if got, want := m.URLFor(st, "10.0.0.2"), "http://10.0.0.2:7444/t/ABCDEFGH"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	st.Direct.Enabled = false
	if got := m.URLFor(st, "10.0.0.2"); got != "" {
		t.Fatalf("disabled should be empty, got %q", got)
	}
	if got := m.URLFor(st, ""); got != "" {
		t.Fatalf("empty ip should be empty, got %q", got)
	}
}

func TestURLForFromCLIURLs(t *testing.T) {
	m := &Manager{DirectPort: 7444}
	st := &Status{}
	st.Direct.Enabled = true
	st.Direct.Port = 7444
	st.Direct.URLs = []string{"http://192.168.1.5:7444/?token=xyz", "http://10.0.0.2:7444/?token=xyz"}
	if got, want := m.URLFor(st, "10.0.0.2"), "http://10.0.0.2:7444/?token=xyz"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
