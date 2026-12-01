package api

import (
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
