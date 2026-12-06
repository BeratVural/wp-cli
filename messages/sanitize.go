// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"github.com/rivo/tview"
	"regexp"
	"strings"
	"unicode"
)

// Includes CSI, OSC and other terminal string commands, in both their ESC
// and C1 forms. Unterminated strings consume the remainder of the input.
var terminalSequences = regexp.MustCompile(`(?:\x1b\[|\x{009b})[0-?]*[ -/]*[@-~]|(?:\x1b\]|\x{009d})[^\x07\x1b\x{009c}]*(?:\x07|\x1b\\|\x{009c}|$)|(?:\x1b[P^_X]|[\x{0090}\x{0098}\x{009e}\x{009f}])[^\x1b\x{009c}]*(?:\x1b\\|\x{009c}|$)|\x1b[ -/]*[@-Z\\-~]`)

// SafeText removes terminal commands, control characters and directional
// overrides from untrusted text while preserving Unicode, newlines and tabs.
// Callers using tview markup must additionally escape its tags.
func SafeText(text string) string {
	text = terminalSequences.ReplaceAllString(text, "")
	return strings.Map(func(r rune) rune {
		if (unicode.IsControl(r) && r != '\n' && r != '\t') ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) ||
			r == 0x061c || r == 0x200e || r == 0x200f {
			return -1
		}
		return r
	}, text)
}

// SafeLabel is single-line text for names, titles and table cells.
func SafeLabel(text string) string {
	return strings.NewReplacer("\n", " ", "\t", " ").Replace(SafeText(text))
}

// DisplayText escapes untrusted values embedded in the existing TUI status markup.
func DisplayText(text string) string { return tview.Escape(SafeText(text)) }
