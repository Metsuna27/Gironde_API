package menu

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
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

	fmt.Println()
	fmt.Println("Lieux publics associés au code postal :")
	if len(annonce.Lieux) == 0 {
		fmt.Println("Aucun lieu importé pour ce code postal.")
	} else {
		for _, lieu := range annonce.Lieux {
			fmt.Printf("- [%s] %s — %s, %s\n", lieu.Categorie, lieu.Titre, lieu.Rue, lieu.Ville)
		}
	}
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

func importerAnnoncesJSON(
	client *api.Client,
	reader *bufio.Reader,
) {

	fmt.Println("\n===== IMPORTATION JSON =====")

	chemin := readInput(reader, "Chemin du fichier JSON : ")
	chemin = strings.Trim(chemin, "\"")

	if chemin == "" {
		fmt.Println("Erreur : chemin obligatoire")
		return
	}

	// Vérifier le fichier
	info, err := os.Stat(chemin)

	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	if info.IsDir() {
		fmt.Println("Erreur : le chemin désigne un dossier")
		return
	}

	if info.Size() > 10*1024*1024 {
		fmt.Println("Erreur : fichier supérieur à 10 Mio")
		return
	}

	// Lire le fichier JSON
	data, err := os.ReadFile(chemin)

	if err != nil {
		fmt.Println("Impossible de lire le fichier :", err)
		return
	}

	// Vérifier la syntaxe JSON
	if !json.Valid(data) {
		fmt.Println("Erreur : fichier JSON invalide")
		return
	}

	// Demander une confirmation
	confirmation := strings.ToUpper(
		readInput(reader, "Confirmer l'importation (O/N) : "),
	)

	if confirmation != "O" {
		fmt.Println("Importation annulée")
		return
	}

	fmt.Println("Importation en cours...")

	// Envoyer les annonces à l'API
	result, err := client.ImportAnnonces(
		json.RawMessage(data),
	)

	if err != nil {
		fmt.Println("Erreur lors de l'importation :", err)
		return
	}

	// Afficher le bilan
	fmt.Println("\n================================")
	fmt.Println("      BILAN DE L'IMPORTATION")
	fmt.Println("================================")

	fmt.Println("Total :", result.Total)
	fmt.Println("Annonces importées :", result.Imported)
	fmt.Println("Doublons ignorés :", result.Skipped)
	fmt.Println("Annonces en échec :", result.Failed)

	if len(result.Errors) > 0 {

		fmt.Println("\nDétail des erreurs :")

		for _, message := range result.Errors {
			fmt.Println("-", message)
		}
	}

	fmt.Println("================================")

	readInput(reader, "Appuyez sur Entrée pour revenir...")
}

func exporterAnnoncesJSON(
	client *api.Client,
	reader *bufio.Reader,
) {

	fmt.Println("\n===== EXPORTATION JSON =====")

	chemin := readInput(
		reader,
		"Nom ou chemin du fichier (Entrée pour annonces_export.json) : ",
	)

	chemin = strings.Trim(chemin, "\"")

	if chemin == "" {
		chemin = "annonces_export.json"
	}

	if !strings.EqualFold(filepath.Ext(chemin), ".json") {
		chemin += ".json"
	}

	// Vérifier si le fichier existe déjà
	if info, err := os.Stat(chemin); err == nil {

		if info.IsDir() {
			fmt.Println("Erreur : le chemin désigne un dossier")
			return
		}

		confirmation := strings.ToUpper(
			readInput(
				reader,
				"Le fichier existe déjà. Le remplacer (O/N) : ",
			),
		)

		if confirmation != "O" {
			fmt.Println("Exportation annulée")
			return
		}

	} else if !os.IsNotExist(err) {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println("Récupération des annonces...")

	// Récupérer toutes les annonces via l'API
	annonces, err := client.ExportAnnonces()

	if err != nil {
		fmt.Println("Erreur lors de l'exportation :", err)
		return
	}

	if annonces == nil {
		annonces = []models.AnnonceJSON{}
	}

	// Convertir les annonces en JSON lisible
	data, err := json.MarshalIndent(annonces, "", "    ")

	if err != nil {
		fmt.Println("Erreur de conversion JSON :", err)
		return
	}

	// Écrire le fichier
	err = os.WriteFile(chemin, data, 0600)

	if err != nil {
		fmt.Println("Impossible de créer le fichier :", err)
		return
	}

	// Récupérer le chemin absolu
	cheminAbsolu, err := filepath.Abs(chemin)

	if err != nil {
		cheminAbsolu = chemin
	}

	fmt.Println("\n================================")
	fmt.Println("       EXPORTATION RÉUSSIE")
	fmt.Println("================================")

	fmt.Println("Annonces exportées :", len(annonces))
	fmt.Println("Fichier :", cheminAbsolu)
	fmt.Println("Taille :", len(data), "octets")

	fmt.Println("================================")

	readInput(reader, "Appuyez sur Entrée pour revenir...")
}
