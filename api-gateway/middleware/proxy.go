package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProxyRequest hace un proxy de la petición a un microservicio
// y agrega headers con información del usuario autenticado
func ProxyRequest(targetServiceURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Construir la URL completa del servicio destino
		targetURL := targetServiceURL + c.Request.URL.Path
		if c.Request.URL.RawQuery != "" {
			targetURL += "?" + c.Request.URL.RawQuery
		}

		// Leer el body de la petición original
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes)) // Restaurar el body
		}

		// Crear la nueva petición HTTP
		req, err := http.NewRequest(c.Request.Method, targetURL, bytes.NewBuffer(bodyBytes))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create proxy request"})
			c.Abort()
			return
		}

		// Copiar headers de la petición original
		for key, values := range c.Request.Header {
			for _, value := range values {
				req.Header.Add(key, value)
			}
		}

		// Agregar headers con información del usuario (si está autenticado)
		if userID, exists := c.Get("user_id"); exists {
			req.Header.Set("X-User-ID", strconv.FormatUint(uint64(userID.(uint)), 10))
		}
		if email, exists := c.Get("email"); exists {
			req.Header.Set("X-User-Email", email.(string))
		}
		if role, exists := c.Get("role"); exists {
			req.Header.Set("X-User-Role", role.(string))
		}
		if username, exists := c.Get("username"); exists {
			req.Header.Set("X-User-Username", username.(string))
		}

		// Realizar la petición al microservicio
		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("Failed to reach service: %v", err)})
			c.Abort()
			return
		}
		defer resp.Body.Close()

		// Leer la respuesta del microservicio
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read service response"})
			c.Abort()
			return
		}

		// Copiar headers de la respuesta del microservicio
		for key, values := range resp.Header {
			for _, value := range values {
				c.Header(key, value)
			}
		}

		// Enviar la respuesta al cliente con el status code original
		c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), responseBody)
	}
}
