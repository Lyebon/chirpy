package main

import (
	"net/http"
	"time"

	"github.com/Lyebon/chirpy/internal/auth"
)

func (apiCfg *apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	tkn, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Invalid token", err)
		return
	}

	tokenRef, err := apiCfg.db.TokenRefreshGet(r.Context(), tkn)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token not valid", err)
		return
	}

	if time.Now().Compare(tokenRef.ExpiresAt) != -1 {
		respondWithError(w, http.StatusUnauthorized, "Token expired", err)
		return
	}

	if tokenRef.RevokeAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Token revoke", err)
		return
	}

	newToken, err := auth.MakeJWT(tokenRef.UserID, apiCfg.secret, (time.Second * 3600))
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Failed to create a new token", err)
		return
	}

	responser := make(map[string]string)
	responser["token"] = newToken

	respondWithJSON(w, http.StatusOK, responser)
}
