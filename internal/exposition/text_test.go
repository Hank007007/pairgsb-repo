package exposition

import "testing"

func TestEscapeLabelValue(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "eu-west", want: "eu-west"},
		{name: "quote", in: `say "hi"`, want: `say \"hi\"`},
		{name: "backslash", in: `C:\tmp`, want: `C:\\tmp`},
		{name: "newline", in: "a\nb", want: `a\nb`},
		{name: "all", in: "a\\b\"c\nd", want: `a\\b\"c\nd`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := escapeLabelValue(tc.in); got != tc.want {
				t.Fatalf("escapeLabelValue(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
