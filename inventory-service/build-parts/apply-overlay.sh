#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
    echo "Usage: $0 <generated-project-directory>" >&2
    exit 1
fi

if [ ! -d "$1" ] || [ -L "$1" ]; then
    echo "Generated project directory not found or is a symlink: $1" >&2
    exit 1
fi

target=$(CDPATH= cd -- "$1" && pwd -P)
overlay=$(CDPATH= cd -- "$(dirname "$0")/overlay" && pwd -P)
if [ ! -f "$target/go.mod" ] || ! grep -Fxq 'module github.com/openchami/inventory-service' "$target/go.mod"; then
    echo "Not an inventory-service generated project: $target" >&2
    exit 1
fi

files=$(mktemp)
trap 'rm -f "$files"' EXIT HUP INT TERM
find "$overlay" -type f -print > "$files"
if [ ! -s "$files" ]; then
    echo "Service overlay is empty: $overlay" >&2
    exit 1
fi

while IFS= read -r source; do
    relative=${source#"$overlay"/}
    destination=$target/$relative
    parent=$(dirname "$destination")
    while [ "$parent" != "$target" ]; do
        if [ -L "$parent" ] || { [ -e "$parent" ] && [ ! -d "$parent" ]; }; then
            echo "Overlay directory conflicts with existing path: $parent" >&2
            exit 1
        fi
        parent=$(dirname "$parent")
    done
    if [ -L "$destination" ] || { [ -e "$destination" ] && ! cmp -s "$source" "$destination"; }; then
        echo "Overlay file conflicts with existing path: $destination" >&2
        exit 1
    fi
done < "$files"

while IFS= read -r source; do
    relative=${source#"$overlay"/}
    destination=$target/$relative
    if [ ! -e "$destination" ]; then
        mkdir -p "$(dirname "$destination")"
        cp "$source" "$destination"
    fi
done < "$files"
