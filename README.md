# dotfiles

Personal terminal & shell configuration files for Linux.

## Contents

| Directory | Description | Target |
| --- | --- | --- |
| [`fish/`](./fish) | Fish shell configuration, theme, and custom functions | `~/.config/fish` |
| [`kitty/`](./kitty) | Modular Kitty terminal configuration & color theme | `~/.config/kitty` |
| [`starship/`](./starship) | Starship cross-shell prompt (`starship.toml`) | `~/.config/starship` |

## Preview

![Starship Prompt Preview](./starship/image.png)

## Installation

```bash
git clone git@github.com:Jav1ki4N/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

`install.sh` creates symlinks under `~/.config/` and automatically backs up any existing directories to `~/.config/.dotfiles-backup-<timestamp>/`.

## Notes

- `fish/config.fish` sets `STARSHIP_CONFIG` to `~/.config/starship/starship.toml`.
- Runtime-generated files (such as `fish/fish_variables`) are ignored by Git.
