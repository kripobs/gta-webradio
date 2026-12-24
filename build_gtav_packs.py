#!/usr/bin/env python3
r"""Build GTA V radio packs from a folder structure into AWCPACK1 .radiopak / .newspak files.

Quell-Layout (beispielhaft, unter --src):
    <sender>/                     -> Musik- oder Talk-Sender
        intro/  general/  to/     -> Clips via .awc.xml Mapping
        id_*/  ident_*/  jingle_*/ -> Jingles
        mono_solo_*/  mono_*/  next_stop/  time/  morning_*/  evening_/ -> Voices
        <song>/track.opus          -> Songs mit optionalen .awc.xml DJ-Markern
    RADIO_ADVERTS/*.opus          -> zentrale Werbung (-> gtav_adverts.radiopak)
    RADIO_NEWS/*.opus             -> zentrale News (-> gtav_news.newspak)

Nur *.opus-Dateien werden verpackt; *.wav wird ignoriert.

Beispiel:
    python build_gtav_packs.py --src ./export_gtav --out ./Pakfiles
"""

import argparse
import json
import os
import struct
import subprocess
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path

GAME = "GTA V"

SENDER_NAMES = {
    "RADIO_01_CLASS_ROCK": "Los Santos Rock Radio",
    "RADIO_02_POP": "Non-Stop-Pop FM",
    "RADIO_03_HIPHOP_NEW": "Radio Los Santos",
    "RADIO_04_PUNK": "Channel X",
    "RADIO_05_TALK_01": "West Coast Talk Radio",
    "RADIO_06_COUNTRY": "Rebel Radio",
    "RADIO_07_DANCE_01": "Soulwax FM",
    "RADIO_08_MEXICAN": "East Los FM",
    "RADIO_09_HIPHOP_OLD": "West Coast Classics",
    "RADIO_11_TALK_02": "Blaine County Radio",
    "RADIO_12_REGGAE": "The Blue Ark",
    "RADIO_13_JAZZ": "Worldwide FM",
    "RADIO_14_DANCE_02": "FlyLo FM",
    "RADIO_15_MOTOWN": "The Lowdown 91.1",
    "RADIO_16_SILVERLAKE": "Radio Mirror Park",
    "RADIO_17_FUNK": "Space 103.2",
    "RADIO_18_90S_ROCK": "Vinewood Boulevard Radio",
}

TALK_SENDERS = {"RADIO_05_TALK_01", "RADIO_11_TALK_02"}

SENDER_LOGOS = {
    "RADIO_01_CLASS_ROCK": "https://static.wikia.nocookie.net/gtawiki/images/7/7c/LosSantosRockRadio-GTAV-Logo.svg/revision/latest?cb=20220108080631",
    "RADIO_02_POP": "https://static.wikia.nocookie.net/gtawiki/images/5/51/NonStopPopFM-GTAV-Logo.svg/revision/latest?cb=20220108080720",
    "RADIO_03_HIPHOP_NEW": "https://static.wikia.nocookie.net/gtawiki/images/e/ea/RadioLosSantos-GTAV-Logo.svg/revision/latest?cb=20220108080747",
    "RADIO_04_PUNK": "https://static.wikia.nocookie.net/gtawiki/images/3/36/ChannelX-GTAV-Logo.svg/revision/latest?cb=20220108080846",
    "RADIO_05_TALK_01": "https://static.wikia.nocookie.net/gtawiki/images/c/c7/WCTR-GTAV-Logo.svg/revision/latest?cb=20220108081829",
    "RADIO_06_COUNTRY": "https://static.wikia.nocookie.net/gtawiki/images/c/ca/RebelRadio-GTAV-Logo.svg/revision/latest?cb=20220108080949",
    "RADIO_07_DANCE_01": "https://static.wikia.nocookie.net/gtawiki/images/3/32/SoulwaxFM-GTAV-Logo.svg/revision/latest?cb=20220108081044",
    "RADIO_08_MEXICAN": "https://static.wikia.nocookie.net/gtawiki/images/c/c4/EastLosFM-GTAV-Logo.svg/revision/latest?cb=20220108081122",
    "RADIO_09_HIPHOP_OLD": "https://static.wikia.nocookie.net/gtawiki/images/9/9f/WestCoastClassics-GTAV-Logo.svg/revision/latest?cb=20220108081157",
    "RADIO_11_TALK_02": "https://static.wikia.nocookie.net/gtawiki/images/5/58/BlaineCountyTalkRadio-GTAV-Logo.svg/revision/latest?cb=20220108081915",
    "RADIO_12_REGGAE": "https://static.wikia.nocookie.net/gtawiki/images/a/a9/TheBlueArk-GTAV-Logo.svg/revision/latest?cb=20220108081231",
    "RADIO_13_JAZZ": "https://static.wikia.nocookie.net/gtawiki/images/a/a8/WorldwideFM-GTAV-Logo.svg/revision/latest?cb=20220108081321",
    "RADIO_14_DANCE_02": "https://static.wikia.nocookie.net/gtawiki/images/3/35/FlyLoFM-GTAV-Logo.svg/revision/latest?cb=20220108081407",
    "RADIO_15_MOTOWN": "https://static.wikia.nocookie.net/gtawiki/images/d/de/TheLowdown91.1-GTAV-Logo.svg/revision/latest?cb=20220108081457",
    "RADIO_16_SILVERLAKE": "https://static.wikia.nocookie.net/gtawiki/images/2/2f/RadioMirrorPark-GTAV-Logo.svg/revision/latest?cb=20220108081629",
    "RADIO_17_FUNK": "https://static.wikia.nocookie.net/gtawiki/images/7/78/Space103.2-GTAV-Logo.svg/revision/latest?cb=20220108081706",
    "RADIO_18_90S_ROCK": "https://static.wikia.nocookie.net/gtawiki/images/5/53/VinewoodBoulevardRadio-GTAV-Logo.svg/revision/latest?cb=20220108081753",
}


def download_logos(logo_dir):
    logo_dir.mkdir(parents=True, exist_ok=True)
    for sender_name, url in SENDER_LOGOS.items():
        out = logo_dir / f"{sender_name}.svg"
        if out.exists():
            continue
        try:
            req = urllib.request.Request(url, headers={
                "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36",
                "Referer": "https://gta.fandom.com/",
            })
            with urllib.request.urlopen(req, timeout=15) as resp:
                data = resp.read()
            with open(out, "wb") as f:
                f.write(data)
            print(f"Downloaded logo: {sender_name}.svg")
        except Exception as e:
            print(f"Failed to download logo for {sender_name}: {e}")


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


def parse_awc_xml_streams(xml_path):
    tree = ET.parse(xml_path)
    root = tree.getroot()
    streams = {}
    for item in root.findall(".//Item"):
        name = item.find("Name")
        filename = item.find("FileName")
        if name is not None and name.text and filename is not None and filename.text:
            streams[name.text.strip()] = filename.text.strip()
    return streams


def parse_awc_xml_dj_markers(xml_path):
    tree = ET.parse(xml_path)
    root = tree.getroot()
    markers = []
    for item in root.findall(".//Item"):
        name = item.find("Name")
        value = item.find("Value")
        if name is not None and name.text == "dj" and value is not None and value.text:
            markers.append(value.text.strip())
    return markers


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
    ap = argparse.ArgumentParser(description="Build GTA V radio packs (AWCPACK1).")
    ap.add_argument("--src", default="./export_gtav",
                    help="Quellverzeichnis mit GTA V Radio-Ordnerstruktur (Default: ./export_gtav)")
    ap.add_argument("--out", default="./Pakfiles",
                    help="Zielverzeichnis für .radiopak / .newspak (Default: ./Pakfiles)")
    ap.add_argument("--logos", default=None,
                    help="Zielverzeichnis für Senderlogos (Default: <out>/web/logos/gtav)")
    return ap.parse_args()


def main():
    args = parse_args()
    src_root = Path(args.src)
    dst_dir = Path(args.out)
    logo_dir = Path(args.logos) if args.logos else dst_dir / "web" / "logos" / "gtav"

    download_logos(logo_dir)
    dst_dir.mkdir(parents=True, exist_ok=True)

    advert_entries = []
    advert_files = {}
    adverts_src = src_root / "RADIO_ADVERTS"
    if adverts_src.exists():
        for opus_path in collect_opus_files(adverts_src):
            key = f"adverts_{opus_path.stem}"
            dur = get_opus_duration(opus_path)
            advert_entries.append({"k": key, "t": "Commercial", "s": dur})
            advert_files[key] = (opus_path, dur)

    for sender_dir in sorted(src_root.iterdir()):
        if not sender_dir.is_dir():
            continue
        sender_name = sender_dir.name
        if sender_name in ("RADIO_NEWS", "RADIO_ADVERTS"):
            continue

        is_talk = sender_name in TALK_SENDERS
        station_name = SENDER_NAMES.get(
            sender_name, sender_name.replace("RADIO_", "").replace("_", " ").title()
        )
        kind = "talk" if is_talk else "music"

        intro_xml = sender_dir / "intro.awc.xml"
        intro_streams = parse_awc_xml_streams(intro_xml) if intro_xml.exists() else {}

        general_xml = sender_dir / "general.awc.xml"
        general_streams = parse_awc_xml_streams(general_xml) if general_xml.exists() else {}

        to_xml = sender_dir / "to.awc.xml"
        to_streams = parse_awc_xml_streams(to_xml) if to_xml.exists() else {}

        intro_clips = []
        intro_dir = sender_dir / "intro"
        if intro_dir.exists():
            for hash_name, wav_name in intro_streams.items():
                opus_name = wav_name.replace(".wav", ".opus")
                opus_path = intro_dir / opus_name
                if not opus_path.exists():
                    opus_path = intro_dir / (hash_name.replace("hash_", "0x") + ".opus")
                if opus_path.exists():
                    dur = get_opus_duration(opus_path)
                    intro_clips.append((hash_name, opus_path, dur))

        general_clips = []
        general_dir = sender_dir / "general"
        if general_dir.exists():
            for hash_name, wav_name in general_streams.items():
                opus_name = wav_name.replace(".wav", ".opus")
                opus_path = general_dir / opus_name
                if not opus_path.exists():
                    opus_path = general_dir / (hash_name.replace("hash_", "0x") + ".opus")
                if opus_path.exists():
                    dur = get_opus_duration(opus_path)
                    general_clips.append((hash_name, opus_path, dur))

        toad_keys = []
        tonews_keys = []
        to_files = {}
        to_dir = sender_dir / "to"
        if to_dir.exists():
            for opus_path in collect_opus_files(to_dir):
                key = f"to_{opus_path.stem}"
                dur = get_opus_duration(opus_path)
                to_files[key] = (opus_path, dur)
                if "ad" in opus_path.stem:
                    toad_keys.append(key)
                elif "news" in opus_path.stem:
                    tonews_keys.append(key)

        jingle_items = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if nm.startswith("id_") or nm.startswith("ident_") or nm.startswith("jingle_"):
                for opus_path in collect_opus_files(item_dir):
                    key = f"jingles_{nm}_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    jingle_items.append((key, opus_path, dur))

        voice_items = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if (nm.startswith("mono_solo_") or nm.startswith("mono_") or
                    nm == "next_stop" or nm == "time" or
                    nm.startswith("morning_") or nm.startswith("evening_")):
                for opus_path in collect_opus_files(item_dir):
                    key = f"voices_{nm}_{opus_path.stem}"
                    dur = get_opus_duration(opus_path)
                    voice_items.append((key, opus_path, dur))

        songs = []
        for item_dir in sender_dir.iterdir():
            if not item_dir.is_dir():
                continue
            nm = item_dir.name
            if (nm == "general" or nm == "intro" or nm == "to" or
                    nm.startswith("id_") or nm.startswith("ident_") or
                    nm.startswith("jingle_") or nm.startswith("mono_") or
                    nm.startswith("mono_solo_") or nm == "next_stop" or
                    nm == "time" or nm.startswith("morning_") or
                    nm.startswith("evening_")):
                continue
            for opus_path in collect_opus_files(item_dir):
                dur = get_opus_duration(opus_path)
                title = opus_path.stem.replace("_", " ").title()
                song_xml = item_dir / f"{opus_path.stem}.awc.xml"
                dj_markers = parse_awc_xml_dj_markers(song_xml) if song_xml.exists() else []
                songs.append({
                    "key": f"songs_{nm}_{opus_path.stem}",
                    "title": title,
                    "artist": "Unknown",
                    "dur": dur,
                    "path": opus_path,
                    "dj_markers": dj_markers,
                })

        logo_path = f"/logos/gtav/{sender_name}.svg"

        station = {
            "name": station_name,
            "logo": logo_path,
            "songs": [],
            "jingles": [],
            "ads": [],
            "talk": [],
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
            "voices": [],
            "toads": toad_keys,
            "tonews": tonews_keys,
            "kind": kind,
        }

        files_map = {}
        files_map.update(to_files)

        for key, path, dur in jingle_items:
            station["jingles"].append({"k": key, "t": "Station ID", "s": dur})
            files_map[key] = (path, dur)

        for key, path, dur in voice_items:
            station["voices"].append({"k": key, "t": "DJ Talk", "s": dur})
            files_map[key] = (path, dur)

        station["ads"] = []

        matched_hashes = set()
        song_intro_map = {i: [] for i in range(len(songs))}
        for si, song in enumerate(songs):
            for marker_hash in song["dj_markers"]:
                for hash_name, opus_path, dur in intro_clips:
                    if hash_name == marker_hash and hash_name not in matched_hashes:
                        matched_hashes.add(hash_name)
                        key = f"intro_{hash_name}"
                        files_map[key] = (opus_path, dur)
                        song_intro_map[si].append((key, 0.5, 0.5 + dur, dur))
                        break

        unmatched = [(h, p, d) for h, p, d in intro_clips if h not in matched_hashes]
        for i, (hash_name, opus_path, dur) in enumerate(unmatched):
            si = i % len(songs) if songs else 0
            key = f"intro_{hash_name}"
            files_map[key] = (opus_path, dur)
            song_intro_map[si].append((key, 0.5, 0.5 + dur, dur))

        song_outro_map = {i: [] for i in range(len(songs))}
        for i, (hash_name, opus_path, dur) in enumerate(general_clips):
            si = i % len(songs) if songs else 0
            song_dur = songs[si]["dur"] if si < len(songs) else 0
            start = max(0.0, song_dur - dur - 1.0)
            end = song_dur
            key = f"general_{hash_name}"
            files_map[key] = (opus_path, dur)
            song_outro_map[si].append((key, start, end, dur))

        for si, song in enumerate(songs):
            dj_intro = []
            dj_outro = []
            for key, s, e, _cd in song_intro_map.get(si, []):
                dj_intro.append([s, e, [key]])
            for key, s, e, _cd in song_outro_map.get(si, []):
                dj_outro.append([s, e, [key]])

            song_entry = {
                "k": song["key"],
                "t": song["title"],
                "a": song["artist"],
                "s": song["dur"],
                "c": 1.0,
            }
            if dj_intro or dj_outro:
                song_entry["dj"] = {"i": dj_intro, "o": dj_outro}
            station["songs"].append(song_entry)
            files_map[song["key"]] = (song["path"], song["dur"])

        if is_talk:
            for key, path, dur in voice_items:
                station["talk"].append({"k": key, "t": "DJ Talk", "s": dur})

        pack_stem = sender_name.lower()
        pack_path = dst_dir / f"{pack_stem}.radiopak"
        pack_data = build_pack(
            [station], [], [], [], files_map, GAME,
        )
        write_pack(pack_path, pack_data)
        print(f"Wrote {pack_path} ({len(pack_data)} bytes, {len(songs)} songs)")

    advert_station = {
        "name": "GTA V Commercials",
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
    advert_pack_path = dst_dir / "gtav_adverts.radiopak"
    advert_pack_data = build_pack(
        [advert_station], [], [], [], advert_files, GAME,
    )
    write_pack(advert_pack_path, advert_pack_data)
    print(f"Wrote {advert_pack_path} ({len(advert_pack_data)} bytes, {len(advert_entries)} commercials)")

    news_src = src_root / "RADIO_NEWS"
    news_items = []
    news_files = {}
    if news_src.exists():
        for opus_path in collect_opus_files(news_src):
            key = f"news_{opus_path.stem}"
            dur = get_opus_duration(opus_path)
            news_items.append({"k": key, "t": "Weazel News", "s": dur})
            news_files[key] = (opus_path, dur)

    news_station = {
        "name": "GTA V News",
        "logo": "",
        "songs": [],
        "jingles": [],
        "ads": [],
        "talk": [],
        "news": True,
        "beds": [],
        "rules": {"table": {"": [["music", 1.0]]}},
        "voices": [],
        "toads": [],
        "tonews": [],
        "kind": "news",
    }
    news_block = {"name": "gtav_news", "items": news_items}

    news_files_map = dict(news_files)
    news_pack_path = dst_dir / "gtav_news.newspak"
    news_pack_data = build_pack(
        [], [news_block], [], [], news_files_map, GAME,
    )
    write_pack(news_pack_path, news_pack_data)
    print(f"Wrote {news_pack_path} ({len(news_pack_data)} bytes, {len(news_items)} news items)")

    print("\nDone.")


if __name__ == "__main__":
    main()