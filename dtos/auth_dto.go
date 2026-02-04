package dtos

type LoginRequest struct {
	Mobile string `json:"mobile"`
}

type LoginResponse struct {
	Status bool   `json:"status"`
	Msg    string `json:"msg"`
}

type VerifyOtpRequest struct {
	Mobile string `json:"mobile"`
	Otp    string `json:"otp"`
}

type VerifyOtpResponse struct {
	Status bool   `json:"status"`
	Token  string `json:"token,omitempty"`
	Msg    string `json:"msg,omitempty"`
}
