# Available Tools

The Bluefin CLI allows you to install various tools and configurations. Below is a comprehensive list of what's available.

## Shell Experience Tools
The shell command manages these modern shell replacements and enhancements.

| Tool | Description |
|------|-------------|
| `eza` | A modern, maintained replacement for `ls` |
| `ugrep` | Ultra-fast grep with interactive TUI |
| `bat` | A cat clone with syntax highlighting and Git integration |
| `atuin` | Magical shell history with sync and encryption |
| `starship` | The cross-shell prompt |
| `zoxide` | A smarter cd command that learns your habits |
| `uutils` | Cross-platform Rust rewrite of GNU Coreutils |
| `direnv` | Per-directory environment variables, hooked when installed |
| `mise` | Tool versions and environments, activated when installed |

## Bundles
You can install these bundles using `bluefin-cli install <bundle>`.

### AI Tools (`ai`)
- [AI Tools List](ai.md)

### Artwork (`artwork`)
- `aurora-wallpapers`
- `bazzite-wallpapers`
- `bluefin-wallpapers`
- `bluefin-wallpapers-extra`
- `framework-wallpapers`

### CLI Essentials (`cli`)
- [bat](https://github.com/sharkdp/bat): Clone of cat(1) with syntax support and Git integration
- [chezmoi](https://chezmoi.io/): Manage your dotfiles across multiple diverse machines, securely
- [direnv](https://direnv.net/): Load/unload environment variables based on $PWD
- [dysk](https://dystroy.org/dysk/): Linux utility to get information on filesystems, like df but better
- [eza](https://github.com/eza-community/eza): Modern, maintained replacement for ls
- [fd](https://github.com/sharkdp/fd): Simple, fast and user-friendly alternative to find
- [gh](https://cli.github.com/): GitHub command-line tool
- [mise](https://mise.jdx.dev/): Polyglot tool version and environment manager
- [podman-tui](https://github.com/containers/podman-tui): Terminal UI for Podman
- [ripgrep](https://github.com/BurntSushi/ripgrep): Search tool similar to grep and The Silver Searcher
- [starship](https://starship.rs/): Cross-shell prompt for astronauts
- [tealdeer](https://tealdeer-rs.github.io/tealdeer/): Fast implementation of tldr in Rust
- [trash-cli](https://github.com/andrefrancia/trash-cli): Command-line interface to the freedesktop.org trashcan
- [yq](https://github.com/mikefarah/yq): Process YAML, JSON, XML, CSV and properties documents from the CLI
- [zoxide](https://github.com/ajeetdsouza/zoxide): Shell extension to navigate your filesystem faster

### CNCF Tools (`cncf`)
- [CNCF Tools List](cncf.md)

### Experimental IDE (`experimental-ide`)
*Note: These are experimental casks.*
- `cursor-linux`
- `clion-linux`
- `datagrip-linux`
- `dataspell-linux`
- `emacs-app-linux`
- `goland-linux`
- `intellij-idea-linux`
- `phpstorm-linux`
- `pycharm-linux`
- `rider-linux`
- `rubymine-linux`
- `rustrover-linux`
- `webstorm-linux`
- `zed`

### Fonts (`fonts`)
- `font-arial`
- `font-arial-black`
- `font-comic-sans-ms`
- `font-impact`
- `font-microsoft-aptos`
- `font-microsoft-fluent`
- `font-microsoft-office`
- `font-opendyslexic-nerd-font`
- `font-dejavu`
- `font-fira-sans`
- `font-montserrat`
- `font-noto-sans`
- `font-roboto`
- `font-ubuntu`

For Nerd Fonts for your terminal, use [`bluefin-cli fonts`](commands/bluefin-cli_fonts.md).

### IDE Tools (`ide`)
- `visual-studio-code-linux`
- `visual-studio-code-linux@insiders`
- `vscodium-linux`
- `antigravity-ide-linux`
- `jetbrains-toolbox-linux`
- `nvim`
- `micro`
- `helix`
- `devcontainer`

### Kubernetes Tools (`k8s`)
- [kind](https://kind.sigs.k8s.io/): Run local Kubernetes cluster in Docker
- [cdk8s](https://cdk8s.io/): Create native k8s apps and abstractions with object-oriented programming
- [k0sctl](https://github.com/k0sproject/k0sctl): Tool for setup and management of k0s Kubernetes clusters
- [k3sup](https://k3sup.dev): Utility to create k3s clusters on any local or remote VM
- [dagger](https://dagger.io): Portable devkit for CI/CD pipelines
- [grype](https://github.com/anchore/grype): Vulnerability scanner for container images and filesystems
- [helm](https://helm.sh/): Kubernetes package manager
- [kubectl](https://kubernetes.io/docs/reference/kubectl/): Kubernetes command-line interface
- [k9s](https://k9scli.io/): Kubernetes CLI To Manage Your Clusters In Style!
- [kubectx](https://github.com/ahmetb/kubectx): Tool that can switch between kubectl contexts easily and create aliases
- [rancher-cli](https://github.com/rancher/cli): Unified tool to manage your Rancher server
- [rancher-machine](https://github.com/rancher/machine): Machine management for a container-centric world
- [pack](https://github.com/buildpacks/pack): A CLI to build apps with Cloud Native Buildpacks
- [syft](https://github.com/anchore/syft): CLI to create a Software Bill of Materials from container images

### Full GNOME Desktop (`full-desktop`)
- [GNOME Tools List](gnome.md)
