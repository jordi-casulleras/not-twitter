package app

import (
	"context"
	"time"

	"github.com/jcasu/not-twitter/internal/domain"
)

type TweetService interface {
	CreateTweet(ctx context.Context, userID string, content string, parentID *string) (*domain.Tweet, error)
	GetGlobalFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error)
	GetFollowingFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error)
	ToggleLike(ctx context.Context, userID string, tweetID string) (bool, error)
}

type tweetService struct {
	repo domain.TweetRepository
}

func NewTweetService(repo domain.TweetRepository) TweetService {
	return &tweetService{repo: repo}
}

func (s *tweetService) CreateTweet(ctx context.Context, userID string, content string, parentID *string) (*domain.Tweet, error) {
	if len(content) == 0 {
		return nil, domain.ErrTweetContentEmpty
	}
	if len(content) > 280 { // Standard length limit for a tweet
		return nil, domain.ErrTweetContentTooLong
	}

	// Sanitize empty string to nil
	if parentID != nil && *parentID == "" {
		parentID = nil
	}

	tweet := &domain.Tweet{
		UserID:    userID,
		Content:   content,
		ParentID:  parentID,
		CreatedAt: time.Now().UTC(),
	}

	err := s.repo.Create(ctx, tweet)
	if err != nil {
		return nil, err
	}

	return tweet, nil
}

func (s *tweetService) GetGlobalFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if cursor.IsZero() {
		cursor = time.Now().UTC()
	}
	return s.repo.GetGlobalFeed(ctx, userID, cursor, limit)
}

func (s *tweetService) GetFollowingFeed(ctx context.Context, userID string, cursor time.Time, limit int) ([]domain.FeedTweet, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if cursor.IsZero() {
		cursor = time.Now().UTC()
	}
	return s.repo.GetFollowingFeed(ctx, userID, cursor, limit)
}

func (s *tweetService) ToggleLike(ctx context.Context, userID string, tweetID string) (bool, error) {
	return s.repo.ToggleLike(ctx, userID, tweetID)
}
