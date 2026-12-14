#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
charts_dir="${script_dir}/charts"

if [[ ! -d "${charts_dir}" ]]; then
    printf 'Charts directory not found: %s\n' "${charts_dir}" >&2
    exit 1
fi

find "${charts_dir}" -mindepth 1 -type f \( -name 'track.mp3' -o -name 'bg.png' -o -name 'pv.mp4' \) -delete

printf 'Removed default media files under %s\n' "${charts_dir}"
