package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"example.com/Gironde_API_G5/models"
	"example.com/Gironde_API_G5/services"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AnnonceHTTPHandler struct {
	annonceService *services.AnnonceService
	reseauClient   *services.ReseauClient
}

func NewAnnonceHTTPHandler(
	annonceService *services.AnnonceService,
	reseauClient *services.ReseauClient,
) *AnnonceHTTPHandler {
	return &AnnonceHTTPHandler{
		annonceService: annonceService,
		reseauClient:   reseauClient,
	}
}

func (h *AnnonceHTTPHandler) CreateAnnonce(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req struct {
		Reference   string  `json:"reference"`
		Titre       string  `json:"titre"`
		Description string  `json:"description"`
		Ville       string  `json:"ville"`
		CodePostal  string  `json:"code_postal"`
		Prix        int64   `json:"prix"`
		Surface     float64 `json:"surface"`
	}

	decoder := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 16384),
	)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Requête JSON invalide",
		})
		return
	}

	annonce := &models.Annonce{
		Reference:   req.Reference,
		Titre:       req.Titre,
		Description: req.Description,
		Ville:       req.Ville,
		CodePostal:  req.CodePostal,
		Prix:        req.Prix,
		Surface:     req.Surface,
	}

	err := h.annonceService.CreateAnnonce(
		r.Context(),
		annonce,
	)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusCreated, annonce)
}

func (h *AnnonceHTTPHandler) GetAnnonces(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Valeurs par défaut
	page := int64(1)
	limit := int64(10)

	// 2. Récupérer page depuis l'URL
	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Paramètre page invalide",
			})
			return
		}

		page = parsed
	}

	// 3. Récupérer limit depuis l'URL
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Paramètre limit invalide",
			})
			return
		}

		limit = parsed
	}

	ville := r.URL.Query().Get("ville")

	prixMax := int64(0)

	if value := r.URL.Query().Get("prix_max"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Paramètre prix_max invalide",
			})
			return
		}

		prixMax = parsed
	}

	surfaceMin := float64(0)

	if value := r.URL.Query().Get("surface_min"); value != "" {
		parsed, err := strconv.ParseFloat(value, 64)

		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"success": false,
				"message": "Paramètre surface_min invalide",
			})
			return
		}

		surfaceMin = parsed
	}

	annonces, err := h.annonceService.GetAnnoncesPaginated(
		r.Context(),
		page,
		limit,
		ville,
		prixMax,
		surfaceMin,
	)

	if errors.Is(err, services.ErrAnnonceInvalide) {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Impossible de récupérer les annonces",
		})
		return
	}

	// 5. Renvoyer une liste vide si aucun résultat
	if annonces == nil {
		annonces = []models.Annonce{}
	}

	writeJSON(w, http.StatusOK, annonces)
}

func (h *AnnonceHTTPHandler) GetAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Récupérer l'identifiant depuis l'URL
	id := r.PathValue("id")

	// Convertir l'identifiant en ObjectID MongoDB
	objectID, err := bson.ObjectIDFromHex(id)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

	// Rechercher l'annonce via le Service
	annonce, err := h.annonceService.GetAnnonceByID(
		r.Context(),
		objectID,
	)

	if errors.Is(err, mongo.ErrNoDocuments) {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Annonce introuvable",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Erreur lors de la recherche",
		})
		return
	}

	// Le détail d'une annonce est enrichi avec les lieux publics du Réseau.
	places, err := h.reseauClient.GetPlacesByPostalCode(r.Context(), annonce.CodePostal)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"success": false,
			"message": "Le serveur Réseau est indisponible",
		})
		return
	}

	annonce.Lieux = places

	// Renvoyer l'annonce trouvée et les lieux obtenus via gRPC.
	writeJSON(w, http.StatusOK, annonce)
}

func (h *AnnonceHTTPHandler) UpdateAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Récupérer l'identifiant depuis l'URL
	id := r.PathValue("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

	// 2. Lire les modifications envoyées en JSON
	var req models.AnnonceUpdate

	decoder := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 16384),
	)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "JSON invalide",
		})
		return
	}

	// 3. Appeler le Service
	found, err := h.annonceService.UpdateAnnonceByID(
		r.Context(),
		objectID,
		req,
	)

	if errors.Is(err, services.ErrAnnonceInvalide) {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Erreur lors de la modification",
		})
		return
	}

	// 4. Vérifier que l'annonce existe
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Annonce introuvable",
		})
		return
	}

	// 5. Confirmer la modification
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Annonce modifiée avec succès",
	})
}

func (h *AnnonceHTTPHandler) DeleteAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Récupérer l'identifiant depuis l'URL
	id := r.PathValue("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

	// 2. Appeler le Service
	deleted, err := h.annonceService.DeleteAnnonceByID(
		r.Context(),
		objectID,
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Erreur lors de la suppression",
		})
		return
	}

	// 3. Vérifier si une annonce a été supprimée
	if !deleted {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Annonce introuvable",
		})
		return
	}

	// 4. Confirmer la suppression
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Annonce supprimée avec succès",
	})
}
