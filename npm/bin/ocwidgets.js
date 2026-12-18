#!/usr/bin/env node
"use strict";
const path = require("path");
const { spawn } = require("child_process");

const bin = path.join(__dirname, process.platform === "win32" ? "ocwidgets.exe" : "ocwidgets");
const child = spawn(bin, process.argv.slice(2), { stdio: "inherit" });
child.on("error", (e) => {
  console.error(`ocwidgets: cannot run ${bin}: ${e.message}`);
  process.exit(1);
});
child.on("exit", (code, signal) => {
  if (signal) process.kill(process.pid, signal);
  else process.exit(code == null ? 1 : code);
});
