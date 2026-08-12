package user_transport_http

import "net/http"

func (h *UserHTTPHandler) Login(w http.ResponseWriter, r *http.Request) {
	username, password, ok := r.BasicAuth()

	if !ok {
		http.Error(w, "authorization required", http.StatusUnauthorized)
		return
	}

	valid, err := h.userService.ValidateCredentials(username, password)
	if err != nil || !valid {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := h.userService.GenerateToken(username)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	w.WriteHeader(http.StatusOK)
}
