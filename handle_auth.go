package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/j-machuca/chirpy/internal/auth"
	"github.com/j-machuca/chirpy/internal/database"
)

const expireIn = 3600 * time.Second

func (cfg *apiConfig) handleLogin(res http.ResponseWriter, req *http.Request) {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type Res struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}

	var data request
	err := parseBody(req.Body, &data)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, err.Error(), err)
		return
	}

	user, err := cfg.dbQueries.GetUserByEmail(req.Context(), data.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(res, http.StatusNotFound, "User does not exists", err)
		} else {
			respondWithError(res, http.StatusInternalServerError, err.Error(), err)
		}
		return
	}

	match, err := auth.CheckPasswordHash(data.Password, user.HashedPassword)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, err.Error(), err)
		return
	}
	if match != true {
		respondWithError(res, http.StatusUnauthorized, "Incorrect email or password", nil)
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.JWTSecret, expireIn)
	refreshToken, err := auth.MakeRefreshToken()

	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed to make a refresh token", err)
		return
	}

	// store the refresh token in the DB
	const refreshTokenExpirationInSeconds = 60 * 24 * 60 * 60 * time.Second
	refreshTokenExpirationDate := time.Now().UTC().Add(refreshTokenExpirationInSeconds)

	_, err = cfg.dbQueries.CreateRefreshToken(req.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		ExpiresAt: refreshTokenExpirationDate,
	})
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed inserting refresh token", err)
		return
	}

	responseData := &Res{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken,
		IsChirpyRed:  user.IsChirpyRed,
	}
	respondWithJSON(res, http.StatusOK, responseData)
}

func (cfg *apiConfig) handleRefreshToken(res http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Missing Bearer Token", err)
		return
	}
	fmt.Printf("Retrieving token %s\n", token)
	tokenRecord, err := cfg.dbQueries.GetRefreshToken(req.Context(), token)

	fmt.Printf("%+v\n", tokenRecord)

	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(res, http.StatusNotFound, "Token not found", err)
		} else {
			respondWithError(res, http.StatusInternalServerError, "Error retrieving token from DB", err)
		}
		return
	}
	if tokenRecord.RevokedAt.Valid == true {
		respondWithError(res, http.StatusUnauthorized, "Token has been revoked", err)
		return
	}
	fmt.Printf("%s\n", time.Now().UTC())
	if time.Now().UTC().Before(tokenRecord.ExpiresAt) == false {
		respondWithError(res, http.StatusUnauthorized, "Token has expired", err)
		return
	}

	newToken, err := auth.MakeJWT(tokenRecord.UserID, cfg.JWTSecret, expireIn)

	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Failure making JWT", err)
		return
	}

	type ResponseData struct {
		Token string `json:"token"`
	}

	respondWithJSON(res, http.StatusOK, &ResponseData{
		Token: newToken,
	})

}

func (cfg *apiConfig) handleRevoke(res http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Missing Authorization Header", err)
		return
	}

	_, err = cfg.dbQueries.GetRefreshToken(req.Context(), token)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(res, http.StatusNotFound, "Token not found", err)
		} else {
			respondWithError(res, http.StatusBadRequest, "Error getting refresh token", err)
		}
		return
	}

	err = cfg.dbQueries.RevokeToken(req.Context(), token)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "error revoking token", err)
		return
	}
	respondWithJSON(res, http.StatusNoContent, nil)

}
