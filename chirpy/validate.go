package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func handlerChirpsValidate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	type returnVals struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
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
	respondWithJSON(w, http.StatusOK, returnVals{
		CleanedBody: params.Body,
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
