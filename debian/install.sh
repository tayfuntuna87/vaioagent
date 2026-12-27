#!/bin/sh
set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
BIN_SRC="$SCRIPT_DIR/vaio_agent"

if [ ! -f "$BIN_SRC" ]; then
    echo "Hata: $BIN_SRC bulunamadi." >&2
    exit 1
fi

if [ "$(id -u)" -eq 0 ]; then
    BIN_DIR="/usr/local/bin"
    ICON_DIR="/usr/local/share/pixmaps"
    APP_DIR="/usr/local/share/applications"
else
    BIN_DIR="${HOME}/.local/bin"
    ICON_DIR="${HOME}/.local/share/icons"
    APP_DIR="${HOME}/.local/share/applications"
fi

mkdir -p "$BIN_DIR" "$ICON_DIR" "$APP_DIR"

cp "$BIN_SRC" "$BIN_DIR/vaio_agent"
chmod 0755 "$BIN_DIR/vaio_agent"

if [ -f "$SCRIPT_DIR/update.sh" ]; then
    cp "$SCRIPT_DIR/update.sh" "$BIN_DIR/vaio-update"
    chmod 0755 "$BIN_DIR/vaio-update"
fi

if [ -f "$SCRIPT_DIR/vaio-icon.png" ]; then
    cp "$SCRIPT_DIR/vaio-icon.png" "$ICON_DIR/vaio-agent.png"
    chmod 0644 "$ICON_DIR/vaio-agent.png"
fi

if [ -f "$SCRIPT_DIR/vaio-agent.desktop" ]; then
    sed "s|/usr/local/bin/vaio_agent|$BIN_DIR/vaio_agent|g" "$SCRIPT_DIR/vaio-agent.desktop" > "$APP_DIR/vaio-agent.desktop"
    chmod 0644 "$APP_DIR/vaio-agent.desktop"
fi

echo "Vaio Agent kuruldu: $BIN_DIR/vaio_agent"
echo "Calistirmak icin:"
echo "  $BIN_DIR/vaio_agent         (yerel Linux uygulamasi - X11)"
echo "  $BIN_DIR/vaio_agent --web   (tarayici / web arayuzu)"
echo "  $BIN_DIR/vaio_agent --cli   (terminal modu)"
