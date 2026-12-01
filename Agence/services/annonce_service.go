package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/Gironde_API_G5/models"
	"example.com/Gironde_API_G5/repositories"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var ErrAnnonceInvalide = errors.New("annonce invalide")

type AnnonceService struct {
	annonceRepository *repositories.AnnonceRepository
}

// constructeur qui permet de créer une nouvelle instance de AnnonceService.
// annonceRepository : instance de AnnonceRepository.
// retourne une instance de AnnonceService.
func NewAnnonceService(
	annonceRepository *repositories.AnnonceRepository,
) *AnnonceService {
	return &AnnonceService{
		annonceRepository: annonceRepository,
	}
}

// méthode pour créer une nouvelle annonce.
// ctx : contexte d'exécution.
// annonce : instance de models.Annonce à créer.
// retourne une erreur si la création échoue.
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
