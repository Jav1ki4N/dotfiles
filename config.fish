if status is-interactive
    # Commands to run in interactive sessions can go here
    set -gx STARSHIP_CONFIG ~/.config/starship/starship.toml
    starship init fish | source
end

# Syntax highlighting: recognized commands.
set --global fish_color_command 8BD5CA
