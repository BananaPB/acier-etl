"""Importe le glossaire communautaire (Google Sheets public) dans le dépôt.

Usage : python3 -I traduction/outils/sync_glossaire.py
Écrit traduction/glossaire-communautaire.csv (une ligne par terme, tous onglets)
traduction/glossaire-communautaire.meta.json (source, date, comptes) et
traduction/corrections-etat.md (état de nos corrections face au nouveau tableur).
Bibliothèque standard, plus PyYAML pour l'état des corrections. Le fichier téléchargé est traité comme une
donnée : rien n'y est exécuté.
"""
import csv, datetime, io, json, pathlib, re, sys, urllib.request, zipfile
import xml.etree.ElementTree as ET

SHEET_ID = "1vmpG4nHqigZHPR4tg7H3HYTXV0mDwbioNl4mlm50Gws"
URL = f"https://docs.google.com/spreadsheets/d/{SHEET_ID}/export?format=xlsx"
SOURCE = f"https://docs.google.com/spreadsheets/d/{SHEET_ID}/edit"
ONGLETS = ["Glossary", "Invocateur", "Cœur-de-fauve"]  # README / Status : vides
OUT = pathlib.Path(__file__).resolve().parent.parent
NS = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main",
      "r": "http://schemas.openxmlformats.org/officeDocument/2006/relationships"}


def lire_xlsx(data):
    z = zipfile.ZipFile(io.BytesIO(data))
    partagees = []
    if "xl/sharedStrings.xml" in z.namelist():
        for si in ET.fromstring(z.read("xl/sharedStrings.xml")).findall("m:si", NS):
            partagees.append("".join(t.text or "" for t in si.iter(f"{{{NS['m']}}}t")))
    rels = {r.get("Id"): r.get("Target") for r in ET.fromstring(z.read("xl/_rels/workbook.xml.rels"))}
    feuilles = {}
    for s in ET.fromstring(z.read("xl/workbook.xml")).find("m:sheets", NS):
        cible = rels[s.get(f"{{{NS['r']}}}id")].lstrip("/")
        cible = cible if cible.startswith("xl/") else "xl/" + cible
        lignes = []
        for row in ET.fromstring(z.read(cible)).iter(f"{{{NS['m']}}}row"):
            vals = {}
            for c in row.findall("m:c", NS):
                v, t = c.find("m:v", NS), c.get("t")
                if t == "s" and v is not None:
                    txt = partagees[int(v.text)]
                elif t == "inlineStr":
                    txt = "".join(x.text or "" for x in c.iter(f"{{{NS['m']}}}t"))
                else:
                    txt = v.text if v is not None else None
                if txt not in (None, ""):
                    col = 0
                    for ch in re.match(r"[A-Z]+", c.get("r")).group():
                        col = col * 26 + ord(ch) - 64
                    vals[col - 1] = txt
            if vals:
                lignes.append([vals.get(i, "") for i in range(max(vals) + 1)])
        feuilles[s.get("name")] = lignes
    return feuilles


def main():
    with urllib.request.urlopen(URL, timeout=60) as r:
        data = r.read()
    feuilles = lire_xlsx(data)
    entete = ["onglet", "categorie", "original", "traduction", "type", "sous_type", "commentaire", "variantes"]
    lignes, comptes = [], {}
    for nom in ONGLETS:
        rows = feuilles.get(nom, [])
        if not rows:
            sys.exit(f"Onglet introuvable ou vide : {nom}")
        tete = [h.strip() for h in rows[0]]
        if tete[:7] != ["Category", "Original", "Translation", "Type", "Subtype", "Commentary", "Variants"]:
            sys.exit(f"Colonnes inattendues dans {nom} : {tete}")
        n = 0
        for r in rows[1:]:
            r = [re.sub(r"\s+", " ", c).strip() for c in r] + [""] * 8
            if not r[1]:
                continue
            lignes.append([nom] + r[:7]); n += 1
        comptes[nom] = n
    with open(OUT / "glossaire-communautaire.csv", "w", encoding="utf-8", newline="") as f:
        w = csv.writer(f, lineterminator="\n")
        w.writerow(entete); w.writerows(lignes)
    meta = {"source": SOURCE, "importe_le": datetime.date.today().isoformat(),
            "termes": comptes, "sans_traduction": sum(1 for l in lignes if not l[3])}
    (OUT / "glossaire-communautaire.meta.json").write_text(json.dumps(meta, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(meta, ensure_ascii=False))
    etat_corrections(lignes)


def etat_corrections(lignes):
    """Classe chaque correction de glossaire.yaml face au tableur fraîchement importé."""
    try:
        import yaml
    except ImportError:
        print("PyYAML absent : état des corrections non vérifié (pip install pyyaml)")
        return
    corrections = yaml.safe_load(open(OUT / "glossaire.yaml", encoding="utf-8")).get("corrections_du_tableur", [])
    out = ["# État des corrections du glossaire communautaire", "",
           f"Régénéré par `sync_glossaire.py` le {datetime.date.today().isoformat()}. "
           "Les corrections elles-mêmes sont dans `glossaire.yaml` → `corrections_du_tableur`.", "",
           "| État | Anglais | Valeur fautive attendue | Tableur aujourd'hui | Notre correction | Nature |",
           "|---|---|---|---|---|---|"]
    bilan = {}
    for c in corrections:
        lig = [l for l in lignes if l[2] == c["original"] and c.get("sous_type", l[5]) == l[5]]
        actuelles = sorted({l[3] for l in lig})
        if not lig:
            e = "⚠️ terme disparu du tableur : à revoir"
        elif c["fr"] in actuelles and c["tableur"] not in actuelles:
            e = "✅ corrigé en amont : correction à retirer"
        elif c["tableur"] in actuelles:
            e = "🔧 toujours appliquée"
        else:
            e = "⚠️ le tableur a changé : correction à revoir"
        bilan[e] = bilan.get(e, 0) + 1
        cell = lambda s: (s or "*(vide)*").replace("|", "\\|")
        out.append(f"| {e} | {cell(c['original'])} | {cell(c['tableur'])} | "
                   f"{cell(' / '.join(actuelles)) if lig else '—'} | {cell(c['fr'])} | {c.get('nature', '')} |")
    (OUT / "corrections-etat.md").write_text("\n".join(out) + "\n", encoding="utf-8")
    for e, n in bilan.items():
        print(f"{n} × {e}")


if __name__ == "__main__":
    main()
