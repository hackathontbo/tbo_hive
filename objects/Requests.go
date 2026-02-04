package objects

type AuthReq struct {
	Mobile string `json:"mobile"`
}

type ValidateOtpReq struct {
	Mobile string `json:"mobile"`
	Otp    string `json:"otp"`
}

type ValidateProfileReq struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

type FollowReq struct {
	UserId string `json:"user_id"`
}

type CommentOnPostReq struct {
	Comment string `json:"comment"`
	PostId  string `json:"post_id"`
}

type FetchPeopleReq struct {
	Name string `json:"name"`
}

// IncomingMessage represents the structure of the JSON sent by the client
type IncomingMessage struct {
	Type    string      `json:"type"` // e.g., "user_chats"
	Payload ChatPayload `json:"payload"`
}

type ChatPayload struct {
	FriendID string `json:"friend_id"`
	Message  string `json:"message"`
}

type FetchChatListReq struct {
	FriendID string `json:"friend_id"`
	ChatID   string `json:"chat_id"`
}
