#!/usr/bin/env bash
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
out=$1
threads=$(nproc)

mkdir -p "$out"
mapfile -t paths < "$here/testdata/paths.txt"
cd "$repo/testdata/corpus"

phpstan() {
  local level=$1 config=$2 report=$3 status=0
  php ../phpstan/vendor/bin/phpstan analyse --configuration "$repo/$config" --level "$level" \
    --error-format=json --no-progress --memory-limit=2G "${paths[@]}" < /dev/null > "$report" || status=$?
  if [ "$status" -gt 1 ]; then
    echo "phpstan failed with status $status for $config at level $level" >&2
    return "$status"
  fi
}

# Psalm runs outside the corpus: in it, it loads the files with functions before
# it starts to record which files the autoloader loads, and knows none of them.
psalm() {
  local config=$1 report=$2 status=0
  (cd ../psalm && php vendor/bin/psalm --config="$repo/$config" --no-cache --no-progress --threads="$threads" \
    --output-format=json "${paths[@]/#/../corpus/}") < /dev/null > "$report" || status=$?
  if [ "$status" -ne 0 ] && [ "$status" -ne 2 ]; then
    echo "psalm failed with status $status for $config" >&2
    return "$status"
  fi
}

while read -r name tool level config; do
  case "$tool" in
    phpstan) phpstan "$level" "$config" "$out/$name.json" ;;
    psalm) psalm "$config" "$out/$name.json" ;;
    *) echo "unknown tool $tool for run $name" >&2; exit 1 ;;
  esac
done < "$here/testdata/runs.txt"
