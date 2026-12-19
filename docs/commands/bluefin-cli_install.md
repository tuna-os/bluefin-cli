## bluefin-cli install

Install tool bundles

### Synopsis

Install predefined bundles or custom Brewfiles.

Available bundles:
- ai: Installs Goose, Codex, Claude Code, and OpenCode.
- cli: Installs GitHub CLI and chezmoi.
- cncf: Installs tools from the Cloud Native Computing Foundation.
- experimental-ide: Installs experimental code editors.
- fonts: Installs Arial, Aptos, Fluent, and OpenDyslexic fonts.
- full-desktop: Installs the applications of the GNOME desktop.
- ide: Installs VS Code and JetBrains Toolbox.
- k8s: Installs kubectl, k9s, and kubectx.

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

