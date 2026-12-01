package main

import (
	"net/http"
	"fmt"
	"encoding/json"
	"rssagg/internal/database"
)

func (cfg *apiconfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameter struct {
		URL    string `json:"URL"`
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	var params parameter
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error decoding request body: %v", err))
		return
	}
	feed , err := cfg.db.CreateFeed(r.Context(), database.CreateFeedParams{
		Name: params.Name,
		Url:    params.URL,
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating feed: %v", err))
		return
	}
	respondWithJSON(w, 201, databaseToFeed(feed))
}


func (cfg *apiconfig) handlerGetFeeds(w http.ResponseWriter, r *http.Request) {
	feeds , err := cfg.db.GetFeeds(r.Context())
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching feeds: %v", err))
		return
	}
	respondWithJSON(w, 200, databaseToFeeds(feeds))
}