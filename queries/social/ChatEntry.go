package social

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"time"
)

func ChatEntry(senderId *string, payload *objects.ChatPayload) bool {

	query := fmt.Sprintf(`
        INSERT INTO %s (user_id, friend_id, message, lut, delete_status) 
        VALUES (?, ?, ?, ?, ?)`, objects.UserChatsCollection)

	// 1. Prepare Data
	lut := time.Now()

	if err := clients.ScyllaSession.Query(query,
		senderId,
		payload.FriendID,
		payload.Message,
		lut,
		false).Exec(); err != nil {

		fmt.Printf("DB Error: Failed to save chat from %s: %v\n", senderId, err)
		// Optionally notify sender of failure here
		return false
	}

	return true
}
