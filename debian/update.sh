#!/bin/sh
set -eu

REPO="tayfuntuna87/vaioagent"
API_URL="https://api.github.com/repos/$REPO/releases/latest"

# Locate existing vaio_agent binary
TARGET="$(command -v vaio_agent 2>/dev/null || true)"
if [ -z "$TARGET" ]; then
    if [ -x "/usr/local/bin/vaio_agent" ]; then
        TARGET="/usr/local/bin/vaio_agent"
    elif [ -x "${HOME}/.local/bin/vaio_agent" ]; then
        TARGET="${HOME}/.local/bin/vaio_agent"
    else
        SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
        TARGET="$SCRIPT_DIR/vaio_agent"
    fi
fi

echo "Vaio Agent guncelleniyor -> $TARGET"

TMP_DIR="$(mktemp -d /tmp/vaio-update.XXXXXX)"
trap 'rm -rf "$TMP_DIR"' EXIT

# Fetch latest release JSON
if command -v curl >/dev/null 2>&1; then
    curl -fsSL -H "Accept: application/vnd.github+json" "$API_URL" -o "$TMP_DIR/rel.json"
elif command -v wget >/dev/null 2>&1; then
    wget -qO "$TMP_DIR/rel.json" "$API_URL"
else
    echo "Hata: curl veya wget gerekli." >&2
    exit 1
fi

DL_URL="$(grep -o 'https://github.com/[^"]*debian-i386[^"]*\.tar\.gz' "$TMP_DIR/rel.json" | head -n 1 || true)"
if [ -z "$DL_URL" ]; then
    echo "Hata: Son surumde Linux Debian i386 paketi bulunamadi." >&2
    exit 1
fi

echo "Indiriliyor: $DL_URL"
if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$DL_URL" -o "$TMP_DIR/pkg.tar.gz"
else
    wget -qO "$TMP_DIR/pkg.tar.gz" "$DL_URL"
fi

tar -xzf "$TMP_DIR/pkg.tar.gz" -C "$TMP_DIR"
if [ ! -f "$TMP_DIR/vaio_agent" ]; then
    echo "Hata: Arsiv icinde vaio_agent bulunamadi." >&2
    exit 1
fi
chmod 0755 "$TMP_DIR/vaio_agent"

# Stop running Vaio Agent instances cleanly
pkill -x vaio_agent 2>/dev/null || true
sleep 0.4

if [ -w "$(dirname "$TARGET")" ]; then
    mv -f "$TMP_DIR/vaio_agent" "$TARGET"
    chmod 0755 "$TARGET"
else
    echo "Sistem klasorune kurulum icin yetki isteniyor..."
    if command -v pkexec >/dev/null 2>&1; then
        pkexec /bin/sh -c "mv -f '$TMP_DIR/vaio_agent' '$TARGET' && chmod 0755 '$TARGET'"
    elif command -v sudo >/dev/null 2>&1; then
        sudo mv -f "$TMP_DIR/vaio_agent" "$TARGET" && sudo chmod 0755 "$TARGET"
    else
        su -c "mv -f '$TMP_DIR/vaio_agent' '$TARGET' && chmod 0755 '$TARGET'"
    fi
fi

echo "Guncelleme tamamlandi: $("$TARGET" --version 2>/dev/null || echo OK)"
if [ -n "${DISPLAY:-}" ]; then
    nohup "$TARGET" >/dev/null 2>&1 &
    echo "Vaio Agent yeniden baslatildi."
fi
