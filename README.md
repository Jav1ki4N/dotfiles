# Starship configuration

The prompt configuration is stored in `starship.toml` in this directory.

The active palette is `phase_powerline`, a seven-step pink-to-purple progression:

```text
#F594C3 → #EA97D8 → #DC9BEB → #CBA1FA → #B6A8FF → #A9ADFF → #9FB0FF
```

The colors keep a similar brightness while using a stronger hue phase so that
neighboring segments are easy to distinguish. The original Catppuccin palettes
remain available in the file by changing the top-level `palette` value.

The prompt is arranged in two lines. The first line contains the Powerline
segments for the OS, user, directory, Git state, language environments, Conda,
battery, time, and command duration. Its left edge uses a Kitty-background
negative-space cutout, and the second line begins with `╰─` followed by a
phase-colored prompt marker:

```text
 User Directionary Git Env Battery Time 
╰─✦˖° ➤
```

The success marker is lavender; after a failed command, only the arrow turns
red. Vim command-mode markers use left-pointing arrows.

Kitty is configured alongside Starship. Its appearance configuration uses
`JetBrainsMono Nerd Font`, a `#28253A` background, pink/purple replacements for
ANSI green (`color2` and `color10`), and a pink active tab in the powerline tab
bar. Kitty loads these files through `kitty.conf`:

```text
~/.config/kitty/conf.d/20-appearance.conf
~/.config/kitty/conf.d/30-tabs.conf
```

Fish sets `STARSHIP_CONFIG` to this file before initializing Starship:

```fish
set -gx STARSHIP_CONFIG ~/.config/starship/starship.toml
starship init fish | source
```

Open a new Fish session after changing `config.fish`, or reload it with:

```fish
source ~/.config/fish/config.fish
```

After changing Kitty settings, reload its configuration with `Ctrl+Shift+F5`,
or open a new Kitty window.
