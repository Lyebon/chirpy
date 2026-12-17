package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	allChirps, err := apiCfg.db.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Chirps was not found", err)
		return
	}

	usr, err := json.Marshal(allChirps)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Chirps was not unpacked", err)
		return
	}

	chirpys := []*ReturnVals{}
	err = json.Unmarshal(usr, &chirpys)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Chirps was not packed", err)
		return
	}
	respondWithJSON(w, 200, chirpys)
}

func (cfg *apiConfig) handlerGetChipr(w http.ResponseWriter, r *http.Request) {

	value := r.PathValue("chirpID")

	id, err := uuid.Parse(value)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "The path is missing", err)
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "The chirp does not exist or not found", err)
		return
	}

	respondWithJSON(w, 200, ReturnVals{
		ID:        chirp.ID,
		CreatedAt: chirp.CreateAt,
		UpdatedAt: chirp.UpdateAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})

}
