## bluefin-cli doctor

Diagnose common problems with your Bluefin CLI setup

### Synopsis

Diagnose common problems with your Bluefin CLI setup.

The exit code is nonzero when a check fails; warnings do not affect it.

--json prints the report on stdout as one JSON document instead of styled
text. It only reports, so it cannot be combined with --fix or --bench.

```
bluefin-cli doctor [flags]
```

### Options

```
      --bench[=true|false]   Benchmark interactive shell startup vs a bare shell
      --fix[=true|false]     Apply safe automatic fixes before reporting
  -h, --help[=true|false]    help for doctor
      --json[=true|false]    Print the report as JSON
```

### SEE ALSO

* [bluefin-cli](bluefin-cli.md)	 — CLI tool for Homebrew and shell setup

