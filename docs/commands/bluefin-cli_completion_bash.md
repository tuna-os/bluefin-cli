## bluefin-cli completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(bluefin-cli completion bash)

To load completions for every new session, execute once:

#### Linux:

	bluefin-cli completion bash > /etc/bash_completion.d/bluefin-cli

#### macOS:

	bluefin-cli completion bash > $(brew --prefix)/etc/bash_completion.d/bluefin-cli

You will need to start a new shell for this setup to take effect.


```
bluefin-cli completion bash
```

### Options

```
  -h, --help[=true|false]              help for bash
      --no-descriptions[=true|false]   disable completion descriptions
```

### SEE ALSO

* [bluefin-cli completion](bluefin-cli_completion.md)	 — Generate the autocompletion script for the specified shell

