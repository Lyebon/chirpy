package main

import (
	"encoding/json"
	"net/http"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/Lyebon/chirpy/internal/database"
)

func (apiCfg *apiConfig) handlerUpdateUsers(w http.ResponseWriter, r *http.Request) {
	tkn, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "The token is not valid", err)
		return
	}

	validUsr, err := auth.ValidateJWT(tkn, apiCfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid Token", err)
		return
	}

	usrGet, err := apiCfg.db.UserIDGet(r.Context(), validUsr)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "The token is not valid for the user", err)
		return
	}

	par := userParameter{}
	decode := json.NewDecoder(r.Body)
	decode.Decode(&par)

	hashedPass, err := auth.HashPassword(par.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "The password was not set", err)
		return
	}

	newUser, err := apiCfg.db.UserUpdate(r.Context(), database.UserUpdateParams{
		Email:          par.Email,
		HashedPassword: hashedPass,
		ID:             usrGet.ID,
	})

	respondWithJSON(w, http.StatusOK, User{
		ID:          newUser.ID,
		CreatedAt:   newUser.CreateAt,
		UpdatedAt:   newUser.UpdateAt,
		Email:       newUser.Email,
		IsChirpyRed: newUser.IsChirpyRed,
	})
}
