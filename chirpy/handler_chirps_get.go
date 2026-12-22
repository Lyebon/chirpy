package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"
)

func (apiCfg *apiConfig) HandlerGetChirpsAuthor(w http.ResponseWriter, r *http.Request) {
	s := r.URL.Query().Get("author_id")
	srt := r.URL.Query().Get("sort")

	if s == "" {
		apiCfg.handlerGetChirps(w, r, srt)
		return
	}

	authorId, err := uuid.Parse(s)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "The id cannot be use", err)
		return
	}

	usr, err := apiCfg.db.UserIDGet(r.Context(), authorId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "The id is not registered", err)
		return
	}

	apiCfg.handlerGetChirpys(w, r, usr.ID, srt)
}

func (apiCfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request, srt string) {
	allChirps, err := apiCfg.db.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Chirps was not found", err)
		return
	}

	chirpys := []ReturnVals{}
	for _, c := range allChirps {
		chirpys = append(chirpys, ReturnVals{
			ID:        c.ID,
			CreatedAt: c.CreateAt,
			UpdatedAt: c.UpdateAt,
			Body:      c.Body,
			UserID:    c.UserID,
			Token:     "",
		})
	}

	if srt == "desc" {
		sort.Slice(chirpys, func(i, j int) bool { return chirpys[i].CreatedAt.After(chirpys[j].CreatedAt) })
	}
	respondWithJSON(w, http.StatusOK, chirpys)
}

func (cfg *apiConfig) handlerGetChirpys(w http.ResponseWriter, r *http.Request, authorId uuid.UUID, srt string) {

	chirp, err := cfg.db.GetChirpsUserID(r.Context(), authorId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "The chirp does not exist or not found", err)
		return
	}

	chirpys := []ReturnVals{}

	for _, c := range chirp {
		chirpys = append(chirpys, ReturnVals{
			ID:        c.ID,
			CreatedAt: c.CreateAt,
			UpdatedAt: c.UpdateAt,
			Body:      c.Body,
			UserID:    c.UserID,
			Token:     "",
		})
	}
	if srt == "desc" {
		sort.Slice(chirpys, func(i, j int) bool { return chirpys[i].CreatedAt.After(chirpys[j].CreatedAt) })
	}
	respondWithJSON(w, http.StatusOK, chirpys)
}
