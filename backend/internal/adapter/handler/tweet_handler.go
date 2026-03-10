package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jcasu/not-twitter/internal/app"
	"github.com/jcasu/not-twitter/internal/domain"
)

type TweetHandler struct {
	tweetService app.TweetService
}

func NewTweetHandler(tweetService app.TweetService) *TweetHandler {
	return &TweetHandler{tweetService: tweetService}
}

type createTweetRequest struct {
	Content  string  `json:"content" binding:"required"`
	ParentID *string `json:"parent_id"`
}

func (h *TweetHandler) Create(c *gin.Context) {
	// Got from AuthMiddleware
	userIDResult, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDResult.(string)

	var req createTweetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tweet, err := h.tweetService.CreateTweet(c.Request.Context(), userID, req.Content, req.ParentID)
	if err != nil {
		if errors.Is(err, domain.ErrTweetContentEmpty) || errors.Is(err, domain.ErrTweetContentTooLong) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create tweet"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":         tweet.ID,
		"user_id":    tweet.UserID,
		"content":    tweet.Content,
		"parent_id":  tweet.ParentID,
		"created_at": tweet.CreatedAt,
	})
}

func (h *TweetHandler) GetGlobalFeed(c *gin.Context) {
	userIDResult, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDResult.(string)

	cursorStr := c.Query("cursor")
	limitStr := c.Query("limit")
	
	var cursor time.Time
	if cursorStr != "" {
		parsed, err := time.Parse(time.RFC3339Nano, cursorStr)
		if err == nil {
			cursor = parsed
		}
	}
	
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	feed, err := h.tweetService.GetGlobalFeed(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get global feed"})
		return
	}

	c.JSON(http.StatusOK, feed)
}

func (h *TweetHandler) GetFollowingFeed(c *gin.Context) {
	userIDResult, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDResult.(string)

	cursorStr := c.Query("cursor")
	limitStr := c.Query("limit")
	
	var cursor time.Time
	if cursorStr != "" {
		parsed, err := time.Parse(time.RFC3339Nano, cursorStr)
		if err == nil {
			cursor = parsed
		}
	}
	
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	feed, err := h.tweetService.GetFollowingFeed(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get following feed"})
		return
	}

	c.JSON(http.StatusOK, feed)
}

func (h *TweetHandler) ToggleLike(c *gin.Context) {
	userIDResult, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDResult.(string)
	tweetID := c.Param("id")

	liked, err := h.tweetService.ToggleLike(c.Request.Context(), userID, tweetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to toggle like"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"liked": liked})
}
