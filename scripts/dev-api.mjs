import { existsSync, readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import path from "node:path";

const root = process.cwd();
const envPath = path.join(root, "deploy", ".env");
const apiDir = path.join(root, "apps", "api");

if (!existsSync(envPath)) {
  console.error("Missing deploy/.env. Copy deploy/.env.example to deploy/.env first.");
  process.exit(1);
}

function parseDotEnv(raw) {
  const vars = {};
  for (const line of raw.split(/\r?\n/)) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#")) {
      continue;
    }
    const eqIndex = trimmed.indexOf("=");
    if (eqIndex <= 0) {
      continue;
    }
    const key = trimmed.slice(0, eqIndex).trim();
    let value = trimmed.slice(eqIndex + 1).trim();
    if (
      (value.startsWith('"') && value.endsWith('"')) ||
      (value.startsWith("'") && value.endsWith("'"))
    ) {
      value = value.slice(1, -1);
    }
    vars[key] = value;
  }
  return vars;
}

const fileEnv = parseDotEnv(readFileSync(envPath, "utf8"));
const childEnv = { ...process.env, ...fileEnv };

const result = spawnSync("go", ["run", "./cmd/server"], {
  cwd: apiDir,
  env: childEnv,
  stdio: "inherit",
  shell: true,
});

process.exit(result.status ?? 1);
