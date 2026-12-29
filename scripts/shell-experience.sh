#!/usr/bin/env bash
# Behavioral end-to-end test of the shell experience, per shell.
#
# scripts/tui-smoke.sh asserts what is on screen and scripts/tui-state.sh
# asserts what lands in config files. Neither runs the init script that every
# user's shell actually evaluates at startup, and the CI syntax job only parses
# it. Parsing is a weak gate: it cannot tell you that `zoxide init posix` exits
# with "PWD hooks are not supported on POSIX shells", or that a bare `return`
# is an error at the top level of an `eval` -- both of which parsed fine and
# shipped.
#
# So this starts each shell for real, evaluates the init the same way the
# documented rc line does, and asserts the resulting experience: the aliases
# exist, the integrations loaded, PATH carries the uutils directories, and
# nothing was printed to stderr on the way.
#
# Usage: scripts/shell-experience.sh <binary> [shell ...]
set -u

BIN=$(cd "$(dirname "$1")" && pwd)/$(basename "${1:?usage: shell-experience.sh <binary> [shell ...]}")
shift || true

fail=0
ok()   { printf 'ok   %s\n' "$1"; }
bad()  { printf 'FAIL %s\n' "$1"; fail=1; }
skip() { printf 'skip %s\n' "$1"; }

# The main pass runs against a capable terminal so the prompt and completion
# assertions have something to assert. This is set unconditionally, not with a
# ${TERM:-...} default: a CI runner exports TERM=dumb rather than leaving it
# unset, so a default never applies and the whole suite silently ran in the
# degraded mode instead of the normal one.
#
# TERM=dumb is then covered deliberately, by test_dumb_terminal below.
export TERM=xterm-256color

# Each shell gets its own sandbox HOME so a real config never leaks in.
SANDBOX=$(mktemp -d)
trap 'rm -rf "$SANDBOX"' EXIT

# have <tool> -- is the tool on PATH? The assertions below are conditional on
# this, so the suite states a real invariant ("an alias exists exactly when its
# tool does") rather than requiring a fully provisioned machine.
have() { command -v "$1" >/dev/null 2>&1; }

# run_in <shell> <script> -- evaluate the init the way that shell's documented
# rc line does, then run <script>. stdout and stderr are captured separately so
# a clean startup can be asserted.
run_in() {
    _shell=$1; _probe=$2
    case "$_shell" in
      bash)  HOME=$SANDBOX bash -c "eval \"\$($BIN init bash 2>/dev/null)\"; $_probe" ;;
      zsh)   HOME=$SANDBOX zsh  -c "eval \"\$($BIN init zsh 2>/dev/null)\"; $_probe" ;;
      ash)   HOME=$SANDBOX busybox ash -c "eval \"\$($BIN init ash 2>/dev/null)\"; $_probe" ;;
      dash)  HOME=$SANDBOX dash -c "eval \"\$($BIN init ash 2>/dev/null)\"; $_probe" ;;
      # fish gates its tool initialization on `status is-interactive`, which is
      # right -- a script has no business starting a prompt -- so the probes
      # have to run in an interactive fish or every integration looks missing.
      fish)  HOME=$SANDBOX fish -i -c "$BIN init fish 2>/dev/null | source; $_probe" ;;
      nu)    HOME=$SANDBOX $BIN init nu >"$SANDBOX/init.nu" 2>/dev/null
             HOME=$SANDBOX nu -c "source $SANDBOX/init.nu; $_probe" ;;
      # Loaded through Invoke-Expression, which is what $PROFILE is documented
      # to use -- the scoping rules differ from dot-sourcing, and that
      # difference is exactly where this script was broken.
      pwsh)  HOME=$SANDBOX $BIN init powershell >"$SANDBOX/init.ps1" 2>/dev/null
             HOME=$SANDBOX pwsh -NoProfile -Command "Invoke-Expression (Get-Content '$SANDBOX/init.ps1' -Raw); $_probe" ;;
    esac
}

# Per-shell probe syntax. Keeping these in one place is what lets the assertion
# bodies below stay shell-agnostic.
probe_alias() {   # is <name> defined as an alias/function (or fish abbreviation)?
    case "$1" in
      fish) printf 'if abbr -q %s; or functions -q %s; echo YES; end' "$2" "$2" ;;
      nu)   printf 'if (scope aliases | where name == "%s" | is-not-empty) { print "YES" }' "$2" ;;
      pwsh) printf 'if (Get-Command %s -CommandType Function -EA SilentlyContinue) { "YES" }' "$2" ;;
      *)    printf 'alias %s >/dev/null 2>&1 && echo YES' "$2" ;;
    esac
}
probe_var() {     # print the value of <name>
    case "$1" in
      fish) printf 'echo $%s' "$2" ;;
      nu)   printf 'print $env.%s' "$2" ;;
      *)    printf 'echo $%s' "$2" ;;
    esac
}
probe_cmd() {     # is <name> a defined command/function?
    case "$1" in
      pwsh) printf 'if (Get-Command %s -EA SilentlyContinue) { "YES" }' "$2" ;;
      fish) printf 'functions -q %s; or type -q %s; and echo YES' "$2" "$2" ;;
      nu)   printf 'if (which %s | is-not-empty) { print "YES" }' "$2" ;;
      *)    printf 'command -v %s >/dev/null 2>&1 && echo YES' "$2" ;;
    esac
}
probe_prompt() { # YES when the shell's prompt is driven by starship
    case "$1" in
      pwsh) printf 'if ((Get-Command prompt -EA SilentlyContinue).Definition -match "starship") { "YES" }' ;;
      *) printf 'case "$PS1$PROMPT$PROMPT_COMMAND" in *starship*) echo YES ;; esac' ;;
    esac
}
probe_path() {    # print PATH
    case "$1" in
      fish) printf 'echo $PATH' ;;
      nu)   printf 'print ($env.PATH | str join ":")' ;;
      *)    printf 'echo $PATH' ;;
    esac
}

# uutils_enabled <shell> -- 1 when the generated init turns uutils-coreutils on.
uutils_enabled() {
    # Anchored to the generated preamble: each script also carries a
    # "default to 1 if unset" block further down that mentions the same
    # variable, and an unanchored match reads that as "enabled".
    case "$1" in
      nu)   $BIN init nu   2>/dev/null | grep -qx '\$env.BLUEFIN_SHELL_ENABLE_UUTILSCOREUTILS = "1"' && echo 1 || echo 0 ;;
      fish) $BIN init fish 2>/dev/null | grep -qx 'set -gx BLUEFIN_SHELL_ENABLE_UUTILSCOREUTILS 1'    && echo 1 || echo 0 ;;
      *)    $BIN init ash  2>/dev/null | grep -qx 'export BLUEFIN_SHELL_ENABLE_UUTILSCOREUTILS=1'     && echo 1 || echo 0 ;;
    esac
}

available() {
    case "$1" in
      ash)  command -v busybox >/dev/null 2>&1 ;;
      pwsh) command -v pwsh >/dev/null 2>&1 ;;
      nu)  command -v nu >/dev/null 2>&1 ;;
      *)   command -v "$1" >/dev/null 2>&1 ;;
    esac
}

test_shell() {
    sh_name=$1
    printf '\n── %s ──\n' "$sh_name"

    if ! available "$sh_name"; then
        skip "$sh_name is not installed"
        return
    fi

    # 1. A clean start prints nothing to stderr. This is the assertion that
    #    catches a tool rejecting the arguments we hand it: zoxide's POSIX
    #    complaint and bash's `return` error both showed up here and nowhere
    #    else, because both leave exit status 0.
    noop=true
    [ "$sh_name" = "nu" ] && noop=ignore   # `true` is a value in nushell and prints
    err=$(run_in "$sh_name" "$noop" 2>&1 >/dev/null)
    if [ -n "$err" ]; then
        bad "$sh_name: startup wrote to stderr: $err"
    else
        ok "$sh_name: startup writes nothing to stderr"
    fi

    #    stdout matters just as much and is easy to miss: zoxide's POSIX
    #    complaint goes to stdout, so a stderr-only check calls it quiet while
    #    the user gets a warning printed over their first prompt.
    out=$(run_in "$sh_name" "$noop" 2>/dev/null)
    if [ -n "$out" ]; then
        bad "$sh_name: startup wrote to stdout: $out"
    else
        ok "$sh_name: startup writes nothing to stdout"
    fi

    # 2. The init identifies the shell to itself, which is what the script uses
    #    to pick each tool's init target.
    if [ "$sh_name" = "pwsh" ]; then
        skip "$sh_name: BLING_SHELL is not part of the PowerShell contract"
    else
    got=$(run_in "$sh_name" "$(probe_var "$sh_name" BLING_SHELL)" 2>/dev/null | tr -d '\r')
    want=$sh_name
    [ "$sh_name" = "dash" ] && want=ash
    if [ "$got" = "$want" ]; then
        ok "$sh_name: BLING_SHELL=$got"
    else
        bad "$sh_name: BLING_SHELL=$got, want $want"
    fi
    fi

    # 3. An alias exists exactly when the tool backing it exists. A stale alias
    #    pointing at a missing binary is worse than no alias: it shadows the
    #    real command and fails on use.
    pairs="eza:ll eza:ls eza:l1 ug:grep"
    # Ugrep declares UnsupportedShells powershell, so no grep alias is offered
    # there, and the PowerShell script defines ll/ls only.
    [ "$sh_name" = "pwsh" ] && pairs="eza:ll eza:ls"
    for pair in $pairs; do
        tool=${pair%%:*}; name=${pair#*:}
        [ "$sh_name" = "nu" ] && [ "$name" = "l1" ] && continue   # nu keeps ll/ls only
        got=$(run_in "$sh_name" "$(probe_alias "$sh_name" "$name")" 2>/dev/null | tr -d '\r')
        if have "$tool"; then
            [ "$got" = "YES" ] && ok "$sh_name: $name aliased ($tool present)" \
                               || bad "$sh_name: $name missing although $tool is installed"
        else
            [ "$got" = "YES" ] && bad "$sh_name: $name aliased but $tool is NOT installed" \
                               || ok "$sh_name: $name correctly absent ($tool missing)"
        fi
    done

    # 4. zoxide is the one integration every supported shell can load, so it is
    #    the check that the tool-init section ran rather than silently failing.
    if ! have zoxide; then
        skip "$sh_name: zoxide not installed"
    elif [ "$sh_name" = "nu" ]; then
        # Nushell cannot source a runtime-computed path, so the integrations are
        # written into its vendor autoload directory, which nushell reads at
        # startup: they go live on the next shell rather than this one. Both
        # halves of that contract are asserted, because "not yet available" is
        # only correct if the file was in fact written.
        got=$(run_in "$sh_name" 'if (($nu.data-dir | path join "vendor" "autoload" "zoxide.nu") | path exists) { print "YES" }' 2>/dev/null | tr -d '\r')
        [ "$got" = "YES" ] && ok "$sh_name: zoxide written to the vendor autoload directory" \
                           || bad "$sh_name: zoxide is installed but no autoload script was written"

        # Whether nushell then *loads* that directory is nushell's business and
        # only happens in a real REPL -- `nu -c` skips vendor autoloads
        # entirely -- so the assertion stops at the boundary bluefin-cli owns:
        # the file exists and contains a real zoxide init rather than an empty
        # file from a failed command.
        autoload=$(run_in "$sh_name" 'print ($nu.data-dir | path join "vendor" "autoload" "zoxide.nu")' 2>/dev/null | tr -d '\r')
        if [ -s "$autoload" ] && grep -q "zoxide" "$autoload" 2>/dev/null; then
            ok "$sh_name: the zoxide autoload script has real content"
        else
            bad "$sh_name: the zoxide autoload script is empty or does not mention zoxide"
        fi
    else
        got=$(run_in "$sh_name" "$(probe_cmd "$sh_name" __zoxide_z)" 2>/dev/null | tr -d '\r')
        [ "$got" = "YES" ] && ok "$sh_name: zoxide initialized" \
                           || bad "$sh_name: zoxide is installed but did not initialize"
    fi

    # 4a. PowerShell's aliases call an executable held in a variable, so being
    #     defined is not the same as working: when that variable is out of
    #     scope the function exists and runs `& $null`. The other shells
    #     inline the command name, so only this one can fail that way -- and it
    #     did, silently, until the executables moved to global scope.
    if [ "$sh_name" = "pwsh" ] && have eza; then
        got=$(run_in "$sh_name" 'try { $o = ls 2>&1; if ($LASTEXITCODE -eq 0 -or $o) { "YES" } } catch { "ERR" }' 2>/dev/null | tr -d '\r')
        [ "$got" = "YES" ] && ok "$sh_name: the ls alias actually runs" \
                           || bad "$sh_name: the ls alias is defined but does not run (got '$got')"
    fi

    # 4a-bis. The PowerShell init caches each tool's generated init, and where
    #     it puts that cache is a correctness question, not a detail: with
    #     LOCALAPPDATA unset (every non-Windows PowerShell) the path used to
    #     resolve to the filesystem root, which a normal user cannot write --
    #     so the cache failed and the tools never initialized. Running the
    #     suite as root hid it completely, because root *can* write there and
    #     merely littered /bluefin-cli instead. Asserted directly so the user
    #     the suite happens to run as cannot change the answer.
    if [ "$sh_name" = "pwsh" ]; then
        # Read back the path shell.ps1 actually used, rather than re-deriving
        # it here: a probe that recomputes the logic only ever tests its own
        # copy of it and passes while the real one is broken.
        got=$(run_in "$sh_name" 'if ($global:BluefinShellCacheDir) { $global:BluefinShellCacheDir }' 2>/dev/null | tr -d '\r')
        if [ -z "$got" ]; then
            skip "$sh_name: no tool needed the init cache, so its location is untested"
        else
            case "$got" in
              "$SANDBOX"*|"$HOME"*|/tmp/*|/var/*)
                ok "$sh_name: the init cache is under a writable user directory ($got)" ;;
              *)
                bad "$sh_name: the init cache resolved to '$got', which a normal user cannot write" ;;
            esac
        fi
    fi

    # 4b. starship is the prompt, and the one integration whose absence a user
    #     notices immediately. It has no ash/dash target, so on those shells the
    #     contract is the opposite: it must be skipped deliberately rather than
    #     handed a shell name it rejects. Both halves are asserted, because
    #     "not initialized" is only correct for the shells that cannot take it.
    if have starship; then
        # Asserted through the prompt itself rather than an internal symbol:
        # starship names its hooks differently per shell (starship_precmd on
        # bash, prompt_starship_precmd on zsh) and renames them between
        # releases, but "the prompt runs starship" is the thing the user
        # actually gets and does not churn.
        got=$(run_in "$sh_name" "$(probe_prompt "$sh_name")" 2>/dev/null | tr -d '\r')
        case "$sh_name" in
          ash|dash)
            [ "$got" = "YES" ] && bad "$sh_name: starship initialized, but it has no $sh_name target" \
                               || ok "$sh_name: starship correctly skipped (no $sh_name target)" ;;
          fish)
            # fish's starship integration replaces fish_prompt rather than
            # defining starship_precmd.
            got=$(run_in "$sh_name" "functions -q fish_prompt; and functions fish_prompt | grep -q starship; and echo YES" 2>/dev/null | tr -d '\r')
            [ "$got" = "YES" ] && ok "$sh_name: starship drives fish_prompt" \
                               || bad "$sh_name: starship is installed but did not take over fish_prompt" ;;
          nu)
            got=$(run_in "$sh_name" 'if (($nu.data-dir | path join "vendor" "autoload" "starship.nu") | path exists) { print "YES" }' 2>/dev/null | tr -d '\r')
            [ "$got" = "YES" ] && ok "$sh_name: starship written to the vendor autoload directory" \
                               || bad "$sh_name: starship is installed but no autoload script was written" ;;
          *)
            [ "$got" = "YES" ] && ok "$sh_name: starship initialized" \
                               || bad "$sh_name: starship is installed but did not initialize" ;;
        esac
    else
        skip "$sh_name: starship not installed"
    fi

    # 5. uutils ship in a libexec directory that is not on PATH by default, so
    #    an enabled uutils has to be prepended there or its binaries are
    #    unreachable. `init` disables tools it cannot find, so the invariant is
    #    conditional: the directory is on PATH exactly when the generated script
    #    turned the tool on.
    if [ "$sh_name" = "pwsh" ]; then
        skip "$sh_name: uutils are not offered on PowerShell"
        return
    fi
    want_uutils=$(uutils_enabled "$sh_name")
    got=$(run_in "$sh_name" "$(probe_path "$sh_name")" 2>/dev/null)
    case "$got" in
      *uutils-coreutils/libexec/uubin*) have_uutils=1 ;;
      *) have_uutils=0 ;;
    esac
    if [ "$want_uutils" = "$have_uutils" ]; then
        [ "$want_uutils" = 1 ] && ok "$sh_name: uutils enabled and on PATH" \
                               || ok "$sh_name: uutils disabled and correctly absent from PATH"
    elif [ "$want_uutils" = 1 ]; then
        bad "$sh_name: uutils is enabled but its libexec directory is not on PATH"
    else
        bad "$sh_name: uutils is disabled but its libexec directory was added to PATH"
    fi
}

# 6. Loading twice must be quiet and must not run the body again -- re-running
#    re-initializes atuin, which is the bug the load-once guard exists for.
#    The POSIX shells and fish carry that guard.
test_double_load() {
    sh_name=$1
    available "$sh_name" || return
    case "$sh_name" in bash|zsh|ash|dash|fish) ;; *) return ;; esac

    tag=$($BIN init "$([ "$sh_name" = dash ] && echo ash || echo "$sh_name")" 2>/dev/null >/dev/null; echo ok)
    [ "$tag" = ok ] || return

    case "$sh_name" in
      bash) sh_bin="bash -c"; arg=bash ;;
      zsh)  sh_bin="zsh -c";  arg=zsh ;;
      ash)  sh_bin="busybox ash -c"; arg=ash ;;
      dash) sh_bin="dash -c"; arg=ash ;;
      fish) sh_bin="fish -i -c"; arg=fish ;;
    esac
    if [ "$sh_name" = fish ]; then
        load="$BIN init fish 2>/dev/null | source"
        drop_ll="abbr -e ll 2>/dev/null; functions -e ll"
        has_ll="if abbr -q ll; or functions -q ll; echo RERAN; end"
    else
        load="eval \"\$($BIN init $arg 2>/dev/null)\""
        drop_ll="unalias ll 2>/dev/null"
        has_ll="alias ll >/dev/null 2>&1 && echo RERAN"
    fi

    err=$(HOME=$SANDBOX $sh_bin "
        $load
        $load
    " 2>&1 >/dev/null)
    if [ -n "$err" ]; then
        bad "$sh_name: loading twice wrote to stderr: $err"
    else
        ok "$sh_name: loading twice is quiet"
    fi

    # The guard has to actually skip the body, not merely survive it. Removing
    # an alias and reloading proves which: if the body re-runs, it comes back.
    if have eza; then
        got=$(HOME=$SANDBOX $sh_bin "
            $load
            $drop_ll
            $load
            $has_ll
        " 2>/dev/null | tr -d '\r')
        [ "$got" = "RERAN" ] && bad "$sh_name: the load-once guard did not stop the body re-running" \
                             || ok "$sh_name: load-once guard held"
    fi
}

# A dumb terminal cannot draw a prompt, and this is where people actually hit
# that: Emacs' M-x shell, several editor terminals, and CI. starship exits with
# a red error there rather than staying quiet, and a bare compinit aborts, so
# both used to print on every shell start. The contract is that startup stays
# silent and the parts that do not need a terminal -- the aliases -- still work.
test_dumb_terminal() {
    sh_name=$1
    available "$sh_name" || return
    case "$sh_name" in bash|zsh) ;; *) return ;; esac

    err=$(TERM=dumb run_in "$sh_name" "true" 2>&1 >/dev/null)
    if [ -n "$err" ]; then
        bad "$sh_name: TERM=dumb startup wrote to stderr: $err"
    else
        ok "$sh_name: TERM=dumb startup is quiet"
    fi

    if have eza; then
        got=$(TERM=dumb run_in "$sh_name" "$(probe_alias "$sh_name" ls)" 2>/dev/null | tr -d '\r')
        [ "$got" = "YES" ] && ok "$sh_name: TERM=dumb still gets the aliases" \
                           || bad "$sh_name: TERM=dumb lost the aliases as well as the prompt"
    fi
}

# The greeting belongs to a terminal: an interactive shell whose output goes
# to a pipe (`fish -i -c ... | less`, an editor running the shell) must not
# print it. A stub bluefin-cli first on PATH stands in for the real greeting,
# so the check does not depend on glow, uwelcome or the MOTD settings. The
# shells skip their rc files: a system greeting there would mark the terminal
# greeted, or reorder PATH, before the init under test runs.
test_greeting_needs_tty() {
    sh_name=$1
    available "$sh_name" || return
    case "$sh_name" in
      bash) arg=bash; sh_bin="bash --norc --noprofile -i -c" ;;
      zsh)  arg=zsh;  sh_bin="zsh -f -i -c" ;;
      fish) arg=fish; sh_bin="fish --no-config -i -c" ;;
      nu)   arg=nu;   sh_bin="nu --no-config-file -i -c" ;;
      *) return ;;
    esac
    stub=$SANDBOX/greet-stub
    mkdir -p "$stub"
    printf '#!/bin/sh\n[ "$1" = motd ] && echo GREETED\nexit 0\n' >"$stub/bluefin-cli"
    chmod +x "$stub/bluefin-cli"
    # The preamble writes the MOTD setting over anything in the environment,
    # and turns it off on a machine without the MOTD's tools, so switch it on
    # in the generated script or the check proves nothing.
    $BIN init "$arg" 2>/dev/null |
        sed '/^\(export \|set -gx \|\$env\.\)BLUEFIN_SHELL_ENABLE_MOTD[ =]/s/0/1/' >"$SANDBOX/init.$arg"
    case "$sh_name" in
      fish|nu) load="source $SANDBOX/init.$arg" ;;
      *)       load=". $SANDBOX/init.$arg" ;;
    esac
    out=$(HOME=$SANDBOX PATH=$stub:$PATH BLUEFIN_SHELL_ENABLE_MOTD=1 env -u BLUEFIN_MOTD_SHOWN -u UWELCOME_SHOWN \
        $sh_bin "$load; true" 2>/dev/null </dev/null)
    case "$out" in
      *GREETED*) bad "$sh_name: greeted although output is not a terminal" ;;
      *)         ok "$sh_name: no greeting when output is not a terminal" ;;
    esac
}

SHELLS=${*:-"bash zsh ash dash fish nu pwsh"}
for s in $SHELLS; do test_shell "$s"; done
printf '\n── load-once guard ──\n'
for s in $SHELLS; do test_double_load "$s"; done
printf '\n── dumb terminal ──\n'
for s in $SHELLS; do test_dumb_terminal "$s"; done
printf '\n── greeting needs a terminal ──\n'
for s in $SHELLS; do test_greeting_needs_tty "$s"; done

printf '\n'
if [ "$fail" -eq 0 ]; then
    echo "Shell experience: all checks passed"
else
    echo "Shell experience: FAILURES"
fi
exit "$fail"
