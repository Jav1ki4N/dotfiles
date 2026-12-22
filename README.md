<div align="center">
    <h1>dotfiles</h1>
</div>

My linux setup.

## Contents

| Directory | Description | Target |
| --- | --- | --- |
| [`fish/`](./fish) | Fish shell configuration, theme, and custom functions | `~/.config/fish` |
| [`kitty/`](./kitty) | Modular Kitty terminal configuration & color theme | `~/.config/kitty` |
| [`starship/`](./starship) | Starship cross-shell prompt (`starship.toml`) | `~/.config/starship` |
| [`startpage/`](./startpage) | Custom Firefox startpage | `file://~/dotfiles/startpage/index.html` |


## Installation

```bash
git clone git@github.com:Jav1ki4N/dotfiles.git ~/dotfiles
cd ~/dotfiles
./install.sh
```

`install.sh` creates symlinks under `~/.config/` and automatically backs up any existing directories to `~/.config/.dotfiles-backup-<timestamp>/`.

## Notes

- `fish/config.fish` sets `STARSHIP_CONFIG` to `~/.config/starship/starship.toml`.
- `startpage/sync_engines.go` reads enabled search engines from Firefox's `search.json.mozlz4` and updates `startpage/index.html` (run `cd startpage && go run sync_engines.go`).
- Runtime-generated files (such as `fish/fish_variables`) are ignored by Git.
