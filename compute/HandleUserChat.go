package compute

import (
	"encoding/json"
	"fmt"
	"tbo_backend/objects"
	"tbo_backend/queries/social"
	"time"

	"github.com/gofiber/contrib/websocket"
)

// handleUserChat processes the chat logic: DB Persist -> Send to Friend
func HandleUserChat(senderId string, payload objects.ChatPayload) {
	if payload.FriendID == "" || payload.Message == "" {
		return
	}

	// 2. Insert into ScyllaDB
	social.ChatEntry(&senderId, &payload)

	// 3. Push to Friend (if online)
	objects.ConnsLock.RLock()
	friendConn, isOnline := objects.ActiveConnections[payload.FriendID]
	objects.ConnsLock.RUnlock()

	if isOnline {
		// Construct the message to send to the friend
		outMsg := map[string]interface{}{
			"type": "new_message",
			"data": map[string]interface{}{
				"from_user_id": senderId,
				"message":      payload.Message,
				"lut":          time.Now(),
			},
		}

		outBytes, _ := json.Marshal(outMsg)

		// Write to friend's socket
		if err := friendConn.WriteMessage(websocket.TextMessage, outBytes); err != nil {
			fmt.Printf("WS Error: Failed to push to friend %s\n", payload.FriendID)
			// If write fails, we might assume they disconnected.
			// The defer function in their handler will clean up the map.
		}
	} else {
		fmt.Printf("Chat saved, but user %s is offline.\n", payload.FriendID)
	}
}
