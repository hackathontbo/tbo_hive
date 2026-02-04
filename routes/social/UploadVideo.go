package social

import (
	"fmt"
	"path/filepath"
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"tbo_backend/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func UploadVideo(c *fiber.Ctx) error {

	defer utils.HandleHttpPanic(c)

	// 1. Parse multipart form
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	// 2. Get Caption (shared for all images in this request)
	caption := ""
	if values := form.Value["caption"]; len(values) > 0 {
		caption = values[0]
	}

	// 3. Get all files under the "image" key
	files := form.File["video"]
	if len(files) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(objects.Response{
			Status: false,
			Msg:    objects.ImageFileRequired,
		})
	}

	// 4. Get upload type as posts or stories
	uploadType := ""
	if values := form.Value["upload_type"]; len(values) > 0 {
		uploadType = values[0]
	}

	userId := c.Locals("userId").(string)
	var uploadedNames []string

	// 5. Iterate and save each file
	for _, fileHeader := range files {
		// Generate a new UUID v4 for each file
		id := uuid.New()

		// It's cleaner to use the UUID as the name and keep the original extension
		ext := filepath.Ext(fileHeader.Filename)
		videoName := fmt.Sprintf("%s%s", id.String(), ext)

		savePath := objects.ConfigObj.LocalPath.Videos + "/" + videoName

		if err := c.SaveFile(fileHeader, savePath); err != nil {
			// In production, you might want to delete previously saved files
			// from this loop if one fails (Rollback)
			return c.Status(fiber.StatusInternalServerError).JSON(objects.Response{
				Status: false,
				Msg:    objects.DefaultResp,
			})
		}

		uploadedNames = append(uploadedNames, videoName)
	}

	// 5. Update Database
	// Note: You likely need a new query method 'UpdateMultiplePhotos'
	// to handle the slice of strings 'uploadedNames'
	ok := social.UpdateMultipleMediasParallel(userId, uploadedNames, &caption, "videos", uploadType)
	if !ok {
		return c.Status(fiber.StatusInternalServerError).JSON(objects.Response{
			Status: false,
			Msg:    objects.DefaultResp,
		})
	}

	return c.Status(fiber.StatusOK).JSON(objects.Response{
		Status: true,
		Msg:    objects.UploadPostsSuccess,
	})
}
