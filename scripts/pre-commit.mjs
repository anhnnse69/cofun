import { execFileSync, spawnSync } from "node:child_process";

const PRETTIER_EXTENSIONS = new Set([
  ".ts",
  ".tsx",
  ".js",
  ".jsx",
  ".mjs",
  ".cjs",
  ".json",
  ".css",
  ".html",
  ".md",
  ".yml",
  ".yaml",
]);

function git(args) {
  return execFileSync("git", args, { encoding: "utf8" }).trim();
}

function stagedFiles() {
  const output = git(["diff", "--cached", "--name-only", "--diff-filter=ACM", "-z"]);
  return output ? output.split("\0").filter(Boolean) : [];
}

function ext(name) {
  const i = name.lastIndexOf(".");
  return i === -1 ? "" : name.slice(i).toLowerCase();
}

function isGoFile(file) {
  return file.endsWith(".go") && file.replace(/\\/g, "/").startsWith("apps/api/");
}

function run(command, args) {
  const result = spawnSync(command, args, {
    stdio: "inherit",
    shell: process.platform === "win32",
  });
  if (result.error) {
    console.error(`pre-commit: failed to run ${command}: ${result.error.message}`);
    process.exit(1);
  }
  return result.status === 0;
}

function fail(message) {
  console.error(`\n[pre-commit] ${message}`);
  process.exit(1);
}

const files = stagedFiles();
const prettierFiles = files.filter((file) => PRETTIER_EXTENSIONS.has(ext(file)));
const goFiles = files.filter(isGoFile);

if (prettierFiles.length === 0 && goFiles.length === 0) {
  process.exit(0);
}

if (prettierFiles.length > 0) {
  const ok = run("pnpm", ["exec", "prettier", "--check", ...prettierFiles]);
  if (!ok) {
    fail(
      [
        "Prettier check failed for staged files.",
        "Fix with:",
        `  pnpm exec prettier --write ${prettierFiles.join(" ")}`,
        "Then re-stage the files and commit again.",
      ].join("\n"),
    );
  }
}

if (goFiles.length > 0) {
  const result = spawnSync("gofmt", ["-l", ...goFiles], {
    encoding: "utf8",
    shell: process.platform === "win32",
  });
  if (result.error) {
    console.error(`pre-commit: failed to run gofmt: ${result.error.message}`);
    process.exit(1);
  }
  const output = `${result.stdout || ""}${result.stderr || ""}`.trim();
  if (result.status !== 0) {
    console.error(output);
    fail("gofmt failed. Fix the Go formatting error above, then retry.");
  }
  if (output) {
    console.error("Unformatted Go files:\n" + output);
    fail(
      [
        "gofmt check failed for staged Go files.",
        "Fix with:",
        `  gofmt -w ${output.split(/\r?\n/).join(" ")}`,
        "Then re-stage the files and commit again.",
      ].join("\n"),
    );
  }
}

console.log("[pre-commit] format check passed.");
