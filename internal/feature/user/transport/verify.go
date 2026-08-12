package user_transport_http

import (
	"net/http"
	"strings"
)

func (h *UserHTTPHandler) Verify(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")

	if authHeader == "" {
		http.Error(w, "authorization required", http.StatusUnauthorized)
		return
	}

	parts := strings.SplitN(authHeader, " ", 2)

	if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
		http.Error(w, "invalid authorization header", http.StatusUnauthorized)
		return
	}

	token, err := h.userService.RefreshToken(parts[1])
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}
