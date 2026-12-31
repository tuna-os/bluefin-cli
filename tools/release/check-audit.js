const fs = require("node:fs");
const path = require("node:path");

const allowedTarAdvisories = new Set([
  "https://github.com/advisories/GHSA-25mm-r35j-6hgm",
  "https://github.com/advisories/GHSA-mhqm-9wj8-w7r4",
  "https://github.com/advisories/GHSA-jmj2-9c5q-vw73",
  "https://github.com/advisories/GHSA-hqgx-p3r3-2cfg",
  "https://github.com/advisories/GHSA-gvrf-jx37-rjv5",
  "https://github.com/advisories/GHSA-6wwr-g865-f46r",
  "https://github.com/advisories/GHSA-4pf9-5fpx-xmr6",
  "https://github.com/advisories/GHSA-3wwj-8j6r-q339",
  "https://github.com/advisories/GHSA-98v3-7xjr-fg83",
  "https://github.com/advisories/GHSA-wpwg-r92p-fjjh",
  "https://github.com/advisories/GHSA-rgjp-p5j7-w36x",
  "https://github.com/advisories/GHSA-qv2w-fc3h-pm27",
  "https://github.com/advisories/GHSA-mpg7-vg3p-wc3m",
  "https://github.com/advisories/GHSA-ffhw-4r4q-5cwv",
  "https://github.com/advisories/GHSA-7c32-79xj-j3jp",
  "https://github.com/advisories/GHSA-72fp-85cc-g945",
  "https://github.com/advisories/GHSA-ph3c-p786-j4rp",
  "https://github.com/advisories/GHSA-xm6h-2993-3ch9",
  "https://github.com/advisories/GHSA-9hmx-4f52-v64x",
  "https://github.com/advisories/GHSA-5qxq-cgm8-6j7r",
  "https://github.com/advisories/GHSA-343g-5v7x-x325",
  "https://github.com/advisories/GHSA-9239-v992-p74f",
]);

// npm uses promzard, through init-package-json, only for `npm init`. As of
// 2026-12-22 no patched promzard exists: the advisory covers every release.
const allowedPromzardAdvisory = "https://github.com/advisories/GHSA-fc4x-77cm-c82f";

const expectedHighNames = ["init-package-json", "npm", "promzard", "tar"];

// Names or advisories in "via" that are high or critical. A name with no record
// of its own counts, so an incomplete report is rejected.
function highVia(vulnerabilities, name) {
  return vulnerabilities[name].via.filter((item) => {
    const severity =
      typeof item === "string" ? vulnerabilities[item]?.severity : item.severity;
    return !["info", "low", "moderate"].includes(severity);
  });
}

function checkAudit(report, lockfile, releaseConfig, auditStatus) {
  const errors = [];
  const counts = report?.metadata?.vulnerabilities;
  const vulnerabilities = report?.vulnerabilities;

  if (report?.error || !counts || !vulnerabilities) {
    return ["npm audit did not return a valid audit report"];
  }

  const high = Object.entries(vulnerabilities).filter(([, vulnerability]) =>
    ["high", "critical"].includes(vulnerability.severity),
  );
  const highCount = counts.high + counts.critical;

  if (auditStatus !== 0 && auditStatus !== 1) {
    errors.push(`npm audit exited with unexpected status ${auditStatus}`);
  }
  if (high.length !== highCount) {
    errors.push("npm audit severity counts do not match its vulnerability records");
  }
  if (auditStatus === 0 && high.length > 0) {
    errors.push("npm audit reported high-severity findings but exited successfully");
  }
  if (auditStatus === 1 && high.length === 0) {
    errors.push("npm audit failed without a high-severity finding");
  }
  if (high.length === 0) {
    return errors;
  }

  const highNames = high.map(([name]) => name).sort();
  if (JSON.stringify(highNames) !== JSON.stringify(expectedHighNames)) {
    errors.push(`unexpected high-severity findings: ${highNames.join(", ")}`);
    return errors;
  }

  const npm = vulnerabilities.npm;
  const npmVia = highVia(vulnerabilities, "npm").sort();
  if (
    npm.severity !== "high" ||
    JSON.stringify(npm.nodes) !== JSON.stringify(["node_modules/npm"]) ||
    JSON.stringify(npmVia) !== JSON.stringify(["init-package-json", "tar"]) ||
    lockfile?.packages?.["node_modules/npm"]?.version !== "11.21.3"
  ) {
    errors.push("npm finding does not match the reviewed npm@11.21.3 dependency tree");
  }

  const tar = vulnerabilities.tar;
  const tarAdvisories = tar.via.filter((item) => item.severity === "high");
  const npmPluginActive = releaseConfig?.plugins?.some(
    (plugin) =>
      plugin === "@semantic-release/npm" ||
      (Array.isArray(plugin) && plugin[0] === "@semantic-release/npm"),
  );
  if (
    !Array.isArray(releaseConfig?.plugins) ||
    npmPluginActive ||
    tar.severity !== "high" ||
    JSON.stringify(tar.nodes) !== JSON.stringify(["node_modules/npm/node_modules/tar"]) ||
    lockfile?.packages?.["node_modules/npm/node_modules/tar"]?.version !== "7.5.22" ||
    tarAdvisories.length === 0 ||
    tarAdvisories.some((item) => !allowedTarAdvisories.has(item.url))
  ) {
    errors.push(
      "tar finding does not match the reviewed inactive bundled tar@7.5.22 version, path, or advisories",
    );
  }

  const promzard = vulnerabilities.promzard;
  const promzardAdvisories = promzard.via.filter((item) =>
    ["high", "critical"].includes(item.severity),
  );
  const initPackageJson = vulnerabilities["init-package-json"];
  if (
    promzard.severity !== "high" ||
    JSON.stringify(promzard.nodes) !==
      JSON.stringify(["node_modules/npm/node_modules/promzard"]) ||
    lockfile?.packages?.["node_modules/npm/node_modules/promzard"]?.version !== "3.0.1" ||
    promzardAdvisories.length === 0 ||
    promzardAdvisories.some((item) => item.url !== allowedPromzardAdvisory) ||
    JSON.stringify(initPackageJson.nodes) !==
      JSON.stringify(["node_modules/npm/node_modules/init-package-json"]) ||
    JSON.stringify(highVia(vulnerabilities, "init-package-json")) !==
      JSON.stringify(["promzard"])
  ) {
    errors.push(
      "promzard finding does not match the reviewed bundled promzard@3.0.1 version, path, or advisory",
    );
  }

  return errors;
}

if (require.main === module) {
  const reportPath = process.argv[2];
  const auditStatus = Number(process.argv[3]);
  const report = JSON.parse(fs.readFileSync(reportPath, "utf8"));
  const lockfile = JSON.parse(
    fs.readFileSync(path.join(__dirname, "package-lock.json"), "utf8"),
  );
  const releaseConfig = JSON.parse(
    fs.readFileSync(path.join(__dirname, "../../.releaserc.json"), "utf8"),
  );
  const errors = checkAudit(report, lockfile, releaseConfig, auditStatus);

  if (errors.length > 0) {
    console.error(errors.join("\n"));
    process.exitCode = 1;
  } else if (auditStatus === 1) {
    console.log(
      "npm audit found only the reviewed, inactive npm@11.21.3 bundled tar@7.5.22 and promzard@3.0.1 advisories",
    );
  } else {
    console.log("npm audit passed with no high-severity findings");
  }
}

module.exports = { checkAudit };
