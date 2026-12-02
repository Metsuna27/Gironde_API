package menu

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
	"strings"

	"example.com/Gironde_API_G5/client/api"
	"example.com/Gironde_API_G5/models"
)

func consulterAnnonces(
	client *api.Client,
	reader *bufio.Reader,
) {

	filter := api.AnnonceFilter{
		Page:  1,
		Limit: 10,
	}

	afficherAnnoncesPaginated(client, reader, filter)
}

func rechercherAnnonces(
	client *api.Client,
	reader *bufio.Reader,
) {

	fmt.Println()
	fmt.Println("===== RECHERCHE D'ANNONCES =====")
	fmt.Println("Laisser vide pour ignorer un critère.")

	ville := readInput(reader, "Ville : ")

	prixInput := readInput(reader, "Prix maximum (€) : ")
	surfaceInput := readInput(reader, "Surface minimum (m²) : ")

	var prixMax int64
	var surfaceMin float64

	if prixInput != "" {
		value, err := strconv.ParseInt(prixInput, 10, 64)

		if err != nil || value < 0 {
			fmt.Println("Prix invalide")
			return
		}

		prixMax = value
	}

	if surfaceInput != "" {
		value, err := strconv.ParseFloat(
			strings.ReplaceAll(surfaceInput, ",", "."),
			64,
		)

		if err != nil || value < 0 ||
			math.IsNaN(value) || math.IsInf(value, 0) {
			fmt.Println("Surface invalide")
			return
		}

		surfaceMin = value
	}

	filter := api.AnnonceFilter{
		Page:       1,
		Limit:      10,
		Ville:      ville,
		PrixMax:    prixMax,
		SurfaceMin: surfaceMin,
	}

	afficherAnnoncesPaginated(client, reader, filter)
}

func afficherAnnoncesPaginated(
	client *api.Client,
	reader *bufio.Reader,
	filter api.AnnonceFilter,
) {

	for {

		annonces, err := client.GetAnnonces(filter)

		if err != nil {
			fmt.Println("Erreur :", err)
			return
		}

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("          LES ANNONCES")
		fmt.Println("================================")
		fmt.Printf("Page : %d\n", filter.Page)

		if len(annonces) == 0 {

			fmt.Println("Aucune annonce trouvée sur cette page.")

		} else {

			afficherListeAnnonces(annonces)
		}

		fmt.Println()
		fmt.Println("================================")

		if int64(len(annonces)) == filter.Limit {
			fmt.Println("N. Page suivante")
		}

		if filter.Page > 1 {
			fmt.Println("P. Page précédente")
		}

		if len(annonces) > 0 {
			fmt.Println("D. Voir le détail d'une annonce")
		}

		fmt.Println("R. Retour au menu")

		choice := strings.ToUpper(
			readInput(reader, "Votre choix : "),
		)

		switch choice {

		case "N":

			if int64(len(annonces)) == filter.Limit {
				filter.Page++
			} else {
				fmt.Println("Dernière page atteinte.")
			}

		case "P":

			if filter.Page > 1 {
				filter.Page--
			}

		case "D":

			if len(annonces) > 0 {
				detailAnnonce(client, reader)
			}

		case "R":
			return

		default:
			fmt.Println("Choix invalide")
		}
	}
}

func afficherListeAnnonces(annonces []models.Annonce) {

	for index, annonce := range annonces {

		fmt.Println("--------------------------------")
		fmt.Printf("Annonce n°%d\n", index+1)
		fmt.Println("ID :", annonce.ID.Hex())
		fmt.Println("Référence :", annonce.Reference)
		fmt.Println("Titre :", annonce.Titre)
		fmt.Println("Ville :", annonce.Ville)
		fmt.Printf("Prix : %d €\n", annonce.Prix)
		fmt.Printf("Surface : %.2f m²\n", annonce.Surface)
	}

	fmt.Println("--------------------------------")
}

func detailAnnonce(
	client *api.Client,
	reader *bufio.Reader,
) {

	fmt.Println()
	fmt.Println("===== DÉTAIL D'UNE ANNONCE =====")

	id := readInput(reader, "Identifiant de l'annonce : ")

	if id == "" {
		fmt.Println("Identifiant obligatoire")
		return
	}

	annonce, err := client.GetAnnonceByID(id)

	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println()
	fmt.Println("================================")
	fmt.Println(annonce.Titre)
	fmt.Println("================================")
	fmt.Println("ID :", annonce.ID.Hex())
	fmt.Println("Référence :", annonce.Reference)
	fmt.Println("Description :", annonce.Description)
	fmt.Println("Ville :", annonce.Ville)
	fmt.Println("Code postal :", annonce.CodePostal)
	fmt.Printf("Prix : %d €\n", annonce.Prix)
	fmt.Printf("Surface : %.2f m²\n", annonce.Surface)
	fmt.Println("================================")

	readInput(reader, "Appuyez sur Entrée pour revenir...")
}

func creerAnnonce(
    client *api.Client,
    reader *bufio.Reader,
) {
    fmt.Println("\n===== CRÉER UNE ANNONCE =====")

    reference := readInput(reader, "Référence : ")
    titre := readInput(reader, "Titre : ")
    description := readInput(reader, "Description : ")
    ville := readInput(reader, "Ville : ")
    codePostal := readInput(reader, "Code postal : ")

    prixInput := readInput(reader, "Prix (€) : ")
    surfaceInput := readInput(reader, "Surface (m²) : ")

    prix, err := strconv.ParseInt(prixInput, 10, 64)

    if err != nil || prix <= 0 {
        fmt.Println("Erreur : prix invalide")
        return
    }

    surfaceInput = strings.ReplaceAll(surfaceInput, ",", ".")

    surface, err := strconv.ParseFloat(surfaceInput, 64)

    if err != nil || surface <= 0 ||
        math.IsNaN(surface) || math.IsInf(surface, 0) {
        fmt.Println("Erreur : surface invalide")
        return
    }

    if strings.TrimSpace(titre) == "" ||
        strings.TrimSpace(ville) == "" {
        fmt.Println("Erreur : titre et ville obligatoires")
        return
    }

    annonce := api.AnnonceCreate{
        Reference:   reference,
        Titre:       titre,
        Description: description,
        Ville:       ville,
        CodePostal:  codePostal,
        Prix:        prix,
        Surface:     surface,
    }

    resultat, err := client.CreateAnnonce(annonce)

    if err != nil {
        fmt.Println("Erreur lors de la création :", err)
        return
    }

    fmt.Println("\nAnnonce créée avec succès !")
    fmt.Println("ID :", resultat.ID.Hex())
    fmt.Println("Titre :", resultat.Titre)
    fmt.Println("Ville :", resultat.Ville)
}

func modifierAnnonce(client *api.Client, reader *bufio.Reader) {
    fmt.Println("\n===== MODIFIER UNE ANNONCE =====")

    id := readInput(reader, "ID de l'annonce : ")

    if strings.TrimSpace(id) == "" {
        fmt.Println("ID obligatoire")
        return
    }

    titre := readInput(reader, "Nouveau titre (Entrée pour conserver) : ")
    prixInput := readInput(reader, "Nouveau prix (Entrée pour conserver) : ")
    surfaceInput := readInput(reader, "Nouvelle surface (Entrée pour conserver) : ")
    description := readInput(reader, "Nouvelle description (Entrée pour conserver) : ")
    ville := readInput(reader, "Nouvelle ville (Entrée pour conserver) : ")
    codePostal := readInput(reader, "Nouveau code postal (Entrée pour conserver) : ")

    modifications := api.AnnonceUpdate{}

    if description != "" {
        modifications.Description = &description
    }

    if ville != "" {
        modifications.Ville = &ville
    }

    if codePostal != "" {
        modifications.CodePostal = &codePostal
    }

    if titre != "" {
        modifications.Titre = &titre
    }

    if prixInput != "" {
        prix, err := strconv.ParseInt(prixInput, 10, 64)

        if err != nil || prix <= 0 {
            fmt.Println("Prix invalide")
            return
        }

        modifications.Prix = &prix
    }

    if surfaceInput != "" {
        surfaceInput = strings.ReplaceAll(surfaceInput, ",", ".")

        surface, err := strconv.ParseFloat(surfaceInput, 64)

        if err != nil || surface <= 0 ||
            math.IsNaN(surface) || math.IsInf(surface, 0) {
            fmt.Println("Surface invalide")
            return
        }

        modifications.Surface = &surface
    }

    if modifications.Titre == nil &&
        modifications.Prix == nil &&
        modifications.Surface == nil &&
        modifications.Description == nil &&
        modifications.Ville == nil &&
        modifications.CodePostal == nil {
        fmt.Println("Aucune modification demandée")
        return
    }

    err := client.UpdateAnnonce(id, modifications)

    if err != nil {
        fmt.Println("Erreur :", err)
        return
    }

    fmt.Println("Annonce modifiée avec succès !")
}

func supprimerAnnonce(client *api.Client, reader *bufio.Reader) {
    fmt.Println("\n===== SUPPRIMER UNE ANNONCE =====")

    id := readInput(reader, "ID de l'annonce : ")

    if strings.TrimSpace(id) == "" {
        fmt.Println("ID obligatoire")
        return
    }

    confirmation := readInput(
        reader,
        "Tapez SUPPRIMER pour confirmer : ",
    )

    if confirmation != "SUPPRIMER" {
        fmt.Println("Suppression annulée")
        return
    }

    err := client.DeleteAnnonce(id)

    if err != nil {
        fmt.Println("Erreur lors de la suppression :", err)
        return
    }

    fmt.Println("Annonce supprimée avec succès !")
}