package main

import (
	"net/http"
	"fmt"
	"encoding/json"
	"rssagg/internal/database"
)

func (cfg *apiconfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameter struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	var params parameter
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error decoding request body: %v", err))
		return
	}
	user , err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Username: params.Username,
		Email:    params.Email,
		Name:     params.Name,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating user: %v", err))
		return
	}
	respondWithJSON(w, 201, databaseToUser(user))
}


func (cfg *apiconfig) handlergetUser(w http.ResponseWriter, r *http.Request , user database.User) {
	respondWithJSON(w, 200, databaseToUser(user))
} 

func (cfg *apiconfig) handlergetFollowedPosts(w http.ResponseWriter, r *http.Request , user database.User) {
	posts, err := cfg.db.GetFollowedPosts(r.Context(),user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error fetching followed posts: %v", err))
		return
	}
	
	respondWithJSON(w, 200, databaseToPosts(posts))
} 