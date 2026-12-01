package main

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"fmt"
	"net/http"
	"rssagg/internal/database"

	"github.com/google/uuid"
)

func (cfg *apiconfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameter struct {
		FeedID uuid.UUID `json:"feed_id"`
	}
	decoder := json.NewDecoder(r.Body)
	var params parameter
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error decoding request body: %v", err))
		return
	}
	fmt.Println("Authenticated User ID:", user.ID)
	fmt.Println("Requested Feed ID:", params.FeedID)
	feedfollow , err := cfg.db.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: params.FeedID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating feed follow: %v", err))
		return
	}
	respondWithJSON(w, 201, databaseToFeedFollow(feedfollow))
}

func (cfg *apiconfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowID := chi.URLParam(r, "feed_follow_id")
	id, err := uuid.Parse(feedFollowID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Invalid feed follow ID: %v", err))
		return
	}
	err = cfg.db.DeleteFeedFollow(r.Context(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		ID: id,
	})
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("feed follow not found: %v", err))
		return
	}
	respondWithJSON(w, 201, map[string]string{"message": "feed follow deleted successfully"})
}

func (cfg *apiconfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feedfollows , err := cfg.db.GetFeedFollowsByUserID(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching feed follows: %v", err))
		return
	}
	respondWithJSON(w, 200, databaseToFeedFollows(feedfollows))
}