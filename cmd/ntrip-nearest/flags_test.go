package main

import "testing"

func TestNormalizeVerboseArgs(t *testing.T) {
	cases := []struct {
		in  []string
		out []string
	}{
		{[]string{"-verbose"}, []string{"-verbose=1"}},
		{[]string{"--verbose"}, []string{"--verbose=1"}},
		{[]string{"-verbose", "2"}, []string{"-verbose=2"}},
		{[]string{"-verbose", "1"}, []string{"-verbose=1"}},
		{[]string{"-verbose=2"}, []string{"-verbose=2"}},
		{[]string{"--listen", ":2101", "-verbose"}, []string{"--listen", ":2101", "-verbose=1"}},
		{[]string{"-verbose", "2", "--admin", "127.0.0.1:7009"}, []string{"-verbose=2", "--admin", "127.0.0.1:7009"}},
	}
	for _, tc := range cases {
		got := normalizeVerboseArgs(tc.in)
		if len(got) != len(tc.out) {
			t.Fatalf("in %v: got %v want %v", tc.in, got, tc.out)
		}
		for i := range got {
			if got[i] != tc.out[i] {
				t.Fatalf("in %v: got %v want %v", tc.in, got, tc.out)
			}
		}
	}
}
