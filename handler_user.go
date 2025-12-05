package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/youngniimu/rssagg/internal/database"
)

// this func signature has to be used if you want to define http handler in a way go expects
func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json: "name"`
	}
	decoder := json.NewDecoder(r.Body)
	params:= parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error creating the user: %v", err))
		return
	}

	user, err :=apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
	})
	if err!= nil {
		respondWithError(w, 400, fmt.Sprintf("Error saving the user to db: %v", err))

	}

	respondWithJSON(w, 200, databaseUserToUser(user))

}