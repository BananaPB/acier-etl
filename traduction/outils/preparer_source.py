#!/usr/bin/env python3
"""Prépare la source française du livre des héros.

    python3 -I traduction/outils/preparer_source.py [--etl "go run ./cmd/steel-etl"]

À lancer depuis la racine du dépôt.

1. Si la source française n'existe pas encore, la crée à partir du livre anglais
   avec `steel-etl pin-ids` : chaque annotation reçoit l'@id que le parseur
   dérive aujourd'hui du titre anglais, si bien que traduire les titres ne change
   plus aucun code SCC.
2. Si elle existe, n'en modifie jamais le texte. Signale seulement les sections
   typées sans @id : leur code changerait dès que leur titre serait traduit.
3. Dans les deux cas, traduit les valeurs @cost (« 3 Focus » → « 3 Concentration »)
   avec le glossaire. Les ressources absentes du glossaire restent en anglais et
   sont listées.

Relancer le script ne change rien à un fichier déjà préparé.
"""
import argparse
import os
import re
import shlex
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import terme  # noqa: E402

EN = Path("input/heroes/Draw Steel Heroes.md")
FR = Path("input/i18n/fr/Draw Steel Heroes.md")

COST = re.compile(r"(@cost:\s*)(\d+\+?)\s+([A-Za-z][A-Za-z ]*?)(\s*(?:\||-->))")


def ressource_fr(index, cache, en):
    if en not in cache:
        res = terme.chercher(index, en)
        fr = res[0]["fr"] if res else None
        # Convention : la forme courte, sans la parenthèse facultative du tableur.
        cache[en] = re.sub(r"\s*\([^)]*\)\s*$", "", fr) if fr else None
    return cache[en]


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[1])
    ap.add_argument("--etl", default=os.environ.get("STEEL_ETL", "go run ./cmd/steel-etl"),
                    help="commande steel-etl (défaut : $STEEL_ETL, sinon go run ./cmd/steel-etl)")
    args = ap.parse_args()

    if not FR.exists():
        FR.parent.mkdir(parents=True, exist_ok=True)
        subprocess.run(shlex.split(args.etl) + ["pin-ids", str(EN), "-o", str(FR)], check=True)
        print(f"Créé : {FR}")

    lignes = FR.read_text(encoding="utf-8").split("\n")

    # Sections dont le code dépend encore du titre : celles que pin-ids épinglerait.
    # Ces @id-là seraient dérivés d'un titre peut-être déjà traduit : on ne les écrit pas.
    essai = subprocess.run(shlex.split(args.etl) + ["pin-ids", str(FR)], check=True,
                           capture_output=True, text=True).stdout.split("\n")
    sans_id = [e.strip() for e in essai if "@id:" in e]
    presentes = {l.strip() for l in lignes}
    sans_id = [e for e in sans_id if e not in presentes]
    if sans_id:
        print(f"⚠️ {len(sans_id)} section(s) sans @id : leur code SCC changera si leur titre est traduit."
              " Ajoutez l'@id anglais à la main :")
        for e in sans_id[:20]:
            print(f"  {e}")

    index, cache, inconnues, traduits = terme.charger(), {}, set(), 0
    deja_fr = {e["fr"] for entrees in index.values() for e in entrees}

    def remplace(m):
        nonlocal traduits
        if m.group(3) in deja_fr and not terme.chercher(index, m.group(3)):
            return m.group(0)  # déjà traduite
        fr = ressource_fr(index, cache, m.group(3))
        if fr is None:
            inconnues.add(m.group(3))
            return m.group(0)
        if fr == m.group(3):
            return m.group(0)
        traduits += 1
        return f"{m.group(1)}{m.group(2)} {fr}{m.group(4)}"

    lignes = [COST.sub(remplace, l) if "@cost:" in l else l for l in lignes]
    FR.write_text("\n".join(lignes), encoding="utf-8")

    print(f"@cost traduits : {traduits}")
    for en in sorted(k for k, v in cache.items() if v):
        print(f"  {en} → {cache[en]}")
    if inconnues:
        print("Ressources absentes du glossaire (laissées en anglais) : " + ", ".join(sorted(inconnues)))


if __name__ == "__main__":
    main()
