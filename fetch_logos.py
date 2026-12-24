#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
fetch_logos.py

Lädt GTA-Senderlogos portierbar in ein lokales Verzeichnis (Default: web/logos/wiki/).
Installiert bei Bedarf automatisch 'curl_cffi' für das GTA Fandom Wiki.
"""

import argparse
import re
import subprocess
import sys
import time
import urllib.parse
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent

FANDOM_HOST = ".".join(["gta", "fandom", "com"])
FANDOM_API = f"https://{FANDOM_HOST}/api.php"
FANDOM_HOME = f"https://{FANDOM_HOST}/wiki/Radio_Stations_in_GTA_V"

PAGES = [
    "Radio_Stations_in_GTA_1",
    "Radio_Stations_in_GTA_2",
    "Radio_Stations_in_GTA_III",
    "Radio_Stations_in_GTA_Vice_City",
    "Radio_Stations_in_GTA_San_Andreas",
    "Radio_Stations_in_GTA_Liberty_City_Stories",
    "Radio_Stations_in_GTA_Vice_City_Stories",
    "Radio_Stations_in_GTA_IV",
    "Radio_Stations_in_GTA_V",
    "Radio_Stations_in_GTA_Online",
]

EXTRA_FILES = [
    "KultFM-GTAO-Logo.svg",
    "RadioStations-GTAVe-LosSantos.png",
]

SKIP_KEYWORDS = (
    "wiki", "fandom", "favicon", "icon", "placeholder", "nav", "button",
    "arrow", "bullet", "checkbox", "radiobutton", "close", "search",
    "download", "edit", "history", "diff", "lock", "unlock", "user",
    "anon", "warning", "error", "info", "success", "delete",
    "protected", "semi", "template", "category", "file", "special",
    "main", "page", "draft", "talk", "project", "help", "portal",
    "colors", "mp3", "mixtape", "magazine", "clipping",
    "billboard", "poster", "site-logo", "small"
)


def parse_args():
    ap = argparse.ArgumentParser(description="Lädt GTA-Senderlogos aus dem Fandom Wiki herunter.")
    ap.add_argument("--out", default="./web/logos/wiki",
                    help="Zielverzeichnis für Logos (Default: ./web/logos/wiki)")
    return ap.parse_args()


def create_session():
    try:
        from curl_cffi import requests as cffi_requests  # type: ignore
    except ImportError:
        print("Installiere fehlende Abhängigkeit 'curl_cffi'...")
        subprocess.check_call([sys.executable, "-m", "pip", "install", "--quiet", "curl_cffi"])
        from curl_cffi import requests as cffi_requests  # type: ignore

    sess = cffi_requests.Session(impersonate="chrome")
    sess.get(FANDOM_HOME, timeout=30)
    return sess


def is_logo_file(fname: str) -> bool:
    low = fname.lower()
    if not (low.endswith(".svg") or low.endswith(".png")):
        return False
    base = re.sub(r"\.[a-z0-9]+$", "", low)
    return not any(sk in base for sk in SKIP_KEYWORDS)


def fetch_logo_names(sess) -> list[str]:
    wanted = set()

    r = sess.get(
        FANDOM_API,
        params={
            "action": "query",
            "list": "allimages",
            "ailimit": "500",
            "aiprefix": "Logo-GTA",
            "format": "json",
        },
        timeout=30,
    )
    r.raise_for_status()
    for ai in r.json().get("query", {}).get("allimages", []):
        name = ai.get("name", "")
        if name:
            wanted.add(name)

    for page in PAGES:
        r = sess.get(
            FANDOM_API,
            params={
                "action": "parse",
                "page": page,
                "prop": "images",
                "redirects": "1",
                "format": "json",
            },
            timeout=30,
        )
        r.raise_for_status()
        for img in r.json().get("parse", {}).get("images", []):
            if is_logo_file(img):
                wanted.add(img)
        time.sleep(0.15)

    for f in EXTRA_FILES:
        wanted.add(f)

    return sorted(wanted)


def main() -> None:
    args = parse_args()
    wiki_dir = Path(args.out)
    wiki_dir.mkdir(parents=True, exist_ok=True)
    print(f"Zielordner: {wiki_dir}\n")

    sess = create_session()

    print("1) Sammle Logo-Dateinamen aus dem GTA Wiki...")
    names = fetch_logo_names(sess)
    print(f"   -> {len(names)} Logos gefunden.\n")

    print("2) Lade Logos herunter...")
    saved = 0
    img_headers = {
        "Referer": FANDOM_HOME,
        "Accept": "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8",
        "Sec-Fetch-Dest": "image",
        "Sec-Fetch-Mode": "no-cors",
        "Sec-Fetch-Site": "cross-site",
    }
    for name in names:
        safe_name = name.replace(" ", "_")
        out_path = wiki_dir / safe_name
        if out_path.exists() and out_path.stat().st_size > 0:
            continue
        try:
            filepath_url = f"https://{FANDOM_HOST}/wiki/Special:FilePath/{urllib.parse.quote(safe_name)}"
            r = sess.get(filepath_url, headers=img_headers, timeout=30)
            r.raise_for_status()
            out_path.write_bytes(r.content)
            print(f"  [+] {safe_name} ({len(r.content)} bytes)")
            saved += 1
        except Exception as e:
            print(f"  [!] Fehler bei {safe_name}: {e}")
        time.sleep(0.1)

    print(f"\nFertig. {len(names)} Logos geprüft, {saved} neu heruntergeladen.")


if __name__ == "__main__":
    main()