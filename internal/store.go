package internal

import (
	"context"
	"database/sql"
	"os"
)

type Store struct {
	db *sql.DB
}

func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}

	if err := s.migrate(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS seen (
		channel_id TEXT NOT NULL,
		message_id INTEGER NOT NULL,
		PRIMARY KEY (channel_id, message_id)`)
	return err
}

func (s *Store) Seen(ctx context.Context, channelID string, messageID int64) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM seen WHERE channelID = ? AND messageID = ?`, channelID, messageID).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) MarkSeen(ctx context.Context, channelID string, messageID int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO seen(channel_id, message_id) VALUES(?, ?)`, channelID, messageID)
	return err
}
