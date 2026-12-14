# Configuration

`bluefin-cli` stores its settings in a YAML config file and reads a small set
of environment variables. This page documents both.

## Config file

The config file lives at `~/.config/bluefin-cli/config.yaml`;
[Viper](https://github.com/spf13/viper) manages it. You normally never edit
it by hand — commands like `bluefin-cli theme <flavor>` and the TUI's
settings screen call `viper.Set` and persist the file for you. The file is
plain YAML if you want to inspect or script against it.

### Location

The code resolves every file on its own, in this order
([`internal/env.ConfigFile`](../internal/env/env.go)):

1. `~/.config/bluefin-cli/<file>` if that file already exists.
2. `$HOMEBREW_PREFIX/etc/bluefin-cli/<file>` if the `HOMEBREW_PREFIX`
   environment variable is set and that file exists there.
3. `~/.config/bluefin-cli/<file>` otherwise (created on first write).

The rule is per file, not per directory. Creation of `~/.config/bluefin-cli`
(with `config.Save()`, or by hand for `bundles/`) does not move a file that
already lives under `$HOMEBREW_PREFIX/etc/bluefin-cli`; the Homebrew copy keeps
being read and written. The same rule covers `config.yaml` and the state files
`countme.json`, `shell.json`, `motd.json`, and `sunset.json`, so no state is
lost when `~/.config/bluefin-cli` appears.

For steps on each platform, see the setup guides for [Linux](setup-linux.md), [macOS](setup-macos.md),
and [Windows](setup-windows.md).

### Keys

| Key | Default | Set by |
|---|---|---|
| `theme` | `catppuccin` | Reserved default; the active flavor is tracked under `ui.flavor` below. |
| `ui.flavor` | `auto` | `bluefin-cli theme <flavor>`, or the Settings screen in the TUI menu. `auto` follows your terminal's reported scheme. |
| `ui.dark_mode` | `true` | The Settings screen in the TUI menu. |
| `bundles.base_url` | `https://raw.githubusercontent.com/projectbluefin/common/main/system_files` | Not currently exposed as a command flag; override via config file or environment variable (see below) if you need a different source for downloaded (non-embedded) bundles. |
| `bundles.default_path` | `shared/usr/share/ublue-os/homebrew` | Same as above. |
| `game.high_score` | `0` | The hidden dino game in the TUI header. |
| `update.last_check` | unset | `bluefin-cli menu`, to throttle the update check to once per 24h. |
| `profile.gist_id` | unset | `bluefin-cli profile push` on the first push, or `bluefin-cli profile pull <gist-id>` when no ID is set. It keeps the GitHub Gist ID for the profile. See [Sync with a GitHub gist](profiles.md#3-sync-with-a-github-gist). |

### Example

```yaml
theme: catppuccin
ui:
  flavor: mocha
  dark_mode: true
game:
  high_score: 1337
```

## Environment variables

### `BLUEFIN_*` config overrides

The config sets up Viper with `SetEnvPrefix("BLUEFIN")` and `AutomaticEnv()`
([`internal/config/config.go`](../internal/config/config.go)), so an
environment variable can override **any** key in the table above. Uppercase
the key and replace `.` with `_`. An environment variable always wins over
the config file.

| Variable | Overrides |
|---|---|
| `BLUEFIN_UI_FLAVOR` | `ui.flavor` |
| `BLUEFIN_UI_DARK_MODE` | `ui.dark_mode` |
| `BLUEFIN_THEME` | `theme` |
| `BLUEFIN_BUNDLES_BASE_URL` | `bundles.base_url` |
| `BLUEFIN_BUNDLES_DEFAULT_PATH` | `bundles.default_path` |

This mechanism is generic — it is not a hardcoded list of `os.Getenv` calls;
Viper reads any `BLUEFIN_<KEY>` variable that exists at process start.

### Other environment variables

These are read directly in Go code and are not part of the Viper config:

| Variable | Effect |
|---|---|
| `HOMEBREW_PREFIX` | When set, `bluefin-cli` uses `$HOMEBREW_PREFIX/etc/bluefin-cli` for each config or state file that exists only there. Also consulted when locating `brew` itself. |
| `BLUEFIN_DISABLE_COUNTME` | Set to any non-empty value to opt out of the anonymous countme usage ping ([`internal/countme/countme.go`](../internal/countme/countme.go)). |
| `WSL_DISTRO_NAME`, `WSL_INTEROP` | Used (alongside `/proc` markers) to detect WSL; affects Windows-specific install paths. |
| `LOCALAPPDATA` | Used on Windows to locate per-user app data for terminal/font registration. |
| `SHELL` | Your login shell. Marks the default shell in `bluefin-cli status` and selects the shell for the shell-integration menu and profiles. `status`, `doctor` and `doctor --fix` act on the shell you are running (the parent process), falling back to `SHELL` when that cannot be determined. |
| `XDG_CURRENT_DESKTOP` | Consulted by the installer to tailor desktop-specific install steps on Linux. |

### XDG Base Directory support

`bluefin-cli` does not yet give full support for the XDG base-directory
specification (`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, etc.). The code hardcodes
the config directory to `~/.config/bluefin-cli` (or the Homebrew prefix
path above), independent of `XDG_CONFIG_HOME`.

## User-defined bundles

Bundles are Homebrew `Brewfile`s. Curated bundles ship embedded in the
binary, but you can add your own:

```bash
mkdir -p ~/.config/bluefin-cli/bundles
cat > ~/.config/bluefin-cli/bundles/my-tools.Brewfile <<'EOF'
brew "ripgrep"
brew "fd"
EOF

bluefin-cli install my-tools
```

bluefin-cli picks up any `*.Brewfile` in that directory automatically
([`internal/install/install.go`](../internal/install/install.go)) and lists
it alongside the curated bundles (`ai`, `cli`, `cncf`, `experimental-ide`,
`fonts`, `full-desktop`, `ide`, `k8s`, `all`) when you run
`bluefin-cli install list` or the TUI's Install Apps menu. User-defined
bundles extend the curated set — they do not shadow or replace any of it.

For Brewfile syntax, Windows entries, and examples, refer to the
[Brewfile guide](brewfile-guide.md).

## MOTD template and tips

Where [uwelcome](https://github.com/projectbluefin/uwelcome) is installed
(Bluefin and other Universal Blue images), it is the welcome message.
`motd show` runs it, `motd toggle` switches it with `uwelcome enable|disable`, and its
own config (`/etc/uwelcome/config.toml`) sets what it says. The templates
below are for systems without it.

`bluefin-cli motd show` renders Markdown (through `glow` when it is
installed). The first source that exists wins:

| Template | Tips (one tip per `*.md` file) | Set by |
|---|---|---|
| `template-file` in `motd.json` | `tips-directory` in `motd.json` | you |
| `/etc/bluefin-cli/motd.md` | `/etc/bluefin-cli/tips/` | the machine's administrator |
| `/usr/share/bluefin-cli/motd.md` | `/usr/share/bluefin-cli/tips/` | the distribution |
| built in | built in | bluefin-cli |

Templates use Go [text/template](https://pkg.go.dev/text/template) syntax with
three fields: `{{.ImageName}}`, `{{.ImageTag}}` and `{{.Tip}}`. On Linux the
image name and tag come from `/usr/share/ublue-os/image-info.json` when it
exists, otherwise from `NAME` and `VERSION_ID` in `/etc/os-release`. A template
that fails to render prints an error on stderr, and Bluefin CLI skips it.

The shell experience shows the MOTD once per terminal: it exports
`BLUEFIN_MOTD_SHOWN=1`, and a shell that inherits it stays quiet. A
distribution can greet every terminal from a login hook (for example
`/etc/profile.d`). The hook runs `bluefin-cli motd show --if-enabled` and
exports the same variable. The hook then honors `bluefin-cli motd toggle all off` and the
shell experience does not greet a second time.
