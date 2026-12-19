import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";
const [target, flag, ...rest] = process.argv.slice(2);
if (
  !["web", "web-admin", "all"].includes(target) ||
  rest.length ||
  (flag && flag !== "--install")
)
  throw Error("usage: build-frontend.mjs web|web-admin|all [--install]");
for (const name of target === "all" ? ["web", "web-admin"] : [target]) {
  const root = new URL("../" + name + "/", import.meta.url);
  for (const args of flag ? [["ci"], ["run", "build"]] : [["run", "build"]]) {
    const p = spawnSync("npm", args, {
      cwd: fileURLToPath(root),
      stdio: "inherit",
      shell: process.platform === "win32",
    });
    if (p.status !== 0) process.exit(p.status || 1);
  }
  if (
    !readFileSync(new URL("dist/index.html", root), "utf8").includes('id="app"')
  )
    throw Error("invalid " + name + " dist");
}
