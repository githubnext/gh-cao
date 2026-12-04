import fs from "node:fs";
import { createRequire } from "node:module";
import * as core from "@actions/core";
import { context, getOctokit as createOctokit } from "@actions/github";
import * as exec from "@actions/exec";
import * as io from "@actions/io";
const require = createRequire(import.meta.url);
const getOctokit = (token, options = {}) => createOctokit(token, { ...options, baseUrl: process.env.SIMULATOR_GITHUB_API_URL });
const github = getOctokit(process.env.GITHUB_TOKEN);
const script = fs.readFileSync(process.argv[2], "utf8");
const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor;

await new AsyncFunction("require", "core", "github", "context", "exec", "io", "getOctokit", script)(
  require, core, github, context, exec, io, getOctokit,
).catch(error => {
  core.setFailed(error.stack || error.message);
});
