package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/Lyebon/chirpy/internal/database"
)

func (apiCfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	par := userParameter{}
	decode := json.NewDecoder(r.Body)
	decode.Decode(&par)

	usr, err := apiCfg.db.UserEmailGet(r.Context(), par.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	verified, err := auth.CheckPasswordHash(par.Password, usr.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	const expInSeconds = 3600
	const expInDays = 1440

	oneHour := time.Duration(expInSeconds) * time.Second
	tme := time.Duration(expInDays) * time.Hour

	newTkn, err := auth.MakeJWT(usr.ID, apiCfg.secret, oneHour)
	newReTkn := auth.MakeRefreshToken()

	tknRefresh := database.TokenRefresherParams{
		Token:     newReTkn,
		UserID:    usr.ID,
		ExpiresAt: time.Now().Add(tme),
	}

	tknDb, err := apiCfg.db.TokenRefresher(r.Context(), tknRefresh)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token not created correctly", err)
		return
	}

	if verified == true {
		respondWithJSON(w, http.StatusOK, User{
			ID:           usr.ID,
			CreatedAt:    usr.CreateAt,
			UpdatedAt:    usr.UpdateAt,
			Email:        usr.Email,
			IsChirpyRed:  usr.IsChirpyRed,
			Token:        newTkn,
			RefreshToken: tknDb.Token,
		})
	} else {
		respondWithJSON(w, http.StatusUnauthorized, "Incorrect email or password")
	}
}
