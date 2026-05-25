package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"kritika-backend/internal/models"
)

 func resolveUser(db *gorm.DB, param string) (*models.User, error) {
	var user models.User
	var err error
	if _, parseErr := uuid.Parse(param); parseErr == nil {
		err = db.First(&user, "id = ?", param).Error
	} else {
		err = db.Where("username = ?", param).First(&user).Error
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := resolveUser(db, c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		var followerCount, followingCount, reviewCount int64
		db.Model(&models.Subscription{}).Where("following_id = ?", user.ID).Count(&followerCount)
		db.Model(&models.Subscription{}).Where("follower_id = ?", user.ID).Count(&followingCount)
		db.Model(&models.Review{}).Where("user_id = ? AND status = 'approved'", user.ID).Count(&reviewCount)

		var avgRating *float64
		db.Model(&models.Review{}).
			Select("ROUND(AVG(rating)::numeric, 1)").
			Where("user_id = ? AND status = 'approved'", user.ID).
			Scan(&avgRating)

		isFollowing := false
		if uid, exists := c.Get("userID"); exists {
			var sub models.Subscription
			isFollowing = db.Where("follower_id = ? AND following_id = ?", uid, user.ID).First(&sub).Error == nil
		}

		c.JSON(http.StatusOK, gin.H{
			"user":          user,
			"followers":     followerCount,
			"following":     followingCount,
			"reviews_count": reviewCount,
			"avg_rating":    avgRating,
			"is_following":  isFollowing,
		})
	}
}

type updateMeInput struct {
	Nickname *string `json:"nickname" binding:"omitempty,min=1,max=50"`
	Bio      *string `json:"bio"`
}

func UpdateMe(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")
		var user models.User
		if err := db.First(&user, "id = ?", userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		var input updateMeInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Nickname != nil {
			user.Nickname = *input.Nickname
		}
		if input.Bio != nil {
			user.Bio = input.Bio
		}

		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func UploadAvatar(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")
		var user models.User
		if err := db.First(&user, "id = ?", userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		url, err := saveUploadedFile(c.Request, "avatar", "avatars")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		removeOldFile(user.AvatarURL)
		user.AvatarURL = &url
		db.Save(&user)
		c.JSON(http.StatusOK, gin.H{"avatar_url": url})
	}
}

func ExportReviews(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("userID")

		var reviews []models.Review
		db.Preload("MediaItem").Preload("Tags").
			Where("user_id = ?", userID).
			Order("created_at DESC").
			Find(&reviews)

		c.Header("Content-Type", "text/csv; charset=utf-8")
		c.Header("Content-Disposition", `attachment; filename="reviews.csv"`)
		c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

		w := csv.NewWriter(c.Writer)
		w.Write([]string{"ID", "Произведение", "Тип", "Оценка", "Текст рецензии", "Спойлер", "Дата"})

		for _, r := range reviews {
			title, mediaType := "", ""
			if r.MediaItem != nil {
				title = r.MediaItem.Title
				mediaType = r.MediaItem.Type
			}
			spoiler := "Нет"
			if r.IsSpoiler {
				spoiler = "Да"
			}
			w.Write([]string{
				r.ID.String(), title, mediaType,
				strconv.Itoa(r.Rating), r.Body,
				spoiler, r.CreatedAt.Format(time.RFC3339),
			})
		}
		w.Flush()
	}
}

func Follow(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		followerID, _ := c.Get("userID")
		followingID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный идентификатор"})
			return
		}
		if followerID.(uuid.UUID) == followingID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Нельзя подписаться на себя"})
			return
		}

		sub := models.Subscription{FollowerID: followerID.(uuid.UUID), FollowingID: followingID}
		if err := db.Create(&sub).Error; err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Вы уже подписаны"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "following"})
	}
}

func Unfollow(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		followerID, _ := c.Get("userID")
		followingID := c.Param("id")
		db.Delete(&models.Subscription{}, "follower_id = ? AND following_id = ?", followerID, followingID)
		c.JSON(http.StatusOK, gin.H{"message": "unfollowed"})
	}
}

func ListFollowers(db *gorm.DB) gin.HandlerFunc {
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

		var subs []models.Subscription
		db.Preload("Follower").
			Where("following_id = ?", id).
			Order("created_at DESC").
			Offset((page-1)*limit).Limit(limit).
			Find(&subs)

		users := make([]models.User, 0, len(subs))
		for _, s := range subs {
			if s.Follower != nil {
				users = append(users, *s.Follower)
			}
		}
		c.JSON(http.StatusOK, gin.H{"users": users})
	}
}

func ListFollowing(db *gorm.DB) gin.HandlerFunc {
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

		var subs []models.Subscription
		db.Preload("Following").
			Where("follower_id = ?", id).
			Order("created_at DESC").
			Offset((page-1)*limit).Limit(limit).
			Find(&subs)

		users := make([]models.User, 0, len(subs))
		for _, s := range subs {
			if s.Following != nil {
				users = append(users, *s.Following)
			}
		}
		c.JSON(http.StatusOK, gin.H{"users": users})
	}
}

func GetUserReviews(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := resolveUser(db, c.Param("id"))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50 {
			limit = 20
		}

		uid, _ := c.Get("userID")
		role, _ := c.Get("role")
		isOwnerOrAdmin := role == "admin" || (uid != nil && uid.(uuid.UUID) == user.ID)

		q := db.Model(&models.Review{}).
			Preload("MediaItem.Genre").Preload("Tags").
			Where("user_id = ?", user.ID)

		if !isOwnerOrAdmin {
			q = q.Where("status = 'approved'")
		}

		var total int64
		q.Count(&total)

		var reviews []models.Review
		q.Order("created_at DESC").Offset((page-1)*limit).Limit(limit).Find(&reviews)

		c.JSON(http.StatusOK, gin.H{"reviews": reviews, "total": total, "page": page, "limit": limit})
	}
}

func AdminListUsers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		search := c.Query("search")
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 50 {
			limit = 20
		}

		q := db.Model(&models.User{})
		if search != "" {
			like := "%" + search + "%"
			q = q.Where("username ILIKE ? OR nickname ILIKE ? OR email ILIKE ?", like, like, like)
		}

		var total int64
		q.Count(&total)

		var users []models.User
		q.Order("created_at DESC").Offset((page-1)*limit).Limit(limit).Find(&users)

		c.JSON(http.StatusOK, gin.H{"users": users, "total": total, "page": page, "limit": limit})
	}
}

type adminUpdateUserInput struct {
	Nickname string `json:"nickname" binding:"required,min=1,max=50"`
	Role     string `json:"role" binding:"required,oneof=user admin"`
}

func AdminUpdateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var user models.User
		if err := db.First(&user, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		var input adminUpdateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user.Nickname = input.Nickname
		user.Role = input.Role
		if err := db.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

func AdminBlockUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := db.Model(&models.User{}).Where("id = ?", id).Update("is_blocked", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "blocked"})
	}
}

func AdminUnblockUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := db.Model(&models.User{}).Where("id = ?", id).Update("is_blocked", false).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "unblocked"})
	}
}
