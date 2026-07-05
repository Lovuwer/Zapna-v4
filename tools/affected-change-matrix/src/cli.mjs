#!/usr/bin/env node
import { detectAffectedChanges } from "./lib.mjs";

const paths = process.argv.slice(2).filter((arg) => !arg.startsWith("--"));
const result = detectAffectedChanges(paths.length > 0 ? paths : ["package.json"]);
console.log(JSON.stringify(result, null, 2));
