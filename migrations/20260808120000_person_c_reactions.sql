-- +goose Up
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    category_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    body TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS post_reactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    post_id INTEGER NOT NULL,
    reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, post_id)
);
CREATE TABLE IF NOT EXISTS comment_reactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    comment_id INTEGER NOT NULL,
    reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, comment_id)
);
-- Categories
INSERT OR IGNORE INTO categories (id, name) VALUES
    (1, 'General'),
    (2, 'Technology'),
    (3, 'Gaming'),
    (4, 'Movies'),
    (5, 'Music'),
    (6, 'Travel'),
    (7, 'Food');

-- Posts
INSERT INTO posts (user_id, title, body, category_id) VALUES
    (1, 'Welcome to the community', 'Just joined! Looking forward to meeting everyone here.', 1),
    (2, 'Best programming language?', 'What programming language do you enjoy using the most and why?', 2),
    (3, 'Favorite games this year', 'What games have you been playing recently?', 3),
    (4, 'Movie recommendations', 'I am looking for a good movie to watch this weekend.', 4),
    (5, 'What are you listening to?', 'Share your favorite songs or albums right now.', 5),
    (1, 'Dream travel destination', 'If you could travel anywhere tomorrow, where would you go?', 6),
    (2, 'Easy dinner ideas', 'Looking for quick and simple meals to make after work.', 7),
    (3, 'Learning something new', 'I started learning a new skill recently. What are you all learning?', 1),
    (4, 'Useful developer tools', 'What tools or apps make your development workflow easier?', 2),
    (5, 'Underrated games', 'Tell me about a game you think deserves more attention.', 3);

-- Comments
INSERT INTO comments (post_id, user_id, body) VALUES
    (1, 2, 'Welcome! Hope you enjoy the community.'),
    (1, 3, 'Glad to have you here!'),
    (2, 4, 'I have been using Go a lot lately and really enjoy it.'),
    (2, 5, 'Python is still my favorite for quick projects.'),
    (3, 1, 'I have been playing a lot of indie games recently.'),
    (4, 2, 'Try watching a mystery movie. There are some great ones out there.'),
    (5, 3, 'I have had the same album on repeat all week.'),
    (6, 4, 'Japan is definitely at the top of my travel list.'),
    (7, 5, 'Pasta is my go-to when I need something quick.'),
    (8, 1, 'I started learning photography recently.'),
    (9, 2, 'A good terminal and database client make a huge difference.'),
    (10, 3, 'There are so many underrated indie games!');

-- Post reactions
INSERT INTO post_reactions (user_id, post_id, reaction_type) VALUES
    (1, 1, 'like'),
    (2, 1, 'like'),
    (3, 1, 'like'),
    (4, 2, 'like'),
    (5, 2, 'dislike'),
    (1, 3, 'like'),
    (2, 3, 'like'),
    (3, 4, 'like'),
    (4, 5, 'like'),
    (5, 6, 'dislike'),
    (1, 7, 'like'),
    (2, 8, 'like'),
    (3, 9, 'like'),
    (4, 10, 'like');

-- Comment reactions
INSERT INTO comment_reactions (user_id, comment_id, reaction_type) VALUES
    (1, 1, 'like'),
    (3, 1, 'like'),
    (4, 2, 'like'),
    (5, 3, 'like'),
    (1, 4, 'like'),
    (2, 5, 'dislike'),
    (3, 6, 'like'),
    (4, 7, 'like'),
    (5, 8, 'like'),
    (1, 9, 'like'),
    (2, 10, 'like'),
    (3, 11, 'dislike'),
    (4, 12, 'like');

-- +goose Down
DROP TABLE IF EXISTS comment_reactions;
DROP TABLE IF EXISTS post_reactions;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS categories;
