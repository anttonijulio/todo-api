package httpx

import "net/http"

func WithNotFound(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)

		if pattern == "" {
			WriteJSON(w, http.StatusNotFound, "route not found", nil)
			return
		}

		h.ServeHTTP(w, r)
	})
}
