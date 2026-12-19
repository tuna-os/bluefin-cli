#!/usr/bin/env node
/**
 * Contract tests for this repository's Auto-QA configuration.
 *
 * `auto-qa-tuner.mjs` validates the shape of `.github/auto-qa-tuning.json`;
 * these checks also bind its gates to the workflows that actually exist here,
 * so a renamed or removed workflow cannot leave a dead gate behind.
 *
 * Dependency-free: uses only the node:test runner and node:assert/strict.
 * Run with: `node --test scripts/test-auto-qa-config.mjs`
 */
import { existsSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, it } from "node:test";
import assert from "node:assert/strict";

import { loadJson, tune, validateConfig } from "./auto-qa-tuner.mjs";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");
const CONFIG_PATH = join(ROOT, ".github", "auto-qa-tuning.json");

const config = loadJson(CONFIG_PATH);

describe(".github/auto-qa-tuning.json", () => {
  it("is valid input for the tuner", () => {
    assert.doesNotThrow(() => validateConfig(config));
  });

  it("names each gate after a workflow in .github/workflows", () => {
    for (const gate of config.gates) {
      const workflowPath = join(ROOT, ".github", "workflows", gate.workflow);
      assert.ok(
        existsSync(workflowPath),
        `gate ${gate.name} points at missing workflow ${gate.workflow}`,
      );
    }
  });

  it("keeps gate names unique", () => {
    const names = config.gates.map((gate) => gate.name);
    assert.equal(new Set(names).size, names.length);
  });

  it("tightens quiet committed gates within bounds and holds failing ones", () => {
    const [failing, ...quiet] = config.gates;
    const observations = { [failing.name]: { runs: 20, failures: 20 } };
    for (const g of quiet) observations[g.name] = { runs: 20, failures: 0 };
    const result = tune(config, observations);
    assert.equal(result.needsAttention, true);
    for (const gate of result.gates) {
      const committed = config.gates.find((g) => g.name === gate.name);
      assert.ok(gate.proposed >= committed.min_threshold);
      assert.ok(gate.proposed <= committed.max_threshold);
      if (gate.name === failing.name) assert.equal(gate.proposed, committed.alert_threshold);
      else assert.ok(gate.proposed < committed.alert_threshold, `${gate.name} should tighten`);
    }
  });
});
