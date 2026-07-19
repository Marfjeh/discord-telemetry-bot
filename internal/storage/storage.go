package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store wraps the sqlite database used to persist emoji usage counts.
type Store struct {
	db *sql.DB
}

// EmojiStat is one row of aggregated emoji usage for a guild.
type EmojiStat struct {
	EmojiID       string
	EmojiName     string
	Animated      bool
	MessageCount  int64
	ReactionCount int64
}

func (s EmojiStat) Total() int64 {
	return s.MessageCount + s.ReactionCount
}

// Formatted renders the emoji in Discord's <a:name:id> / <:name:id> syntax.
func (s EmojiStat) Formatted() string {
	if s.Animated {
		return fmt.Sprintf("<a:%s:%s>", s.EmojiName, s.EmojiID)
	}
	return fmt.Sprintf("<:%s:%s>", s.EmojiName, s.EmojiID)
}

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	const schema = `
	CREATE TABLE IF NOT EXISTS emoji_usage (
		guild_id       TEXT NOT NULL,
		emoji_id       TEXT NOT NULL,
		emoji_name     TEXT NOT NULL,
		animated       INTEGER NOT NULL DEFAULT 0,
		message_count  INTEGER NOT NULL DEFAULT 0,
		reaction_count INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (guild_id, emoji_id)
	);`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// IncrementMessageUsage records one occurrence of a custom emoji in a sent message.
func (s *Store) IncrementMessageUsage(guildID, emojiID, name string, animated bool) error {
	const q = `
	INSERT INTO emoji_usage (guild_id, emoji_id, emoji_name, animated, message_count, reaction_count)
	VALUES (?, ?, ?, ?, 1, 0)
	ON CONFLICT(guild_id, emoji_id) DO UPDATE SET
		emoji_name = excluded.emoji_name,
		animated = excluded.animated,
		message_count = message_count + 1;`
	_, err := s.db.Exec(q, guildID, emojiID, name, boolToInt(animated))
	return err
}

// IncrementReactionUsage records one occurrence of a custom emoji used as a reaction.
func (s *Store) IncrementReactionUsage(guildID, emojiID, name string, animated bool) error {
	const q = `
	INSERT INTO emoji_usage (guild_id, emoji_id, emoji_name, animated, message_count, reaction_count)
	VALUES (?, ?, ?, ?, 0, 1)
	ON CONFLICT(guild_id, emoji_id) DO UPDATE SET
		emoji_name = excluded.emoji_name,
		animated = excluded.animated,
		reaction_count = reaction_count + 1;`
	_, err := s.db.Exec(q, guildID, emojiID, name, boolToInt(animated))
	return err
}

// TopEmojis returns the most-used emoji for a guild, ordered by total usage descending.
func (s *Store) TopEmojis(guildID string, limit int) ([]EmojiStat, error) {
	const q = `
	SELECT emoji_id, emoji_name, animated, message_count, reaction_count
	FROM emoji_usage
	WHERE guild_id = ?
	ORDER BY (message_count + reaction_count) DESC
	LIMIT ?;`
	rows, err := s.db.Query(q, guildID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []EmojiStat
	for rows.Next() {
		var st EmojiStat
		var animated int
		if err := rows.Scan(&st.EmojiID, &st.EmojiName, &animated, &st.MessageCount, &st.ReactionCount); err != nil {
			return nil, err
		}
		st.Animated = animated != 0
		stats = append(stats, st)
	}
	return stats, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
