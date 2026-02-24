package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/j-machuca/chirpy/internal/auth"
	"github.com/j-machuca/chirpy/internal/database"
)

type User struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

func (cfg *apiConfig) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var data request

	err := parseBody(r.Body, &data)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	hashedPassword, err := auth.HashPassword(data.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
	}

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          data.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}
	user := User{
		ID:          dbUser.ID,
		CreatedAt:   dbUser.CreatedAt,
		UpdatedAt:   dbUser.UpdatedAt,
		Email:       dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusCreated, user)
}

func (cfg *apiConfig) handleUpdateUser(res http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Missing Authorization Token", err)
		return
	}

	user, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Failed validating token", err)
		return
	}

	type payload struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var requestData payload
	err = parseBody(req.Body, &requestData)

	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Bad request", err)
		return
	}

	hashedPassword, err := auth.HashPassword(requestData.Password)

	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "failed hashing password", err)
		return
	}

	userData, err := cfg.dbQueries.UpdateUser(req.Context(), database.UpdateUserParams{
		Email:          requestData.Email,
		HashedPassword: hashedPassword,
		ID:             user,
	})
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed updating user", err)
		return
	}

	type updateUserResponse struct {
		ID          uuid.UUID `json:"id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	respondWithJSON(res, http.StatusOK, &updateUserResponse{
		ID:          userData.ID,
		Email:       userData.Email,
		CreatedAt:   userData.CreatedAt,
		UpdatedAt:   userData.UpdatedAt,
		IsChirpyRed: userData.IsChirpyRed,
	})

}

func (cfg *apiConfig) handleUserMembership(res http.ResponseWriter, req *http.Request) {
	apiKey, err := auth.GetAPIKey(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Missing Bearer Token", err)
		return
	}

	if apiKey != cfg.PolkaKey {
		respondWithError(res, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	type polcaRequest struct {
		Event string `json:"event"`
		Data  struct {
			UserId uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	var requestData polcaRequest
	err = parseBody(req.Body, &requestData)

	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Error parsing data", err)
		return
	}

	if requestData.Event != "user.upgraded" {
		respondWithJSON(res, http.StatusNoContent, nil)
		return
	}

	_, err = cfg.dbQueries.GetUserById(req.Context(), requestData.Data.UserId)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(res, http.StatusNotFound, "User not found", err)
		} else {
			respondWithError(res, http.StatusInternalServerError, "Error getting user by ID", err)
		}
		return
	}

	err = cfg.dbQueries.UpdateUserMembership(req.Context(), requestData.Data.UserId)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed to update user membership", err)
		return
	}
	respondWithJSON(res, http.StatusNoContent, nil)

}
