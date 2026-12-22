package main

import (
	"encoding/json"
	"net/http"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/google/uuid"
)

type UpgradeResponse struct {
	Event string `json:"event"`
	Data  struct {
		UserId uuid.UUID `json:"user_id"`
	} `json:"data"`
}

func (apiCfg *apiConfig) handlerUpgradeUser(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetApiToken(r.Header)
	if apiKey != apiCfg.polkaApi {
		respondWithError(w, http.StatusUnauthorized, "The request cannot be process", err)
		return
	}

	var upgradeRes UpgradeResponse

	decode := json.NewDecoder(r.Body)
	err = decode.Decode(&upgradeRes)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "The request cannot be read", err)
		return
	}

	if upgradeRes.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, upgradeRes)
		return
	}

	err = apiCfg.db.UserUpChirpRed(r.Context(), upgradeRes.Data.UserId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "The user cannot be found", err)
		return
	}

	usr, err := apiCfg.db.UserIDGet(r.Context(), upgradeRes.Data.UserId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "The user cannot be found", err)
		return
	}

	if !usr.IsChirpyRed {
		respondWithError(w, http.StatusInternalServerError, "The user cannot be upgraded successfully", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, "")
}
