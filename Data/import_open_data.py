"""Importe les établissements scolaires et les gares publics de Gironde.

Sources officielles :
- Annuaire de l'éducation nationale (API Opendatasoft)
- Gares de voyageurs SNCF (API Opendatasoft)
- Géocodage inverse de l'API Adresse pour compléter les gares

Les mairies et les catégories manquantes peuvent être chargées pour la
démonstration avec seed_demo_places.py. Chaque document est normalisé dans la
collection `places` attendue par le serveur gRPC.
"""

import os
import time
import unicodedata
from decimal import Decimal, ROUND_HALF_UP
from pathlib import Path

import requests
from dotenv import load_dotenv
from pymongo import MongoClient


EDUCATION_URL = "https://data.education.gouv.fr/api/explore/v2.1/catalog/datasets/fr-en-annuaire-education/records"
STATIONS_URL = "https://ressources.data.sncf.com/api/explore/v2.1/catalog/datasets/gares-de-voyageurs/records"
REVERSE_GEOCODE_URL = "https://api-adresse.data.gouv.fr/reverse/"
DEPARTMENT = "33"


def compact(value: str) -> str:
    return "".join(
        char for char in unicodedata.normalize("NFD", value.lower())
        if unicodedata.category(char) != "Mn"
    )


def category_from_school(record: dict) -> str | None:
    kind = compact(record.get("type_etablissement") or "")
    if "college" in kind:
        return "college"
    if "lycee" in kind:
        return "lycee"
    if "ecole" in kind:
        return "ecole"
    return None


def rounded(value: float | None) -> float:
    value = value or 0
    return float(Decimal(str(value)).quantize(Decimal("0.000001"), rounding=ROUND_HALF_UP))


def fetch_all(url: str, params: dict | None = None) -> list[dict]:
    params = dict(params or {})
    records: list[dict] = []
    offset = 0
    while True:
        response = requests.get(url, params={**params, "limit": 100, "offset": offset}, timeout=30)
        response.raise_for_status()
        batch = response.json().get("results", [])
        records.extend(batch)
        if len(batch) < 100:
            return records
        offset += len(batch)


def reverse_geocode(longitude: float, latitude: float) -> dict | None:
    response = requests.get(
        REVERSE_GEOCODE_URL,
        params={"lon": longitude, "lat": latitude},
        timeout=20,
    )
    response.raise_for_status()
    features = response.json().get("features", [])
    if not features:
        return None
    return features[0]["properties"]


def upsert(collection, source_id: str, document: dict) -> None:
    collection.replace_one({"source_id": source_id}, {"source_id": source_id, **document}, upsert=True)


def import_education(collection) -> int:
    records = fetch_all(EDUCATION_URL, {"where": "code_departement='033'"})
    count = 0
    for record in records:
        category = category_from_school(record)
        position = record.get("position") or {}
        if not category or not record.get("code_postal") or not position:
            continue
        upsert(collection, f"education:{record['identifiant_de_l_etablissement']}", {
            "titre": record.get("nom_etablissement", "Établissement sans nom"),
            "categorie": category,
            "rue": record.get("adresse_1") or "",
            "code_postal": str(record["code_postal"]),
            "ville": record.get("nom_commune") or "",
            "departement": DEPARTMENT,
            "position": {"lon": rounded(position.get("lon")), "lat": rounded(position.get("lat"))},
        })
        count += 1
    return count


def import_stations(collection) -> int:
    records = fetch_all(STATIONS_URL)
    count = 0
    for record in records:
        if not str(record.get("codeinsee", "")).startswith(DEPARTMENT):
            continue
        position = record.get("position_geographique") or {}
        longitude, latitude = position.get("lon"), position.get("lat")
        if longitude is None or latitude is None:
            continue
        address = reverse_geocode(longitude, latitude)
        if not address or not address.get("postcode"):
            continue
        upsert(collection, f"sncf:{record['id']}", {
            "titre": record.get("nom", "Gare sans nom"),
            "categorie": "gare",
            "rue": address.get("name") or "",
            "code_postal": str(address["postcode"]),
            "ville": address.get("city") or address.get("municipality") or "",
            "departement": DEPARTMENT,
            "position": {"lon": rounded(longitude), "lat": rounded(latitude)},
        })
        count += 1
        time.sleep(0.05)
    return count


def main() -> None:
    load_dotenv(Path(__file__).with_name(".env"))
    uri = os.environ.get("MONGODB_URI")
    if not uri:
        raise SystemExit("MONGODB_URI manquant")

    database_name = os.environ.get("RESEAU_MONGODB_DATABASE", "reseau_gironde")
    client = MongoClient(uri, serverSelectionTimeoutMS=10_000)
    client.admin.command("ping")
    collection = client[database_name]["places"]

    schools = import_education(collection)
    stations = import_stations(collection)
    collection.create_index([("code_postal", 1), ("categorie", 1), ("titre", 1)])
    print(f"Import terminé : {schools} établissements et {stations} gares.")


if __name__ == "__main__":
    main()
