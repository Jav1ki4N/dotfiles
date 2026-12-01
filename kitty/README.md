# Kitty configuration

My Personal configuration for [Kitty](https://sw.kovidgoyal.net/kitty/), a GPU-accelerated terminal emulator. 

## System

```bash
❯ fastfetch --logo none
i4N@Erebus
----------
OS: Arch Linux x86_64
Host: 20XKA000CD (ThinkPad T14 Gen 2a)
Kernel: Linux 7.1.4-zen1-1-zen
Uptime: 4 hours, 28 mins
Packages: 898 (pacman)
Shell: fish 4.8.1
Display (LEN40A9): 1920x1080 @ 1.25x in 14", 60 Hz [Built-in]
DE: KDE Plasma 6.7.3
WM: KWin (Wayland)
WM Theme: Breeze
Theme: Breeze (Light) [Qt], Breeze-Dark [GTK2], Breeze [GTK3]
Icons: Papirus-Dark [Qt], Papirus-Dark [GTK2/3/4]
Font: Google Sans Flex (10pt) [Qt], Google Sans Flex Medium (10pt) [GTK2/3/4]
Cursor: breeze (24px)
Terminal: kitty 0.48.0
Terminal Font: Hack-Regular (12pt)
CPU: AMD Ryzen 5 PRO 5650U (12) @ 2.30 GHz
GPU: AMD Radeon Vega Series / Radeon Vega Mobile Series [Integrated]
Memory: 8.08 GiB / 14.45 GiB (56%)
Swap: 0 B / 14.45 GiB (0%)
Disk (/): 22.31 GiB / 125.01 GiB (18%) - btrfs
Local IP (Mihomo): 198.18.0.1/30
Battery (5B10W51826): 100% [AC Connected]
Locale: en_US.UTF-8
```

```bash
kitty -v
kitty 0.48.0 created by Kovid Goyal
```

## Layout

```text
~/.config/kitty/
├── kitty.conf                 # Entry point and include order
├── current-theme.conf         # Active Catppuccin theme
├── conf.d/
│   ├── 10-shell.conf          # Default shell
│   ├── 20-appearance.conf     # Font, opacity, padding, and decorations
│   ├── 30-tabs.conf           # Tab bar layout and styling
│   ├── 40-interaction.conf    # Cursor, mouse, links, and clipboard
│   ├── 50-behavior.conf       # Bells, history, scrolling, remote control
│   └── 60-shortcuts.conf      # Custom key mappings
└── backups/                   # Inactive historical files
```

The numeric prefixes make the load order explicit. Later files can override earlier settings. The theme loads first so local appearance choices, such as the Wayland titlebar color, take precedence.

## Making changes

Edit the file matching the setting's purpose, then reload the configuration:

```sh
kitty @ load-config
```


## Theme

`current-theme.conf` contains Catppuccin Macchiato. The end of
`conf.d/20-appearance.conf` applies a midpoint between Catppuccin's default
blue-gray base and a warmer, red-leaning purple variant. Change the theme interactively with `kitten themes`;
the marked theme block in `kitty.conf` is retained so Kitty's theme tool can
update it safely. Re-apply the local overrides afterward if a theme change
replaces them.

## Notes

- `allow_remote_control yes` enables the reload command above. Only enable
  broader remote-control access deliberately.
- Files under `backups/` are documentation only and are never included.
