## bluefin-cli init

Create a shell setup script

### Synopsis

Create the shell setup script for bluefin-cli.
Add the following to your shell configuration file:

Bash (~/.bashrc):
  eval "$(bluefin-cli init bash)"

Zsh (~/.zshrc):
  eval "$(bluefin-cli init zsh)"

Fish (~/.config/fish/config.fish):
  bluefin-cli init fish | source

PowerShell ($PROFILE):
  Invoke-Expression (& bluefin-cli init powershell)

Ash (~/.ashrc, with ENV="$HOME/.ashrc" exported from ~/.profile):
  eval "$(bluefin-cli init ash)"

Nushell (~/.config/nushell/config.nu) — Nushell cannot evaluate a string.
Save the script to a file and source it from there:
  bluefin-cli init nu | save -f ~/.config/nushell/bluefin-cli.nu
  source ~/.config/nushell/bluefin-cli.nu

'bluefin-cli shell enable <shell>' wires any of these up for you.


```
bluefin-cli init [bash|zsh|fish|ash|nu|powershell|pwsh] [flags]
```

### Options

```
      --atuin[=true|false]             Enable Atuin
      --bat[=true|false]               Enable Bat (default true)
      --carapace[=true|false]          Enable Carapace
      --direnv[=true|false]            Enable Direnv
      --eza[=true|false]               Enable Eza (default true)
      --fzf[=true|false]               Enable Fzf (default true)
      --glow[=true|false]              Enable Glow (default true)
      --gsudo[=true|false]             Enable Gsudo (default true)
  -h, --help[=true|false]              help for init
      --mise[=true|false]              Enable Mise
      --motd[=true|false]              Enable MOTD (default true)
      --starship[=true|false]          Enable Starship (default true)
      --ugrep[=true|false]             Enable Ugrep
      --uutilscoreutils[=true|false]   Enable UutilsCoreutils (default true)
      --uutilsdiffutils[=true|false]   Enable UutilsDiffutils (default true)
      --uutilsfindutils[=true|false]   Enable UutilsFindutils (default true)
      --zoxide[=true|false]            Enable Zoxide (default true)
```

### SEE ALSO

* [bluefin-cli](bluefin-cli.md)	 — CLI tool for Homebrew and shell setup

