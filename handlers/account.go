package handlers

import (
	"encoding/json"
	"net/http"

	"backend-gin/database"
	"backend-gin/models"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type UpdateAccountRequest struct {
	FullName       *string               `json:"full_name"`
	Bio            *string               `json:"bio"`
	Pronouns       *string               `json:"pronouns"`
	Company        *string               `json:"company"`
	Telegram       *string               `json:"telegram"`
	SocialAccounts []map[string]string   `json:"social_accounts"` // arbitrary list of { label, url }
}

type ChangeUsernameRequest struct {
	NewUsername string `json:"new_username" binding:"required"`
}

// GET /api/account/me
func GetMyAccountHandler(c *gin.Context) {
	userIfc, ok := c.Get("user")
	if !ok { c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"}); return }
	user := userIfc.(*models.User)

	var socials interface{}
	if len(user.SocialAccounts) > 0 {
		_ = json.Unmarshal(user.SocialAccounts, &socials)
	}
	name := ""
	if user.Name != nil { name = *user.Name }
	c.JSON(http.StatusOK, gin.H{
		"email": user.Email,
		"username": name,
		"full_name": user.FullName,
		"bio": user.Bio,
		"pronouns": user.Pronouns,
		"company": user.Company,
		"telegram": user.Telegram,
		"social_accounts": socials,
		"balance": user.Balance,
	})
}

// PUT /api/account
func UpdateMyAccountHandler(c *gin.Context) {
	userIfc, ok := c.Get("user")
	if !ok { c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"}); return }
	user := userIfc.(*models.User)

	var req UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request tidak valid"})
		return
	}

	if req.FullName != nil { user.FullName = req.FullName }
	if req.Bio != nil { user.Bio = *req.Bio }
	if req.Pronouns != nil { user.Pronouns = *req.Pronouns }
	if req.Company != nil { user.Company = *req.Company }
	if req.Telegram != nil { user.Telegram = *req.Telegram }
	if req.SocialAccounts != nil {
		b, _ := json.Marshal(req.SocialAccounts)
		user.SocialAccounts = datatypes.JSON(b)
	}
	if err := database.DB.Save(user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// POST /api/account/change-username
// Deducts Rp100.000 from balance and updates unique username
func ChangeUsernamePaidHandler(c *gin.Context) {
	userIfc, ok := c.Get("user")
	if !ok { c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"}); return }
	user := userIfc.(*models.User)

	var req ChangeUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.NewUsername == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username baru wajib diisi"})
		return
	}

	// Check sufficient balance: price 100000 IDR
	const price = 100000.0
	if user.Balance < price {
		c.JSON(http.StatusPaymentRequired, gin.H{"error": "Saldo tidak cukup. Butuh Rp.100.000"})
		return
	}

	// Check username availability
	var count int64
	database.DB.Model(&models.User{}).Where("name = ?", req.NewUsername).Count(&count)
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Username sudah digunakan"})
		return
	}

	// Update within transaction: deduct balance then set username
	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.User{}).Where("id = ?", user.ID).
			Updates(map[string]interface{}{"balance": gorm.Expr("balance - ?", price)}).Error; err != nil {
			return err
		}
		// set username
		if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Update("name", req.NewUsername).Error; err != nil {
			return err
		}
		user.Balance -= price
		name := req.NewUsername
		user.Name = &name
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memproses perubahan username"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "new_username": req.NewUsername, "balance": user.Balance})
}

// Public projection used by GetPublicUserProfileHandler will include new fields
func BuildPublicProfile(u *models.User) gin.H {
	var socials interface{}
	if len(u.SocialAccounts) > 0 { _ = json.Unmarshal(u.SocialAccounts, &socials) }
	name := ""
	if u.Name != nil { name = *u.Name }
	return gin.H{
		"username": name,
		"full_name": u.FullName,
		"bio": u.Bio,
		"pronouns": u.Pronouns,
		"company": u.Company,
		"telegram": u.Telegram,
		"social_accounts": socials,
		"avatar_url": u.AvatarURL,
		"id": u.ID,
	}
}
