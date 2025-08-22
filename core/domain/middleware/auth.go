package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/logger"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/security"
)

const SERVICE_HEADER = "x-smartreg-service-name"

func AuthMiddleware(secretKey string, skipPaths ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// skip auth check for given endpoints
		for _, path := range skipPaths {
			if strings.HasSuffix(c.Request.URL.Path, path) {
				c.Next()
				return
			}
		}

		// get auth header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Log.Error("authorization header missing")
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// split the header to get type and token
		authParts := strings.SplitN(authHeader, " ", 2)
		if authParts[0] != "Bearer" {
			logger.Log.Errorf("authorization type not supported - %s", authParts[0])
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// validate the token
		claims, err := security.ParseToken(authParts[1], secretKey)
		if err != nil {
			logger.Log.Errorf("JWT parsing error - %v", err)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// check if service header is set
		if serviceName := c.GetHeader(SERVICE_HEADER); serviceName != "" {
			// if serviceName does not match with subject in claims then token is invalid
			if !strings.EqualFold(claims.Subject, serviceName) {
				logger.Log.Errorf("Service token not valid")
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			claims.Roles = append(claims.Roles, security.RoleService)
		}

		// set the claims to req context
		c.Set("claims", claims)
		c.Next()
	}
}
