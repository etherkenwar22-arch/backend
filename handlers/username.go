package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"backend-gin/database"
	"backend-gin/dto"
	"backend-gin/models"
)

func CreateUsernameHandler(c *gin.Context) {
    userCtx, exists := c.Get("user")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
        return
    }

    user := userCtx.(*models.User) // ✅ cast ke models.User

    var req dto.CreateUsernameRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid"})
        return
    }

    // Validasi passphrase: 1-12 kata
    words := strings.Fields(req.Passphrase)
    if len(words) == 0 || len(words) > 12 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Kata sandi transfer harus 1-12 kata"})
        return
    }

    // Proteksi: hanya boleh set jika belum di-set sebelumnya
    if (user.Name != nil && *user.Name != "") || user.TransferPasswordHash != "" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Kredensial sudah pernah di-set dan tidak bisa diubah"})
        return
    }

    // Cek username sudah dipakai user lain
    var existingUser models.User
    if database.DB.Where("name = ?", req.Username).First(&existingUser).Error == nil {
        c.JSON(http.StatusConflict, gin.H{"error": "Username sudah digunakan"})
        return
    }

    // Hash passphrase
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Passphrase), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses kata sandi transfer"})
        return
    }

    user.Name = &req.Username
    user.TransferPasswordHash = string(hash)

    if err := database.DB.Save(user).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan kredensial"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "user": gin.H{
            "email":      user.Email,
            "name":       *user.Name,
            "avatar_url": user.AvatarURL,
        },
        "setup_completed": true,
    })
}
