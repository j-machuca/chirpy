package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/j-machuca/chirpy/internal/auth"
	"github.com/j-machuca/chirpy/internal/database"
)

type chirpReq struct {
	Body   string `json:"body"`
	UserID string `json:"user_id"`
}

type chirpRes struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func validateChirp(chirp *string) error {
	const maxChirpLength = 140
	chirpData := *chirp
	if len(chirpData) > maxChirpLength {
		return fmt.Errorf("Chirp is too long")
	}
	filterWords := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Fields(chirpData)
	for i, word := range words {
		for _, filtered := range filterWords {
			if strings.ToLower(word) == filtered {
				words[i] = "****"
			}
		}
	}
	chirp = &chirpData
	return nil
}

func (cfg *apiConfig) handleCreateChirp(w http.ResponseWriter, r *http.Request) {
	var data chirpReq
	token, err := auth.GetBearerToken(r.Header)

	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing Authorization header", err)
		return
	}

	userId, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err)
		return
	}

	err = parseBody(r.Body, &data)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}
	err = validateChirp(&data.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   data.Body,
		UserID: userId,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}
	responseData := chirpRes{
		Body:      chirp.Body,
		UserID:    chirp.UserID,
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
	}
	respondWithJSON(w, http.StatusCreated, responseData)
}

func (cfg *apiConfig) handleGetChirps(w http.ResponseWriter, r *http.Request) {
	authorId := r.URL.Query().Get("author_id")
	sort := r.URL.Query().Get("sort")
	var chirps []database.Chirp
	var err error
	if authorId != "" {
		chirps, err = cfg.dbQueries.GetChirpsByAuthor(r.Context(), uuid.MustParse(authorId))
	} else {
		chirps, err = cfg.dbQueries.GetChirps(r.Context())
	}

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error retriving chirps", err)
		return
	}

	chirpList := make([]chirpRes, len(chirps))
	for i, c := range chirps {
		chirpList[i] = chirpRes{
			ID:        c.ID,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
			Body:      c.Body,
			UserID:    c.UserID,
		}
	}

	slices.SortFunc(chirpList, func(a, b chirpRes) int {
		if sort == "" || sort == "asc" {
			return a.CreatedAt.Compare(b.CreatedAt)
		} else {
			return a.CreatedAt.Compare(b.CreatedAt) * -1
		}
	})
	respondWithJSON(w, http.StatusOK, chirpList)

}

func (cfg *apiConfig) getChirpById(w http.ResponseWriter, req *http.Request) {
	chirpID, err := uuid.Parse(req.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't parse string to uuid", err)
		return
	}

	chirp, err := cfg.dbQueries.GetChirpByID(req.Context(), chirpID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Chirp not found", err)
		} else {
			respondWithError(w, http.StatusInternalServerError, "Error fetching chirp by ID", err)
		}
		return
	}
	response := chirpRes{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(w, http.StatusOK, response)
}

func (cfg *apiConfig) handleDeleteChirp(res http.ResponseWriter, req *http.Request) {
	token, err := auth.GetBearerToken(req.Header)
	if err != nil {
		respondWithError(res, http.StatusUnauthorized, "Missing Authorization Header", err)
		return
	}
	// get chirp id from path
	chirpID, err := uuid.Parse(req.PathValue("chirpID"))
	if err != nil {
		respondWithError(res, http.StatusBadRequest, "Missing chirpId", err)
		return
	}
	// get the user id from token
	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed to validate token", err)
		return
	}

	// get the chirp they're trying to delete
	chirp, err := cfg.dbQueries.GetChirpByID(req.Context(), chirpID)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(res, http.StatusNotFound, "Chirp not found", err)
		} else {
			respondWithError(res, http.StatusInternalServerError, "Failed to retrieve chirp", err)
		}
		return
	}
	if chirp.UserID != userID {
		respondWithError(res, http.StatusForbidden, "Chirp author does not match user", err)
		return
	}

	err = cfg.dbQueries.DeleteChirpById(req.Context(), chirp.ID)
	if err != nil {
		respondWithError(res, http.StatusInternalServerError, "Failed to delete chirp", err)
		return
	}
	respondWithJSON(res, http.StatusNoContent, nil)

}
