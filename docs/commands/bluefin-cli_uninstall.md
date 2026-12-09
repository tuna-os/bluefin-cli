## bluefin-cli uninstall

Remove the Bluefin shell setup and managed tools

### Synopsis

Remove shell initialization for powershell, bash, zsh, and fish.

By default this command also tries to uninstall managed software:
  - Windows: winget-managed shell tools
  - Linux/macOS/WSL: Homebrew-managed shell tools

Use flags to keep software/modules/config as needed.

```
bluefin-cli uninstall [flags]
```

### Options

```
  -h, --help[=true|false]          help for uninstall
      --keep-config[=true|false]   Keep Bluefin shell preferences JSON
      --modules[=true|false]       Uninstall PowerShell modules managed by Bluefin CLI (default true)
      --software[=true|false]      Uninstall managed software packages (default true)
```

### SEE ALSO

* [bluefin-cli](bluefin-cli.md)	 — CLI tool for Homebrew and shell setup

