package main

import (
	"rssagg/internal/auth"
	"fmt"
	"net/http"
	"rssagg/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (cfg *apiconfig) authMiddleware(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		APIKey, err := auth.GetAPIKeyFromHeader(&r.Header)
	if err != nil {
		respondWithError(w, 403, fmt.Sprintf("Error getting API key from header: %v", err))
		return
	}
	user, err := cfg.db.GetUserByAPIKey(r.Context(), APIKey)
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("User Not found: %v", err))
		return
	}
	handler(w, r, user)}
}