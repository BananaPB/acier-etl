#!/usr/bin/env python3
"""Contrôle la source française en la générant et en la comparant à l'anglaise.

    python3 -I traduction/outils/verifier.py [--etl "go run ./cmd/steel-etl"] [--garder DOSSIER]

À lancer depuis la racine du dépôt. Génère le livre des héros en anglais puis en
français dans un dossier temporaire, puis vérifie :

1. aucun avertissement (WARN) pendant la génération française ;
2. les mêmes fichiers JSON des deux côtés : aucun code SCC n'a changé ;
3. aucun champ structuré perdu : un champ rempli en anglais (trigger, cost,
   tier1…) doit l'être aussi en français. Un champ vide signale presque toujours
   un libellé mal traduit (« Déclencheur : » écrit autrement, etc.).

Code de sortie 0 si tout est bon, 1 sinon.
"""
import argparse
import json
import os
import shlex
import subprocess
import sys
import tempfile
from pathlib import Path

import yaml

LIVRE = "heroes"


def config(base, racine, locale):
    c = yaml.safe_load(open(racine / "pipeline.yaml", encoding="utf-8"))
    c["locale"] = locale
    c["i18n_dir"] = str(racine / "input/i18n")
    c["classification"]["registry"] = str(base / f"classification-{locale}.json")
    o = c["output"]
    o["base_dir"] = str(base / locale)
    o["stripped"]["enabled"] = False
    o["aggregate"]["enabled"] = False
    o["scc_api"]["enabled"] = False
    o["scc_map"]["enabled"] = False
    c["books"] = []
    chemin = racine / f".verif-{locale}.tmp.yaml"  # les chemins d'entrée sont relatifs à la config
    chemin.write_text(yaml.safe_dump(c, allow_unicode=True), encoding="utf-8")
    return chemin


def generer(etl, racine, base, locale):
    cfg = config(base, racine, locale)
    try:
        r = subprocess.run(shlex.split(etl) + ["gen", "--book", "mcdm.heroes.v1", "--locale", locale, "-c", str(cfg)],
                           cwd=racine, capture_output=True, text=True)
    finally:
        cfg.unlink()
    if r.returncode:
        sys.exit(f"Échec de la génération {locale} :\n{r.stderr[-2000:]}")
    return [l for l in (r.stdout + r.stderr).splitlines() if "WARN" in l], base / locale / locale / "books" / LIVRE / "json"


def vide(v):
    return v is None or v == "" or v == [] or v == {}


def champs_perdus(en, fr, chemin=""):
    """Chemins des valeurs non vides en anglais et vides ou absentes en français."""
    if isinstance(en, dict):
        fr = fr if isinstance(fr, dict) else {}
        for k, v in en.items():
            if k != "metadata":
                yield from champs_perdus(v, fr.get(k), f"{chemin}.{k}" if chemin else k)
    elif isinstance(en, list):
        fr = fr if isinstance(fr, list) else []
        if en and not fr:
            yield chemin
        for i, v in enumerate(en[: len(fr)]):
            yield from champs_perdus(v, fr[i], f"{chemin}[{i}]")
    elif not vide(en) and vide(fr):
        yield chemin


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[1])
    ap.add_argument("--etl", default=os.environ.get("STEEL_ETL", "go run ./cmd/steel-etl"))
    ap.add_argument("--garder", help="générer dans ce dossier et le conserver (sinon dossier temporaire)")
    args = ap.parse_args()
    racine = Path.cwd()
    if not (racine / "input/i18n/fr/Draw Steel Heroes.md").exists():
        sys.exit("Source française absente : lancez d'abord traduction/outils/preparer_source.py")

    with tempfile.TemporaryDirectory() as tmp:
        base = Path(args.garder).resolve() if args.garder else Path(tmp)
        _, json_en = generer(args.etl, racine, base, "en")
        warns, json_fr = generer(args.etl, racine, base, "fr")

        en = {p.relative_to(json_en) for p in json_en.rglob("*.json")}
        fr = {p.relative_to(json_fr) for p in json_fr.rglob("*.json")}
        perdus = []
        for rel in sorted(en & fr):
            de = json.loads((json_en / rel).read_text(encoding="utf-8"))
            df = json.loads((json_fr / rel).read_text(encoding="utf-8"))
            perdus += [f"{rel} : {c}" for c in champs_perdus(de, df)]

    erreurs = 0
    for titre, lignes in (("Avertissements de génération", warns),
                          ("Fichiers absents en français (code SCC changé ?)", sorted(map(str, en - fr))),
                          ("Fichiers en trop en français (code SCC changé ?)", sorted(map(str, fr - en))),
                          ("Champs remplis en anglais mais vides en français", perdus)):
        print(f"{'✅' if not lignes else '❌'} {titre} : {len(lignes)}")
        for l in lignes[:30]:
            print(f"   {l}")
        if len(lignes) > 30:
            print(f"   … et {len(lignes) - 30} autres")
        erreurs += len(lignes)
    print(f"{len(fr)} fichiers JSON comparés.")
    sys.exit(1 if erreurs else 0)


if __name__ == "__main__":
    main()
