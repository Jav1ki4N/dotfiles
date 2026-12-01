#!/usr/bin/env bash
set -euo pipefail

DOTFILES_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CONFIG_DIR="${XDG_CONFIG_HOME:-$HOME/.config}"
BACKUP_DIR=""

MODULES=(fish kitty starship)

mkdir -p "$CONFIG_DIR"

link_module() {
  local name="$1"
  local src="$DOTFILES_DIR/$name"
  local dst="$CONFIG_DIR/$name"

  if [ ! -e "$src" ]; then
    echo "[skip] source not found: $src"
    return
  fi

  if [ -L "$dst" ] && [ "$(readlink -f "$dst")" = "$(readlink -f "$src")" ]; then
    echo "[ok]   $dst -> $src (already linked)"
    return
  fi

  if [ -e "$dst" ] || [ -L "$dst" ]; then
    if [ -z "$BACKUP_DIR" ]; then
      BACKUP_DIR="$CONFIG_DIR/.dotfiles-backup-$(date +%Y%m%d-%H%M%S)"
      mkdir -p "$BACKUP_DIR"
    fi
    echo "[bak]  moving existing $dst -> $BACKUP_DIR/$name"
    mv "$dst" "$BACKUP_DIR/$name"
  fi

  ln -s "$src" "$dst"
  echo "[link] $dst -> $src"
}

for mod in "${MODULES[@]}"; do
  link_module "$mod"
done

if [ -n "$BACKUP_DIR" ]; then
  echo "Done. Backups saved to: $BACKUP_DIR"
else
  echo "Done."
fi
