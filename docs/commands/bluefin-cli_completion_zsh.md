## bluefin-cli completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(bluefin-cli completion zsh)

To load completions for every new session, execute once:

#### Linux:

	bluefin-cli completion zsh > "${fpath[1]}/_bluefin-cli"

#### macOS:

	bluefin-cli completion zsh > $(brew --prefix)/share/zsh/site-functions/_bluefin-cli

You will need to start a new shell for this setup to take effect.


```
bluefin-cli completion zsh [flags]
```

### Options

```
  -h, --help[=true|false]              help for zsh
      --no-descriptions[=true|false]   disable completion descriptions
```

### SEE ALSO

* [bluefin-cli completion](bluefin-cli_completion.md)	 — Generate the autocompletion script for the specified shell

