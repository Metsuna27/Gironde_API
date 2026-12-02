# Richnou Immo — Groupe 5, Gironde

Le projet sépare les données propres à l'agence (utilisateurs et annonces) des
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

## Démonstration attendue

1. Charger des lieux dans `reseau_gironde.places`.
2. Créer ou importer une annonce avec un code postal existant, par exemple `33000`.
3. Ouvrir le détail de l'annonce depuis le CLI ou `GET /api/annonces/{id}`.
4. L'Agence appelle `PlaceService.GetPlacesByPostalCode` et ajoute les lieux
   publics à la réponse JSON sous la clé `lieux`.
