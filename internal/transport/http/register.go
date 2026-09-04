package transporthttp

import (
	"encoding/json"
	"net/http"
)

func (h *UserHTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	username, password, ok := r.BasicAuth()

	if !ok {
		http.Error(w, "authorization required", http.StatusUnauthorized)
		return
	}

	user, err := h.userService.RegisterUser(ctx, username, password)
	if err != nil {
		errResponse(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(registerResponse{
		ID:       user.ID,
		Username: user.Username,
	})
}
