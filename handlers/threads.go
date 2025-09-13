package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"backend-gin/database"
	"backend-gin/dto"
	"backend-gin/models"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

type ThreadListItem struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Username  string `json:"username"`
	Category  string `json:"category"`
	CreatedAt int64  `json:"created_at"`
}

func GetCategoriesHandler(c *gin.Context) {
	var cats []models.Category
	if err := database.DB.Order("name asc").Find(&cats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca kategori"})
		return
	}
	out := make([]gin.H, 0, len(cats))
	for _, cat := range cats {
		out = append(out, gin.H{"slug": cat.Slug, "name": cat.Name, "description": cat.Description})
	}
	c.JSON(http.StatusOK, gin.H{"categories": out})
}

func GetThreadsByCategoryHandler(c *gin.Context) {
	slug := c.Param("slug")
	cat := models.Category{}
	if err := database.DB.Where("slug = ?", slug).First(&cat).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "kategori tidak ditemukan"})
		return
	}
	var threads []models.Thread
	if err := database.DB.Preload("User").Where("category_id = ?", cat.ID).Order("created_at desc").Limit(100).Find(&threads).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca threads"})
		return
	}
	items := make([]ThreadListItem, 0, len(threads))
	for _, t := range threads {
		uname := ""
		if t.User.Name != nil {
			uname = *t.User.Name
		}
		items = append(items, ThreadListItem{
			ID:        t.ID,
			Title:     t.Title,
			Summary:   t.Summary,
			Username:  uname,
			Category:  cat.Slug,
			CreatedAt: t.CreatedAt.Unix(),
		})
	}
	c.JSON(http.StatusOK, gin.H{"category": cat.Slug, "threads": items})
}

func GetThreadDetailHandler(c *gin.Context) {
	id := c.Param("id")
	thr := models.Thread{}
	if err := database.DB.Preload("User").Preload("Category").First(&thr, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "thread tidak ditemukan"})
		return
	}
	uname := ""
	if thr.User.Name != nil {
		uname = *thr.User.Name
	}
	// Decode JSON blobs to proper JSON objects in response
	var content interface{}
	_ = json.Unmarshal(thr.ContentJSON, &content)
	var meta interface{}
	_ = json.Unmarshal(thr.Meta, &meta)

	c.JSON(http.StatusOK, gin.H{
		"id":          thr.ID,
		"title":       thr.Title,
		"summary":     thr.Summary,
		"content_type": thr.ContentType,
		"content":     content,
		"telegram":    meta["telegram"],
		"created_at":  thr.CreatedAt.Unix(),
		"user": gin.H{
			"username":   uname,
			"avatar_url": thr.User.AvatarURL,
			"id":         thr.UserID,
		},
		"category": gin.H{"slug": thr.Category.Slug, "name": thr.Category.Name},
	})
}

func CreateThreadHandler(c *gin.Context) {
	userIfc, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	user := userIfc.(*models.User)

	var req dto.CreateThreadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request tidak valid"})
		return
	}
	if req.Telegram == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Contact telegram wajib diisi"})
		return
	}
	req.ContentType = strings.ToLower(req.ContentType)
	if req.ContentType == "" {
		req.ContentType = "table"
	}

	cat := models.Category{}
	if err := database.DB.Where("slug = ?", req.CategorySlug).First(&cat).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kategori tidak ditemukan"})
		return
	}

	// Masukkan telegram ke meta JSON
	meta := req.Meta
	if meta == nil {
		meta = make(map[string]interface{})
	}
	meta["telegram"] = req.Telegram

	contentJSON := datatypes.JSON([]byte("{}"))
	if req.Content != nil {
		b, _ := json.Marshal(req.Content)
		contentJSON = datatypes.JSON(b)
	}
	metaJSON := datatypes.JSON([]byte("{}"))
	if meta != nil {
		b, _ := json.Marshal(meta)
		metaJSON = datatypes.JSON(b)
	}

	thr := models.Thread{
		CategoryID:  cat.ID,
		UserID:      user.ID,
		Title:       req.Title,
		Summary:     req.Summary,
		ContentType: req.ContentType,
		ContentJSON: contentJSON,
		Meta:        metaJSON,
	}
	if err := database.DB.Create(&thr).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat thread"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": thr.ID})
}
