"""Charge des lieux publics réalistes de Gironde dans la base Réseau.

Ce jeu reproductible sert à la démonstration gRPC. Les scripts de récupération
Open Data pourront ensuite remplacer ou compléter ces données.
"""

import os
from decimal import Decimal, ROUND_HALF_UP
from pathlib import Path

from dotenv import load_dotenv
from pymongo import MongoClient


PLACES = [
    ("ecole-33000-1", "École élémentaire Paul-Bert", "ecole", "7 rue des Écoles", "33000", "Bordeaux", -0.579188, 44.837789),
    ("ecole-33000-2", "École maternelle Gambetta", "ecole", "21 rue de la République", "33000", "Bordeaux", -0.575329, 44.840219),
    ("college-33000-1", "Collège Aliénor-d'Aquitaine", "college", "15 rue du Palais", "33000", "Bordeaux", -0.575955, 44.837224),
    ("lycee-33000-1", "Lycée Montaigne", "lycee", "118 cours Victor-Hugo", "33000", "Bordeaux", -0.570352, 44.831531),
    ("mairie-33000-1", "Hôtel de ville de Bordeaux", "mairie", "Place Pey-Berland", "33000", "Bordeaux", -0.576003, 44.837999),
    ("gare-33000-1", "Gare de Bordeaux Saint-Jean", "gare", "Rue Charles-Domercq", "33800", "Bordeaux", -0.556674, 44.825809),
    ("ecole-33100-1", "École Benauge", "ecole", "10 rue de la Benauge", "33100", "Bordeaux", -0.543985, 44.850198),
    ("college-33100-1", "Collège Lestonnat", "college", "3 avenue Thiers", "33100", "Bordeaux", -0.552131, 44.849408),
    ("lycee-33100-1", "Lycée Sainte-Marie Bastide", "lycee", "2 rue de la Benauge", "33100", "Bordeaux", -0.542804, 44.850513),
    ("mairie-33100-1", "Mairie de quartier Bastide", "mairie", "38 rue de Nuits", "33100", "Bordeaux", -0.546482, 44.850633),
    ("ecole-33400-1", "École élémentaire Joliot-Curie", "ecole", "Rue Joliot-Curie", "33400", "Talence", -0.590185, 44.807901),
    ("college-33400-1", "Collège Victor-Louis", "college", "20 cours de la Libération", "33400", "Talence", -0.586462, 44.807462),
    ("lycee-33400-1", "Lycée Victor-Louis", "lycee", "2 avenue de Thouars", "33400", "Talence", -0.597664, 44.801878),
    ("mairie-33400-1", "Mairie de Talence", "mairie", "Rue du Professeur-Arnozan", "33400", "Talence", -0.589649, 44.807287),
    ("gare-33400-1", "Gare de Talence-Médoquine", "gare", "Cours de la Libération", "33400", "Talence", -0.589938, 44.806201),
    ("ecole-33600-1", "École élémentaire de Pessac Centre", "ecole", "Place de la Ve République", "33600", "Pessac", -0.631882, 44.805125),
    ("college-33600-1", "Collège Noës", "college", "Avenue du Pont-de-l'Orient", "33600", "Pessac", -0.635009, 44.795103),
    ("lycee-33600-1", "Lycée Pape-Clément", "lycee", "1 rue Léo-Lagrange", "33600", "Pessac", -0.632944, 44.803884),
    ("mairie-33600-1", "Mairie de Pessac", "mairie", "Place de la Ve République", "33600", "Pessac", -0.631559, 44.805701),
    ("gare-33600-1", "Gare de Pessac", "gare", "Avenue Jean-Jaurès", "33600", "Pessac", -0.628816, 44.802928),
    ("ecole-33520-1", "École élémentaire du Centre", "ecole", "Avenue de l'Hôtel-de-Ville", "33520", "Bruges", -0.611739, 44.879693),
    ("college-33520-1", "Collège Rosa-Bonheur", "college", "Rue des Écoles", "33520", "Bruges", -0.610813, 44.878251),
    ("lycee-33520-1", "Lycée hôtelier de Gascogne", "lycee", "15 rue François-Rabelais", "33520", "Bruges", -0.603388, 44.880177),
    ("mairie-33520-1", "Mairie de Bruges", "mairie", "Rue de l'Hôtel-de-Ville", "33520", "Bruges", -0.611468, 44.880086),
    ("gare-33520-1", "Gare de Bruges", "gare", "Rue de la Gare", "33520", "Bruges", -0.604955, 44.885266),
]


def rounded(value: float) -> float:
    return float(Decimal(str(value)).quantize(Decimal("0.000001"), rounding=ROUND_HALF_UP))


def main() -> None:
    load_dotenv(Path(__file__).with_name(".env"))
    uri = os.environ.get("MONGODB_URI")
    if not uri:
        raise SystemExit("MONGODB_URI manquant")

    database_name = os.environ.get("RESEAU_MONGODB_DATABASE", "reseau_gironde")
    client = MongoClient(uri, serverSelectionTimeoutMS=10_000)
    client.admin.command("ping")
    collection = client[database_name]["places"]

    for source_id, titre, categorie, rue, postal_code, ville, longitude, latitude in PLACES:
        collection.replace_one(
            {"source_id": source_id},
            {
                "source_id": source_id,
                "titre": titre,
                "categorie": categorie,
                "rue": rue,
                "code_postal": postal_code,
                "ville": ville,
                "departement": "33",
                "position": {"lon": rounded(longitude), "lat": rounded(latitude)},
            },
            upsert=True,
        )

    collection.create_index([("code_postal", 1), ("categorie", 1), ("titre", 1)])
    print(f"{len(PLACES)} lieux importés dans {database_name}.places")


if __name__ == "__main__":
    main()
