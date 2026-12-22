package main

import (
	"net/http"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handleDeleteChirps(w http.ResponseWriter, r *http.Request) {

	chirpId := r.PathValue("chirpID")

	tkn, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "You can't delete this chirp", err)
		return
	}

	validTkn, err := auth.ValidateJWT(tkn, apiCfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "You can't delete this chirp", err)
		return
	}

	chirpIdUuid, err := uuid.Parse(chirpId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Invalid chirp id", err)
		return
	}

	chirpUserID, err := apiCfg.db.GetChirp(r.Context(), chirpIdUuid)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Invalid chirp id", err)
		return
	}

	if validTkn != chirpUserID.UserID {
		respondWithError(w, http.StatusForbidden, "Cannot delete the chirp whit this id", err)
		return
	}

	err = apiCfg.db.DeleteChirp(r.Context(), chirpIdUuid)
	if err != nil {
		respondWithError(w, http.StatusForbidden, "Cannot delete the chirp whit this id", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, "")
}
