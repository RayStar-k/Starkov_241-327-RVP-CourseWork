package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"kritika-backend/internal/models"
)

func Feed(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		mode := c.DefaultQuery("mode", "subscriptions")
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50 {
			limit = 20
		}

		var total int64
		var reviews []models.Review

		q := db.Model(&models.Review{}).
			Preload("User").
			Preload("MediaItem.Genre").
			Preload("Tags")

		if mode == "popular" {
			since := time.Now().AddDate(0, 0, -30)
			q = q.Where("reviews.created_at >= ? AND reviews.status = 'approved'", since).
				Order("likes_count DESC, created_at DESC")
		} else {
			if userID == nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Необходима авторизация"})
				return
			}
			followingSubQuery := db.Model(&models.Subscription{}).
				Select("following_id").
				Where("follower_id = ?", userID)
			q = q.Where("user_id IN (?) AND reviews.status = 'approved'", followingSubQuery).
				Order("created_at DESC")
		}

		q.Count(&total)
		q.Offset((page - 1) * limit).
			Limit(limit).
			Find(&reviews)

		markIsLiked(db, userID, reviews)

		c.JSON(http.StatusOK, gin.H{
			"reviews": reviews,
			"total":   total,
			"page":    page,
			"limit":   limit,
		})
	}
}
