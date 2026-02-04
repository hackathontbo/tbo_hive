package createtables

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

// PostsTable initializes the user_posts table in ScyllaDB
func PostsTable() {
	// 1. Recover from potential panics during session execution
	defer utils.HandlePanic()

	// 2. CQL query with correct syntax
	// user_id is the Partition Key to group posts by user on a single shard
	// created_at and image_name are Clustering Keys for sorting and uniqueness
	query := fmt.Sprintf(`
       CREATE TABLE IF NOT EXISTS %s (
           post_id uuid,
           user_id text,
           created_at timestamp,
           media text,
           caption text,
           posts_type text,
           upload_type text,
           PRIMARY KEY ((user_id), created_at, media)
       ) WITH CLUSTERING ORDER BY (created_at DESC, media ASC)
         AND compression = {'sstable_compression': 'lz4'}
         AND speculative_retry = '99p'`, objects.PostsCollection)

	fmt.Println("Creating table 'user_posts' if it does not exist...")

	// 3. Execute the query using the ScyllaDB session
	if err := clients.ScyllaSession.Query(query).Exec(); err != nil {
		fmt.Printf("Error creating posts table: %v\n", err)
		return
	}

	fmt.Println("Table 'user_posts' is ready.")
}
