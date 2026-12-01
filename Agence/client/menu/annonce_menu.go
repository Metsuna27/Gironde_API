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
