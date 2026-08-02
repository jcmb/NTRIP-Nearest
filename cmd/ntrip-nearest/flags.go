package main

import (
	"strings"
	"unicode"
)

// normalizeVerboseArgs makes -verbose valid without a value (same as -verbose=1)
// and supports -verbose 2 as well as -verbose=2.
func normalizeVerboseArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name, hasPrefix := verboseFlagName(arg)
		if !hasPrefix {
			out = append(out, arg)
			continue
		}
		if name != arg {
			out = append(out, arg)
			continue
		}
		if i+1 < len(args) && isVerboseLevelToken(args[i+1]) {
			out = append(out, name+"="+args[i+1])
			i++
			continue
		}
		out = append(out, name+"=1")
	}
	return out
}

func verboseFlagName(arg string) (string, bool) {
	switch {
	case arg == "-verbose", arg == "--verbose":
		return arg, true
	case strings.HasPrefix(arg, "-verbose="):
		return "-verbose", true
	case strings.HasPrefix(arg, "--verbose="):
		return "--verbose", true
	default:
		return arg, false
	}
}

func isVerboseLevelToken(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
