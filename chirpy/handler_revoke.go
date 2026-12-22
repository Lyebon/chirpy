package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/Lyebon/chirpy/internal/database"
)

func (apiCfg *apiConfig) handleRevoke(w http.ResponseWriter, r *http.Request) {
	tkn, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Invalid token", err)
		return
	}

	err = apiCfg.db.TokenRevokeUpdate(r.Context(), database.TokenRevokeUpdateParams{
		UpdatedAt: time.Now(),
		RevokeAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		Token: tkn,
	})
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token not valid", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, "")
}
