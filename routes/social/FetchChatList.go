package social

import (
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"tbo_backend/utils"
	"tbo_backend/validations"

	"github.com/gofiber/fiber/v2"
)

func FetchChatList(c *fiber.Ctx) error {

	// handling exception
	defer utils.HandleHttpPanic(c)

	// declare the auth object
	authObj := objects.FetchChatListReq{}

	// Parse the JSON request body into the User struct
	if err := c.BodyParser(&authObj); err != nil {
		return c.Status(fiber.StatusOK).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// valdiate the requests
	valid := validations.ValidateChatList(&authObj)
	if !valid.Status {
		return c.Status(fiber.StatusOK).JSON(valid)
	}

	userId := c.Locals("userId").(string)

	// fetch chats of that user
	status := social.FetchChats(&userId, &authObj.FriendID, &authObj.ChatID)

	println(status)

	return c.Status(fiber.StatusOK).JSON(objects.Response{
		Status: false,
		Msg:    objects.DefaultResp,
	})
}
