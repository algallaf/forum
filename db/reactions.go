package db

import (
	"database/sql"
)

// PostExists reports whether a post with this ID exists.
// Used by handlers to return 404 instead of silently inserting
// an orphaned reaction row for a post that isn't there.
func PostExists(conn *sql.DB, postID int) (bool, error) {
	var id int
	err := conn.QueryRow(`SELECT id FROM posts WHERE id = ?`, postID).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// CommentExists reports whether a comment with this ID exists.
func CommentExists(conn *sql.DB, commentID int) (bool, error) {
	var id int
	err := conn.QueryRow(`SELECT id FROM comments WHERE id = ?`, commentID).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// SetPostReaction implements: insert new / switch like<->dislike / remove on repeat click.
// Requires schema constraint: UNIQUE(user_id, post_id) on post_reactions.
func SetPostReaction(conn *sql.DB, userID, postID int, value string) error {
	var existing string
	//there is previos Reaction?
	err := conn.QueryRow(
		`SELECT reaction_type FROM post_reactions WHERE user_id = ? AND post_id = ?`,
		userID, postID,
	).Scan(&existing)

	switch {
		// HAVE NO REACTION BEFORE > ADD ONE
	case err == sql.ErrNoRows:
		_, err = conn.Exec(
			`INSERT INTO post_reactions (user_id, post_id, reaction_type) VALUES (?, ?, ?)`,
			userID, postID, value,
		)
		return err

	case err != nil:
		return err

	case existing == value:
		// clicking the same reaction again removes it
		_, err = conn.Exec(
			`DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?`,
			userID, postID,
		)
		return err
// from like to dislike or like to dislike (change the value)
	default:
		_, err = conn.Exec(
			`UPDATE post_reactions SET reaction_type = ? WHERE user_id = ? AND post_id = ?`,
			value, userID, postID,
		)
		return err
	}
}

// SetCommentReaction mirrors SetPostReaction for comments.
// Requires schema constraint: UNIQUE(user_id, comment_id) on comment_reactions.
func SetCommentReaction(conn *sql.DB, userID, comID int, value string) error {
	var existing string
	err := conn.QueryRow(
		`SELECT reaction_type FROM comment_reactions WHERE user_id = ? AND comment_id = ?`,
		userID, comID,
	).Scan(&existing)

	switch {
	case err == sql.ErrNoRows:
		_, err = conn.Exec(
			`INSERT INTO comment_reactions (user_id, comment_id, reaction_type) VALUES (?, ?, ?)`,
			userID, comID, value,
		)
		return err

	case err != nil:
		return err

	case existing == value:
		_, err = conn.Exec(
			`DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?`,
			userID, comID,
		)
		return err

	default:
		_, err = conn.Exec(
			`UPDATE comment_reactions SET reaction_type = ? WHERE user_id = ? AND comment_id = ?`,
			value, userID, comID,
		)
		return err
	}
}

// GetPostReactionCounts returns (likes, dislikes) for a post. Visible to everyone.
func GetPostReactionCounts(conn *sql.DB, postID int) (likes int, dislikes int, err error) {
	err = conn.QueryRow(
		`SELECT
			COALESCE(SUM(CASE WHEN reaction_type = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
		 FROM post_reactions WHERE post_id = ?`,
		postID,
	).Scan(&likes, &dislikes)
	return
}

// GetCommentReactionCounts mirrors the above for comments.
func GetCommentReactionCounts(conn *sql.DB, comID int) (likes int, dislikes int, err error) {
	err = conn.QueryRow(
		`SELECT
			COALESCE(SUM(CASE WHEN reaction_type = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
		 FROM comment_reactions WHERE comment_id = ?`,
		comID,
	).Scan(&likes, &dislikes)
	return
}