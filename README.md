# Dotfiles

Config files for macOS (Apple Silicon), managed with GNU Stow. Each subfolder
(e.g. `zsh`, `nvim`, `tmux`) is a Stow package that mirrors the home directory
layout and gets symlinked into `$HOME`.

## Quick start

```
git clone https://github.com/baliharko/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

`install.sh` is idempotent — re-run it any time. What it does, in order:

1. Installs Homebrew if missing.
2. Installs everything in the `Brewfile` (CLI tools, work tools like
   colima/docker/kubectl, Ghostty, Karabiner-Elements, AeroSpace, JetBrains
   Mono Nerd Font). Apps that were installed manually are adopted by brew
   instead of failing.
3. Stows all packages. Any pre-existing file in the way is moved to
   `~/.dotfiles-backup/<timestamp>/` — nothing is merged or overwritten in place.
4. Sets up oh-my-zsh (official installer, unattended, never touches the stowed
   `.zshrc`) and its plugins (`scripts/install_zsh_dependencies.sh`).
5. Installs tpm and the tmux plugins (`scripts/install_tmux_plugins.sh`).
6. Optionally builds and installs [aerospace-yoink](https://github.com/baliharko/aerospace-yoink)
   (see below). Skip with `--no-yoink`, force with `--yoink`.

Afterwards: grant Karabiner-Elements and AeroSpace their permissions in System
Settings, restore `~/.zshrc.work` on a work machine (see below), and open a
new shell.

## Work-specific shell config

This repo is public, so anything tied to work (AWS profiles, cluster and
namespace names, internal hosts) lives in `~/.zshrc.work` instead of the
stowed `.zshrc`. The last line of `.zshrc` sources it if it exists:

```
[[ -r ~/.zshrc.work ]] && source ~/.zshrc.work
```

The file is not in this repo and `install.sh` does not create it. On a new
work machine, copy it over from the old one (or a password manager / private
backup). Without it the shell works normally; only the work helpers are
missing — currently `actx <profile>`, which runs `assume` (Granted) for an AWS
profile and switches `kubectx`/`kubens` to the matching cluster and namespace.

Add new work-only aliases, functions and exports there, not in `.zshrc`.

## Manual use

Individual packages can still be stowed on their own from the repo root:

```
stow zsh
```

Both helper scripts in `scripts/` are idempotent and re-runnable standalone,
e.g. after adding a tmux plugin to `tmux/.config/tmux/tmux.conf`:

```
./scripts/install_tmux_plugins.sh
```

## aerospace-yoink

The AeroSpace config uses [aerospace-yoink](https://github.com/baliharko/aerospace-yoink)
to pull windows from other workspaces. It runs as a daemon on startup and is
bound to `hyper+y`. The AeroSpace config expects the binary at
`/usr/local/bin/yoink`.

`install.sh` handles this (clone, `swift build -c release`, sudo-install to
`/usr/local/bin`). To do it manually:

```
cd ~/dev
git clone https://github.com/baliharko/aerospace-yoink.git
cd aerospace-yoink
swift build -c release
sudo install -m 755 .build/release/yoink /usr/local/bin/yoink
```

## Validation

Run the isolated correctness checks with Python 3, zsh, and tmux installed:

```sh
python3 tests/correctness.py
zsh -n zsh/.zshrc
zsh -n zsh/.config/zsh/init-cache.zsh
shellcheck scripts/install_tmux_plugins.sh
```

These checks exercise concurrent shell-cache writes and failed generation,
and verify that TPM installation cleans up its private server on both success
and failure. They do not install plugins or attach to your normal tmux server.
The installer reads plugin declarations from your config on disk while using
an isolated server, so it does not need to start a temporary session in your
working server.

When reviewing changes, use a separate worktree: editing files in the stowed
checkout changes the live configuration immediately. Restow the zsh package
when adopting changes that add helper files, before opening a new shell.
