package createtables

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

// CommentsOnPost initializes the table for storing post comments
func CommentsOnPost() {
	defer utils.HandlePanic()

	// 1. Updated Schema for Comments
	// post_id: Partition Key (all comments for a post stay together)
	// created_at & comment_id: Clustering Keys (for chronological sorting & uniqueness)
	query := fmt.Sprintf(`
       CREATE TABLE IF NOT EXISTS %s (
           post_id uuid,
           created_at timestamp,
           comment_id uuid,
           user_id text,
           comment_text text,
           PRIMARY KEY ((post_id), created_at, comment_id)
       ) WITH CLUSTERING ORDER BY (created_at DESC, comment_id ASC)
         AND compression = {'sstable_compression': 'lz4'}
         AND speculative_retry = '99p'`, objects.CommentsCollection)

	fmt.Printf("Creating table '%s' if it does not exist...\n", objects.CommentsCollection)

	// 2. Execute the query
	if err := clients.ScyllaSession.Query(query).Exec(); err != nil {
		fmt.Printf("Error creating comments table: %v\n", err)
		return
	}

	fmt.Printf("Table '%s' is ready.\n", objects.CommentsCollection)
}
