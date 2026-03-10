package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrTweetNotFound       = errors.New("tweet not found")
	ErrTweetContentEmpty   = errors.New("tweet content cannot be empty")
	ErrTweetContentTooLong = errors.New("tweet content too long")
)

type Tweet struct {
	ID        string
	UserID    string
	Content   string
	ParentID  *string // nil if it's a root tweet
	CreatedAt time.Time
}

type FeedTweet struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	Username   string    `json:"username"`
	Content    string    `json:"content"`
	ParentID   *string   `json:"parentId"`
	CreatedAt  time.Time `json:"createdAt"`
	LikesCount int       `json:"likesCount"`
	IsLiked    bool      `json:"isLiked"`
}

type TweetRepository interface {
	Create(ctx context.Context, tweet *Tweet) error
	GetByID(ctx context.Context, id string) (*Tweet, error)
	GetGlobalFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]FeedTweet, error)
	GetFollowingFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]FeedTweet, error)
	ToggleLike(ctx context.Context, userID string, tweetID string) (bool, error)
}
