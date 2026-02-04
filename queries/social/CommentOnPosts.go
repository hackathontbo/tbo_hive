package social

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
	"time"

	"github.com/google/uuid"
)

func CommentOnPosts(obj *objects.CommentOnPostReq, userId *string) bool {
	// 1. Recover from potential panics during database execution
	defer utils.HandlePanic()

	// 2. Prepare the CQL Query
	// We use the collection name from your objects package
	query := fmt.Sprintf(`
        INSERT INTO %s (post_id, created_at, comment_id, user_id, comment_text) 
        VALUES (?, ?, ?, ?, ?)`, objects.CommentsCollection)

	// 3. Generate unique identifiers and current timestamp
	commentId := uuid.New()
	now := time.Now()

	// 4. Execute the query
	// Ensure obj.PostId is passed as a uuid.UUID or gocql.UUID
	if err := clients.ScyllaSession.Query(query,
		obj.PostId,  // Partition Key
		now,         // Clustering Key 1
		commentId,   // Clustering Key 2
		*userId,     // Author of the comment
		obj.Comment, // The actual text
	).Exec(); err != nil {
		fmt.Printf("ScyllaDB Comment Insert Error: %v\n", err)
		return false
	}

	return true
}
