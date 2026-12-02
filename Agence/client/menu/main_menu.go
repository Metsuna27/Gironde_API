package menu

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/Gironde_API_G5/client/api"
	"example.com/Gironde_API_G5/models"

	"golang.org/x/term"
)

func Start(client *api.Client) {

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("         RICHNOU IMMO")
		fmt.Println("        GIRONDE - CLI")
		fmt.Println("================================")
		fmt.Println("1. Se connecter")
		fmt.Println("2. S'inscrire")
		fmt.Println("3. Quitter")
		fmt.Println("================================")

		switch readInput(reader, "Votre choix : ") {

		case "1":
			login(client, reader)

		case "2":
			register(client, reader)

		case "3":
			fmt.Println("Au revoir !")
			return

		default:
			fmt.Println("Choix invalide")
		}
	}
}

func login(
	client *api.Client,
	reader *bufio.Reader,
) {

	email := readInput(reader, "Email : ")

	fmt.Print("Mot de passe : ")

	password, err := term.ReadPassword(
		int(os.Stdin.Fd()),
	)

	fmt.Println()

	if err != nil {
		fmt.Println("Impossible de lire le mot de passe")
		return
	}

	response, err := client.Login(
		email,
		string(password),
	)

	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println()
	fmt.Println("Connexion réussie !")
	fmt.Println("Utilisateur :", response.UserID)
	fmt.Println("Rôle :", response.Role)

	switch response.Role {

	case models.RoleAdmin:
		adminMenu(client, reader)

	case models.RoleVendeur:
		vendeurMenu(client, reader)

	default:
		fmt.Println("Rôle utilisateur inconnu")
		client.Logout()
	}
}

func readInput(
	reader *bufio.Reader,
	message string,
) string {

	fmt.Print(message)

	value, err := reader.ReadString('\n')

	if err != nil {
		os.Exit(0)
	}

	return strings.TrimSpace(value)
}

func showProfile(client *api.Client) {

	user, err := client.Me()

	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println()
	fmt.Println("===== MON PROFIL =====")
	fmt.Println("Identifiant :", user.UserID)
	fmt.Println("Rôle :", user.Role)
	fmt.Println("======================")
}

func register(
	client *api.Client,
	reader *bufio.Reader,
) {

	fmt.Println()
	fmt.Println("================================")
	fmt.Println("       CRÉATION DE COMPTE")
	fmt.Println("================================")

	firstname := readInput(reader, "Prénom : ")
	lastname := readInput(reader, "Nom : ")
	email := readInput(reader, "Email : ")

	if firstname == "" || lastname == "" || email == "" {
		fmt.Println("Tous les champs sont obligatoires.")
		return
	}

	fmt.Print("Mot de passe : ")

	password, err := term.ReadPassword(
		int(os.Stdin.Fd()),
	)

	fmt.Println()

	if err != nil {
		fmt.Println("Impossible de lire le mot de passe.")
		return
	}

	if len(password) == 0 {
		fmt.Println("Le mot de passe est obligatoire.")
		return
	}

	fmt.Print("Confirmer le mot de passe : ")

	confirmation, err := term.ReadPassword(
		int(os.Stdin.Fd()),
	)

	fmt.Println()

	if err != nil {
		fmt.Println("Impossible de lire le mot de passe.")
		return
	}

	if string(password) != string(confirmation) {
		fmt.Println("Les mots de passe ne correspondent pas.")
		return
	}

	response, err := client.Register(
		firstname,
		lastname,
		email,
		string(password),
	)

	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}

	fmt.Println()
	fmt.Println("Compte créé avec succès !")
	fmt.Println("Identifiant :", response.UserID)
	fmt.Println("Vous pouvez maintenant vous connecter.")

	readInput(reader, "Appuyez sur Entrée pour continuer...")
}

func vendeurMenu(
	client *api.Client,
	reader *bufio.Reader,
) {

	for {

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("         ESPACE VENDEUR")
		fmt.Println("================================")
		fmt.Println("1. Consulter les annonces")
		fmt.Println("2. Rechercher une annonce")
		fmt.Println("3. Détail d'une annonce")
		fmt.Println("4. Mon profil")
		fmt.Println("5. Se déconnecter")

		switch readInput(reader, "Votre choix : ") {

		case "1":
			consulterAnnonces(client, reader)

		case "2":
			rechercherAnnonces(client, reader)

		case "3":
			detailAnnonce(client, reader)

		case "4":
			showProfile(client)

		case "5":
			client.Logout()
			fmt.Println("Déconnexion réussie")
			return

		default:
			fmt.Println("Choix invalide")
		}

	}
}

func adminMenu(
	client *api.Client,
	reader *bufio.Reader,
) {

	for {

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("          ESPACE ADMIN")
		fmt.Println("================================")
		fmt.Println("1. Consulter les annonces")
		fmt.Println("2. Rechercher une annonce")
		fmt.Println("3. Détail d'une annonce")
		fmt.Println("4. Créer une annonce")
		fmt.Println("5. Modifier une annonce")
		fmt.Println("6. Supprimer une annonce")
		fmt.Println("7. Importer des annonces JSON")
		fmt.Println("8. Exporter les annonces JSON")
		fmt.Println("9. Mon profil")
		fmt.Println("10. Se déconnecter")

		switch readInput(reader, "Votre choix : ") {

		case "1":
			consulterAnnonces(client, reader)

		case "2":
			rechercherAnnonces(client, reader)

		case "3":
			detailAnnonce(client, reader)

		case "4":
			creerAnnonce(client, reader)

		case "5":
			modifierAnnonce(client, reader)
		
		case "6":
			supprimerAnnonce(client, reader)

		case "7":
			fmt.Println("Importation JSON en développement")

		case "8":
			fmt.Println("Exportation JSON en développement")

		case "9":
			showProfile(client)

		case "10":
			client.Logout()
			fmt.Println("Déconnexion réussie")
			return

		default:
			fmt.Println("Choix invalide")
		}

	}
}
