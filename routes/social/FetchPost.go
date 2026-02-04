package social

import (
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"tbo_backend/utils"

	"github.com/gofiber/fiber/v2"
)

func FetchPost(c *fiber.Ctx) error {

	// handling exception
	defer utils.HandleHttpPanic(c)

	userId := c.Locals("userId").(string)

	// fetch stories from database
	stories, err := social.GetFollowedStories(userId, "posts")
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	return c.Status(fiber.StatusOK).JSON(objects.StoriesResponse{
		Status: true,
		Data:   stories,
	})
}
