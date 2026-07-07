#!/usr/bin/env node
import { collectWorkspaceProjects } from "./lib.mjs";

const projects = await collectWorkspaceProjects(process.cwd());
console.log(JSON.stringify(projects, null, 2));
