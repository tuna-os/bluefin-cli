# Auto-QA self-tuning

`.github/auto-qa-tuning.json` declares failure-rate thresholds for the CI
gates that protect this repository. `scripts/auto-qa-tuner.mjs` compares those
thresholds with observed workflow outcomes and proposes a change only when a
gate has enough samples.

This is the `acmm:auto-qa-tuning` criterion (#222). It adds no scheduled job
and no write permission. A maintainer reviews a proposal and applies it in a
normal pull request.

## Files

| Path | Purpose |
|---|---|
| `.github/auto-qa-tuning.json` | Gate names, workflow files, and threshold bounds. |
| `scripts/auto-qa-tuner.mjs` | Tuning engine. Copied from `tuna-os/.github`. |
| `scripts/test-auto-qa-tuner.mjs` | Unit and CLI tests for the tuner. |
| `scripts/test-auto-qa-config.mjs` | Contract test for this repository's policy file. |

## Tune a gate

Collect one observation per gate for the last `window_days` days. Each
observation has the number of completed runs and the number that failed:

```json
{
  "ci": {"runs": 20, "failures": 1},
  "actions-security": {"runs": 20, "failures": 0}
}
```

Run the tuner from the repository root:

```bash
node scripts/auto-qa-tuner.mjs \
  --config .github/auto-qa-tuning.json \
  --observations /tmp/observations.json \
  --report /tmp/tuning-report.md
```

Review the report. To apply it to the policy file after that review:

```bash
node scripts/auto-qa-tuner.mjs \
  --config .github/auto-qa-tuning.json \
  --observations /tmp/observations.json \
  --apply
```

The tuner uses these rules:

- Fewer than `min_sample_runs` runs: keep the threshold.
- Failure rate above the threshold: keep the threshold and report a breach.
  The tuner never loosens a gate while that gate reports a failure.
- Healthy gate: tighten by at most `step` toward the observed rate, within
  `min_threshold` and `max_threshold`.
- A rate exactly at the threshold is steady, not a breach.

Exit code `0` means steady, `1` means a breach or a proposed change, and `2`
means invalid input.

## Gates

Each gate names a workflow in `.github/workflows`. The contract test fails when
a gate points at a workflow that does not exist.

| Gate | Workflow |
|---|---|
| `ci` | `ci.yml` |
| `actions-security` | `actions-security.yml` |
| `prose` | `ste.yml` |
| `update-resources` | `update-resources.yml` |
| `windows-scheduled-validation` | `windows-scheduled-validation.yml` |

## Test

```bash
node --test scripts/test-auto-qa-tuner.mjs scripts/test-auto-qa-config.mjs
```

CI runs the same command in the `Auto-QA tuner` job.
