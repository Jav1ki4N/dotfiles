# Starship configuration

The prompt configuration is stored in `starship.toml` in this directory.

<p align="center">
  <img src="image.png" alt="Starship prompt preview">
</p>

The active palette is `phase_powerline`. Seven colors are sampled from every
other position in a 13-step pink-to-purple progression:

```text
phase0 → phase2 → phase4 → phase6 → phase8 → phase10 → phase12
#ED9AC1  #E39CD3  #D7A0E3  #C8A5F0  #B6ABF9   #A3B2FE    #8EB8FE
```

The skipped phases give neighboring sections more hue separation while keeping
their brightness and chroma consistent. The seven text-bearing sections map to
the palette as follows:

| Section | Content | Color |
| --- | --- | --- |
| 1 | OS and user | `phase0` |
| 2 | Directory | `phase2` |
| 3 | Git | `phase4` |
| 4 | Language/runtime | `phase6` |
| 5 | Conda | `phase8` |
| 6 | Time | `phase10` |
| 7 | Battery | `phase12` |

The original Catppuccin palettes remain available in the file by changing the
top-level `palette` value.

Each selected phase also has a hue-matched dark text companion, such as
`phase0_text` and `phase12_text`. Powerline text therefore follows its segment's
pink-to-purple hue instead of using one flat dark foreground across the entire
prompt. Segment text is rendered bold to make the dark hue shifts more visible.

The prompt is arranged in two lines. The first line contains the Powerline
segments for the OS, user, directory, Git state, language environments, Conda,
battery, time, and command duration. Its left edge uses the full-height ``
rounded Powerline cap in `phase0`, with Kitty's real transparent/blurred
background around it. The second line begins with `╰─` followed by a
phase-colored prompt marker:

```text
 User Directory Git Env Time Battery 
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
