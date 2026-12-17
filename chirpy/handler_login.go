package main

import (
	"encoding/json"
	"net/http"

	"github.com/Lyebon/chirpy/internal/auth"
)

func (apiCfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	par := userParameter{}
	decode := json.NewDecoder(r.Body)
	decode.Decode(&par)

	usr, err := apiCfg.db.GetUser(r.Context(), par.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	verified, err := auth.CheckPasswordHash(par.Password, usr.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	if verified == true {
		respondWithJSON(w, http.StatusOK, User{
			ID:        usr.ID,
			CreatedAt: usr.CreateAt,
			UpdatedAt: usr.UpdateAt,
			Email:     usr.Email,
		})
	} else {
		respondWithJSON(w, http.StatusUnauthorized, "Incorrect email or password")
	}
}
