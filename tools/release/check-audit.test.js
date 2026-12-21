const test = require("node:test");
const assert = require("node:assert/strict");
const { checkAudit } = require("./check-audit.js");

const npmVia = [
  "@npmcli/arborist",
  "@npmcli/config",
  "@npmcli/map-workspaces",
  "@npmcli/metavuln-calculator",
  "@sigstore/tuf",
  "glob",
  "libnpmdiff",
  "libnpmexec",
  "libnpmfund",
  "libnpmpack",
  "libnpmpublish",
  "minimatch",
  "pacote",
  "tar",
];

const expectedAudit = {
  metadata: {
    vulnerabilities: { info: 0, low: 0, moderate: 21, high: 2, critical: 0, total: 23 },
  },
  vulnerabilities: {
    npm: {
      severity: "high",
      via: npmVia,
      nodes: ["node_modules/npm"],
    },
    tar: {
      severity: "high",
      via: [
        {
          severity: "high",
          url: "https://github.com/advisories/GHSA-25mm-r35j-6hgm",
        },
      ],
      nodes: ["node_modules/npm/node_modules/tar"],
    },
  },
};

const lockfile = {
  packages: {
    "node_modules/npm": { version: "11.21.3" },
    "node_modules/npm/node_modules/tar": { version: "7.5.22" },
  },
};

const releaseConfig = {
  plugins: ["@semantic-release/commit-analyzer", "@semantic-release/github"],
};

test("allows only the known bundled npm tar findings", () => {
  assert.deepEqual(checkAudit(expectedAudit, lockfile, releaseConfig, 1), []);
});

test("rejects a high-severity finding outside the npm bundle", () => {
  const report = structuredClone(expectedAudit);
  report.vulnerabilities["cross-spawn"] = {
    severity: "high",
    via: [],
    nodes: ["node_modules/cross-spawn"],
  };
  report.metadata.vulnerabilities.high = 3;
  report.metadata.vulnerabilities.total = 24;

  assert.match(checkAudit(report, lockfile, releaseConfig, 1).join("\n"), /cross-spawn/);
});

test("rejects an audit exception after the bundled dependency version changes", () => {
  const changedLockfile = structuredClone(lockfile);
  changedLockfile.packages["node_modules/npm/node_modules/tar"].version = "8.0.2";

  assert.match(
    checkAudit(expectedAudit, changedLockfile, releaseConfig, 1).join("\n"),
    /version/,
  );
});

test("rejects the exception if the npm plugin becomes active", () => {
  const changedConfig = {
    plugins: [...releaseConfig.plugins, "@semantic-release/npm"],
  };

  assert.match(
    checkAudit(expectedAudit, lockfile, changedConfig, 1).join("\n"),
    /inactive/,
  );
});
