#!/usr/bin/env node
/**
 * Contract tests for release-publishing behavior configured in GoReleaser.
 *
 * Dependency-free: uses only the node:test runner and node:assert/strict.
 * Run with: `node --test scripts/test-goreleaser-config.mjs`
 */
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, it } from "node:test";
import assert from "node:assert/strict";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");
const goreleaser = readFileSync(join(ROOT, ".goreleaser.yaml"), "utf8");
const releaseGuide = readFileSync(join(ROOT, "docs", "release-publishing.md"), "utf8");
const brewsStart = goreleaser.indexOf("\nbrews:\n");
const scoopsStart = goreleaser.indexOf("\nscoops:\n", brewsStart);

assert.notEqual(brewsStart, -1, "GoReleaser config must define brews");
assert.notEqual(scoopsStart, -1, "GoReleaser config must define scoops");
const brews = goreleaser.slice(brewsStart, scoopsStart);

describe("Homebrew release publishing", () => {
  it("publishes to a versioned branch and lets the tap workflow open the PR", () => {
    assert.match(brews, /^\s+branch: bluefin-cli-\{\{ \.Version \}\}$/m);
    assert.match(brews, /bluefin-cli-pr\.yml workflow opens the pull request on push/);
    assert.doesNotMatch(brews, /^\s+pull_request:/m);
  });

  it("documents the per-release branch and tap pull-request workflow", () => {
    const homebrew = releaseGuide.slice(releaseGuide.indexOf("### Homebrew"));
    const scoopStart = homebrew.indexOf("### Scoop");
    assert.notEqual(scoopStart, -1, "release guide must define the next channel");
    const homebrewGuide = homebrew.slice(0, scoopStart);
    assert.match(homebrewGuide, /bluefin-cli-\{\{ \.Version \}\}/);
    assert.match(homebrewGuide, /bluefin-cli-pr\.yml/);
  });
});
