package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/mail"
	"os"
	"strings"
	"time"

	"example.com/Gironde_API_G5/database"
	"example.com/Gironde_API_G5/models"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	// 1. Charger le fichier .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Fichier .env introuvable")
	}

	// 2. Connexion à MongoDB
	client, err := database.ConnectMongoDB()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	dbName := os.Getenv("MONGODB_DATABASE")
	if dbName == "" {
		log.Fatal("MONGODB_DATABASE manquant")
	}

	collection := client.Database(dbName).Collection("users")

	// 3. Saisie des informations
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Prénom : ")
	firstname, _ := reader.ReadString('\n')

	fmt.Print("Nom : ")
	lastname, _ := reader.ReadString('\n')

	fmt.Print("Email : ")
	email, _ := reader.ReadString('\n')

	firstname = strings.TrimSpace(firstname)
	lastname = strings.TrimSpace(lastname)
	email = strings.ToLower(strings.TrimSpace(email))

	// 4. Validation des informations
	if firstname == "" || lastname == "" {
		log.Fatal("Prénom et nom obligatoires")
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		log.Fatal("Email invalide")
	}

	// 5. Saisie du mot de passe
	fmt.Print("Mot de passe administrateur : ")

	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	if err != nil {
		log.Fatal(err)
	}

	if len(password) < 12 || len(password) > 72 {
		log.Fatal("Mot de passe : entre 12 et 72 octets")
	}

	// 6. Hachage du mot de passe
	hashedPassword, err := bcrypt.GenerateFromPassword(
		password,
		bcrypt.DefaultCost,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 7. Créer le contexte APRÈS les saisies utilisateur
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	// 9. Vérifier que l'email n'est pas utilisé
	existing, err := collection.CountDocuments(
		ctx,
		bson.M{"email": email},
	)
	if err != nil {
		log.Fatal(err)
	}

	if existing > 0 {
		log.Fatal("Cet email est déjà utilisé")
	}

	// 10. Préparer l'administrateur
	now := time.Now().UTC()

	admin := models.User{
		ID:        bson.NewObjectID(),
		Firstname: firstname,
		Lastname:  lastname,
		Email:     email,
		Password:  string(hashedPassword),
		Role:      models.RoleAdmin,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 11. Enregistrer dans MongoDB
	_, err = collection.InsertOne(ctx, admin)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Administrateur créé avec succès !")
}
