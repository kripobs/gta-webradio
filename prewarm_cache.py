#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
prewarm_cache.py

Rendert den Low-Bandwidth-Disk-Cache (./cache_low) vorab auf dem PC,
statt auf On-the-Fly-Transcoding zu warten. Liest .radiopak / .newspak
(AWCPACK1, siehe pack.go) und transkodiert jedes eingebettete .opus
via opusdec + opusenc in den Server-kompatiblen Cache.

Ergebnisse landen exakt unter <cache-dir>/<packDatei>/<key>.opus
(und unter <cache-dir>/legacy/<relPfad>.opus für --legacy-dir),
damit der Go-Server sie ohne Anpassung als Cache-Hit ausliefert.

Beispiel:
    python prewarm_cache.py --packs ./Pakfiles --cache-dir ./cache_low --workers 8
"""

import argparse
import concurrent.futures
import json
import os
import shutil
import struct
import subprocess
import sys
from pathlib import Path

HEADER_SIZE = 32
MAGIC = b"AWCPACK1"

VOICE_KEYWORDS = ("adverts", "news", "jingle", "dj", "intro", "outro", "toads", "tonews", "id_")


def parse_args():
    ap = argparse.ArgumentParser(description="Pre-render Low-Bandwidth audio cache (cache_low).")
    ap.add_argument("--packs", default="./Pakfiles",
                    help="Ordner mit .radiopak / .newspak-Dateien (Default: ./Pakfiles)")
    ap.add_argument("--legacy-dir", default="",
                    help="Optionaler Legacy-Audio-Ordner (Default: keine)")
    ap.add_argument("--cache-dir", default="./cache_low",
                    help="Ziel-Cache-Verzeichnis (Default: ./cache_low)")
    ap.add_argument("--low-bitrate", type=int, default=48,
                    help="kbps für Musik & Talkshows (Default: 48)")
    ap.add_argument("--low-voice-bitrate", type=int, default=24,
                    help="kbps für Sprache, Ads, News, Jingles, DJ & Mono (Default: 24)")
    ap.add_argument("--workers", type=int, default=(os.cpu_count() or 4),
                    help="Parallele Worker-Threads (Default: CPU-Anzahl oder 4)")
    return ap.parse_args()


def find_opus_tools():
    """Sucht opusenc/opusdec im aktuellen Verzeichnis und im PATH."""
    for name in ("opusenc", "opusenc.exe"):
        enc = shutil.which(name, path=".")
        if enc:
            dec_name = "opusdec.exe" if name.endswith(".exe") else "opusdec"
            dec = shutil.which(dec_name, path=".")
            if dec:
                return enc, dec
    enc = shutil.which("opusenc")
    dec = shutil.which("opusdec")
    return enc, dec


def read_pack_index(path):
    """Liest den AWCPACK1-Header + JSON-Index einer Pack-Datei."""
    with open(path, "rb") as f:
        header = f.read(HEADER_SIZE)
        if len(header) < HEADER_SIZE or header[:8] != MAGIC:
            raise ValueError(f"not an AWCPACK1 pack: {path}")
        joff = struct.unpack_from("<Q", header, 16)[0]
        jlen = struct.unpack_from("<Q", header, 24)[0]
        f.seek(joff)
        raw = f.read(jlen)
    data = json.loads(raw.decode("utf-8"))
    files = {}
    for key, val in data.get("files", {}).items():
        if isinstance(val, list) and len(val) >= 2:
            files[key] = (int(val[0]), int(val[1]))
    return files


def is_opus_mono(data):
    """Prüft, ob ein .opus-Blob im OpusHead-Header Mono (channels==1) meldet."""
    idx = data.find(b"OpusHead")
    if idx < 0 or idx + 10 > len(data):
        return False
    return data[idx + 9] == 1


def extract_audio(pack_path, key):
    """Liest die eingebetteten Opus-Bytes für einen Key aus der Pack-Datei."""
    files = read_pack_index(pack_path)
    if key not in files:
        return None
    offset, length = files[key]
    with open(pack_path, "rb") as f:
        f.seek(offset)
        return f.read(length)


def transcode_bytes(data, enc, dec, voice_bitrate, music_bitrate):
    """Transkodiert Opus-Bytes via opusdec -> opusenc und gibt (out_bytes, voice) zurück."""
    voice = is_opus_mono(data)
    rate = voice_bitrate if voice else music_bitrate
    profile = "--downmix-mono --speech" if voice else "--music"

    dec_proc = subprocess.run(
        [dec, "--force-wav", "-", "-"],
        input=data, capture_output=True,
    )
    if dec_proc.returncode != 0:
        return None, voice

    enc_proc = subprocess.run(
        [enc, "--quiet", "--bitrate", str(rate)] + profile.split() + ["-", "-"],
        input=dec_proc.stdout, capture_output=True,
    )
    if enc_proc.returncode != 0:
        return None, voice
    return enc_proc.stdout, voice


def transcode_file(src_path, enc, dec, voice_bitrate, music_bitrate):
    """Transkodiert eine Legacy-Datei via opusdec -> opusenc."""
    voice = is_opus_mono(Path(src_path).read_bytes())
    rate = voice_bitrate if voice else music_bitrate
    profile = "--downmix-mono --speech" if voice else "--music"

    dec_proc = subprocess.run(
        [dec, "--force-wav", src_path, "-"],
        capture_output=True,
    )
    if dec_proc.returncode != 0:
        return None, voice

    enc_proc = subprocess.run(
        [enc, "--quiet", "--bitrate", str(rate)] + profile.split() + ["-", "-"],
        input=dec_proc.stdout, capture_output=True,
    )
    if enc_proc.returncode != 0:
        return None, voice
    return enc_proc.stdout, voice


def is_voice_key(key):
    low = key.lower()
    return any(kw in low for kw in VOICE_KEYWORDS)


def should_skip_key(key):
    """Ignoriere Nicht-Audio-Keys wie Logos."""
    low = key.lower()
    return low.startswith("logos/") or low.endswith((".png", ".jpg", ".jpeg", ".webp", ".svg"))


def process_pack_entry(pack_path, key, cache_dir, enc, dec, voice_bitrate, music_bitrate):
    """Transkodiert einen einzelnen Pack-Eintrag und schreibt den Cache."""
    if should_skip_key(key):
        return None, 0, 0

    pack_name = Path(pack_path).name
    rel_cache = Path(pack_name) / (key + ".opus")
    cache_path = Path(cache_dir) / rel_cache

    if cache_path.exists() and cache_path.stat().st_size > 0:
        return cache_path, 0, 0  # bereits vorhanden

    data = extract_audio(pack_path, key)
    if data is None or len(data) == 0:
        return None, 0, 0

    out_bytes, voice = transcode_bytes(data, enc, dec, voice_bitrate, music_bitrate)
    if out_bytes is None:
        return None, 0, 0

    cache_path.parent.mkdir(parents=True, exist_ok=True)
    tmp_path = str(cache_path) + ".tmp.opus"
    with open(tmp_path, "wb") as f:
        f.write(out_bytes)
    os.replace(tmp_path, cache_path)

    rate = voice_bitrate if voice else music_bitrate
    return cache_path, len(out_bytes), rate


def process_legacy_file(src_path, rel_path, cache_dir, enc, dec, voice_bitrate, music_bitrate):
    """Transkodiert eine einzelne Legacy-Datei in den Cache."""
    cache_path = Path(cache_dir) / "legacy" / (rel_path + ".opus")
    if cache_path.exists() and cache_path.stat().st_size > 0:
        return cache_path, 0, 0

    if not Path(src_path).exists():
        return None, 0, 0

    out_bytes, voice = transcode_file(src_path, enc, dec, voice_bitrate, music_bitrate)
    if out_bytes is None:
        return None, 0, 0

    cache_path.parent.mkdir(parents=True, exist_ok=True)
    tmp_path = str(cache_path) + ".tmp.opus"
    with open(tmp_path, "wb") as f:
        f.write(out_bytes)
    os.replace(tmp_path, cache_path)

    rate = voice_bitrate if voice else music_bitrate
    return cache_path, len(out_bytes), rate


def main():
    args = parse_args()

    enc, dec = find_opus_tools()
    if not enc or not dec:
        print("FEHLER: opusenc und opusdec (opus-tools) wurden nicht gefunden.", file=sys.stderr)
        print("        Bitte opus-tools installieren oder opusenc.exe/opusdec.exe ins",
              "aktuelle Verzeichnis legen.", file=sys.stderr)
        sys.exit(1)

    packs_dir = Path(args.packs)
    cache_dir = Path(args.cache_dir)
    cache_dir.mkdir(parents=True, exist_ok=True)

    # Alle Pack-Dateien sammeln
    pack_files = []
    if packs_dir.exists():
        for p in sorted(packs_dir.iterdir()):
            if p.is_file() and p.suffix in (".radiopak", ".newspak", ".pak"):
                pack_files.append(p)

    # Alle Einträge sammeln (Pack-Dateien)
    jobs = []  # (beschreibung, callable)
    total_original = 0
    for pack_path in pack_files:
        try:
            files = read_pack_index(pack_path)
        except Exception as e:
            print(f"Überspringe {pack_path.name}: {e}", file=sys.stderr)
            continue
        for key in files:
            if should_skip_key(key):
                continue
            jobs.append((f"{pack_path.name} -> {key}",
                         lambda pp=pack_path, k=key: process_pack_entry(
                             pp, k, cache_dir, enc, dec,
                             args.low_voice_bitrate, args.low_bitrate)))

    # Legacy-Dateien sammeln
    legacy_files = []
    if args.legacy_dir:
        legacy_root = Path(args.legacy_dir)
        if legacy_root.exists():
            audio_exts = {".opus", ".ogg", ".mp3", ".flac", ".wav", ".m4a", ".aac"}
            for root, _dirs, files in os.walk(legacy_root):
                for fn in files:
                    p = Path(root) / fn
                    if p.suffix.lower() in audio_exts:
                        rel = p.relative_to(legacy_root).as_posix()
                        legacy_files.append((p, rel))

    for p, rel in legacy_files:
        jobs.append((f"legacy -> {rel}",
                     lambda pp=p, r=rel: process_legacy_file(
                         pp, r, cache_dir, enc, dec,
                         args.low_voice_bitrate, args.low_bitrate)))

    total = len(jobs)
    if total == 0:
        print("Keine transkodierbaren Einträge gefunden.")
        return

    print(f"Opus-Tools: enc={enc} dec={dec}")
    print(f"Packs: {len(pack_files)}, Legacy-Dateien: {len(legacy_files)}, "
          f"Einträge gesamt: {total}, Worker: {args.workers}")
    print("-" * 70)

    done = 0
    saved_mb = 0.0
    with concurrent.futures.ThreadPoolExecutor(max_workers=args.workers) as ex:
        futures = {ex.submit(fn): desc for desc, fn in jobs}
        for fut in concurrent.futures.as_completed(futures):
            desc = futures[fut]
            try:
                cache_path, size, rate = fut.result()
            except Exception as e:
                print(f"FEHLER bei {desc}: {e}")
                done += 1
                continue
            done += 1
            if cache_path:
                saved_mb += size / (1024 * 1024)
                voice = "24k" if rate == args.low_voice_bitrate else "48k"
                print(f"[{done:>4}/{total}] {desc} ({voice})")
            else:
                print(f"[{done:>4}/{total}] {desc} (übersprungen/fehler)")

    print("-" * 70)
    print(f"Fertig: {done}/{total} Einträge verarbeitet, "
          f"Cache unter {cache_dir} (~{saved_mb:.1f} MB).")


if __name__ == "__main__":
    main()
