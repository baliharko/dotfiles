#!/usr/bin/env bash

set -euo pipefail

UPDATE_SOURCES=0
case "${1:-}" in
  '') ;;
  --update-sources) UPDATE_SOURCES=1; shift ;;
  -h|--help) echo "Usage: $0 [--update-sources]"; exit 0 ;;
  *) echo "Usage: $0 [--update-sources]" >&2; exit 1 ;;
esac
[ "$#" -eq 0 ] || { echo "Unexpected arguments: $*" >&2; exit 1; }

ZSH_DIR="${ZSH:-$HOME/.oh-my-zsh}"
ZSH_CUSTOM_DIR="${ZSH_CUSTOM:-$ZSH_DIR/custom}"

require_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "Missing required command: $1" >&2
    exit 1
  fi
}

ensure_clone() {
  local repo_url=$1
  local dest=$2

  if [ -d "$dest/.git" ]; then
    if [ "$UPDATE_SOURCES" -eq 1 ]; then
      echo "Updating $(basename "$dest")..."
      git -C "$dest" pull --ff-only
    else
      echo "Already installed: $dest (use --update-sources to update)"
    fi
  elif [ -d "$dest" ]; then
    echo "Skipping $dest because it exists but is not a git repo" >&2
  else
    echo "Cloning $repo_url -> $dest"
    git clone "$repo_url" "$dest"
  fi
}

require_cmd git
require_cmd curl

echo "Using ZSH directory: $ZSH_DIR"

if [ ! -d "$ZSH_DIR" ]; then
  echo "Installing oh-my-zsh via the official installer..."
  # --keep-zshrc: never replace ~/.zshrc (it is a stow symlink into this repo).
  installer="$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)"
  RUNZSH=no CHSH=no KEEP_ZSHRC=yes \
    sh -c "$installer" \
    "" --unattended --keep-zshrc
else
  echo "oh-my-zsh already present."
fi

mkdir -p "$ZSH_CUSTOM_DIR/plugins"

ensure_clone https://github.com/zsh-users/zsh-syntax-highlighting.git \
  "$ZSH_CUSTOM_DIR/plugins/zsh-syntax-highlighting"

ensure_clone https://github.com/zsh-users/zsh-autosuggestions.git \
  "$ZSH_CUSTOM_DIR/plugins/zsh-autosuggestions"

if ! command -v starship >/dev/null 2>&1; then
  echo "Note: starship not found. Install it via 'brew bundle' from the repo Brewfile." >&2
fi

echo "zsh dependencies ready. Start a new shell or reload ~/.zshrc."
