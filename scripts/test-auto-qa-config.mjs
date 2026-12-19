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
import { existsSync, readFileSync } from "node:fs";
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

  it("can tune the committed thresholds without changing their bounds", () => {
    const result = tune(config, {});
    for (const gate of result.gates) {
      assert.ok(gate.proposed >= gate.threshold - config.step);
      assert.ok(gate.proposed <= config.gates.find((g) => g.name === gate.name).max_threshold);
    }
  });

  it("uses the tuner gates schema, not a signals schema", () => {
    const raw = readFileSync(CONFIG_PATH, "utf8");
    assert.equal(raw.includes("signals"), false, "use the tuner's gates schema, not signals");
  });
});
