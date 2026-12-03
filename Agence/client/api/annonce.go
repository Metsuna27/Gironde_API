package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"example.com/Gironde_API_G5/models"
)

type AnnonceFilter struct {
	Page       int64
	Limit      int64
	Ville      string
	PrixMax    int64
	SurfaceMin float64
}

func (c *Client) GetAnnonces(
	filter AnnonceFilter,
) ([]models.Annonce, error) {

	params := url.Values{}

	params.Set("page", strconv.FormatInt(filter.Page, 10))
	params.Set("limit", strconv.FormatInt(filter.Limit, 10))

	if filter.Ville != "" {
		params.Set("ville", filter.Ville)
	}

	if filter.PrixMax > 0 {
		params.Set(
			"prix_max",
			strconv.FormatInt(filter.PrixMax, 10),
		)
	}

	if filter.SurfaceMin > 0 {
		params.Set(
			"surface_min",
			strconv.FormatFloat(filter.SurfaceMin, 'f', -1, 64),
		)
	}

	endpoint := "/api/annonces?" + params.Encode()

	var annonces []models.Annonce

	err := c.Request(
		http.MethodGet,
		endpoint,
		nil,
		&annonces,
	)

	if err != nil {
		return nil, err
	}

	return annonces, nil
}

func (c *Client) GetAnnonceByID(
	id string,
) (*models.Annonce, error) {

	var annonce models.Annonce

	err := c.Request(
		http.MethodGet,
		"/api/annonces/"+url.PathEscape(id),
		nil,
		&annonce,
	)

	if err != nil {
		return nil, err
	}

	return &annonce, nil
}

type AnnonceCreate struct {
	Reference   string  `json:"reference"`
	Titre       string  `json:"titre"`
	Description string  `json:"description"`
	Ville       string  `json:"ville"`
	CodePostal  string  `json:"code_postal"`
	Prix        int64   `json:"prix"`
	Surface     float64 `json:"surface"`
}

func (c *Client) CreateAnnonce(
	annonce AnnonceCreate,
) (*models.Annonce, error) {

	var resultat models.Annonce

	err := c.Request(
		http.MethodPost,
		"/api/annonces",
		annonce,
		&resultat,
	)

	if err != nil {
		return nil, err
	}

	return &resultat, nil
}

type AnnonceUpdate struct {
	Titre       *string  `json:"titre,omitempty"`
	Prix        *int64   `json:"prix,omitempty"`
	Surface     *float64 `json:"surface,omitempty"`
	Description *string  `json:"description,omitempty"`
	CodePostal  *string  `json:"code_postal,omitempty"`
	Ville       *string  `json:"ville,omitempty"`
}

func (c *Client) UpdateAnnonce(
	id string,
	modifications AnnonceUpdate,
) error {

	return c.Request(
		http.MethodPatch,
		"/api/annonces/"+id,
		modifications,
		nil,
	)
}

func (c *Client) DeleteAnnonce(id string) error {
	return c.Request(
		http.MethodDelete,
		"/api/annonces/"+id,
		nil,
		nil,
	)
}

func (c *Client) ImportAnnonces(
	data json.RawMessage,
) (*models.ImportResult, error) {

	var result models.ImportResult

	err := c.Request(
		http.MethodPost,
		"/api/annonces/import",
		data,
		&result,
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) ExportAnnonces() ([]models.AnnonceJSON, error) {

	var annonces []models.AnnonceJSON

	err := c.Request(
		http.MethodGet,
		"/api/annonces/export",
		nil,
		&annonces,
	)

	if err != nil {
		return nil, err
	}

	return annonces, nil
}
