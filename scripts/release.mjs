import { execFileSync } from "node:child_process";
import {
  mkdirSync,
  readFileSync,
  writeFileSync,
  copyFileSync,
  existsSync,
} from "node:fs";
import { fileURLToPath } from "node:url";
import { createHash } from "node:crypto";
process.chdir(fileURLToPath(new URL("..", import.meta.url)));
const [version = "dev", ...targets] = process.argv.slice(2);
if (!/^[a-zA-Z0-9][a-zA-Z0-9._-]*$/.test(version))
  throw Error("invalid version");
let commit = execFileSync("git", ["rev-parse", "--short", "HEAD"], {
  encoding: "utf8",
}).trim();
if (execFileSync("git", ["status", "--porcelain"], { encoding: "utf8" }).trim())
  commit += "-dirty";
for (const name of ["application", "application-dev", "application-pro"]) {
  const body = readFileSync("configs/" + name + ".yaml", "utf8");
  if (/(?:password|dsn|secret|token)\s*:/i.test(body))
    throw Error("Refusing to package credentials in " + name);
}
const built = new Date().toISOString();
const mod = "github.com/cng1985/posgo/internal/app";
execFileSync(
  process.execPath,
  ["scripts/build-frontend.mjs", "all", "--install"],
  { stdio: "inherit" },
);
for (const target of targets.length ? targets : ["linux/amd64"]) {
  if (!["linux/amd64", "linux/arm64", "windows/amd64"].includes(target))
    throw Error("unsupported target");
  const [os, arch] = target.split("/");
  const dir = "release/posgo-" + version + "-" + os + "-" + arch;
  if (existsSync(dir)) throw Error("release directory exists " + dir);
  mkdirSync(dir + "/configs", { recursive: true });
  const exe = "posgo" + (os === "windows" ? ".exe" : "");
  const flags = ["Version=" + version, "Commit=" + commit, "Built=" + built]
    .map((p) => "-X " + mod + "." + p)
    .join(" ");
  execFileSync(
    "go",
    [
      "build",
      "-trimpath",
      "-tags",
      "nomsgpack",
      "-ldflags",
      flags,
      "-o",
      dir + "/" + exe,
      "./cmd/server",
    ],
    {
      stdio: "inherit",
      env: { ...process.env, GOOS: os, GOARCH: arch, CGO_ENABLED: "0" },
    },
  );
  const files = [
    "configs/application.yaml",
    "configs/application-dev.yaml",
    "configs/application-pro.yaml",
    "README.md",
  ];
  if (os === "linux") files.push("posgo.sh", "install-linux.sh");

  for (const name of files)
    copyFileSync(
      name.endsWith(".sh") ? "scripts/" + name : name,
      dir + "/" + name,
    );
  writeFileSync(dir + "/ARCH", arch + "\n");
  writeFileSync(dir + "/VERSION", [version, commit, built].join(" ") + "\n");
  writeFileSync(
    dir + "/SHA256SUMS",
    [...files, exe, "ARCH", "VERSION"]
      .map(
        (name) =>
          createHash("sha256")
            .update(readFileSync(dir + "/" + name))
            .digest("hex") +
          "  " +
          name +
          "\n",
      )
      .join(""),
  );
  execFileSync("tar", ["-czf", dir + ".tar.gz", "-C", dir, "."], {
    stdio: "inherit",
  });
}
