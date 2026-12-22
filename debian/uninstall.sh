#!/bin/sh
set -eu

if [ "$(id -u)" -eq 0 ]; then
    BIN_PATH="/usr/local/bin/vaio_agent"
    ICON_PATH="/usr/local/share/pixmaps/vaio-agent.png"
    APP_PATH="/usr/local/share/applications/vaio-agent.desktop"
else
    BIN_PATH="${HOME}/.local/bin/vaio_agent"
    ICON_PATH="${HOME}/.local/share/icons/vaio-agent.png"
    APP_PATH="${HOME}/.local/share/applications/vaio-agent.desktop"
fi

rm -f "$BIN_PATH" "$ICON_PATH" "$APP_PATH"
echo "Vaio Agent kaldirildi."
echo "Not: Kayitli API anahtari varsa silmek icin: rm -rf \"\${XDG_CONFIG_HOME:-\$HOME/.config}/vaio-agent\""
