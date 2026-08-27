package transporthttp

type registerResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}
