package handlers

import (
	"fullstack-blog/backend/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PostsHandler 封装了 post 相关的依赖
type PostsHandler struct {
	DB *gorm.DB
}

// NewPostsHandler 创建一个新的 PostsHandler
func NewPostsHandler(db *gorm.DB) *PostsHandler {
	return &PostsHandler{DB: db}
}

// CreatePost 创建一篇新文章
func (h *PostsHandler) CreatePost(c *gin.Context) {
	var newPost models.Post
	if err := c.ShouldBindJSON(&newPost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// 简单的验证
	if newPost.Title == "" || newPost.Content == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title and content cannot be empty"})
		return
	}

	if err := h.DB.Create(&newPost).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}
	c.JSON(http.StatusCreated, newPost)
}

// GetAllPosts 获取所有文章
func (h *PostsHandler) GetAllPosts(c *gin.Context) {
	var posts []models.Post
	if err := h.DB.Order("created_at desc").Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve posts"})
		return
	}
	c.JSON(http.StatusOK, posts)
}

// GetPostByID 获取单篇文章
func (h *PostsHandler) GetPostByID(c *gin.Context) {
	var post models.Post
	id := c.Param("id")

	if err := h.DB.First(&post, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve post"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// UpdatePost 更新一篇文章
func (h *PostsHandler) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := h.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	var updatedPost models.Post
	if err := c.ShouldBindJSON(&updatedPost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	post.Title = updatedPost.Title
	post.Content = updatedPost.Content

	if err := h.DB.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}
	c.JSON(http.StatusOK, post)
}

// DeletePost 删除一篇文章
func (h *PostsHandler) DeletePost(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := h.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	if err := h.DB.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}
