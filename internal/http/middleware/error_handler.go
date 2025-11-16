package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/apierror"
	"go.uber.org/zap"
)

func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			var httpErr *apierror.AppError
			if errors.As(err, &httpErr) {
				c.JSON(httpErr.Status, apierror.ErrorResponse{
					Error: apierror.APIError{
						Code:    httpErr.Code,
						Message: httpErr.Message,
					},
				})
			} else {
				logger.Error("Unhandled apierror", zap.Error(err))
				c.JSON(500, apierror.ErrorResponse{
					Error: apierror.APIError{
						Code:    "INTERNAL_ERROR",
						Message: "internal server apierror",
					},
				})
			}
		}
	}
}
