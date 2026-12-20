#!/usr/bin/env bun
// --from-spec skips rebuilding openapi.json. Only changed files are written, so no-op rebuilds don't reload Vite.
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { createClient } from "@hey-api/openapi-ts";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const apiDir = join(root, "api");
const specPath = join(apiDir, "openapi.json");
const outDir = join(root, "frontend", "src", "api", "gen");

if (!process.argv.includes("--from-spec")) {
  execFileSync("go", ["run", "./cmd/api", "openapi", "-o", "openapi.json"], {
    cwd: apiDir,
    stdio: "inherit",
  });
}

const tmp = mkdtempSync(join(tmpdir(), "api-gen-"));
try {
  await createClient({
    // An object, not a path: a relative path string is read as a Hey API registry name.
    input: JSON.parse(readFileSync(specPath, "utf8")),
    output: { path: tmp },
    logs: { level: "silent" },
    plugins: [
      "@hey-api/client-fetch",
      "@hey-api/typescript",
      "@hey-api/sdk",
      "@tanstack/react-query",
    ],
  });

  const next = new Set(listFiles(tmp));
  let changed = 0;
  for (const file of next) {
    const content = readFileSync(join(tmp, file), "utf8");
    const dest = join(outDir, file);
    if (readOrEmpty(dest) === content) continue;
    mkdirSync(dirname(dest), { recursive: true });
    writeFileSync(dest, content);
    changed++;
  }
  for (const file of listFiles(outDir)) {
    if (!next.has(file)) {
      rmSync(join(outDir, file));
      changed++;
    }
  }

  console.log(
    `[gen] ${relative(root, specPath)} -> ${relative(root, outDir)}/` +
      (changed ? ` (${changed} file${changed === 1 ? "" : "s"} updated)` : " (unchanged)"),
  );
} finally {
  rmSync(tmp, { recursive: true, force: true });
}

function listFiles(dir) {
  try {
    return readdirSync(dir, { recursive: true, withFileTypes: true })
      .filter((e) => e.isFile())
      .map((e) => relative(dir, join(e.parentPath, e.name)));
  } catch {
    return [];
  }
}

function readOrEmpty(path) {
  try {
    return readFileSync(path, "utf8");
  } catch {
    return "";
  }
}
