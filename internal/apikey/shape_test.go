package apikey

import "testing"

func TestParseShape(t *testing.T) {
	valid := "km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEF"
	if _, err := Parse(valid); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}

	cases := map[string]string{
		"not a key":            "not-a-key",
		"missing secret":       "km_prod_abcdefgh",
		"wrong prefix":         "xx_prod_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEF",
		"uppercase env":        "km_PROD_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEF",
		"unknown env":          "km_test_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEF",
		"short id":             "km_prod_abcdef_abcdefghijklmnopqrstuvwxyzABCDEF",
		"long id":              "km_prod_abcdefghi_abcdefghijklmnopqrstuvwxyzABCDEF",
		"uppercase id":         "km_prod_ABCDEFGH_abcdefghijklmnopqrstuvwxyzABCDEF",
		"short secret":         "km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDE",
		"long secret":          "km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyzABCDEFG",
		"underscore in secret": "km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyz_ABCDE",
		"space in secret":      "km_prod_abcdefgh_abcdefghijklmnopqrstuvwxyz BCDEF",
		"leading whitespace":   " " + valid,
		"trailing whitespace":  valid + " ",
		"too many fields":      "km_prod_abcdefgh_abcdefgh_ijklmnopqrstuvwxyzABCDEF",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(in); err != ErrMalformed {
				t.Fatalf("Parse(%q) err = %v, want ErrMalformed", in, err)
			}
		})
	}
}
