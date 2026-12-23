import { copyFileSync, existsSync } from "node:fs";

if (!existsSync(".env")) {
  copyFileSync(".env.example", ".env");
  console.log("[env] created .env from .env.example (TEST_MODE=true)");
}
