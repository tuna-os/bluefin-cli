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
  "init-package-json",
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
    vulnerabilities: { info: 0, low: 0, moderate: 21, high: 4, critical: 0, total: 25 },
  },
  vulnerabilities: {
    "init-package-json": {
      severity: "high",
      via: ["promzard"],
      nodes: ["node_modules/npm/node_modules/init-package-json"],
    },
    npm: {
      severity: "high",
      via: npmVia,
      nodes: ["node_modules/npm"],
    },
    promzard: {
      severity: "high",
      via: [
        {
          severity: "high",
          url: "https://github.com/advisories/GHSA-fc4x-77cm-c82f",
        },
      ],
      nodes: ["node_modules/npm/node_modules/promzard"],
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
    "node_modules/npm/node_modules/promzard": { version: "3.0.1" },
    "node_modules/npm/node_modules/tar": { version: "7.5.22" },
  },
};

const releaseConfig = {
  plugins: ["@semantic-release/commit-analyzer", "@semantic-release/github"],
};

test("allows only the known bundled npm tar and promzard findings", () => {
  assert.deepEqual(checkAudit(expectedAudit, lockfile, releaseConfig, 1), []);
});

test("ignores moderate dependencies of the excepted findings", () => {
  const report = structuredClone(expectedAudit);
  report.vulnerabilities["@npmcli/package-json"] = { severity: "moderate", via: ["glob"] };
  report.vulnerabilities.npm.via = [...npmVia, "@npmcli/package-json", "cacache"];
  report.vulnerabilities["init-package-json"].via = ["@npmcli/package-json", "promzard"];

  assert.deepEqual(checkAudit(report, lockfile, releaseConfig, 1), []);
});

test("rejects a high-severity advisory on npm itself", () => {
  const report = structuredClone(expectedAudit);
  report.vulnerabilities.npm.via = [
    ...npmVia,
    { severity: "high", url: "https://github.com/advisories/GHSA-0000-0000-0000" },
  ];

  assert.match(checkAudit(report, lockfile, releaseConfig, 1).join("\n"), /npm finding/);
});

test("rejects a high-severity finding outside the npm bundle", () => {
  const report = structuredClone(expectedAudit);
  report.vulnerabilities["cross-spawn"] = {
    severity: "high",
    via: [],
    nodes: ["node_modules/cross-spawn"],
  };
  report.metadata.vulnerabilities.high = 5;
  report.metadata.vulnerabilities.total = 26;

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

test("rejects promzard findings outside the reviewed exception", () => {
  const cases = {
    advisory: (report) => {
      report.vulnerabilities.promzard.via.push({
        severity: "critical",
        url: "https://github.com/advisories/GHSA-0000-0000-0000",
      });
    },
    path: (report) => {
      report.vulnerabilities.promzard.nodes.push("node_modules/promzard");
    },
    "dependent path": (report) => {
      report.vulnerabilities["init-package-json"].nodes.push("node_modules/init-package-json");
    },
    "dependent advisory": (report) => {
      report.vulnerabilities["init-package-json"].via.push({
        severity: "high",
        url: "https://github.com/advisories/GHSA-0000-0000-0000",
      });
    },
    version: (_report, lock) => {
      lock.packages["node_modules/npm/node_modules/promzard"].version = "4.0.0";
    },
  };

  for (const [name, change] of Object.entries(cases)) {
    const report = structuredClone(expectedAudit);
    const changedLockfile = structuredClone(lockfile);
    change(report, changedLockfile);
    assert.match(
      checkAudit(report, changedLockfile, releaseConfig, 1).join("\n"),
      /promzard finding does not match/,
      name,
    );
  }
});

test("ignores moderate findings inside the reviewed bundle", () => {
  const report = structuredClone(expectedAudit);
  for (const name of ["@npmcli/package-json", "cacache"]) {
    report.vulnerabilities[name] = { severity: "moderate", via: [], nodes: [] };
  }
  report.vulnerabilities.npm.via = [...npmVia, "@npmcli/package-json", "cacache"];
  report.vulnerabilities["init-package-json"].via = ["@npmcli/package-json", "promzard"];

  assert.deepEqual(checkAudit(report, lockfile, releaseConfig, 1), []);
});

test("rejects a new high-severity advisory on npm itself", () => {
  const report = structuredClone(expectedAudit);
  report.vulnerabilities.npm.via = [
    ...npmVia,
    { severity: "high", url: "https://github.com/advisories/GHSA-0000-0000-0000" },
  ];

  assert.match(checkAudit(report, lockfile, releaseConfig, 1).join("\n"), /npm finding/);
});
