"use strict";
const https = require("https");
const fs = require("fs");
const path = require("path");
const crypto = require("crypto");
const zlib = require("zlib");
const { spawnSync } = require("child_process");

const VERSION = require("./package.json").version;
const REPO = "neonxp/ocwidgets";
const BASE = `https://gitrepo.ru/${REPO}/releases/download/v${VERSION}`;
const UA = "git/2.52.0";

function target() {
  const os = { linux: "linux", darwin: "darwin", win32: "windows" }[process.platform];
  const arch = { x64: "amd64", arm64: "arm64" }[process.arch];
  if (!os || !arch) throw new Error(`ocwidgets: unsupported platform ${process.platform}/${process.arch}`);
  return { os, arch, file: `ocwidgets_${VERSION}_${os}_${arch}.tar.gz`, bin: os === "windows" ? "ocwidgets.exe" : "ocwidgets" };
}

function get(url, headers = {}) {
  return new Promise((resolve, reject) => {
    https
      .get(url, { headers: { "User-Agent": UA, ...headers } }, (res) => {
        if (res.statusCode >= 301 && res.statusCode <= 308 && res.headers.location) return resolve(get(res.headers.location, headers));
        if (res.statusCode !== 200) return reject(new Error(`HTTP ${res.statusCode} for ${url}`));
        const chunks = [];
        res.on("data", (c) => chunks.push(c));
        res.on("end", () => resolve(Buffer.concat(chunks)));
        res.on("error", reject);
      })
      .on("error", reject);
  });
}

function getRaw(url) {
  return get(url, { Accept: "*/*" });
}

function untar(buf, name) {
  const gz = zlib.gunzipSync(buf);
  let off = 0;
  while (off + 512 <= gz.length) {
    const header = gz.subarray(off, off + 512);
    if (header.every((b) => b === 0)) break;
    const prefix = header.subarray(345, 500).toString("utf8").replace(/\0.*$/, "");
    const fname = (prefix ? prefix + "/" : "") + header.subarray(0, 100).toString("utf8").replace(/\0.*$/, "");
    const size = parseInt(header.subarray(124, 136).toString("utf8").replace(/\0.*$/, "").trim() || "0", 8);
    const type = String.fromCharCode(header[156]);
    const dataOff = off + 512;
    off = dataOff + Math.ceil(size / 512) * 512;
    if (fname === name && (type === "0" || type === "\0")) return gz.subarray(dataOff, dataOff + size);
  }
  throw new Error(`ocwidgets: ${name} not found in archive`);
}

async function main() {
  const t = target();
  const binDir = path.join(__dirname, "bin");
  const dest = path.join(binDir, t.bin);
  const [tarball, sums] = await Promise.all([getRaw(`${BASE}/${t.file}`), getRaw(`${BASE}/checksums.txt`)]);
  const want = sums
    .toString("utf8")
    .split("\n")
    .map((l) => l.trim().split(/\s+/))
    .find(([, f]) => f === t.file);
  const got = crypto.createHash("sha256").update(tarball).digest("hex");
  if (!want || want[0] !== got) throw new Error(`ocwidgets: checksum mismatch for ${t.file}`);
  fs.mkdirSync(binDir, { recursive: true });
  fs.writeFileSync(dest, untar(tarball, t.bin));
  fs.chmodSync(dest, 0o755);
  console.log(`ocwidgets: installed ${t.bin} v${VERSION} (${t.os}/${t.arch})`);
}

main().catch((e) => {
  console.error(String(e.message || e));
  process.exit(1);
});
