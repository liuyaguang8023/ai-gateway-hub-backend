package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/ai-gateway-hub/backend/internal/model"
	"github.com/ai-gateway-hub/backend/internal/pkg/apperror"
)

// Claims represents JWT token claims.
type Claims struct {
	TenantID string `json:"tenantId"`
	UserID   string `json:"userId"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWTSecret is set at startup from config.
var JWTSecret string

// JWTAuth middleware validates JWT tokens from Authorization header.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c)
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "未提供认证令牌",
			})
			c.Abort()
			return
		}

		claims, err := parseJWT(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "认证令牌无效或已过期",
			})
			c.Abort()
			return
		}

		c.Set("tenantId", claims.TenantID)
		c.Set("userId", claims.UserID)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// APIKeyAuth middleware validates API keys from Authorization header.
func APIKeyAuth(keyValidator func(keyHash string) (*model.ApiKey, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c)
		if tokenStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "未提供 API Key",
			})
			c.Abort()
			return
		}

		// Validate the API key
		apiKey, err := keyValidator(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "API Key 无效或已过期",
			})
			c.Abort()
			return
		}

		c.Set("tenantId", apiKey.TenantID)
		c.Set("apiKeyId", apiKey.ID)
		c.Set("scope", string(apiKey.Scope))
		c.Set("authMethod", "apikey")

		c.Next()
	}
}

// GetTenantID extracts tenant ID from context.
func GetTenantID(c *gin.Context) (string, error) {
	id, exists := c.Get("tenantId")
	if !exists {
		return "", apperror.AuthError("未认证")
	}
	return id.(string), nil
}

// GetUserID extracts user ID from context.
func GetUserID(c *gin.Context) (string, error) {
	id, exists := c.Get("userId")
	if !exists {
		return "", apperror.AuthError("未认证")
	}
	return id.(string), nil
}

// GetRole extracts user role from context.
func GetRole(c *gin.Context) string {
	role, exists := c.Get("role")
	if !exists {
		return ""
	}
	return role.(string)
}

// GenerateJWT creates a new JWT token.
func GenerateJWT(tenantID, userID, role string) (string, error) {
	claims := &Claims{
		TenantID: tenantID,
		UserID:   userID,
		Role:     role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

// parseJWT validates and parses a JWT token.
func parseJWT(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperror.AuthError("签名算法不匹配")
		}
		return []byte(JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, apperror.AuthError("令牌无效")
	}

	return claims, nil
}

// extractBearerToken extracts token from Authorization header.
func extractBearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		// Also check query param (for WebSocket)
		auth = c.Query("token")
		if auth != "" {
			return auth
		}
		return ""
	}

	parts := strings.SplitN(auth, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}

	return auth
}
