// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"strings"
	"testing"

	"github.com/PalWorks/whatscli/messages"
)

func TestMessageRenderSanitizesUntrustedText(t *testing.T) {
	msg := messages.Message{Id: "ABC123", Text: "İyi günler [red] \x1b]52;c;payload\a", ContactShort: "[blue]Ali\n\x1b[2J"}
	got := getTextMessageString(&msg)
	if strings.ContainsAny(got, "\x1b\a") || strings.Contains(got, "payload") {
		t.Fatalf("terminal command survived: %q", got)
	}
	if !strings.Contains(got, "İyi günler [red[]") || !strings.Contains(got, "[blue[]Ali ") {
		t.Fatalf("text/label escaping failed: %q", got)
	}
	msg.Id = "bad\"][red]"
	if got := getTextMessageString(&msg); strings.Contains(got, "[\"bad\"][red]") {
		t.Fatalf("region injection: %q", got)
	}
}
