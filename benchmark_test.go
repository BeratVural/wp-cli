// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"testing"

	"github.com/PalWorks/whatscli/messages"
)

func BenchmarkSidebarSearch1000(b *testing.B) {
	chats := make([]*messages.Conversation, 1000)
	for i := range chats {
		chats[i] = &messages.Conversation{JID: fmt.Sprintf("synthetic-%d@s.whatsapp.net", i), Name: fmt.Sprintf("Türkçe kişi %d", i)}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(matchChats(chats, "999", 10)) != 1 {
			b.Fatal("search result changed")
		}
	}
}
