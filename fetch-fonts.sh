#!/bin/sh
# Run once from the repository root. No npm or build step required.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p site/static/fonts/files
for font in exo-2 jetbrains-mono; do
    mkdir "$tmp/$font"
    curl -fsSL "https://registry.npmjs.org/@fontsource-variable/$font/-/$font-5.3.1.tgz" -o "$tmp/$font.tgz"
    tar -xzf "$tmp/$font.tgz" -C "$tmp/$font"
    src="$tmp/$font/package"
    cp "$src/LICENSE" "site/static/fonts/$font-LICENSE.txt"
    cp "$src"/files/*.woff2 site/static/fonts/files/
    sed 's/ Variable//g' "$src/wght.css" "$src/wght-italic.css" >> "$tmp/fonts.css"
done
cp "$tmp/fonts.css" site/static/fonts/fonts.css
