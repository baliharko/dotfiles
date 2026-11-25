#!/usr/bin/env bash

set -euo pipefail

# Must match where tpm looks: with the config at ~/.config/tmux/tmux.conf,
# tpm uses the XDG plugin path, not ~/.tmux/plugins.
TMUX_PLUGIN_MANAGER_PATH="${TMUX_PLUGIN_MANAGER_PATH:-${XDG_CONFIG_HOME:-$HOME/.config}/tmux/plugins}"
TPM_DIR="${TPM_DIR:-$TMUX_PLUGIN_MANAGER_PATH/tpm}"

echo "tmux plugin directory: ${TMUX_PLUGIN_MANAGER_PATH}"

if [ ! -d "$TMUX_PLUGIN_MANAGER_PATH" ]; then
  mkdir -p "$TMUX_PLUGIN_MANAGER_PATH"
fi

if [ ! -d "$TPM_DIR" ]; then
  if ! command -v git >/dev/null 2>&1; then
    echo "git is required to install tmux plugins" >&2
    exit 1
  fi

  echo "Installing tmux plugin manager (tpm)..."
  git clone https://github.com/tmux-plugins/tpm "$TPM_DIR"
else
  echo "tpm already present at $TPM_DIR"
fi

if ! command -v tmux >/dev/null 2>&1; then
  echo "tmux must be installed to install plugins" >&2
  exit 1
fi

if [ ! -x "$TPM_DIR/scripts/install_plugins.sh" ]; then
  echo "tpm install script not found at $TPM_DIR/scripts/install_plugins.sh" >&2
  exit 1
fi

echo "Installing tmux plugins via tpm..."
# TPM reads plugin declarations from the config on disk. Give its tmux calls
# a private server, without sourcing the live config or loading plugins.
# Keep the Unix socket path short, even with macOS's long TMPDIR.
install_dir="$(mktemp -d /tmp/dotfiles-tpm.XXXXXXXX)"
install_socket="$install_dir/socket"
cleanup() {
  tmux -S "$install_socket" kill-server 2>/dev/null || true
  rm -rf "$install_dir"
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
tmux -S "$install_socket" -f /dev/null new-session -d -s install "sleep 3600"
server_pid="$(tmux -S "$install_socket" display-message -p '#{pid}')"
# Explicitly pass the private server to all tmux commands inside TPM.
export TMUX="$install_socket,$server_pid,0"
tmux -S "$install_socket" set-environment -g TMUX_PLUGIN_MANAGER_PATH "$TMUX_PLUGIN_MANAGER_PATH"
"$TPM_DIR/scripts/install_plugins.sh"

echo "Done. Restart tmux or reload the config to pick up any new plugins."
