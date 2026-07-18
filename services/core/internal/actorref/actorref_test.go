package actorref

import "testing"

func TestValid(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		value string
		want  bool
	}{
		{value: "service:v2-033-parser", want: true},
		{value: "00000000-0000-4000-8000-000000000029", want: true},
		{value: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", want: true},
		{value: "service:has/slash", want: false},
		{value: " service:trimmed", want: false},
		{value: "service:", want: false},
		{value: "", want: false},
	} {
		if got := Valid(test.value); got != test.want {
			t.Errorf("Valid(%q) = %t, want %t", test.value, got, test.want)
		}
	}
}
