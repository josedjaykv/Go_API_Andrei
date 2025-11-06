package controllers

import (
	"net/http"
	"strconv"

	"content-service/config"
	"content-service/models"

	"github.com/gin-gonic/gin"
)

// CreatePost maneja la creación de un nuevo post
// Recibe info del usuario desde headers enviados por el API Gateway
func CreatePost(c *gin.Context) {
	var input models.PostCreate

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Leer información del usuario desde headers (enviados por el Gateway)
	userIDStr := c.GetHeader("X-User-ID")
	username := c.GetHeader("X-User-Username")
	role := c.GetHeader("X-User-Role")

	// Convertir user ID a uint
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	userIDUint := uint(userID)

	// Crear el post con desnormalización
	post := models.Post{
		Title:          input.Title,
		Body:           input.Body,
		Media:          input.Media,
		AuthorID:       &userIDUint,
		AuthorUsername: username, // ← Desnormalización
		AuthorRole:     role,     // ← Desnormalización
		Anonymous:      false,
	}

	// Guardar en la base de datos
	if err := config.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"post": post.ToResponse()})
}

// CreateAnonymousPost maneja la creación de posts anónimos (Network Admins)
func CreateAnonymousPost(c *gin.Context) {
	var input models.PostCreate

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar que el usuario sea Network Admin (el Gateway ya validó esto)
	role := c.GetHeader("X-User-Role")
	if role != "network_admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only network admins can create anonymous posts"})
		return
	}

	// Crear post anónimo (sin author_id)
	post := models.Post{
		Title:          input.Title,
		Body:           input.Body,
		Media:          input.Media,
		AuthorID:       nil, // Sin autor
		AuthorUsername: "",  // Sin username
		AuthorRole:     "",  // Sin role
		Anonymous:      true,
	}

	// Guardar en la base de datos
	if err := config.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create anonymous post"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"post": post.ToResponse()})
}

// GetResistancePage retorna el feed público de posts
// Este endpoint NO requiere autenticación
func GetResistancePage(c *gin.Context) {
	var posts []models.Post

	// Obtener todos los posts ordenados por fecha (más recientes primero)
	if err := config.DB.Order("created_at DESC").Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	// Convertir a PostResponse
	var postsResponse []models.PostResponse
	for _, post := range posts {
		postsResponse = append(postsResponse, post.ToResponse())
	}

	c.JSON(http.StatusOK, gin.H{"posts": postsResponse})
}

// GetAllPosts retorna todos los posts (solo para Andrei)
// Incluye más detalles que GetResistancePage
func GetAllPosts(c *gin.Context) {
	var posts []models.Post

	if err := config.DB.Order("created_at DESC").Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	// Retornar posts completos (no usar ToResponse para que Andrei vea todo)
	c.JSON(http.StatusOK, gin.H{"posts": posts})
}

// GetPostByID retorna un post específico por ID
func GetPostByID(c *gin.Context) {
	postID := c.Param("id")
	id, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var post models.Post
	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"post": post.ToResponse()})
}

// DeletePost elimina un post (solo para Andrei)
func DeletePost(c *gin.Context) {
	postID := c.Param("id")
	id, err := strconv.ParseUint(postID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// Soft delete
	if err := config.DB.Delete(&models.Post{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post deleted successfully"})
}

// HealthCheck endpoint para verificar que el servicio está funcionando
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "content-service",
	})
}
