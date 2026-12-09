## bluefin-cli completion nushell

Generate the autocompletion script for nushell

### Synopsis

Generate the autocompletion script for nushell.

To load completions for every new session, execute once:

	mkdir ($nu.data-dir | path join "vendor/autoload")
	bluefin-cli completion nushell | save -f ($nu.data-dir | path join "vendor/autoload/bluefin-cli.nu")

You will need to start a new shell for this setup to take effect.


```
bluefin-cli completion nushell [flags]
```

### Options

```
  -h, --help[=true|false]              help for nushell
      --no-descriptions[=true|false]   disable completion descriptions
```

### SEE ALSO

* [bluefin-cli completion](bluefin-cli_completion.md)	 — Generate the autocompletion script for the specified shell

