package middleware

import (
	"net/http"

	"billing-service/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidationMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Set("validator", validate)
		c.Next()
	})
}

func ValidateStruct(c *gin.Context, obj interface{}) bool {
	if err := validate.Struct(obj); err != nil {
		var errors []models.Error
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, models.Error{
				Code:        "VALIDATION_ERROR",
				Message:     getValidationMessage(err),
				Description: err.Error(),
				Params: []models.Param{
					{Key: "field", Value: err.Field()},
					{Key: "tag", Value: err.Tag()},
					{Key: "value", Value: err.Value().(string)},
				},
			})
		}
		c.JSON(http.StatusBadRequest, errors)
		return false
	}
	return true
}

func getValidationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return err.Field() + " is required"
	case "min":
		return err.Field() + " must be at least " + err.Param() + " characters"
	case "max":
		return err.Field() + " must be at most " + err.Param() + " characters"
	case "len":
		return err.Field() + " must be exactly " + err.Param() + " characters"
	case "email":
		return err.Field() + " must be a valid email address"
	case "uuid":
		return err.Field() + " must be a valid UUID"
	default:
		return err.Field() + " is invalid"
	}
}

func ErrorHandler() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			c.JSON(http.StatusInternalServerError, models.Error{
				Code:        "INTERNAL_SERVER_ERROR",
				Message:     "An internal server error occurred",
				Description: err.Error(),
			})
		}
	})
}