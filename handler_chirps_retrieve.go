package main

import (
	"sort"
	"net/http"
	"github.com/google/uuid"
	"github.com/RevenueCutter/Chirpy/internal/database"
)

func (cfg *apiConfig) handlerRetrieveChirps(w http.ResponseWriter, r *http.Request) {
	var dbChirps []database.Chirp
	var err error

	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		dbChirps, err = cfg.db.RetrieveChirps(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "couldn't retrieve chirp", err)
			return
		}
	} else {
		authorID, err := uuid.Parse(authorIDString)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "provided author ID is malformed", err)
			return
		}

		dbChirps, err = cfg.db.GetChirpsByAuthor(r.Context(), authorID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "couldn't retrieve chirp by author", err)
			return
		}
	}

	results := []Chirp{}

	for _, chirp := range dbChirps {
		results = append(results, Chirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body: chirp.Body,
			UserID: chirp.UserID,
		})
	}

	sortDirection := "asc"
	if r.URL.Query().Get("sort") == "desc" {
		sortDirection = "desc"
	}

	sort.Slice(results, func(i, j int) bool {
		if sortDirection == "desc" {
			return results[i].CreatedAt.After(results[j].CreatedAt)
		}
		return results[i].CreatedAt.Before(results[j].CreatedAt)
	})

	respondWithJSON(w, http.StatusOK, results)
}
func (cfg *apiConfig) handlerRetrieveChirpByID(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("chirpID")

	chirpID, err := uuid.Parse(chirpIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't parse chirp ID", err)
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "couldn't find chirp by provided ID", err)
		return
	}

	respondWithJSON(w, http.StatusOK, Chirp{
		ID: chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body: chirp.Body,
		UserID: chirp.UserID,
	})
	return
}

