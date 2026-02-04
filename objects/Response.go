package objects

type Response struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type ResponseWithData struct {
	Status bool            `json:"status"`
	Data   UserProfileData `json:"data"`
}

type StoriesResponse struct {
	Status bool                `json:"status"`
	Data   []StoryFeedResponse `json:"data"`
}

type UserData struct {
	MobileNumber string `json:"mobile_number" cql:"mobile_number"`
	Name         string `json:"name" cql:"name"`
	UserName     string `json:"user_name" cql:"user_name"`
	ProfilePhoto string `json:"profile_photo" cql:"profile_photo"`
}

type PeopleResponse struct {
	Status bool       `json:"status"`
	Data   []UserData `json:"data"`
}
