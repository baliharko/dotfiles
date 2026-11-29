# Dotfiles

I manage my macOS dotfiles with GNU Stow. Each config folder is a Stow package.
From `~/dotfiles`, run `stow zsh` to symlink the zsh config into your home directory.

## Setup

On Apple Silicon, install the Xcode Command Line Tools (`xcode-select --install`), then run:

```sh
git clone https://github.com/baliharko/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

The script installs the Brewfile dependencies, stows the configs, and sets up
zsh and tmux plugins. It backs up conflicting files under `~/.dotfiles-backup/`.

On a work machine, copy your `~/.zshrc.work` over for work-specific shell settings.
