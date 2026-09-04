package transporthttp

import (
	"fmt"
	"net/http"
)

func (h *UserHTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	username, password, ok := r.BasicAuth()

	if !ok {
		http.Error(w, "authorization required", http.StatusUnauthorized)
		return
	}

	valid, err := h.userService.ValidateCredentials(ctx, username, password)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if !valid {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := h.userService.GenerateToken(ctx, username)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}
