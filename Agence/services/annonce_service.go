package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"example.com/Gironde_API_G5/models"
	"example.com/Gironde_API_G5/repositories"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ErrAnnonceInvalide = errors.New("annonce invalide")

type AnnonceService struct {
	annonceRepository *repositories.AnnonceRepository
}

func NewAnnonceService(
	annonceRepository *repositories.AnnonceRepository,
) *AnnonceService {
	return &AnnonceService{
		annonceRepository: annonceRepository,
	}
}

func (s *AnnonceService) CreateAnnonce(
	ctx context.Context,
	annonce *models.Annonce,
) error {

	annonce.Titre = strings.TrimSpace(annonce.Titre)
	annonce.Ville = strings.TrimSpace(annonce.Ville)

	if annonce.Titre == "" || annonce.Ville == "" {
		return errors.New("titre et ville obligatoires")
	}

	if annonce.Prix <= 0 || annonce.Surface <= 0 {
		return errors.New("prix et surface doivent être positifs")
	}

	now := time.Now().UTC()

	annonce.ID = bson.NewObjectID()
	annonce.CreatedAt = now
	annonce.UpdatedAt = now

	return s.annonceRepository.CreateAnnonce(ctx, annonce)
}

func (s *AnnonceService) GetAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
) (*models.Annonce, error) {

	return s.annonceRepository.GetAnnonceByID(ctx, id)
}

func (s *AnnonceService) UpdateAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
	req models.AnnonceUpdate,
) (bool, error) {

	modifications := bson.M{}

	if req.Titre != nil {
		titre := strings.TrimSpace(*req.Titre)

		if titre == "" {
			return false, fmt.Errorf("%w: titre invalide", ErrAnnonceInvalide)
		}

		modifications["titre"] = titre
	}

	if req.Description != nil {
		modifications["description"] = strings.TrimSpace(*req.Description)
	}

	if req.Ville != nil {
		ville := strings.TrimSpace(*req.Ville)

		if ville == "" {
			return false, fmt.Errorf("%w: ville invalide", ErrAnnonceInvalide)
		}

		modifications["ville"] = ville
	}

	if req.CodePostal != nil {
		codePostal := strings.TrimSpace(*req.CodePostal)

		if codePostal == "" {
			return false, fmt.Errorf("%w: code postal invalide", ErrAnnonceInvalide)
		}

		modifications["code_postal"] = codePostal
	}

	if req.Prix != nil {
		if *req.Prix <= 0 {
			return false, fmt.Errorf("%w: prix invalide", ErrAnnonceInvalide)
		}

		modifications["prix"] = *req.Prix
	}

	if req.Surface != nil {
		if *req.Surface <= 0 {
			return false, fmt.Errorf("%w: surface invalide", ErrAnnonceInvalide)
		}

		modifications["surface"] = *req.Surface
	}

	if len(modifications) == 0 {
		return false, fmt.Errorf("%w: aucune modification fournie", ErrAnnonceInvalide)
	}

	modifications["updated_at"] = time.Now().UTC()

	return s.annonceRepository.UpdateAnnonceByID(
		ctx,
		id,
		modifications,
	)
}

func (s *AnnonceService) DeleteAnnonceByID(
	ctx context.Context,
	id bson.ObjectID,
) (bool, error) {

	return s.annonceRepository.DeleteAnnonceByID(ctx, id)
}

func (s *AnnonceService) GetAnnoncesPaginated(
	ctx context.Context,
	page int64,
	limit int64,
	ville string,
	prixMax int64,
	surfaceMin float64,
) ([]models.Annonce, error) {

	if page < 1 {
		return nil, fmt.Errorf(
			"%w: la page doit être supérieure à 0",
			ErrAnnonceInvalide,
		)
	}

	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf(
			"%w: la limite doit être comprise entre 1 et 100",
			ErrAnnonceInvalide,
		)
	}

	ville = strings.TrimSpace(ville)

	if prixMax < 0 {
		return nil, fmt.Errorf(
			"%w: le prix maximum ne peut pas être négatif",
			ErrAnnonceInvalide,
		)
	}

	if surfaceMin < 0 {
		return nil, fmt.Errorf(
			"%w: la surface minimum ne peut pas être négative",
			ErrAnnonceInvalide,
		)
	}

	return s.annonceRepository.GetAnnoncesPaginated(
		ctx,
		page,
		limit,
		ville,
		prixMax,
		surfaceMin,
	)
}

func (s *AnnonceService) ExportAnnonces(
	ctx context.Context,
) ([]models.AnnonceJSON, error) {

	annonces, err := s.annonceRepository.GetAllAnnonces(ctx)

	if err != nil {
		return nil, err
	}

	result := make([]models.AnnonceJSON, 0, len(annonces))

	for _, annonce := range annonces {

		result = append(result, models.AnnonceJSON{
			Reference:   annonce.Reference,
			Titre:       annonce.Titre,
			Description: annonce.Description,
			Ville:       annonce.Ville,
			CodePostal:  annonce.CodePostal,
			Prix:        annonce.Prix,
			Surface:     annonce.Surface,
		})
	}

	return result, nil
}

func (s *AnnonceService) ImportAnnonces(
	ctx context.Context,
	annonces []models.AnnonceJSON,
) (*models.ImportResult, error) {

	result := &models.ImportResult{
		Total:  len(annonces),
		Errors: []string{},
	}

	if len(annonces) == 0 {
		return nil, fmt.Errorf(
			"%w: aucune annonce à importer",
			ErrAnnonceInvalide,
		)
	}

	for index, item := range annonces {

		if err := ctx.Err(); err != nil {
			return result, err
		}

		reference := strings.TrimSpace(item.Reference)
		titre := strings.TrimSpace(item.Titre)
		ville := strings.TrimSpace(item.Ville)
		codePostal := strings.TrimSpace(item.CodePostal)

		if reference == "" ||
			titre == "" ||
			ville == "" ||
			codePostal == "" ||
			item.Prix <= 0 ||
			item.Surface <= 0 ||
			math.IsNaN(item.Surface) ||
			math.IsInf(item.Surface, 0) {

			result.Failed++

			result.Errors = append(
				result.Errors,
				fmt.Sprintf(
					"Annonce %d : informations invalides",
					index+1,
				),
			)

			continue
		}

		exists, err := s.annonceRepository.ExistsByReference(
			ctx,
			reference,
		)

		if err != nil {
			result.Failed++

			result.Errors = append(
				result.Errors,
				fmt.Sprintf(
					"Annonce %d : vérification impossible",
					index+1,
				),
			)

			continue
		}

		if exists {
			result.Skipped++
			continue
		}

		annonce := &models.Annonce{
			Reference:   reference,
			Titre:       titre,
			Description: strings.TrimSpace(item.Description),
			Ville:       ville,
			CodePostal:  codePostal,
			Prix:        item.Prix,
			Surface:     item.Surface,
		}

		err = s.CreateAnnonce(ctx, annonce)

		if mongo.IsDuplicateKeyError(err) {
			result.Skipped++
			continue
		}

		if err != nil {
			result.Failed++

			result.Errors = append(
				result.Errors,
				fmt.Sprintf(
					"Annonce %d (%s) : création impossible",
					index+1,
					reference,
				),
			)

			continue
		}

		result.Imported++
	}

	return result, nil
}
