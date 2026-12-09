## bluefin-cli completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	bluefin-cli completion fish | source

To load completions for every new session, execute once:

	bluefin-cli completion fish > ~/.config/fish/completions/bluefin-cli.fish

You will need to start a new shell for this setup to take effect.


```
bluefin-cli completion fish [flags]
```

### Options

```
  -h, --help[=true|false]              help for fish
      --no-descriptions[=true|false]   disable completion descriptions
```

### SEE ALSO

* [bluefin-cli completion](bluefin-cli_completion.md)	 — Generate the autocompletion script for the specified shell

