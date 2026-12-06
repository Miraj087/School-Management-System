package middleware

import (
	"net/http"
	"strings"

	"school-management/utils"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
 header:= c.GetHeader("Authorization")
 if!strings.HasPrefix(header, "Bearer ") {
 c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "লগইন করা নেই"})
 return
}

 userID, role, err:= utils.ParseToken(strings.TrimPrefix(header, "Bearer "))
 if err!= nil {
 c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token সঠিক নয় বা মেয়াদ শেষ"})
 return
}

 c.Set("user_id", userID)
 c.Set("role", role)
 c.Next()
}
}