package telegram

type UpdatesResponse struct {
	Ok bool `json:"ok"`
}
type Updates struct {
	ID      int    `json:"update_id"`
	Message string `json:"message"`
}
