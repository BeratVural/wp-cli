// SPDX-License-Identifier: AGPL-3.0-only

package messages

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func BenchmarkSQLiteSearch(b *testing.B) {
	db, err := sql.Open("sqlite3", filepath.Join(b.TempDir(), "synthetic.db"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	md := &MessageDatabase{}
	if err := md.InitWithDB(db); err != nil {
		b.Fatal(err)
	}
	transaction, err := db.Begin()
	if err != nil {
		b.Fatal(err)
	}
	statement, err := transaction.Prepare(`INSERT INTO messages(id,chat_id,contact_id,contact_name,contact_short,timestamp,from_me,forwarded,text) VALUES(?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 20000; i++ {
		if _, err := statement.Exec(fmt.Sprintf("S%06d", i), fmt.Sprintf("synthetic-%d", i%50), "synthetic", "Kişi", "Kişi", i, 0, 0, "Sentetik mesaj: İstanbul, iyi günler ve Türkçe karakterler 👋"); err != nil {
			b.Fatal(err)
		}
	}
	statement.Close()
	if err := transaction.Commit(); err != nil {
		b.Fatal(err)
	}
	for _, test := range []struct{ name, chat string }{{"Chat400", "synthetic-1"}, {"All20000", ""}} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				rows, err := md.SearchMessages(test.chat, "mesaj", 50)
				if err != nil || len(rows) != 50 {
					b.Fatalf("search: %d %v", len(rows), err)
				}
			}
		})
	}
}
