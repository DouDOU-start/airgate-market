package money

import "testing"

func TestParseFormat(t *testing.T) {
	cases := map[string]int64{
		"0":           0,
		"1":           Scale,
		"12.5":        12*Scale + 50_000_000,
		"0.00000001":  1,
		"99.12345678": 99*Scale + 12_345_678,
	}
	for raw, want := range cases {
		got, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%q): %v", raw, err)
		}
		if got != want {
			t.Fatalf("Parse(%q) = %d, want %d", raw, got, want)
		}
		if round, err := Parse(Format(got)); err != nil || round != want {
			t.Fatalf("round trip %q = %d, %v", raw, round, err)
		}
	}
}

func TestParseRejectsInvalid(t *testing.T) {
	for _, raw := range []string{"", "-1", "1.000000001", "1.2.3", "abc"} {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("Parse(%q) 应失败", raw)
		}
	}
}
