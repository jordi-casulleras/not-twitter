package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jcasu/not-twitter/internal/domain"
)

type tweetpg struct {
	db *pgxpool.Pool
}

func NewTweetRepository(db *pgxpool.Pool) domain.TweetRepository {
	return &tweetpg{db: db}
}

func (r *tweetpg) Create(ctx context.Context, tweet *domain.Tweet) error {
	query := `INSERT INTO tweets (user_id, content, parent_id, created_at) 
	          VALUES ($1, $2, $3, $4) RETURNING id`

	err := r.db.QueryRow(ctx, query, tweet.UserID, tweet.Content, tweet.ParentID, tweet.CreatedAt).Scan(&tweet.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *tweetpg) GetByID(ctx context.Context, id string) (*domain.Tweet, error) {
	query := `SELECT id, user_id, content, parent_id, created_at FROM tweets WHERE id = $1`
	var tweet domain.Tweet

	err := r.db.QueryRow(ctx, query, id).Scan(
		&tweet.ID,
		&tweet.UserID,
		&tweet.Content,
		&tweet.ParentID,
		&tweet.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTweetNotFound
		}
		return nil, err
	}
	return &tweet, nil
}

func (r *tweetpg) GetGlobalFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error) {
	query := `
		SELECT t.id, t.user_id, u.username, t.content, t.parent_id, t.created_at,
		       (SELECT COUNT(*) FROM likes WHERE tweet_id = t.id) as likes_count,
		       EXISTS(SELECT 1 FROM likes WHERE tweet_id = t.id AND user_id = $1) as is_liked
		FROM tweets t
		JOIN users u ON t.user_id = u.id
		WHERE t.created_at < $2
		ORDER BY t.created_at DESC
		LIMIT $3
	`
	rows, err := r.db.Query(ctx, query, userID, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feed []domain.FeedTweet
	for rows.Next() {
		var ft domain.FeedTweet
		if err := rows.Scan(&ft.ID, &ft.UserID, &ft.Username, &ft.Content, &ft.ParentID, &ft.CreatedAt, &ft.LikesCount, &ft.IsLiked); err != nil {
			return nil, err
		}
		feed = append(feed, ft)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if feed == nil {
		return []domain.FeedTweet{}, nil
	}
	return feed, nil
}

func (r *tweetpg) GetFollowingFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error) {
	query := `
		SELECT t.id, t.user_id, u.username, t.content, t.parent_id, t.created_at,
		       (SELECT COUNT(*) FROM likes WHERE tweet_id = t.id) as likes_count,
		       EXISTS(SELECT 1 FROM likes WHERE tweet_id = t.id AND user_id = $1) as is_liked
		FROM tweets t
		JOIN users u ON t.user_id = u.id
		JOIN follows f ON t.user_id = f.following_id
		WHERE f.follower_id = $1 AND t.created_at < $2
		ORDER BY t.created_at DESC
		LIMIT $3
	`
	rows, err := r.db.Query(ctx, query, userID, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feed []domain.FeedTweet
	for rows.Next() {
		var ft domain.FeedTweet
		if err := rows.Scan(&ft.ID, &ft.UserID, &ft.Username, &ft.Content, &ft.ParentID, &ft.CreatedAt, &ft.LikesCount, &ft.IsLiked); err != nil {
			return nil, err
		}
		feed = append(feed, ft)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if feed == nil {
		return []domain.FeedTweet{}, nil
	}
	return feed, nil
}

func (r *tweetpg) ToggleLike(ctx context.Context, userID string, tweetID string) (bool, error) {
	var count int
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM likes WHERE user_id = $1 AND tweet_id = $2", userID, tweetID).Scan(&count)
	if err != nil {
		return false, err
	}
	
	if count > 0 {
		_, err = r.db.Exec(ctx, "DELETE FROM likes WHERE user_id = $1 AND tweet_id = $2", userID, tweetID)
		return false, err
	} else {
		_, err = r.db.Exec(ctx, "INSERT INTO likes (user_id, tweet_id) VALUES ($1, $2)", userID, tweetID)
		return true, err
	}
}
