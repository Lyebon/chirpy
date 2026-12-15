package main

import (
	"encoding/json"
	"net/http"
	"time"
	"uuid"
)

type userParameter struct {
	Email string `json:"email"`
}

func (apiCfg *apiConfig) handlerCreateUsers(w http.ResponseWriter, r *http.Request) {
	userPar := userParameter{}
	decode := json.NewDecoder(r.Body)
	err := decode.Decode(&userPar)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	userCreate, err := apiCfg.db.CreateUser(r.Context(), userPar.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Create the user", err)
		return
	}

	usr, err := json.Marshal(userCreate)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Create the user", err)
		return
	}

	user := User{}
	err = json.Unmarshal(usr, &user)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Create the user", err)
		return
	}
	respondWithJSON(w, 201, user)
}
