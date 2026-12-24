#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
enrich_artists.py

Updated alle .radiopak-Dateien im Pak-Verzeichnis mit
game == "GTA IV" oder "GTA V": ersetzt "a": "Unknown" durch den echten
Interpreten, der von den Fandom-Tracklist-Seiten
(Radio Stations in GTA IV / GTA V plus verlinkte Senderseiten) scraped wird.

Nutzt urllib.request mit Browser-User-Agent (Mozilla/5.0) ueber
https://gta.fandom.com (MediaWiki API, da das rohe HTML 403 liefert).
"""

import argparse
import json
import os
import re
import time
import urllib.error
import urllib.parse
import urllib.request

FAMILY = ("GTA IV", "GTA V")
USER_AGENT = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
API_BASE = "https://gta.fandom.com/api.php"

REQUEST_DELAY = 0.25


def parse_args():
    ap = argparse.ArgumentParser(description="Ersetzt 'Unknown'-Artists in .radiopak-Dateien via Fandom-Tracklisten.")
    ap.add_argument("--dir", default="./Pakfiles",
                    help="Verzeichnis mit .radiopak-Dateien (Default: ./Pakfiles)")
    return ap.parse_args()


def http_get(url, timeout=40):
    req = urllib.request.Request(url, headers={"User-Agent": USER_AGENT, "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.read().decode("utf-8", "replace")


def api_parse(page):
    params = {"action": "parse", "page": page, "prop": "wikitext", "format": "json"}
    url = API_BASE + "?" + urllib.parse.urlencode(params)
    raw = http_get(url)
    data = json.loads(raw)
    if "error" in data:
        raise RuntimeError("API error for %r: %s" % (page, data["error"]))
    return data["parse"]["wikitext"]["*"]


def normalize(text):
    """kleingeschrieben, ohne Satzzeichen/Leerzeichen"""
    if not text:
        return ""
    text = text.lower()
    text = re.sub(r"[^a-z0-9]+", "", text)
    return text


def clean_fragment(s):
    """Entfernt Wiki-Markup aus einem Textstueck."""
    s = re.sub(r"\{\{WP\|[^}|]*\|([^}]*)\}\}", r"\1", s)
    s = re.sub(r"\{\{WP\|([^}]*)\}\}", r"\1", s)
    s = re.sub(r"\[\[([^\]]*\|)?([^\]]+)\]\]", r"\2", s)
    s = re.sub(r"''+", "", s)
    return s.strip()


def extract_pairs_wikitext(wt):
    """Extrahiere (artist, title) aus Wikitext:
       "Song Title" by Artist (Year)
    """
    pairs = []
    for line in wt.splitlines():
        line = line.strip()
        m = re.match(r'\|?"(.+?)"\s+by\s+(.+?)\s*\(\d{4}\)', line)
        if not m:
            continue
        title = clean_fragment(m.group(1))
        artist_raw = clean_fragment(m.group(2))
        if not title or not artist_raw:
            continue
        primary = re.split(r"\s+(?:feat\.?|ft\.?|and|&)\s+", artist_raw, flags=re.I)[0].strip()
        primary = re.sub(r"\s*\([^)]*\)\s*$", "", primary).strip()
        artist = primary if primary else artist_raw
        pairs.append((artist, title))
    return pairs


def extract_pairs_html(html):
    """Extrahiere (artist, title) aus HTML-Format:
       Artist – "Song Title" / Artist - "Song Title"
    """
    pairs = []
    for m in re.finditer(r"<li>(.*?)</li>", html, re.S):
        cell = m.group(1)
        cell = re.sub(r"<[^>]+>", " ", cell)
        cell = cell.replace("&amp;", "&").replace("&quot;", '"').replace("&#39;", "'")
        cell = re.sub(r"\s+", " ", cell).strip()
        mm = re.search(r"^(.+?)\s+[–-]\s+\"(.+?)\"\s*\(\d{4}\)", cell)
        if not mm:
            continue
        artist = mm.group(1).strip()
        title = mm.group(2).strip()
        primary = re.split(r"\s+(?:feat\.?|ft\.?|and|&)\s+", artist, flags=re.I)[0].strip()
        pairs.append((primary if primary else artist, title))
    return pairs


def station_links_from_main(wt):
    links = set()
    for m in re.finditer(r"\[\[([^\]]*?)\]\]", wt):
        target = m.group(1)
        if ":" in target:
            continue
        target = target.split("|")[0].strip()
        if target:
            links.add(target)
    return links


def looks_like_station(title):
    t = title.lower()
    skip_ns = ("file:", "category:", "template:", "help:", "special:", "wp:", "wikipedia:")
    if any(t.startswith(s) for s in skip_ns):
        return False
    skip_words = ("grand theft auto", "gta online", "radio stations", "disambig",
                  "main page", "the gunrunner", "import/export")
    if any(s in t for s in skip_words):
        return False
    return True


def collect_artists():
    title_to_artist = {}
    mains = ["Radio Stations in GTA IV", "Radio Stations in GTA V"]

    for main in mains:
        print("Lade Hauptseite: %s" % main)
        try:
            wt = api_parse(main)
        except Exception as e:
            print("  FEHLER %s: %s" % (main, e))
            continue
        time.sleep(REQUEST_DELAY)

        candidates = station_links_from_main(wt)
        stations = [t for t in candidates if looks_like_station(t)]
        print("  %d Kandidaten, %d plausible Sender" % (len(candidates), len(stations)))

        fetch_list = []
        for st in stations:
            fetch_list.append(st)
            fetch_list.append(st + "/Tracklist")

        for page in fetch_list:
            try:
                page_wt = api_parse(page)
            except Exception as e:
                continue
            time.sleep(REQUEST_DELAY)
            for artist, title in extract_pairs_wikitext(page_wt):
                key = normalize(title)
                if key and key not in title_to_artist:
                    title_to_artist[key] = artist

    return title_to_artist


def read_pack(path):
    with open(path, "rb") as f:
        data = f.read()
    if data[:8] != b"AWCPACK1":
        return None
    joff = int.from_bytes(data[16:24], "little")
    jlen = int.from_bytes(data[24:32], "little")
    idx = json.loads(data[joff:joff + jlen].decode("utf-8"))
    return data, joff, jlen, idx


def write_pack(path, data, joff, jlen, idx):
    new_json = json.dumps(idx, ensure_ascii=False).encode("utf-8")
    new_jlen = len(new_json)
    header = bytearray(data[:32])
    header[24:32] = new_jlen.to_bytes(8, "little")
    out = bytes(header) + data[32:joff] + new_json + data[joff + jlen:]
    assert len(out) >= len(data) - 1024, f"audio truncated: {len(out)} < {len(data) - 1024}"
    with open(path, "wb") as f:
        f.write(out)
    return out


def main():
    args = parse_args()
    pak_dir = args.dir

    title_to_artist = collect_artists()
    print("Gesammelte Titel->Kuenstler: %d" % len(title_to_artist))

    results = {}
    total_files = 0
    total_updated = 0

    for name in sorted(os.listdir(pak_dir)):
        if not name.endswith(".radiopak"):
            continue
        path = os.path.join(pak_dir, name)
        packed = read_pack(path)
        if packed is None:
            continue
        data, joff, jlen, idx = packed
        game = idx.get("game")
        if game not in FAMILY:
            continue

        total_files += 1
        file_updated = 0

        for station in idx.get("stations", []):
            sname = station.get("name", "?")
            updated = 0
            for song in station.get("songs", []):
                if song.get("a") not in (None, "Unknown"):
                    continue
                title = song.get("t") or song.get("k", "")
                key = normalize(title)
                if not key:
                    continue
                artist = title_to_artist.get(key)
                if artist:
                    song["a"] = artist
                    updated += 1
            if updated:
                results[sname] = results.get(sname, 0) + updated
                file_updated += updated

        if file_updated:
            write_pack(path, data, joff, jlen, idx)
            total_updated += file_updated
            print("  %s: %d Songs aktualisiert" % (name, file_updated))

    print("\n=== Zusammenfassung ===")
    print("Bearbeitete .radiopak-Dateien (GTA IV / GTA V): %d" % total_files)
    print("Insgesamt Songs aktualisiert: %d" % total_updated)
    print("Pro Sender:")
    for sname in sorted(results):
        print("  %s: %d" % (sname, results[sname]))


if __name__ == "__main__":
    main()