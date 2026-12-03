# Richnou Immo — Groupe 5, Gironde

Présentation du projet
Richnou Immo est une application de gestion d'annonces immobilières permettant de consulter, rechercher, créer, modifier et supprimer des annonces.

Le projet permet également d'enrichir les annonces immobilières avec des informations publiques associées à leur code postal : écoles, collèges, lycées, mairies et gares du département de la Gironde (33).

L'application distingue deux types d'utilisateurs : les administrateurs et les vendeurs.

# Architecture
   Gironde_API_G5/
   ├── Agence/
   │   ├── client/
   │   ├── cmd/
   │   ├── database/
   │   ├── dto/
   │   ├── handlers/
   │   ├── middleware/
   │   ├── models/
   │   ├── repositories/
   │   ├── routes/
   │   ├── services/
   │   └── Dockerfile
   ├── Reseau/
   │   ├── cmd/
   │   ├── database/
   │   ├── models/
   │   ├── repositories/
   │   ├── server/
   │   └── Dockerfile
   ├── Data/
   ├── proto/
   ├── .env.example
   ├── .dockerignore
   ├── .gitignore
   ├── docker-compose.yml
   └── READme.md

# Technologies utilisées
   -Go
   -API REST
   -gRPC
   -Protocol Buffers
   -MongoDB
   -MongoDB Atlas
   -JWT
   -bcrypt
   -Python
   -Docker
   -Docker Compose
   -Git et GitHub

# Installation du projet
   Cloner le dépôt GitHub :

   git clone https://github.com/Metsuna27/Gironde_API.git
   cd Gironde_API

   Configuration JWT

   Créer un fichier .env à la racine du projet à partir du fichier .env.example.

   Sous Windows PowerShell :

   Copy-Item .env.example .env

   Sous Linux ou macOS :

   cp .env.example .env

   Renseigner une clé secrète suffisamment longue et aléatoire :

   JWT_SECRET=VOTRE_CLE_SECRETE


# Démarrage des services
   ## Depuis la racine du projet :

   docker compose up --build -d

   ## Vérifier les conteneurs :

   docker compose ps


# Création du premier administrateur
   cd Agence

   if (-not (Test-Path .env)) {
      Copy-Item .env.example .env
   }

   $env:MONGODB_URI="mongodb://127.0.0.1:27017"
   $env:MONGODB_DATABASE="gironde_api"

   go run ./cmd/create-admin

   Remove-Item Env:MONGODB_URI
   Remove-Item Env:MONGODB_DATABASE

# Lancement du client CLI

   Depuis le dossier Agence :
   go run ./cmd/client



# Le projet sépare les données propres à l'agence (utilisateurs et annonces) des
données publiques de Gironde (écoles, collèges, lycées, mairies et gares).

```text
Client CLI → API REST Agence → MongoDB Agence
                         └→ gRPC PlaceService → MongoDB Réseau
```

## Les dossiers

- `Agence/` : API REST en Go, authentification, annonces et client CLI.
- `Reseau/` : serveur gRPC en Go et sa base de lieux publics.
- `Data/` : scripts de récupération Open Data et jeu de démonstration.
- `proto/reseau.proto` : contrat gRPC utilisé entre l'Agence et le Réseau.

## Lancer avec Docker

```bash
docker compose up --build -d
```

Le serveur Agence est alors disponible sur `http://localhost:8080` et le
serveur gRPC Réseau sur le port `50052`.

Charger les lieux de démonstration dans la base Réseau :

```bash
cd Data
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
MONGODB_URI=mongodb://localhost:27018 python seed_demo_places.py
```

Pour compléter les établissements scolaires, les gares et les mairies depuis
les API publiques, dans le même environnement Python :

```bash
MONGODB_URI=mongodb://localhost:27018 python import_open_data.py
```

## Lancer sans Docker (MongoDB Atlas)

Créer un fichier `.env` dans `Agence/` à partir de `.env.example`, puis un
second fichier `.env` dans `Reseau/` à partir de son modèle. Les deux services
peuvent utiliser le même cluster Atlas, mais avec deux bases distinctes :
`gironde_api` et `reseau_gironde`.

Dans deux terminaux :

```bash
cd Reseau && go run ./cmd/server
cd Agence && go run ./cmd/server
```

Puis lancer le client terminal :

```bash
cd Agence && go run ./cmd/client
```

# Arrêt et redémarrage du projet
   ## Arrêter les services :
      docker compose down

   ## Redémarrer les services :
      docker compose up -d



# Compilation et tests

   ## Depuis le dossier Agence :
   go build ./...
   go test ./...

   ## Depuis le dossier Reseau :
   go build ./...
   go test ./...