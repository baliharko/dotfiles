# Dotfiles

I manage my macOS dotfiles with GNU Stow. Each config folder is a Stow package.
From `~/dotfiles`, run `stow zsh` to symlink the zsh config into your home directory.

## Setup

On an Apple Silicon Mac, install the Xcode Command Line Tools with
`xcode-select --install`. Once they’re installed, clone the repo and run the installer.

```sh
git clone https://github.com/baliharko/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

`install.sh` installs Homebrew if needed, installs the tools, apps, and font in
the [Brewfile](Brewfile), stows the configs, and sets up the zsh and tmux plugins.
It backs up conflicting files under `~/.dotfiles-backup/` and offers to install
`aerospace-yoink`. Pass `--no-yoink` to skip it.

Grant Karabiner-Elements and AeroSpace their permissions in System Settings,
then open a new terminal. On a work machine, copy over your `~/.zshrc.work`.

## Install individual pieces

Run these from `~/dotfiles` as needed.

- `brew bundle --file=Brewfile` installs the tools and apps if you already have Homebrew.
- `./scripts/install_zsh_dependencies.sh` installs Oh My Zsh, syntax highlighting,
  and autosuggestions. Starship comes from the Brewfile.
- To rebuild the tmux frame helper, run `(cd tools/tmux-frames && go build -o ~/.local/libexec/tmux-frames .)`. The installer builds it automatically.
- `./scripts/install_tmux_plugins.sh` installs TPM and the plugins from your tmux
  config. Run it after installing tmux and stowing the `tmux` package.
