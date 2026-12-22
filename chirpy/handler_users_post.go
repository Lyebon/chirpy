package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Lyebon/chirpy/internal/auth"
	"github.com/Lyebon/chirpy/internal/database"
	"github.com/google/uuid"
)

type userParameter struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

func (apiCfg *apiConfig) handlerCreateUsers(w http.ResponseWriter, r *http.Request) {
	userPar := userParameter{}
	decode := json.NewDecoder(r.Body)
	err := decode.Decode(&userPar)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	userPar.Password, err = auth.HashPassword(userPar.Password)
	if err != nil {
		respondWithError(w, http.StatusNonAuthoritativeInfo, "Couldn't encripth the password", err)
		return
	}

	userC := database.CreateUserParams{
		Email:          userPar.Email,
		HashedPassword: userPar.Password,
	}
	userCreate, err := apiCfg.db.CreateUser(r.Context(), userC)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Create the user", err)
		return
	}

	respondWithJSON(w, 201, User{
		ID:          userCreate.ID,
		CreatedAt:   userCreate.CreateAt,
		UpdatedAt:   userCreate.UpdateAt,
		Email:       userCreate.Email,
		IsChirpyRed: userCreate.IsChirpyRed,
	})
}
