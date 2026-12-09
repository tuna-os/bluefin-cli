## bluefin-cli countme

Set options for anonymous usage counts

### Synopsis

bluefin-cli participates in Fedora's countme protocol to report
anonymous install counts alongside native Bluefin Linux installs.

Each week, a single GET request is sent to Fedora's mirror infrastructure
with a User-Agent that identifies the platform (mac, wsl, powershell).
The count does not include personal data, IP addresses, or machine identifiers.
The aggregate data is publicly available at:
  https://data-analysis.fedoraproject.org/csv-reports/countme/totals.csv

Opt out at any time:
  bluefin-cli countme --disable
  # or permanently via environment:
  export BLUEFIN_DISABLE_COUNTME=1

```
bluefin-cli countme [flags]
```

### Options

```
      --disable[=true|false]   Persistently opt out of anonymous usage counting
      --enable[=true|false]    Re-enable anonymous usage counting after opting out
  -h, --help[=true|false]      help for countme
      --status[=true|false]    Show current countme configuration (default behaviour)
```

### SEE ALSO

* [bluefin-cli](bluefin-cli.md)	 — CLI tool for Homebrew and shell setup

