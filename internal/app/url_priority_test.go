package app

import (
	"slices"
	"testing"
)

func TestHostURLPriorityPrefersLANOverTailscaleAndLoopback(t *testing.T) {
	urls := []string{
		"http://127.0.0.1:4545",
		"http://100.127.238.59:4545",
		"http://192.168.1.3:4545",
	}
	slices.SortStableFunc(urls, func(a, b string) int {
		aPriority := hostURLPriority(a)
		bPriority := hostURLPriority(b)
		if aPriority < bPriority {
			return -1
		}
		if aPriority > bPriority {
			return 1
		}
		return 0
	})
	if got, want := urls[0], "http://192.168.1.3:4545"; got != want {
		t.Fatalf("first URL = %q, want %q; sorted=%v", got, want, urls)
	}
	if got, want := urls[len(urls)-1], "http://127.0.0.1:4545"; got != want {
		t.Fatalf("last URL = %q, want %q; sorted=%v", got, want, urls)
	}
}
