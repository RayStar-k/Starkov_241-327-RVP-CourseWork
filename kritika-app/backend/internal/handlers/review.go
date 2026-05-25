package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"kritika-backend/internal/models"
)

func GetReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var review models.Review
		if err := db.Preload("User").Preload("Tags").Preload("MediaItem.Genre").
			First(&review, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		if review.Status != "approved" {
			uid, ok := c.Get("userID")
			role, _ := c.Get("role")
			if !ok || (uid.(uuid.UUID) != review.UserID && role != "admin") {
				c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
				return
			}
		}
		if uid, ok := c.Get("userID"); ok {
			tmp := []models.Review{review}
			markIsLiked(db, uid, tmp)
			review.IsLiked = tmp[0].IsLiked
		}
		c.JSON(http.StatusOK, gin.H{"review": review})
	}
}

func markIsLiked(db *gorm.DB, userID interface{}, reviews []models.Review) {
	if len(reviews) == 0 || userID == nil {
		return
	}
	ids := make([]interface{}, len(reviews))
	for i, r := range reviews {
		ids[i] = r.ID
	}
	var liked []models.ReviewLike
	db.Where("user_id = ? AND review_id IN ?", userID, ids).Find(&liked)
	likedSet := make(map[string]struct{}, len(liked))
	for _, l := range liked {
		likedSet[l.ReviewID.String()] = struct{}{}
	}
	for i := range reviews {
		if _, ok := likedSet[reviews[i].ID.String()]; ok {
			reviews[i].IsLiked = true
		}
	}
}

func ListReviews(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50 {
			limit = 20
		}

		q := db.Model(&models.Review{}).
			Preload("User").Preload("Tags").
			Where("media_item_id = ? AND status = 'approved'", id)

		if c.DefaultQuery("sort", "date") == "rating" {
			q = q.Order("rating DESC, created_at DESC")
		} else {
			q = q.Order("created_at DESC")
		}

		var total int64
		q.Count(&total)

		var reviews []models.Review
		q.Offset((page - 1) * limit).Limit(limit).Find(&reviews)

		if uid, ok := c.Get("userID"); ok {
			markIsLiked(db, uid, reviews)
		}

		c.JSON(http.StatusOK, gin.H{
			"reviews": reviews,
			"total":   total,
			"page":    page,
			"limit":   limit,
		})
	}
}

type reviewInput struct {
	Rating    int      `json:"rating" binding:"required,min=1,max=10"`
	Body      string   `json:"body" binding:"required,min=1"`
	IsSpoiler bool     `json:"is_spoiler"`
	Tags      []string `json:"tags"`
}

func findOrCreateTags(db *gorm.DB, names []string) []models.Tag {
	result := make([]models.Tag, 0, len(names))
	seen := make(map[string]struct{})
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || len([]rune(name)) > 50 {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		var tag models.Tag
		db.Where("name = ?", name).FirstOrCreate(&tag, models.Tag{Name: name})
		result = append(result, tag)
		if len(result) >= 10 {
			break
		}
	}
	return result
}

func CreateReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		mediaID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный идентификатор произведения"})
			return
		}
		userID, _ := c.Get("userID")

		var existing models.Review
		if db.Where("user_id = ? AND media_item_id = ?", userID, mediaID).First(&existing).Error == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Вы уже написали рецензию на это произведение"})
			return
		}

		var input reviewInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте правильность заполнения полей"})
			return
		}

		review := models.Review{
			UserID:      userID.(uuid.UUID),
			MediaItemID: mediaID,
			Rating:      input.Rating,
			Body:        input.Body,
			IsSpoiler:   input.IsSpoiler,
			Status:      "pending",
		}

		review.Tags = findOrCreateTags(db, input.Tags)

		if err := db.Create(&review).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		db.Preload("User").Preload("Tags").First(&review, review.ID)
		c.JSON(http.StatusCreated, gin.H{"review": review})
	}
}

func UpdateReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		userID, _ := c.Get("userID")
		role, _ := c.Get("role")

		var review models.Review
		if err := db.First(&review, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		if review.UserID != userID.(uuid.UUID) && role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещён"})
			return
		}

		var input reviewInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте правильность заполнения полей"})
			return
		}

		review.Rating = input.Rating
		review.Body = input.Body
		review.IsSpoiler = input.IsSpoiler
		if role != "admin" {
			review.Status = "pending"
		}

		tags := findOrCreateTags(db, input.Tags)
		db.Model(&review).Association("Tags").Replace(tags)

		if err := db.Save(&review).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		db.Preload("User").Preload("Tags").First(&review, review.ID)
		c.JSON(http.StatusOK, gin.H{"review": review})
	}
}

func DeleteReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		userID, _ := c.Get("userID")
		role, _ := c.Get("role")

		var review models.Review
		if err := db.First(&review, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		if review.UserID != userID.(uuid.UUID) && role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ запрещён"})
			return
		}

		db.Model(&review).Association("Tags").Clear()
		if err := db.Delete(&review).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "deleted"})
	}
}

func LikeReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		reviewID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный идентификатор рецензии"})
			return
		}
		userID := c.MustGet("userID").(uuid.UUID)

		like := models.ReviewLike{UserID: userID, ReviewID: reviewID}
		result := db.Create(&like)
		if result.Error != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Вы уже оценили эту рецензию"})
			return
		}

		var review models.Review
		db.Select("likes_count").First(&review, "id = ?", reviewID)
		c.JSON(http.StatusOK, gin.H{"likes_count": review.LikesCount, "is_liked": true})
	}
}

func UnlikeReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		reviewID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный идентификатор рецензии"})
			return
		}
		userID := c.MustGet("userID").(uuid.UUID)

		like := models.ReviewLike{UserID: userID, ReviewID: reviewID}
		result := db.Delete(&like)
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Оценка не найдена"})
			return
		}

		var review models.Review
		db.Select("likes_count").First(&review, "id = ?", reviewID)
		c.JSON(http.StatusOK, gin.H{"likes_count": review.LikesCount, "is_liked": false})
	}
}

func AdminListPendingReviews(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50 {
			limit = 20
		}

		q := db.Model(&models.Review{}).
			Preload("User").Preload("Tags").Preload("MediaItem").
			Where("status = 'pending'").
			Order("created_at ASC")

		var total int64
		q.Count(&total)

		var reviews []models.Review
		q.Offset((page - 1) * limit).Limit(limit).Find(&reviews)

		c.JSON(http.StatusOK, gin.H{
			"reviews": reviews,
			"total":   total,
			"page":    page,
			"limit":   limit,
		})
	}
}

type moderateInput struct {
	Action string `json:"action" binding:"required,oneof=approve reject"`
}

func AdminModerateReview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var input moderateInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Укажите действие: approve или reject"})
			return
		}

		var review models.Review
		if err := db.First(&review, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		if input.Action == "approve" {
			review.Status = "approved"
		} else {
			review.Status = "rejected"
		}

		if err := db.Save(&review).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"review": review})
	}
}
