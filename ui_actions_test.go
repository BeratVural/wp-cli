// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"strings"
	"testing"

	"github.com/PalWorks/whatscli/messages"
	"github.com/gdamore/tcell/v2"
)

func TestReplyComposerAndFailedDraftPreservation(t *testing.T) {
	syntheticWorkspace(t)
	ctx.CurrentReceiver = messages.Chat{Id: "synthetic@s.whatsapp.net"}
	ctx.CurRegions = []messages.Message{{Id: "ORIGINAL", ChatId: ctx.CurrentReceiver.Id, Text: "Merhaba"}}
	ctx.TextInput.SetText("Yanıt\nİkinci satır")
	globalKeys(tcell.NewEventKey(tcell.KeyCtrlR, 0, tcell.ModNone))
	if ctx.ReplyTargets[ctx.CurrentReceiver.Id].Id != "ORIGINAL" {
		t.Fatal("Ctrl+R did not set reply target")
	}
	if !sendComposerText(ctx.TextInput.GetText()) {
		t.Fatal("reply not queued")
	}
	command := <-ctx.SessionManager.CommandChannel
	if command.Name != "reply" || len(command.Params) != 2 || command.Params[0] != "ORIGINAL" || command.Params[1] != "Yanıt\nİkinci satır" {
		t.Fatalf("reply payload: %+v", command)
	}
	ctx.TextInput.SetText("new typing")
	restoreFailedDraft(ctx.CurrentReceiver.Id, "failed message")
	if ctx.TextInput.GetText() != "failed message\nnew typing" {
		t.Fatal("failed send discarded new input")
	}
	restoreFailedDraft(ctx.CurrentReceiver.Id, "failed message")
	if strings.Count(ctx.TextInput.GetText(), "failed message") != 1 {
		t.Fatal("failure duplicated draft")
	}
}

func TestCommandParsingPreservesMessageWhitespaceAndPaths(t *testing.T) {
	for _, test := range []struct{ in, name, last string }{
		{"/reply ID İyi  günler\nİkinci satır", "reply", "İyi  günler\nİkinci satır"},
		{"/edit ID a  b", "edit", "a  b"},
		{"/upload /tmp/a  b.txt", "upload", "/tmp/a  b.txt"},
		{"/sendimage\t/tmp/a  b.png", "sendimage", "/tmp/a  b.png"},
	} {
		command := parseTypedCommand(test.in)
		if command.Name != test.name || len(command.Params) == 0 || command.Params[len(command.Params)-1] != test.last {
			t.Fatalf("parsed %q as %+v", test.in, command)
		}
	}
	if command := parseTypedCommand("/"); command.Name != "" {
		t.Fatal("empty command parsed as action")
	}
}

func TestMessageStatusAndQuoteRenderSafely(t *testing.T) {
	msg := messages.Message{Id: "OWN", FromMe: true, Text: "new", Delivery: 3, ReplyID: "ORIGINAL", ReplyText: "[red]\x1b[2Jquoted", Reactions: "👍"}
	rendered := getTextMessageString(&msg)
	if !strings.Contains(rendered, "(read)") || !strings.Contains(rendered, "[red[]quoted") || strings.ContainsRune(rendered, '\x1b') {
		t.Fatalf("unsafe or missing message details: %q", rendered)
	}
}
