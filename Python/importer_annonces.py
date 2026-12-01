
import json
import requests
from pathlib import Path
from getpass import getpass

BASE_URL = "http://localhost:8080"

fichier = Path(__file__).with_name("annonces_demo.json")

# Lire les 20 annonces générées
annonces = json.loads(fichier.read_text(encoding="utf-8"))

# Récupérer les annonces déjà enregistrées
response = requests.get(f"{BASE_URL}/api/annonces", timeout=10)
response.raise_for_status()

annonces_existantes = response.json()

# Vérifier les références pour éviter les doublons
references = {
    annonce["reference"]
    for annonce in annonces_existantes
}

annonces_a_importer = [
    annonce
    for annonce in annonces
    if annonce["reference"] not in references
]

print(f"Annonces dans le fichier : {len(annonces)}")
print(f"Annonces déjà présentes : {len(annonces) - len(annonces_a_importer)}")
print(f"Annonces à importer : {len(annonces_a_importer)}")

# Demander les identifiants administrateur
if annonces_a_importer:
    email = input("Email administrateur : ")
    password = getpass("Mot de passe : ")

    login = requests.post(
        f"{BASE_URL}/api/auth/login",
        json={"email": email, "password": password},
        timeout=10,
    )
    login.raise_for_status()

    session = login.json()

    if session.get("role") != "admin":
        raise SystemExit("Compte administrateur requis")

    headers = {
        "Authorization": f"Bearer {session['token']}"
    }

    for annonce in annonces_a_importer:
        response = requests.post(
            f"{BASE_URL}/api/annonces",
            json=annonce,
            headers=headers,
            timeout=10,
        )
        response.raise_for_status()

        print(f"Créée : {annonce['reference']}")

print("Importation terminée !")
