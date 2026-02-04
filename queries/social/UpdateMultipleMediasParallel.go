package social

import (
	"fmt"
	"sync"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
	"time"

	"github.com/google/uuid"
)

func UpdateMultipleMediasParallel(userId string, medias []string, caption *string, postsType string, uploadType string) bool {
	// 1. Handle potential panic and ensure we don't leak resources
	defer utils.HandlePanic()

	var wg sync.WaitGroup
	// Buffer the channel to prevent goroutines from blocking on send
	errChan := make(chan error, len(medias))

	postId := uuid.New()
	query := fmt.Sprintf("INSERT INTO %s (post_id, media, created_at, caption, user_id, posts_type, upload_type) VALUES (?, ?, ?, ?, ?, ?, ?)", objects.PostsCollection)
	now := time.Now()

	// 2. Safe dereferencing of caption
	var captionVal string
	if caption != nil {
		captionVal = *caption
	}

	for _, media := range medias {
		wg.Add(1)

		// 3. Pass all variables as arguments to the goroutine
		// to avoid closure capture issues with pointers
		go func(postId uuid.UUID, name string, uId string, cap string, postsType string, uploadType string) {
			defer wg.Done()

			if err := clients.ScyllaSession.Query(query, postId, name, now, cap, uId, postsType, uploadType).Exec(); err != nil {
				fmt.Printf("Scylla Parallel Insert Error: %v\n", err)
				errChan <- err
			}
		}(postId, media, userId, captionVal, postsType, uploadType)
	}

	wg.Wait()
	close(errChan)

	// 4. Return true only if no errors were reported
	return len(errChan) == 0
}
