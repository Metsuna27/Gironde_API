
import json
import random
from pathlib import Path

random.seed(33)

villes = [
    ("Bordeaux", "33000"),
    ("Mérignac", "33700"),
    ("Pessac", "33600"),
    ("Talence", "33400"),
    ("Bègles", "33130"),
    ("Le Bouscat", "33110"),
    ("Cenon", "33150"),
    ("Lormont", "33310"),
    ("Floirac", "33270"),
    ("Gradignan", "33170"),
    ("Villenave-d'Ornon", "33140"),
    ("Eysines", "33320"),
    ("Bruges", "33520"),
    ("Blanquefort", "33290"),
    ("Saint-Médard-en-Jalles", "33160"),
    ("Libourne", "33500"),
    ("Arcachon", "33120"),
    ("La Teste-de-Buch", "33260"),
    ("Langon", "33210"),
    ("Saint-André-de-Cubzac", "33240"),
]

annonces = []

for i, (ville, code_postal) in enumerate(villes, start=1):
    surface = random.randint(35, 150)
    prix = random.randint(120000, 550000)
    pieces = random.randint(2, 5)

    annonce = {
        "reference": f"DEMO-G5-{i:03d}",
        "titre": f"Appartement T{pieces} à {ville}",
        "description": f"Appartement de {surface} m² situé à {ville}.",
        "ville": ville,
        "code_postal": code_postal,
        "prix": prix,
        "surface": float(surface),
    }

    annonces.append(annonce)

fichier = Path(__file__).with_name("annonces_demo.json")

fichier.write_text(
    json.dumps(annonces, indent=4, ensure_ascii=False),
    encoding="utf-8",
)

print(f"{len(annonces)} annonces générées dans {fichier}")