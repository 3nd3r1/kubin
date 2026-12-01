#!/bin/sh
# Renders the link preview and the icon sizes into public/. Run from ui/
# inside nix-shell, which provides ImageMagick and KUBIN_FONT_DIR (Geist TTFs).
set -eu
: "${KUBIN_FONT_DIR:?run inside nix-shell}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cat >"$tmp/fonts.conf" <<CONF
<?xml version="1.0"?>
<fontconfig>
  <include ignore_missing="yes">/etc/fonts/fonts.conf</include>
  <dir>$KUBIN_FONT_DIR</dir>
  <cachedir>$tmp/cache</cachedir>
</fontconfig>
CONF
export FONTCONFIG_FILE="$tmp/fonts.conf"

magick -background none RSVG:og/og-image.svg -strip public/og.png

# The icon in its light colours (navy ink), as browsers and launchers show it.
icon() { magick -background "$1" -density 600 public/icon.svg -resize "$2x$2" -strip "$3"; }
icon none 16 "$tmp/16.png"
icon none 32 "$tmp/32.png"
icon none 48 "$tmp/48.png"
magick "$tmp/16.png" "$tmp/32.png" "$tmp/48.png" public/favicon.ico
icon none 192 public/icon-192.png
# iOS fills transparency with black, so the touch icon gets a white ground.
icon white 180 public/apple-touch-icon.png
