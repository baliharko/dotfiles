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
   `~/.dotfiles-backup/<timestamp>.<unique suffix>/` — nothing is merged or overwritten in place.
   Conflicting parent files and foreign directory symlinks are backed up as
   whole entries; files behind a foreign symlink are left untouched.
4. Sets up oh-my-zsh (official installer, unattended, never touches the stowed
   `.zshrc`) and its plugins (`scripts/install_zsh_dependencies.sh`).
5. Installs tpm and the tmux plugins (`scripts/install_tmux_plugins.sh`).
6. Optionally builds and installs [aerospace-yoink](https://github.com/baliharko/aerospace-yoink)
   (see below). Skip with `--no-yoink`, force with `--yoink`.

Afterwards: grant Karabiner-Elements and AeroSpace their permissions in System
Settings, restore `~/.zshrc.work` on a work machine (see below), and open a
new shell.

## Dependencies and updates

Install Xcode Command Line Tools before bootstrap (including Git, Swift, and
Apple's clangd). The Brewfile supplies the managed CLI tools, including htop.
Neovim uses `/usr/bin/clangd`; Mason manages the other configured language
servers. Buffer completion is supplied by the pinned `cmp-buffer` dependency.

NVM and SDKMAN are optional, separately installed integrations. NVM is detected
at `~/.nvm/nvm.sh` or `/opt/homebrew/opt/nvm/nvm.sh`; SDKMAN at
`~/.sdkman/bin/sdkman-init.sh`. Wrappers are only enabled when their loader is
present. Without them, Node/Java commands resolve normally through PATH.
Install the Node/JDK versions needed by your projects and language servers
separately. No private `.zshenv` is required for the managed interactive shell's
Homebrew setup; machine-specific environment settings remain your responsibility.

Bootstrap installs missing dependencies but keeps existing shell-plugin and
yoink checkouts at their current revisions. To explicitly pull those sources:

```sh
./install.sh --update-sources --yoink
# Or update only the two custom shell plugins:
./scripts/install_zsh_dependencies.sh --update-sources
```

`--update-sources` does not update Homebrew packages, oh-my-zsh itself, TPM
plugins, or Neovim plugins. Those retain their own update commands. Yoink is
only pulled when its installation is selected; `--no-yoink` skips it entirely.
Even without pulling, selecting yoink still builds and installs its current
checkout. Source updates use fast-forward-only pulls and stop on Git errors.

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

## Reviewing changes

Use a separate worktree for review: editing files in the stowed checkout
changes the live configuration immediately. Restow a package when adopting
new helper files, before reloading its configuration. TPM installation uses
a private server and cleans it up on success or failure; it does not create
a temporary session in your working server.

## Status-bar performance

The tmux package keeps the Kanagawa/Ukiyo theme's generated styles, then
`status/configure` replaces its Git, battery, and attached-client jobs. Git
uses one porcelain-v2 snapshot for the pane being displayed; battery uses one
macOS query; client count and time use native tmux formats. tmux retains job
output between refreshes, so these scripts need no separate disk cache.
Agent status follows `@agent_popup_dir`, including a manually loaded review
checkout. The override targets the theme paths used by this configuration;
when changing theme/plugin installation paths, update and test it too.

Restow the **tmux** package before adopting these changes, then source the tmux
config. If the theme menu regenerates the status bar, source the config again
to reapply the overrides. No installed theme files are patched.
