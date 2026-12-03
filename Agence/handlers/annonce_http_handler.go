package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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
	page := int64(1)
	limit := int64(10)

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

	if annonces == nil {
		annonces = []models.Annonce{}
	}

	writeJSON(w, http.StatusOK, annonces)
}

func (h *AnnonceHTTPHandler) GetAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	objectID, err := bson.ObjectIDFromHex(id)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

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

	places, err := h.reseauClient.GetPlacesByPostalCode(r.Context(), annonce.CodePostal)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"success": false,
			"message": "Le serveur Réseau est indisponible",
		})
		return
	}

	annonce.Lieux = places

	writeJSON(w, http.StatusOK, annonce)
}

func (h *AnnonceHTTPHandler) UpdateAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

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

	if !found {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Annonce introuvable",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Annonce modifiée avec succès",
	})
}

func (h *AnnonceHTTPHandler) DeleteAnnonceByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Identifiant invalide",
		})
		return
	}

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

	if !deleted {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"success": false,
			"message": "Annonce introuvable",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Annonce supprimée avec succès",
	})
}

func (h *AnnonceHTTPHandler) ExportAnnonces(
	w http.ResponseWriter,
	r *http.Request,
) {

	annonces, err := h.annonceService.ExportAnnonces(
		r.Context(),
	)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"success": false,
			"message": "Impossible d'exporter les annonces",
		})
		return
	}

	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="annonces_export.json"`,
	)

	writeJSON(w, http.StatusOK, annonces)
}

func (h *AnnonceHTTPHandler) ImportAnnonces(
	w http.ResponseWriter,
	r *http.Request,
) {

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		10*1024*1024,
	)

	body, err := io.ReadAll(r.Body)

	if err != nil {

		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{
				"success": false,
				"message": "Le fichier JSON est trop volumineux",
			})
			return
		}

		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Impossible de lire le fichier JSON",
		})
		return
	}

	body = bytes.TrimSpace(body)

	if len(body) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Le fichier JSON est vide",
		})
		return
	}

	var annonces []models.AnnonceJSON

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	switch body[0] {

	case '[':
		err = decoder.Decode(&annonces)

	case '{':
		var annonce models.AnnonceJSON

		err = decoder.Decode(&annonce)

		if err == nil {
			annonces = append(annonces, annonce)
		}

	default:
		err = errors.New("format JSON invalide")
	}

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Format JSON invalide",
		})
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"success": false,
			"message": "Contenu JSON supplémentaire invalide",
		})
		return
	}

	result, err := h.annonceService.ImportAnnonces(
		r.Context(),
		annonces,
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
			"message": "L'importation a été interrompue",
			"result":  result,
		})
		return
	}

	writeJSON(w, http.StatusOK, result)
}
