#!/usr/bin/env bash
# compare.sh [part]: run one part of the tests, or all of them, but those of internal/soundness. Every package is in one part.
set -euo pipefail

analyzer=(./analyzer)
session=(./session)
syntax=(./lexer ./parser ./names ./symbols ./phpdoc)
changes=(./fixes ./refactor ./types ./internal/undeclared)
apart=("${analyzer[@]}" "${session[@]}" "${syntax[@]}" "${changes[@]}" ./internal/soundness)

case "${1:-all}" in
  analyzer) packages=("${analyzer[@]}") ;;
  session) packages=("${session[@]}") ;;
  syntax) packages=("${syntax[@]}") ;;
  changes) packages=("${changes[@]}") ;;
  rest) mapfile -t packages < <(comm -23 <(go list ./... | sort) <(go list "${apart[@]}" | sort)) ;;
  all) mapfile -t packages < <(go list ./... | grep -vx "$(go list ./internal/soundness)") ;;
  *) echo "compare.sh: there is no part $1" >&2; exit 2 ;;
esac
go test -timeout 600s "${packages[@]}"
