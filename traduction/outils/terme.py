"""Cherche la traduction d'un terme selon l'ordre de priorité du projet.

    python3 -I traduction/outils/terme.py "Inspiring Strike" "Melee"
    python3 -I traduction/outils/terme.py --manquants fichier.txt   # un terme par ligne

Ordre : glossaire communautaire (corrections_du_tableur appliquées) > complements
(voir traduction/glossaire.yaml). Plusieurs résultats possibles : le tableur
contient des homonymes (ex. un terme de règle et une capacité de monstre).
Nécessite PyYAML (python3-yaml).
"""
import csv, pathlib, re, sys
import yaml

DIR = pathlib.Path(__file__).resolve().parent.parent


def cle(s):
    s = s.replace("’", "'").replace("‘", "'").lower()
    s = re.sub(r"\s*\((?:[a-z]{1,4}|mot-clé[^)]*|ressource[^)]*|chapitre|type[^)]*|distance[^)]*|abrégé)\)", "", s)
    s = re.sub(r"[\[\]\"“”!?.,«»]", "", s)
    return re.sub(r"\s+", " ", s).strip()


def charger():
    g = yaml.safe_load(open(DIR / "glossaire.yaml", encoding="utf-8"))
    index = {}

    def ajoute(en, entree):
        abrev = re.findall(r"\(([A-Za-z]{2,4})\)", en)  # « End of Turn (EoT) » → aussi « eot »
        for variante in [en] + [p for p in en.split(" / ") if " / " in en] + abrev:
            index.setdefault(cle(variante), []).append(entree)

    corrections = g.get("corrections_du_tableur", [])
    with open(DIR / "glossaire-communautaire.csv", encoding="utf-8") as f:
        for r in csv.DictReader(f):
            fr, source, note = r["traduction"], "tableur", r["commentaire"]
            for c in corrections:
                if (c["original"] == r["original"] and c.get("sous_type", r["sous_type"]) == r["sous_type"]
                        and c["tableur"] == r["traduction"]):
                    fr, source = c["fr"], "tableur corrigé"
                    note = f"tableur : « {c['tableur']} » ; {c['nature']}" + (f" — {c['raison']}" if c.get("raison") else "")
            if fr:
                ajoute(r["original"], {"source": source, "fr": fr, "type": r["type"],
                                       "sous_type": r["sous_type"], "note": note})
    for e in g.get("complements", []):
        ajoute(e["en"], {"source": "complément", "fr": e["fr"], "statut": e["statut"], "note": e.get("note", "")})
    return index


def singulier(mot):
    for fin, rempl in (("ies", "y"), ("sses", "ss"), ("nesses", "ness"), ("s", "")):
        if mot.endswith(fin) and len(mot) > len(fin) + 2:
            return mot[: -len(fin)] + rempl
    return mot


def variantes(terme):
    k = cle(terme)
    k = re.sub(r"\b\d+(?:st|nd|rd|th)-level\b", "nth-level", k)
    k = re.sub(r"\b\d+-focus\b", "n-focus", k)
    mots = k.split(" ")
    return [k, " ".join(mots[:-1] + [singulier(mots[-1])]), " ".join(singulier(m) for m in mots)]


def chercher(index, terme):
    return next((index[v] for v in variantes(terme) if v in index), [])


def main(args):
    index = charger()
    if args[:1] == ["--manquants"]:
        termes = [l.strip() for l in open(args[1], encoding="utf-8") if l.strip()]
        manquants = [t for t in termes if not chercher(index, t)]
        print(f"{len(termes) - len(manquants)}/{len(termes)} trouvés")
        for t in manquants:
            print("MANQUANT", t)
        return
    for t in args:
        res = chercher(index, t)
        if not res:
            print(f"{t} → (absent : à proposer et à faire arbitrer)")
        for r in res:
            extra = " · ".join(x for x in [r.get("type", ""), r.get("sous_type", ""), r.get("note", "")] if x)
            print(f"{t} → {r['fr']}  [{r['source']}{' · ' + extra if extra else ''}]")


if __name__ == "__main__":
    main(sys.argv[1:])
