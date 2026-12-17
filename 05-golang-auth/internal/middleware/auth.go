package middleware

import (
	"go-auth/internal/auth"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// store our auth data info -> into gin context
const (
	ctxUserIDKey = "auth.userId"
	ctxRoleKey   = "auth.role"
)

// AuthRequired => Authorization : `Bearer {token}`
func AuthRequired(jwtSecret string) gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		authHeader := strings.TrimSpace(ginCtx.GetHeader("Authorization"))

		if authHeader == "" {
			ginCtx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Authorization header is required",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 {
			ginCtx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Authorization header is invalid",
			})
			return
		}

		scheme := strings.TrimSpace(parts[0])      // like Bearer
		tokenString := strings.TrimSpace(parts[1]) // like the actual token ezygladsfj...

		if !strings.EqualFold(scheme, "Bearer") {
			ginCtx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Authorization scheme must be Bearer",
			})
			return
		}
		if tokenString == "" {
			ginCtx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Missing Token string",
			})
			return
		}

		claims, error := auth.ParseToken(jwtSecret, tokenString)
		if error != nil {
			ginCtx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Invalid or expired Token",
			})
			return
		}

		// set our authentication keys
		ginCtx.Set(ctxUserIDKey, claims.Subject)
		ginCtx.Set(ctxRoleKey, claims.Role)

		// call the next handler after auth-ing
		ginCtx.Next()
	}
}

func getAuthValue(ginCtx *gin.Context, key string) (string, bool) {
	result, ok := ginCtx.Get(key)
	if !ok {
		return "", false
	}

	value, ok := result.(string)
	if !ok {
		return "", false
	}

	return value, true
}

func GetUserID(ginCtx *gin.Context) (string, bool) {
	return getAuthValue(ginCtx, ctxUserIDKey)
}

func GetRole(ginCtx *gin.Context) (string, bool) {
	return getAuthValue(ginCtx, ctxRoleKey)
}
