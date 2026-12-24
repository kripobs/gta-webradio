#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
build_gta6_packs.py

Baut GTA VI Radio-Packs (AWCPACK1, siehe pack.go) aus einem Quellverzeichnis
in Pakfiles/*.radiopak bzw. *.newspak um.

Quell-Layout (beispielhaft, unter --src):
    <sender>/                     -> Musik- oder Talk-Sender
        <song>/track.opus
        INTRO/*.opus
        GENERAL/*.opus
        TO/*.opus
        ID_*/*.opus               -> Jingles
        SOLO_*/*.opus             -> Voices
        TIME/*.opus               -> Voices
    <podcast>/                    -> Podcast (Erkennung via --podcast oder Name)
        episodes/*.opus
    <playlist>/                   -> Mix/Playlist
        tracks/*.opus
    ADVERTS/*.opus                -> zentrale Werbung (-> gta6_adverts.radiopak)
    NEWS/*.opus                   -> zentrale News (-> gta6_news.newspak)

Nur *.opus-Dateien werden verpackt; *.wav wird strikt ignoriert.

Beispiel:
    python build_gta6_packs.py --src ./export_gta6 --out ./Pakfiles
"""

import argparse
import json
import os
import struct
import subprocess
import sys
from pathlib import Path

GAME = "GTA VI"
HEADER_SIZE = 32
MAGIC = b"AWCPACK1"

# Ordner, die kein eigener Sender sind
SKIP_DIRS = {"RADIO_NEWS", "RADIO_ADVERTS", "RADIO_WEATHER",
             "RADIO_EXTRATRACKS", "RADIO_INDEPENDENCE", "ADVERTS", "NEWS"}

# Ordner, die innerhalb eines Senders Sonderbedeutung haben
INTRO_DIRS = {"INTRO", "intro"}
GENERAL_DIRS = {"GENERAL", "general"}
TO_DIRS = {"TO", "to"}
VOICE_PREFIXES = ("SOLO_", "solo_", "mono_solo_", "mono_", "TIME", "time",
                  "morning_", "evening_", "next_stop")
JINGLE_PREFIXES = ("ID_", "id_", "ident_", "jingle_", "jingle")

TALK_SENDERS = {"RADIO_05_TALK_01", "RADIO_11_TALK_02",
                "RADIO_LAZLOW", "RADIO_PLR", "RADIO_WKTT"}


def parse_args():
    ap = argparse.ArgumentParser(description="Build GTA VI radio packs.")
    ap.add_argument("--src", default="./export_gta6",
                    help="Quellverzeichnis (Default: ./export_gta6)")
    ap.add_argument("--out", default="./Pakfiles",
                    help="Zielverzeichnis (Default: ./Pakfiles)")
    ap.add_argument("--game", default=GAME,
                    help='Spiel-Name im JSON-Index (Default: "GTA VI")')
    return ap.parse_args()


def get_opus_duration(path):
    try:
        result = subprocess.run(
            ["ffprobe", "-v", "quiet", "-show_entries", "format=duration",
             "-of", "default=noprint_wrappers=1:nokey=1", str(path)],
            capture_output=True, text=True, timeout=10,
        )
        if result.returncode == 0 and result.stdout.strip():
            return float(result.stdout.strip())
    except Exception:
        pass
    return 0.0


def collect_opus_files(folder):
    """Strikt nur *.opus-Dateien (rekursiv). .wav wird ignoriert."""
    files = []
    if not folder or not folder.exists():
        return files
    for root, _dirs, filenames in os.walk(folder):
        for fn in filenames:
            p = Path(root) / fn
            if p.suffix.lower() == ".opus":
                files.append(p)
    return files


def build_pack(stations, news_blocks, podcasts, playlists, file_specs, game):
    """file_specs: dict key -> (opus_path, duration). Gibt Pack-Bytes zurück."""
    audio_data = b""
    file_entries = {}
    offset = HEADER_SIZE
    for key, (opus_path, _dur) in file_specs.items():
        with open(opus_path, "rb") as f:
            data = f.read()
        file_entries[key] = [offset, len(data)]
        audio_data += data
        offset += len(data)

    json_data = {
        "stations": stations,
        "news": news_blocks,
        "podcasts": podcasts,
        "playlists": playlists,
        "files": file_entries,
        "game": game,
    }
    json_bytes = json.dumps(json_data, separators=(",", ":")).encode("utf-8")

    header = MAGIC
    header += struct.pack("<Q", 1)          # version
    header += struct.pack("<Q", HEADER_SIZE + len(audio_data))  # json offset
    header += struct.pack("<Q", len(json_bytes))                # json length

    return header + audio_data + json_bytes


def write_pack(path, pack_data):
    with open(path, "wb") as f:
        f.write(pack_data)


def station_from_sender(sender_dir, game):
    """Erstellt ein Stations-Dict inkl. file_specs-Eintraegen aus einem Sender-Ordner."""
    sender_name = sender_dir.name
    is_talk = sender_name in TALK_SENDERS
    kind = "talk" if is_talk else "music"

    logo_path = f"/logos/gta6/{sender_name}.png"

    # Clips sammeln
    intro_clips = []
    for d in sender_dir.iterdir():
        if d.is_dir() and d.name.upper() in INTRO_DIRS:
            for opus_path in collect_opus_files(d):
                intro_clips.append((opus_path, get_opus_duration(opus_path)))

    general_clips = []
    for d in sender_dir.iterdir():
        if d.is_dir() and d.name.upper() in GENERAL_DIRS:
            for opus_path in collect_opus_files(d):
                general_clips.append((opus_path, get_opus_duration(opus_path)))

    to_files = {}
    toad_keys = []
    tonews_keys = []
    for d in sender_dir.iterdir():
        if d.is_dir() and d.name.upper() in TO_DIRS:
            for opus_path in collect_opus_files(d):
                key = f"to_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                to_files[key] = (opus_path, dur)
                stem_l = opus_path.stem.lower()
                if "ad" in stem_l:
                    toad_keys.append(key)
                elif "news" in stem_l or "weather" in stem_l:
                    tonews_keys.append(key)

    jingle_items = []
    voice_items = []
    songs = []

    for item_dir in sender_dir.iterdir():
        if not item_dir.is_dir():
            continue
        nm = item_dir.name
        if nm.upper() in (d.upper() for d in INTRO_DIRS | GENERAL_DIRS | TO_DIRS):
            continue
        if nm.startswith(JINGLE_PREFIXES):
            for opus_path in collect_opus_files(item_dir):
                key = f"jingles_{nm}_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                jingle_items.append((key, opus_path, dur))
        elif any(nm.startswith(p) for p in VOICE_PREFIXES) or nm.upper() in {"TIME"}:
            for opus_path in collect_opus_files(item_dir):
                key = f"voices_{nm}_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                voice_items.append((key, opus_path, dur))
        else:
            # Musik-Songs (alle verbleibenden Unterordner)
            for opus_path in collect_opus_files(item_dir):
                dur = get_opus_duration(opus_path)
                title = opus_path.stem.replace("_", " ").title()
                songs.append({
                    "key": f"songs_{nm}_{opus_path.stem}",
                    "title": title,
                    "artist": "Unknown",
                    "dur": dur,
                    "path": opus_path,
                    "folder": nm,
                })

    # Intro/Outro zuordnen (round-robin wie in build_gta4_packs.py)
    song_intro_map = {i: [] for i in range(len(songs))}
    for si, song in enumerate(songs):
        folder_prefix = song["folder"].upper()
        matches = [(p, d) for p, d in intro_clips
                   if p.stem.rsplit("_", 1)[0].upper() == folder_prefix]
        for opus_path, dur in matches:
            key = f"intro_{opus_path.stem}"
            song_intro_map[si].append((key, 0.5, 0.5 + dur, dur))

    song_outro_map = {i: [] for i in range(len(songs))}
    for i, (opus_path, dur) in enumerate(general_clips):
        si = i % len(songs) if songs else 0
        song_dur = songs[si]["dur"] if si < len(songs) else 0
        start = max(0.0, song_dur - dur - 1.0)
        end = song_dur
        key = f"general_{opus_path.stem}"
        song_outro_map[si].append((key, start, end, dur))

    files_map = {}
    for key, (path, dur) in to_files.items():
        files_map[key] = (path, dur)

    station_songs = []
    for si, song in enumerate(songs):
        dj_intro = []
        dj_outro = []
        for key, s, e, _cd in song_intro_map.get(si, []):
            dj_intro.append([s, e, [key]])
            # opus path fuer diesen Intro-Key finden
            for p, _d in intro_clips:
                if f"intro_{p.stem}" == key:
                    files_map[key] = (p, get_opus_duration(p))
                    break
        for key, s, e, _cd in song_outro_map.get(si, []):
            dj_outro.append([s, e, [key]])
            for p, _d in general_clips:
                if f"general_{p.stem}" == key:
                    files_map[key] = (p, get_opus_duration(p))
                    break

        song_entry = {
            "k": song["key"],
            "t": song["title"],
            "a": song["artist"],
            "s": song["dur"],
            "c": 1.0,
        }
        if dj_intro or dj_outro:
            song_entry["dj"] = {"i": dj_intro, "o": dj_outro}
        station_songs.append(song_entry)
        files_map[song["key"]] = (song["path"], song["dur"])

    station = {
        "name": sender_name.replace("RADIO_", "").replace("_", " ").title(),
        "logo": logo_path,
        "songs": station_songs,
        "jingles": [{"k": k, "t": "Station ID", "s": d} for k, _, d in jingle_items],
        "ads": [],
        "talk": [{"k": k, "t": "DJ Talk", "s": d} for k, _, d in voice_items] if is_talk else [],
        "news": False,
        "beds": [],
        "rules": {
            "table": {
                "": (
                    [["music", 0.45], ["ident", 0.22], ["dj_banter", 0.18],
                     ["advert", 0.08], ["news", 0.07]]
                    if not is_talk else
                    [["talk", 0.65], ["ident", 0.15], ["advert", 0.10], ["news", 0.10]]
                )
            }
        },
        "voices": [{"k": k, "t": "DJ Talk", "s": d} for k, _, d in voice_items] if not is_talk else [],
        "toads": toad_keys,
        "tonews": tonews_keys,
        "kind": kind,
    }
    return station, files_map


def build_central_pool(folder, key_prefix, station_name, game):
    """Baut einen zentralen Pool (Adverts/News) aus einem Ordner."""
    entries = []
    files_map = {}
    if not folder.exists():
        return entries, files_map
    for opus_path in collect_opus_files(folder):
        key = f"{key_prefix}_{opus_path.stem}"
        dur = get_opus_duration(opus_path)
        entries.append({"k": key, "t": station_name, "s": dur})
        files_map[key] = (opus_path, dur)
    return entries, files_map


def main():
    args = parse_args()
    src = Path(args.src)
    out = Path(args.out)
    game = args.game

    if not src.exists():
        print(f"Quellverzeichnis nicht gefunden: {src}")
        sys.exit(1)
    out.mkdir(parents=True, exist_ok=True)

    # ---- Zentrale Pools ----
    adverts_src = src / "ADVERTS"
    advert_entries, advert_files = build_central_pool(
        adverts_src, "adverts", "GTA VI Commercials", game)

    news_src = src / "NEWS"
    news_entries, news_files = build_central_pool(
        news_src, "news", "GTA VI News", game)

    # ---- Sender verarbeiten ----
    for sender_dir in sorted(src.iterdir()):
        if not sender_dir.is_dir():
            continue
        sender_name = sender_dir.name
        if sender_name in SKIP_DIRS:
            continue

        station, files_map = station_from_sender(sender_dir, game)

        pack_stem = sender_name.lower()
        pack_path = out / f"{pack_stem}.radiopak"
        pack_data = build_pack(
            [station], [], [], [], files_map, game,
        )
        write_pack(pack_path, pack_data)
        print(f"Wrote {pack_path} ({len(pack_data)} bytes, "
              f"{len(station['songs'])} songs)")

    # ---- Advert pack ----
    advert_station = {
        "name": "GTA VI Commercials",
        "logo": "",
        "songs": advert_entries,
        "jingles": [],
        "ads": advert_entries,
        "talk": [],
        "news": False,
        "beds": [],
        "rules": {"table": {"": [["music", 1.0]]}},
        "voices": [],
        "toads": [],
        "tonews": [],
        "kind": "adverts",
    }
    advert_pack_path = out / "gta6_adverts.radiopak"
    advert_pack_data = build_pack(
        [advert_station], [], [], [], advert_files, game,
    )
    write_pack(advert_pack_path, advert_pack_data)
    print(f"Wrote {advert_pack_path} ({len(advert_pack_data)} bytes, "
          f"{len(advert_entries)} commercials)")

    # ---- News pack ----
    news_block = {"name": "gta6_news", "items": news_entries}
    news_pack_path = out / "gta6_news.newspak"
    news_pack_data = build_pack(
        [], [news_block], [], [], news_files, game,
    )
    write_pack(news_pack_path, news_pack_data)
    print(f"Wrote {news_pack_path} ({len(news_pack_data)} bytes, "
          f"{len(news_entries)} news items)")

    print("\nDone.")


if __name__ == "__main__":
    main()
