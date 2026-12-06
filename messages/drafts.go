// SPDX-License-Identifier: AGPL-3.0-only

package messages

// LoadDrafts returns unsent text saved on a previous clean shutdown.
func (sm *SessionManager) LoadDrafts() (map[string]string, error) {
	drafts := make(map[string]string)
	if sm.db == nil {
		return drafts, nil
	}
	rows, err := sm.db.db.Query(`SELECT chat_id,text FROM drafts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var chat, text string
		if err := rows.Scan(&chat, &text); err != nil {
			return nil, err
		}
		drafts[chat] = text
	}
	return drafts, rows.Err()
}

// SaveDrafts atomically replaces the UI snapshot after Stop has drained sends
// and their failure callbacks, and before Shutdown closes metadata SQLite.
func (sm *SessionManager) SaveDrafts(drafts map[string]string) error {
	if sm.db == nil {
		return nil
	}
	transaction, err := sm.db.db.Begin()
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.Exec(`DELETE FROM drafts`); err != nil {
		return err
	}
	for chat, text := range drafts {
		if text == "" {
			continue
		}
		if _, err := transaction.Exec(`INSERT INTO drafts(chat_id,text) VALUES(?,?)`, chat, text); err != nil {
			return err
		}
	}
	return transaction.Commit()
}
