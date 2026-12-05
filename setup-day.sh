#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || "$1" == "-h" || "$1" == "--help" ]]; then
    echo "Usage: bash setup-day.sh DAY_DIRECTORY"
    echo 'Example: bash setup-day.sh "2026/Day 5"'
    [[ $# -eq 1 && ( "$1" == "-h" || "$1" == "--help" ) ]] && exit 0
    exit 1
fi

root="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
case "$1" in
    /*) target="$1" ;;
    *) target="$root/$1" ;;
esac

for name in go.mod main.go; do
    if [[ -e "$target/$name" || -L "$target/$name" ]]; then
        echo "Refusing to overwrite $target/$name" >&2
        exit 1
    fi
done

version="$(go env GOVERSION)"
version="${version#go}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
    echo "Expected a stable Go toolchain; found $version" >&2
    exit 1
fi

mkdir -p -- "$target"
(
    set -o noclobber
    printf 'module adventofcode/day\n\ngo %s\n' "$version" > "$target/go.mod"
    cat "$root/templates/day-main.go.tmpl" > "$target/main.go"
)
gofmt -w "$target/main.go"

printf 'Created Go app in %s\n' "$target"
if [[ ! -f "$target/Input.txt" ]]; then
    echo "Add Input.txt, or pass your input file to go run ."
fi
printf 'Run: cd "%s" && go run .\n' "$target"
