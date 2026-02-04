package createtables

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

// UserChatsTable initializes the table for storing private chats
func UserChatsTable() {
	defer utils.HandlePanic()

	// Schema Strategy:
	// Partition Key: (user_id, friend_id) -> Keeps conversation between two specific people on the same node.
	// Clustering Key: lut (Last Update Time) -> Sorts messages chronologically.
	query := fmt.Sprintf(`
       CREATE TABLE IF NOT EXISTS %s (
           user_id text,
           friend_id text,
           message text,
           lut timestamp,
           delete_status boolean,
           PRIMARY KEY ((user_id, friend_id), lut)
       ) WITH CLUSTERING ORDER BY (lut DESC)
         AND compression = {'sstable_compression': 'lz4'}
         AND speculative_retry = '99p'`, objects.UserChatsCollection)

	fmt.Printf("Creating table '%s' if it does not exist...\n", objects.UserChatsCollection)

	if err := clients.ScyllaSession.Query(query).Exec(); err != nil {
		fmt.Printf("Error creating user_chats table: %v\n", err)
		return
	}

	fmt.Printf("Table '%s' is ready.\n", objects.UserChatsCollection)
}
