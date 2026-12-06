// SPDX-License-Identifier: AGPL-3.0-only

package messages

import "testing"

func TestSafeText(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"İstanbul, ığüşöç 🇹🇷 👩‍💻\nmerhaba\tdünya", "İstanbul, ığüşöç 🇹🇷 👩‍💻\nmerhaba\tdünya"},
		{"before\x1b[2Jafter", "beforeafter"},
		{"\x1b]52;c;c2VjcmV0\aok", "ok"},
		{"\x1b]0;fake title\x1b\\ok", "ok"},
		{"\x1b]52;c;unterminated", ""},
		{"\x1bPpayload\x1b\\ok", "ok"},
		{"\u009b31mred\u009b0m", "red"},
		{"a\x00\x07\x08\r\x7fb\u202eevil\u2069", "abevil"},
	} {
		if got := SafeText(tt.in); got != tt.want {
			t.Errorf("SafeText(%q)=%q, want %q", tt.in, got, tt.want)
		}
	}
	if got := SafeLabel("Ali\nVeli\t[red]"); got != "Ali Veli [red]" {
		t.Fatal(got)
	}
}
