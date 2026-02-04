package social

import (
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"tbo_backend/utils"

	"github.com/gofiber/fiber/v2"
)

func FetchPeople(c *fiber.Ctx) error {

	// handling exception
	defer utils.HandleHttpPanic(c)

	// declare the auth object
	authObj := objects.FetchPeopleReq{}

	// Parse the JSON request body into the User struct
	if err := c.BodyParser(&authObj); err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	people, err := social.GetPeople(&authObj)

	if err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	return c.Status(fiber.StatusOK).JSON(objects.PeopleResponse{
		Status: true,
		Data:   people,
	})
}
