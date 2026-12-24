#!/usr/bin/env python3
r"""Build GTA IV radio packs from a folder structure into AWCPACK1 .radiopak files.

Quell-Layout (beispielhaft, unter --src):
    <sender>/                     -> Musik- oder Talk-Sender
        <song>/track.opus
        INTRO/*.opus
        GENERAL/*.opus
        TO/*.opus
        ID_*/*.opus               -> Jingles
        SOLO_*/*.opus             -> Voices
        TIME/*.opus               -> Voices
    RADIO_ADVERTS/*.opus          -> zentrale Werbung (-> gta4_adverts.radiopak)
    RADIO_NEWS/*.opus             -> zentrale News (-> gta4_news.newspak)
    RADIO_WEATHER/*.opus          -> weitere News-Items
    RADIO_INDEPENDENCE/...        -> Independence FM (DJ Intro/Outro, Voices, Jingles, Toads, Tonews)

Nur *.opus-Dateien werden verpackt; *.wav wird ignoriert.

Beispiel:
    python build_gta4_packs.py --src ./export_gta4 --out ./Pakfiles
"""

import argparse
import json
import os
import struct
import subprocess
from pathlib import Path

GAME = "GTA IV"

SENDER_NAMES = {
    "RADIO_AFRO_BEAT": "IF99 - International Funk",
    "RADIO_BABYLON": "Tuff Gong Radio",
    "RADIO_BEAT_95": "The Beat 102.7",
    "RADIO_BOBY_KONDERS": "Massive B Soundsystem 96.9",
    "RADIO_CLASSICAL_AMBIENT": "The Journey",
    "RADIO_DANCE_MIX": "Electro-Choc",
    "RADIO_DANCE_ROCK": "Radio Broker",
    "RADIO_FUSION_FM": "Fusion FM",
    "RADIO_HARDCORE": "L.C.H.C. (Liberty City Hardcore)",
    "RADIO_JAZZ_NATION": "Jazz Nation Radio 108.5",
    "RADIO_K109_THE_STUDIO": "K109 The Studio",
    "RADIO_LAZLOW": "Integrity 2.0",
    "RADIO_LIBERTY_ROCK": "Liberty Rock Radio 97.8",
    "RADIO_MEDITATION": "Self-Actualization FM",
    "RADIO_NY_CLASSICS": "The Classics 104.1",
    "RADIO_PLR": "PLR - Public Liberty Radio",
    "RADIO_RAMJAMFM": "RamJam FM",
    "RADIO_SAN_JUAN_SOUNDS": "San Juan Sounds",
    "RADIO_THE_VIBE": "The Vibe 98.8",
    "RADIO_VCFM": "Vice City FM",
    "RADIO_VLADIVOSTOK": "Vladivostok FM",
    "RADIO_WKTT": "WKTT - We Know The Truth",
}

TALK_SENDERS = {"RADIO_LAZLOW", "RADIO_PLR", "RADIO_WKTT"}

# RADIO_EXTRATRACKS -> real sender name mapping
EXTRATRACKS_MAP = {
    "Electro-Choc": [
        "ANDDOWN", "BAGRAIDERS", "BRAINLEECH", "GETAWAY", "ITHOUGHT", "MAKEIT",
        "NOFRAID", "NOPRESSURE", "OPTIMO", "RAISEITUP", "SIGNALFAILURE",
        "TESTAROSSA", "TURNTORED", "WATERSNAZARETH",
    ],
    "The Beat 102.7": [
        "ALLABOUTWEED", "ANYBODYCAN", "BADDERDEN", "BRRRT", "BULLETPROOF",
        "CALLPON", "DAORDER", "DIRTYNY", "DRIVER", "NICKNAME", "PRICEONHEAD",
        "STICKEM", "WARIS", "WETEMUP", "WHATSTHEPROBLEM", "WHEREMY",
    ],
    "RamJam FM": [
        "DONT_FUSS_NOR_FIGHT", "JAMMYS_A_SHINE", "OUTTA_JAMAICA",
        "POLICE_IN_HELICOPTER", "WORRIES_IN_THE_DANCE", "YOUTHDEM",
    ],
    "Radio Broker": [
        "CHURCH", "DEVILINUS", "LASTNIGHT", "LETYOURBODY",
        "REALMCKOY", "SETITOFF", "TITS",
    ],
}


def download_logos():
    return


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
    files = []
    if not folder.exists():
        return files
    for root, _dirs, filenames in os.walk(folder):
        for fn in filenames:
            if fn.lower().endswith(".opus"):
                files.append(Path(root) / fn)
    return files


def build_pack(stations, news_blocks, podcasts, playlists, file_specs, game):
    audio_data = b""
    file_entries = {}
    offset = 32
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

    header = b"AWCPACK1"
    header += struct.pack("<Q", 1)
    header += struct.pack("<Q", 32 + len(audio_data))
    header += struct.pack("<Q", len(json_bytes))

    return header + audio_data + json_bytes


def write_pack(path, pack_data):
    with open(path, "wb") as f:
        f.write(pack_data)


def parse_args():
    ap = argparse.ArgumentParser(description="Build GTA IV radio packs (AWCPACK1).")
    ap.add_argument("--src", default="./export_gta4",
                    help="Quellverzeichnis mit GTA IV Radio-Ordnerstruktur (Default: ./export_gta4)")
    ap.add_argument("--out", default="./Pakfiles",
                    help="Zielverzeichnis für .radiopak / .newspak (Default: ./Pakfiles)")
    return ap.parse_args()


def main():
    args = parse_args()
    src_root = Path(args.src)
    dst_dir = Path(args.out)

    download_logos()
    dst_dir.mkdir(parents=True, exist_ok=True)

    skip_dirs = {"RADIO_NEWS", "RADIO_ADVERTS", "RADIO_WEATHER",
                 "RADIO_EXTRATRACKS", "RADIO_INDEPENDENCE"}

    sender_to_name = dict(SENDER_NAMES)

    extra_by_stem = {}
    for station_name, track_names in EXTRATRACKS_MAP.items():
        for tn in track_names:
            extra_by_stem[tn.upper()] = station_name

    for sender_dir in sorted(src_root.iterdir()):
        if not sender_dir.is_dir():
            continue
        sender_name = sender_dir.name
        if sender_name in skip_dirs:
            continue

        is_talk = sender_name in TALK_SENDERS
        station_name = SENDER_NAMES.get(
            sender_name, sender_name.replace("RADIO_", "").replace("_", " ").title()
        )
        kind = "talk" if is_talk else "music"
        logo_path = f"/logos/gta4/{sender_name}.png"

        intro_dir = sender_dir / "INTRO"
        intro_by_prefix = {}
        if intro_dir.exists():
            for opus_path in collect_opus_files(intro_dir):
                stem = opus_path.stem
                prefix = stem.rsplit("_", 1)[0]
                intro_by_prefix.setdefault(prefix, []).append((opus_path, get_opus_duration(opus_path)))

        general_clips = []
        general_dir = sender_dir / "GENERAL"
        if general_dir.exists():
            for opus_path in collect_opus_files(general_dir):
                general_clips.append((opus_path, get_opus_duration(opus_path)))

        toad_keys = []
        tonews_keys = []
        to_files = {}
        to_dir = sender_dir / "TO"
        if to_dir.exists():
            for opus_path in collect_opus_files(to_dir):
                key = f"to_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                to_files[key] = (opus_path, dur)
                stem_lower = opus_path.stem.lower()
                if "ad" in stem_lower:
                    toad_keys.append(key)
                elif "news" in stem_lower or "weather" in stem_lower:
                    tonews_keys.append(key)

        jingle_items = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if nm.startswith("ID_"):
                for opus_path in collect_opus_files(item_dir):
                    key = f"jingles_{nm}_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    jingle_items.append((key, opus_path, dur))

        voice_items = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if nm.startswith("SOLO_"):
                for opus_path in collect_opus_files(item_dir):
                    key = f"voices_{nm}_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    voice_items.append((key, opus_path, dur))
        time_dir = sender_dir / "TIME"
        if time_dir.exists():
            for opus_path in collect_opus_files(time_dir):
                key = f"voices_TIME_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                voice_items.append((key, opus_path, dur))

        songs = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if (nm == "GENERAL" or nm == "INTRO" or nm == "TO" or
                    nm.startswith("ID_") or nm.startswith("ident_") or
                    nm.startswith("jingle_") or nm.startswith("SOLO_") or
                    nm.startswith("mono_") or nm == "next_stop" or
                    nm == "time" or nm.startswith("morning_") or
                    nm.startswith("evening_")):
                continue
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

        extra_src = src_root / "RADIO_EXTRATRACKS"
        if extra_src.exists():
            for opus_path in collect_opus_files(extra_src):
                stem_upper = opus_path.stem.upper()
                if stem_upper in extra_by_stem and extra_by_stem[stem_upper] == station_name:
                    dur = get_opus_duration(opus_path)
                    title = opus_path.stem.replace("_", " ").title()
                    songs.append({
                        "key": f"songs_extra_{opus_path.stem}",
                        "title": title,
                        "artist": "Unknown",
                        "dur": dur,
                        "path": opus_path,
                        "folder": "EXTRA",
                    })

        song_intro_map = {i: [] for i in range(len(songs))}
        for si, song in enumerate(songs):
            folder_prefix = song["folder"].upper()
            if folder_prefix in intro_by_prefix:
                for opus_path, dur in intro_by_prefix[folder_prefix]:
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
                for p, _d in intro_by_prefix.get(song["folder"].upper(), []):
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
            "name": station_name,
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
                        [["music", 0.45], ["ident", 0.22], ["dj_banter", 0.18], ["advert", 0.08], ["news", 0.07]]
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

        pack_stem = sender_name.lower()
        pack_path = dst_dir / f"{pack_stem}.radiopak"
        pack_data = build_pack(
            [station], [], [], [], files_map, GAME,
        )
        write_pack(pack_path, pack_data)
        print(f"Wrote {pack_path} ({len(pack_data)} bytes, {len(station_songs)} songs)")

    advert_entries = []
    advert_files = {}
    adverts_src = src_root / "RADIO_ADVERTS"
    if adverts_src.exists():
        for opus_path in collect_opus_files(adverts_src):
            key = f"adverts_{opus_path.stem}"
            dur = get_opus_duration(opus_path)
            advert_entries.append({"k": key, "t": "Commercial", "s": dur})
            advert_files[key] = (opus_path, dur)

    advert_station = {
        "name": "GTA IV Commercials",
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
    advert_pack_path = dst_dir / "gta4_adverts.radiopak"
    advert_pack_data = build_pack(
        [advert_station], [], [], [], advert_files, GAME,
    )
    write_pack(advert_pack_path, advert_pack_data)
    print(f"Wrote {advert_pack_path} ({len(advert_pack_data)} bytes, {len(advert_entries)} commercials)")

    news_items = []
    news_files = {}
    for news_src_name in ("RADIO_NEWS", "RADIO_WEATHER"):
        news_src = src_root / news_src_name
        if not news_src.exists():
            continue
        for opus_path in collect_opus_files(news_src):
            key = f"news_{news_src_name}_{opus_path.stem}"
            dur = get_opus_duration(opus_path)
            news_items.append({"k": key, "t": "Weazel News", "s": dur})
            news_files[key] = (opus_path, dur)

    news_block = {"name": "gta4_news", "items": news_items}
    news_pack_path = dst_dir / "gta4_news.newspak"
    news_pack_data = build_pack(
        [], [news_block], [], [], news_files, GAME,
    )
    write_pack(news_pack_path, news_pack_data)
    print(f"Wrote {news_pack_path} ({len(news_pack_data)} bytes, {len(news_items)} news items)")

    indep_dir = src_root / "RADIO_INDEPENDENCE"
    indepo_files = {}
    dj_intro_pool = []
    dj_outro_pool = []
    voice_pool = []
    jingle_pool = []
    toad_pool = []
    tonews_pool = []

    if indep_dir.exists():
        for i in range(1, 39):
            folder = indep_dir / f"INTRO_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"dj_intro_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    dj_intro_pool.append({"k": key, "t": "DJ Intro", "s": dur})
                    indepo_files[key] = (opus_path, dur)

        for i in range(1, 42):
            folder = indep_dir / f"OUTRO_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"dj_outro_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    dj_outro_pool.append({"k": key, "t": "DJ Outro", "s": dur})
                    indepo_files[key] = (opus_path, dur)

        for i in range(1, 46):
            folder = indep_dir / f"SOLO_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"voices_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    voice_pool.append({"k": key, "t": "DJ Talk", "s": dur})
                    indepo_files[key] = (opus_path, dur)

        for i in range(1, 18):
            folder = indep_dir / f"ID_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"jingles_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    jingle_pool.append({"k": key, "t": "Station ID", "s": dur})
                    indepo_files[key] = (opus_path, dur)

        for i in range(1, 6):
            folder = indep_dir / f"TO_AD_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"toads_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    toad_pool.append(key)
                    indepo_files[key] = (opus_path, dur)

        for i in range(1, 5):
            folder = indep_dir / f"TO_NEWS_{i:02d}"
            if folder.exists():
                for opus_path in collect_opus_files(folder):
                    key = f"tonews_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    tonews_pool.append(key)
                    indepo_files[key] = (opus_path, dur)

    indep_station = {
        "name": "Independence FM",
        "logo": f"/logos/gta4/RADIO_INDEPENDENCE.png",
        "songs": [],
        "jingles": jingle_pool,
        "ads": [],
        "talk": [],
        "news": False,
        "beds": [],
        "rules": {"table": {"": [["music", 1.0]]}},
        "voices": voice_pool,
        "toads": toad_pool,
        "tonews": tonews_pool,
        "kind": "music",
    }
    indep_pack_path = dst_dir / "radio_independence.radiopak"
    indep_pack_data = build_pack(
        [indep_station], [], [], [], indepo_files, GAME,
    )
    write_pack(indep_pack_path, indep_pack_data)
    print(f"Wrote {indep_pack_path} ({len(indep_pack_data)} bytes, 0 songs)")

    print("\nDone.")


if __name__ == "__main__":
    main()