#!/usr/bin/env bash
# Mutation test one package (default: internal/profile) and fail on survivors.
# A surviving mutant is a behaviour change that no test noticed.
#
# go-mutesting rewrites source files in place and exits 0 even when mutants
# survive, so this runs it on a scratch copy and reads its summary line.
set -euo pipefail

version=v0.0.0-20261002081621-9ce5f731e321
pkg=${1:-./internal/profile}
limit=${MUTATION_TIMEOUT:-600} # seconds, for the whole run

root=$(cd "$(dirname "$0")/.." && pwd)
scratch=$root/tmp/mutation
rm -rf "$scratch/work" "$scratch/tmp"
mkdir -p "$scratch/bin" "$scratch/work" "$scratch/tmp"
cp -R "$root/go.mod" "$root/go.sum" "$root/internal" "$scratch/work/"

# The tool needs a newer Go than go.mod asks of the project.
GOBIN=$scratch/bin GOTOOLCHAIN=${MUTATION_GOTOOLCHAIN:-auto} \
	go install "github.com/avito-tech/go-mutesting/cmd/go-mutesting@$version"

# /tmp is noexec on some setups.
export TMPDIR=$scratch/tmp GOTMPDIR=$scratch/tmp
cd "$scratch/work"

# Against a failing suite every mutant would look killed.
go test -count=1 "$pkg"

timeout "$limit" "$scratch/bin/go-mutesting" --exec-timeout=60 "$pkg" | tee "$scratch/mutation.log"

summary=$(grep '^The mutation score is' "$scratch/mutation.log")
if ! grep -q ' 0 failed,' <<<"$summary" || grep -q 'total is 0)' <<<"$summary" ||
	grep -q '^UNKOWN ' "$scratch/mutation.log"; then
	echo "mutation: surviving mutants in $pkg; see the FAIL diffs in $scratch/mutation.log" >&2
	exit 1
fi
