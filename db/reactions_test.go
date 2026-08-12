package db

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sql.DB {
	conn, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}

	// Matches the real production schema (see InitDB in db.go) so this test
	// actually catches regressions instead of testing against a fake table.
	schema := `
	CREATE TABLE post_reactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		post_id INTEGER NOT NULL,
		reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like','dislike')),
		UNIQUE(user_id, post_id)
	);`

	if _, err := conn.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestSetPostReaction_InsertThenSwitchThenRemove(t *testing.T) {
	conn := setupTestDB(t)
	defer conn.Close()

	// 1. First reaction: insert
	if err := SetPostReaction(conn, 1, 100, "like"); err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	likes, dislikes, _ := GetPostReactionCounts(conn, 100)
	if likes != 1 || dislikes != 0 {
		t.Fatalf("expected 1 like 0 dislikes, got %d/%d", likes, dislikes)
	}

	// 2. Switch to dislike: should UPDATE, not duplicate the row
	if err := SetPostReaction(conn, 1, 100, "dislike"); err != nil {
		t.Fatalf("switch failed: %v", err)
	}
	likes, dislikes, _ = GetPostReactionCounts(conn, 100)
	if likes != 0 || dislikes != 1 {
		t.Fatalf("expected 0 likes 1 dislike, got %d/%d", likes, dislikes)
	}

	// 3. Click dislike again: should remove the reaction entirely
	if err := SetPostReaction(conn, 1, 100, "dislike"); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	likes, dislikes, _ = GetPostReactionCounts(conn, 100)
	if likes != 0 || dislikes != 0 {
		t.Fatalf("expected 0 likes 0 dislikes after removal, got %d/%d", likes, dislikes)
	}
}

func TestSetPostReaction_NoDuplicateRows(t *testing.T) {
	conn := setupTestDB(t)
	defer conn.Close()

	SetPostReaction(conn, 2, 200, "like")
	SetPostReaction(conn, 2, 200, "like") // same click twice -> should toggle off, not duplicate

	var count int
	conn.QueryRow(`SELECT COUNT(*) FROM post_reactions WHERE user_id = 2 AND post_id = 200`).Scan(&count)
	if count != 0 {
		t.Fatalf("expected reaction to be removed, found %d rows", count)
	}
}