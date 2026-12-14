## bluefin-cli install

Install tool bundles

### Synopsis

Install predefined bundles or custom Brewfiles.

Available bundles:
- ai: AI tools: Goose, Codex, Claude Code, OpenCode, etc.
- cli: CLI essentials: GitHub CLI, chezmoi, etc.
- cncf: Cloud Native Computing Foundation tools.
- experimental-ide: Experimental IDE tools.
- fonts: Desktop fonts: Arial, Aptos, Fluent, OpenDyslexic, etc.
- full-desktop: Apps for the full GNOME desktop.
- ide: IDE tools: VS Code, JetBrains Toolbox, etc.
- k8s: Kubernetes tools: kubectl, k9s, kubectx, etc.

Or provide a path to a local Brewfile.

```
bluefin-cli install [bundle] [flags]
```

### Options

```
  -h, --help[=true|false]   help for install
```

### SEE ALSO

* [bluefin-cli](bluefin-cli.md)	 — CLI tool for Homebrew and shell setup
* [bluefin-cli install list](bluefin-cli_install_list.md)	 — Show the available bundles
* [bluefin-cli install wallpapers](bluefin-cli_install_wallpapers.md)	 — Install wallpaper casks from ublue-os/tap

