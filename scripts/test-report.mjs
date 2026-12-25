import { appendFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import path from "node:path";

const root = process.cwd();
const apiDir = path.join(root, "apps", "api");
const outDir = path.join(root, "coverage", "api");
const covOut = path.join(outDir, "coverage.out");
const covHtml = path.join(outDir, "coverage.html");
const eventsPath = path.join(outDir, "test-events.jsonl");
const junitPath = path.join(outDir, "junit.xml");
const historyPath = path.join(outDir, "history.json");
const summaryHtml = path.join(outDir, "index.html");
const shouldOpen = process.argv.includes("--open");

const DEFAULT_TEST_DB_URL = "postgres://cofun:change-me@127.0.0.1:5433/cofun_test";
const DEFAULT_TEST_REDIS_URL = "redis://127.0.0.1:6380/0";

mkdirSync(outDir, { recursive: true });

function loadLocalTestEnv() {
  const envPath = path.join(root, "deploy", ".env");
  const vars = {};
  if (existsSync(envPath)) {
    for (const line of readFileSync(envPath, "utf8").split(/\r?\n/)) {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) continue;
      const eq = trimmed.indexOf("=");
      if (eq <= 0) continue;
      vars[trimmed.slice(0, eq).trim()] = trimmed.slice(eq + 1).trim();
    }
  }
  const toLocalIPv4 = (url) =>
    url.replace("://localhost:", "://127.0.0.1:").replace("@localhost:", "@127.0.0.1:");
  return {
    TEST_DATABASE_URL: toLocalIPv4(vars.TEST_DATABASE_URL || DEFAULT_TEST_DB_URL),
    TEST_REDIS_URL: toLocalIPv4(vars.TEST_REDIS_URL || DEFAULT_TEST_REDIS_URL),
  };
}

function readGitMeta() {
  const branch =
    spawnSync("git", ["rev-parse", "--abbrev-ref", "HEAD"], {
      cwd: root,
      encoding: "utf8",
    }).stdout?.trim() || "unknown";
  const commit =
    spawnSync("git", ["rev-parse", "--short", "HEAD"], {
      cwd: root,
      encoding: "utf8",
    }).stdout?.trim() || "unknown";
  return { branch, commit };
}

const testEnv = { ...loadLocalTestEnv(), ...process.env };

const testRun = spawnSync(
  "go",
  [
    "test",
    "-count=1",
    "-json",
    "-covermode=atomic",
    "-coverpkg=./internal/...",
    `-coverprofile=${covOut}`,
    "./...",
  ],
  { cwd: apiDir, env: testEnv, encoding: "utf8", shell: true },
);

const rawEvents = testRun.stdout || "";
writeFileSync(eventsPath, rawEvents, "utf8");

if (testRun.stderr) {
  process.stderr.write(testRun.stderr);
}

let funcStdout = "";
if (existsSync(covOut)) {
  const covHtmlRun = spawnSync("go", ["tool", "cover", `-html=${covOut}`, `-o=${covHtml}`], {
    cwd: apiDir,
    encoding: "utf8",
    shell: true,
  });
  if (covHtmlRun.status !== 0 && covHtmlRun.stderr) {
    console.error(covHtmlRun.stderr);
  }

  const covFuncRun = spawnSync("go", ["tool", "cover", `-func=${covOut}`], {
    cwd: apiDir,
    encoding: "utf8",
    shell: true,
  });
  if (covFuncRun.status === 0) {
    funcStdout = covFuncRun.stdout || "";
  } else if (covFuncRun.stderr) {
    console.error(covFuncRun.stderr);
  }
}

function parseTestEvents(jsonl) {
  const tests = [];
  const outputs = new Map();
  const packages = new Map();

  for (const line of jsonl.split(/\r?\n/)) {
    if (!line.trim()) continue;
    let ev;
    try {
      ev = JSON.parse(line);
    } catch {
      continue;
    }
    if (!ev.Package) continue;

    if (!packages.has(ev.Package)) {
      packages.set(ev.Package, {
        pkg: ev.Package,
        status: "unknown",
        elapsed: 0,
        passed: 0,
        failed: 0,
        skipped: 0,
        tests: [],
      });
    }
    const pkgEntry = packages.get(ev.Package);

    if (ev.Test) {
      const key = `${ev.Package}::${ev.Test}`;
      if (ev.Action === "output" && ev.Output) {
        const prev = outputs.get(key) || [];
        prev.push(ev.Output);
        outputs.set(key, prev);
      } else if (ev.Action === "pass" || ev.Action === "fail" || ev.Action === "skip") {
        const log = (outputs.get(key) || []).join("").trim();
        const record = {
          pkg: ev.Package,
          name: ev.Test,
          status: ev.Action,
          elapsed: ev.Elapsed ?? 0,
          output: log,
        };
        tests.push(record);
        pkgEntry.tests.push(record);
        if (ev.Action === "pass") pkgEntry.passed += 1;
        if (ev.Action === "fail") pkgEntry.failed += 1;
        if (ev.Action === "skip") pkgEntry.skipped += 1;
      }
    } else if (ev.Action === "pass" || ev.Action === "fail" || ev.Action === "skip") {
      pkgEntry.status = ev.Action;
      pkgEntry.elapsed = ev.Elapsed ?? 0;
    }
  }
  return { tests, packages: [...packages.values()] };
}

function parseCoverageFuncs(raw) {
  const rows = [];
  let total = "0.0%";
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const parts = trimmed.split(/\s+/);
    if (parts.length < 3) continue;
    const pct = parts[parts.length - 1];
    const fn = parts[parts.length - 2];
    const loc = parts.slice(0, parts.length - 2).join(" ");
    if (loc === "total:") {
      total = pct;
      continue;
    }
    rows.push({ loc, fn, pct, num: parseFloat(pct) || 0 });
  }
  return { total, totalNum: parseFloat(total) || 0, rows };
}

function esc(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function escXml(value) {
  return esc(value).replaceAll("'", "&apos;");
}

function buildJUnitXML(packages, totalTests, totalFailures, totalSkipped, totalTime) {
  const suites = packages
    .filter((p) => p.tests.length > 0)
    .map((p) => {
      const cases = p.tests
        .map((t) => {
          const attrs = `classname="${escXml(p.pkg)}" name="${escXml(t.name)}" time="${t.elapsed.toFixed(4)}"`;
          if (t.status === "fail") {
            const firstLine = (
              t.output.split(/\r?\n/).find((l) => l.trim() && !l.startsWith("=== RUN")) ||
              "Test failed"
            ).trim();
            return `    <testcase ${attrs}>\n      <failure message="${escXml(firstLine)}">${escXml(t.output)}</failure>\n    </testcase>`;
          }
          if (t.status === "skip") {
            return `    <testcase ${attrs}>\n      <skipped message="${escXml(t.output || "skipped")}"/>\n    </testcase>`;
          }
          return `    <testcase ${attrs}/>`;
        })
        .join("\n");
      return `  <testsuite name="${escXml(p.pkg)}" tests="${p.tests.length}" failures="${p.failed}" skipped="${p.skipped}" time="${p.elapsed.toFixed(4)}">\n${cases}\n  </testsuite>`;
    })
    .join("\n");

  return `<?xml version="1.0" encoding="UTF-8"?>\n<testsuites name="cofun-api" tests="${totalTests}" failures="${totalFailures}" skipped="${totalSkipped}" time="${totalTime}">\n${suites}\n</testsuites>\n`;
}

function updateHistory(entry) {
  let history = [];
  if (existsSync(historyPath)) {
    try {
      const parsed = JSON.parse(readFileSync(historyPath, "utf8"));
      if (Array.isArray(parsed)) history = parsed;
    } catch {
      history = [];
    }
  }
  const prev = history.length > 0 ? history[history.length - 1] : null;
  const delta = prev ? Number((entry.coveragePct - prev.coveragePct).toFixed(1)) : 0;
  const enriched = { ...entry, delta };
  history.push(enriched);
  const trimmed = history.slice(-30);
  writeFileSync(historyPath, JSON.stringify(trimmed, null, 2), "utf8");
  return { history: trimmed, delta, hasPrev: Boolean(prev) };
}

const { tests, packages } = parseTestEvents(rawEvents);
const { total, totalNum, rows: funcRows } = parseCoverageFuncs(funcStdout);

const passCount = tests.filter((t) => t.status === "pass").length;
const failCount = tests.filter((t) => t.status === "fail").length;
const skipCount = tests.filter((t) => t.status === "skip").length;
const failedTests = tests.filter((t) => t.status === "fail");
const totalDuration = packages.reduce((acc, p) => acc + p.elapsed, 0).toFixed(2);
const generatedAt = new Date().toISOString();
const gitMeta = readGitMeta();

const junitXml = buildJUnitXML(packages, tests.length, failCount, skipCount, totalDuration);
writeFileSync(junitPath, junitXml, "utf8");

const { history, delta, hasPrev } = updateHistory({
  timestamp: generatedAt,
  branch: gitMeta.branch,
  commit: gitMeta.commit,
  passed: passCount,
  failed: failCount,
  skipped: skipCount,
  coveragePct: totalNum,
  durationSec: Number(totalDuration),
});

const deltaText = !hasPrev
  ? "baseline"
  : delta > 0
    ? `+${delta.toFixed(1)}%`
    : `${delta.toFixed(1)}%`;
const deltaClass = delta > 0 ? "green" : delta < 0 ? "red" : "cyan";

const failedSection =
  failedTests.length === 0
    ? ""
    : `<div class="section fail-box">
      <h2>Failed Tests (${failedTests.length})</h2>
      ${failedTests
        .map(
          (t) => `<details open class="log-item">
        <summary><code>${esc(t.pkg)}</code> :: <strong>${esc(t.name)}</strong> (${t.elapsed.toFixed(2)}s)</summary>
        <pre>${esc(t.output || "No output captured")}</pre>
      </details>`,
        )
        .join("")}
    </div>`;

const html = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>CoFun API — Test &amp; Coverage Report</title>
  <style>
    :root { --bg:#0b1020; --panel:#131b31; --border:#263252; --text:#e6ecf8; --muted:#93a5c9; --green:#34d399; --red:#fb7185; --amber:#fbbf24; --cyan:#38bdf8; }
    * { box-sizing: border-box; }
    body { margin: 0; font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; background: var(--bg); color: var(--text); padding: 28px; }
    .wrap { max-width: 1180px; margin: 0 auto; }
    .top { display: flex; justify-content: space-between; align-items: center; gap: 16px; flex-wrap: wrap; margin-bottom: 22px; }
    h1 { margin: 0; font-size: 22px; }
    .sub { color: var(--muted); font-size: 13px; margin-top: 4px; }
    .actions { display: flex; gap: 10px; flex-wrap: wrap; }
    .btn { display: inline-block; background: linear-gradient(135deg, #0284c7, #4f46e5); color: #fff; text-decoration: none; padding: 9px 14px; border-radius: 8px; font-weight: 600; font-size: 13px; }
    .btn.secondary { background: #1c2744; border: 1px solid var(--border); }
    .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(175px, 1fr)); gap: 14px; margin-bottom: 22px; }
    .card { background: var(--panel); border: 1px solid var(--border); border-radius: 10px; padding: 14px 16px; }
    .card .k { font-size: 12px; color: var(--muted); }
    .card .v { font-size: 24px; font-weight: 700; margin-top: 6px; font-variant-numeric: tabular-nums; }
    .green { color: var(--green); } .red { color: var(--red); } .amber { color: var(--amber); } .cyan { color: var(--cyan); }
    .section { background: var(--panel); border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 20px; overflow-x: auto; }
    .section.fail-box { border-color: rgba(251,113,133,.5); }
    .section h2 { margin: 0 0 12px 0; font-size: 15px; color: var(--cyan); }
    .section.fail-box h2 { color: var(--red); }
    table { width: 100%; border-collapse: collapse; font-size: 13px; }
    th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--border); vertical-align: top; }
    th { color: var(--muted); font-weight: 600; font-size: 12px; }
    .badge { display: inline-block; padding: 2px 8px; border-radius: 99px; font-size: 11px; font-weight: 700; text-transform: uppercase; }
    .b-pass { background: rgba(52,211,153,.15); color: var(--green); }
    .b-fail { background: rgba(251,113,133,.15); color: var(--red); }
    .b-skip { background: rgba(251,191,36,.15); color: var(--amber); }
    .bar { width: 110px; height: 8px; background: #0b1020; border-radius: 99px; overflow: hidden; display: inline-block; vertical-align: middle; margin-right: 8px; }
    .bar > span { display: block; height: 100%; background: var(--green); }
    details.log-item { margin-bottom: 8px; }
    details summary { cursor: pointer; font-size: 12px; color: var(--muted); }
    pre { margin: 8px 0 0 0; padding: 10px; background: #090e1c; border: 1px solid var(--border); border-radius: 8px; font-size: 12px; color: #f8fafc; overflow-x: auto; white-space: pre-wrap; }
  </style>
</head>
<body>
  <div class="wrap">
    <div class="top">
      <div>
        <h1>CoFun Go API — Test &amp; Coverage Report</h1>
        <div class="sub">Generated at ${esc(generatedAt)} • ${esc(gitMeta.branch)}@${esc(gitMeta.commit)} • Scope: ./internal/... (excludes cmd/server)</div>
      </div>
      <div class="actions">
        <a class="btn secondary" href="./junit.xml" target="_blank">JUnit XML</a>
        <a class="btn" href="./coverage.html" target="_blank">Open Line-by-Line Source Coverage</a>
      </div>
    </div>

    <div class="cards">
      <div class="card"><div class="k">Tests Passed</div><div class="v green">${passCount}</div></div>
      <div class="card"><div class="k">Tests Failed</div><div class="v ${failCount ? "red" : ""}">${failCount}</div></div>
      <div class="card"><div class="k">Tests Skipped</div><div class="v amber">${skipCount}</div></div>
      <div class="card"><div class="k">Total Coverage</div><div class="v cyan">${esc(total)}</div></div>
      <div class="card"><div class="k">Coverage Delta</div><div class="v ${deltaClass}">${esc(deltaText)}</div></div>
      <div class="card"><div class="k">Total Duration</div><div class="v">${totalDuration}s</div></div>
    </div>

    ${failedSection}

    <div class="section">
      <h2>Packages (${packages.length})</h2>
      <table>
        <thead><tr><th>Package</th><th>Status</th><th>Pass</th><th>Fail</th><th>Skip</th><th>Elapsed</th></tr></thead>
        <tbody>
          ${packages
            .map(
              (p) =>
                `<tr><td><code>${esc(p.pkg)}</code></td><td><span class="badge b-${esc(p.status)}">${esc(p.status)}</span></td><td>${p.passed}</td><td>${p.failed}</td><td>${p.skipped}</td><td>${p.elapsed.toFixed(2)}s</td></tr>`,
            )
            .join("")}
        </tbody>
      </table>
    </div>

    <div class="section">
      <h2>Test Cases (${tests.length})</h2>
      <table>
        <thead><tr><th>Package</th><th>Test</th><th>Status</th><th>Elapsed</th></tr></thead>
        <tbody>
          ${tests
            .map((t) => {
              const details =
                t.status !== "pass" && t.output
                  ? `<details${t.status === "fail" ? " open" : ""}><summary>View output</summary><pre>${esc(t.output)}</pre></details>`
                  : "";
              return `<tr><td><code>${esc(t.pkg)}</code></td><td>${esc(t.name)}${details}</td><td><span class="badge b-${esc(t.status)}">${esc(t.status)}</span></td><td>${t.elapsed.toFixed(2)}s</td></tr>`;
            })
            .join("")}
        </tbody>
      </table>
    </div>

    <div class="section">
      <h2>Recent History (${history.length} runs)</h2>
      <table>
        <thead><tr><th>Time (UTC)</th><th>Branch@Commit</th><th>Pass / Fail / Skip</th><th>Coverage</th><th>Delta</th><th>Duration</th></tr></thead>
        <tbody>
          ${[...history]
            .reverse()
            .slice(0, 10)
            .map((h) => {
              const d = h.delta > 0 ? `+${h.delta.toFixed(1)}%` : `${h.delta.toFixed(1)}%`;
              return `<tr><td>${esc(h.timestamp)}</td><td><code>${esc(h.branch)}@${esc(h.commit)}</code></td><td>${h.passed} / ${h.failed} / ${h.skipped}</td><td><strong>${h.coveragePct.toFixed(1)}%</strong></td><td>${esc(d)}</td><td>${h.durationSec.toFixed(2)}s</td></tr>`;
            })
            .join("")}
        </tbody>
      </table>
    </div>

    <div class="section">
      <h2>Function Coverage (${funcRows.length})</h2>
      <table>
        <thead><tr><th>Location</th><th>Function</th><th>Coverage</th></tr></thead>
        <tbody>
          ${funcRows
            .map(
              (r) =>
                `<tr><td><code>${esc(r.loc)}</code></td><td><code>${esc(r.fn)}</code></td><td><span class="bar"><span style="width:${r.num}%"></span></span><strong>${esc(r.pct)}</strong></td></tr>`,
            )
            .join("")}
        </tbody>
      </table>
    </div>
  </div>
</body>
</html>`;

writeFileSync(summaryHtml, html, "utf8");

if (process.env.GITHUB_STEP_SUMMARY) {
  const md = [
    `## CoFun Go API — Test & Coverage Report`,
    ``,
    `| Metric | Value |`,
    `| :--- | :--- |`,
    `| **Passed** | ${passCount} |`,
    `| **Failed** | ${failCount} |`,
    `| **Skipped** | ${skipCount} |`,
    `| **Coverage (\`./internal/...\`)** | **${total}** (${deltaText}) |`,
    `| **Duration** | ${totalDuration}s |`,
    ``,
    ...(failedTests.length > 0
      ? [
          `### Failed Tests`,
          ...failedTests.map((t) => `- \`${t.pkg}\` :: **${t.name}**\n\`\`\`\n${t.output}\n\`\`\``),
        ]
      : []),
    ``,
  ].join("\n");
  appendFileSync(process.env.GITHUB_STEP_SUMMARY, md, "utf8");
}

console.log(`Test Report Dashboard : ${summaryHtml}`);
console.log(`JUnit XML (CI)        : ${junitPath}`);
console.log(`Source Coverage HTML  : ${covHtml}`);
console.log(`Coverage Profile      : ${covOut}`);
console.log(`History JSON          : ${historyPath}`);
console.log(`Raw JSON Events       : ${eventsPath}`);
console.log(
  `Summary: ${passCount} passed, ${failCount} failed, ${skipCount} skipped | Coverage: ${total} (${deltaText})`,
);

if (shouldOpen && process.platform === "win32") {
  spawnSync("cmd", ["/c", "start", "", summaryHtml], { stdio: "ignore" });
} else if (shouldOpen && process.platform === "darwin") {
  spawnSync("open", [summaryHtml], { stdio: "ignore" });
} else if (shouldOpen) {
  spawnSync("xdg-open", [summaryHtml], { stdio: "ignore" });
}

process.exit(testRun.status ?? 1);
