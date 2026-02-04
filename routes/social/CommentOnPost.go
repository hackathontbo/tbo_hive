package social

import (
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"tbo_backend/utils"
	"tbo_backend/validations"

	"github.com/gofiber/fiber/v2"
)

func CommentOnPost(c *fiber.Ctx) error {

	// handling exception
	defer utils.HandleHttpPanic(c)

	// declare the auth object
	authObj := objects.CommentOnPostReq{}

	// Parse the JSON request body into the User struct
	if err := c.BodyParser(&authObj); err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// validate the requests
	valid := validations.ValidateCommentPosts(&authObj)
	if !valid.Status {
		return c.Status(fiber.StatusOK).JSON(valid)
	}

	// insert into database
	// get user id from context
	userId := c.Locals("userId").(string)

	// query on scylladb to insert comment
	status := social.CommentOnPosts(&authObj, &userId)
	if !status {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// return response
	return c.Status(fiber.StatusOK).JSON(objects.Response{
		Status: true,
		Msg:    objects.CommentPostedSuccessfully,
	})
}
