package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Lyebon/chirpy/internal/database"
	"github.com/google/uuid"
)

type ReturnVals struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type chirpsParameters struct {
	Body   string    `json:"body"`
	UserID uuid.UUID `json:"user_id"`
}

func (apiCfg *apiConfig) handlerCreateChiprs(w http.ResponseWriter, r *http.Request) {

	params := chirpsParameters{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	const maxChirpLength = 140
	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	params.Body = profanityFilter(params.Body)
	args := database.CreateChirpsParams{
		Body:   params.Body,
		UserID: params.UserID,
	}

	chirp, err := apiCfg.db.CreateChirps(r.Context(), args)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Chirp was not generated", err)
		return
	}

	respondWithJSON(w, 201, ReturnVals{
		ID:        chirp.ID,
		CreatedAt: chirp.CreateAt,
		UpdatedAt: chirp.UpdateAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})
}

func profanityFilter(words string) string {
	profane := []string{"kerfuffle", "sharbert", "fornax"}

	split := strings.Split(words, " ")

	for i, word := range split {
		for j := 0; j < len(profane); j++ {
			lower := strings.ToLower(word)
			if lower == profane[j] {
				split[i] = "****"
			}
		}
	}
	return strings.Join(split, " ")
}
