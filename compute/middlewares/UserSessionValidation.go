package middlewares

import (
	"fmt"
	"strings"
	"tbo_backend/objects"
	"tbo_backend/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func UserSessionValidation(c *fiber.Ctx) error {
	defer utils.HandleHttpPanic(c)

	var token string

	// 1. Try getting token from Headers
	headers := c.GetReqHeaders()
	if auth, ok := headers["Authorization"]; ok && len(auth) > 0 {
		parts := strings.Split(auth[0], " ")
		if len(parts) == 2 {
			token = parts[1]
		}
	}

	// 2. Fallback: Try getting token from Query Param (Required for Browser WebSockets)
	if token == "" {
		token = c.Query("token")
	}

	// 3. If still empty, return Unauthorized
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(objects.Response{
			Status: false,
			Msg:    objects.InvalidAuthorization,
		})
	}

	userClaims := &objects.UserClaims{}
	_, err := jwt.ParseWithClaims(token, userClaims, func(token *jwt.Token) (interface{}, error) {
		// Ensure that the signing method is HMAC and not something else
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(objects.ConfigObj.SecretKey), nil
	})

	if err != nil {
		println(err.Error())
		return c.Status(fiber.StatusUnauthorized).JSON(objects.Response{
			Status: false,
			Msg:    objects.InvalidAuthorization,
		})
	}

	c.Locals("userId", userClaims.UserId)
	c.Locals("name", userClaims.Name)

	return c.Next()
}
