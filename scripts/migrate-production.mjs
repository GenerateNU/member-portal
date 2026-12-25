#!/usr/bin/env bun
import { execFileSync } from "node:child_process";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const productionDatabaseURL = process.env.PRODUCTION_DATABASE_URL;
if (!productionDatabaseURL) {
  console.error("[migrate] PRODUCTION_DATABASE_URL is not set: add it to .env or the environment");
  process.exit(1);
}

execFileSync("go", ["run", "./cmd/api", "migrate"], {
  cwd: join(dirname(fileURLToPath(import.meta.url)), "..", "api"),
  stdio: "inherit",
  env: { ...process.env, DATABASE_URL: productionDatabaseURL },
});
