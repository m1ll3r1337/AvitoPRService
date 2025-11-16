package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/apierror"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/token"
)

type contextKey string

const (
	ContextPayload contextKey = "is_admin"
)

type TokenMaker interface {
	CreateToken(userID string, userType model.UserType, duration time.Duration) (string, *token.Payload, error)
	VerifyToken(token string) (*token.Payload, error)
}

func AuthMiddleware(maker TokenMaker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString := ctx.GetHeader("Authorization")
		if tokenString == "" {
			ctx.Error(apierror.NewNotAuthorizedError())
			ctx.Abort()
			return
		}

		if len(tokenString) > 7 && strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = tokenString[7:]
		}

		payload, err := maker.VerifyToken(tokenString)
		if err != nil {
			ctx.Error(apierror.NewNotAuthorizedError())
			ctx.Abort()
			return
		}

		ctx.Set(ContextPayload, payload)
		ctx.Next()
	}
}
