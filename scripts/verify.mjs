import { spawnSync } from "node:child_process";

const root = process.cwd();
const apiDir = `${root}/apps/api`;
const results = [];

function run(label, command, args, cwd, options = {}) {
  const result = spawnSync(command, args, { cwd, shell: true, encoding: "utf8" });
  const output = `${result.stdout || ""}${result.stderr || ""}`.trim();
  const ok = result.status === 0;
  results.push({ label, ok, output });
  console.log(`${ok ? "[PASS]" : "[FAIL]"} ${label}`);
  if (output && (!ok || options.showOutput)) {
    console.log(output);
  }
  return { ok, output };
}

run("eslint", "pnpm", ["exec", "eslint", "."], root);
run("prettier --check", "pnpm", ["exec", "prettier", "--check", "."], root);
run("typecheck (workspace)", "pnpm", ["-r", "--if-present", "typecheck"], root);
run("unit tests (workspace)", "pnpm", ["-r", "--if-present", "test"], root);
run("build (workspace)", "pnpm", ["-r", "--if-present", "build"], root);

const gofmt = run("gofmt -l (apps/api)", "gofmt", ["-l", "."], apiDir, {
  showOutput: true,
});
if (gofmt.ok && gofmt.output.length > 0) {
  results[results.length - 1].ok = false;
  console.log("[FAIL] gofmt -l (apps/api): unformatted files listed above");
}

run("go vet ./...", "go", ["vet", "./..."], apiDir);
run("go test ./...", "go", ["test", "./..."], apiDir);

const golangci = spawnSync("where", ["golangci-lint"], {
  cwd: root,
  shell: true,
  encoding: "utf8",
});
if (golangci.status === 0) {
  run("golangci-lint run", "golangci-lint", ["run", "./..."], apiDir);
} else {
  console.log("[SKIP] golangci-lint run (binary not found)");
  console.log(
    "       Optional install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest",
  );
}

run(
  "docker compose config",
  "docker",
  ["compose", "-f", "deploy/docker-compose.dev.yml", "config", "--quiet"],
  root,
);

const failed = results.filter((item) => !item.ok);
if (failed.length > 0) {
  console.error(`\nVerify failed: ${failed.map((item) => item.label).join(", ")}`);
  process.exit(1);
}

console.log("\nVerify OK");
