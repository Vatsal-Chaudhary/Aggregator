package main

import (
	"fmt"
	"net/http"

	"github.com/Vatsal-Chaudhary/rssagg/internal/auth"
	"github.com/Vatsal-Chaudhary/rssagg/internal/db"
)

type authedHanlder func(http.ResponseWriter, *http.Request, db.User)

func (cfg *apiConfig) middlewareAuth(handler authedHanlder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetApiKey(r.Header)
		if err != nil {
			respondWithError(w, 401, "Unauthorized: API key missing or invalid")
			return
		}
		user, err := cfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("User not found: %v", err))
			return
		}
		handler(w, r, user)
	}
}
