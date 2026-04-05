#!/usr/bin/env sh
set -eu

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
OUT_DIR="$ROOT_DIR/perf/backend/.fixtures"

mkdir -p "$OUT_DIR"

create_fixture() {
  size_mb="$1"
  name="$2"
  size_bytes=$((size_mb * 1024 * 1024))
  out_file="$OUT_DIR/$name"

  if [ -f "$out_file" ]; then
    current_size="$(wc -c < "$out_file" | tr -d ' ')"
    if [ "$current_size" = "$size_bytes" ]; then
      echo "fixture exists: $name (${size_mb}MB)"
      return
    fi
  fi

  echo "generating fixture: $name (${size_mb}MB)"
  dd if=/dev/zero of="$out_file" bs=1m count="$size_mb" status=none
}

create_fixture_bytes() {
  size_bytes="$1"
  name="$2"
  out_file="$OUT_DIR/$name"

  if [ -f "$out_file" ]; then
    current_size="$(wc -c < "$out_file" | tr -d ' ')"
    if [ "$current_size" = "$size_bytes" ]; then
      echo "fixture exists: $name (${size_bytes} bytes)"
      return
    fi
  fi

  echo "generating fixture: $name (${size_bytes} bytes)"
  dd if=/dev/zero of="$out_file" bs=1024 count=$((size_bytes / 1024)) status=none
}

create_fixture_bytes $((256 * 1024)) small_256kb.bin
create_fixture 1 medium_1mb.bin
create_fixture 5 large_5mb.bin

echo "fixtures ready in $OUT_DIR"