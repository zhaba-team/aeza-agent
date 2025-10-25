package message

type HttpErrResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}
