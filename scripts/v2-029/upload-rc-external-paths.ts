import { lstatSync, readdirSync, realpathSync } from "node:fs";
import { basename, dirname, isAbsolute, join, relative, resolve } from "node:path";
import process from "node:process";

export type ExternalRootOptions = {
  mustExist: boolean;
  requireEmpty?: boolean;
};

export function canonicalExternalRoot(path: string, repoRoot: string, options: ExternalRootOptions): string {
  if (!isAbsolute(path)) throw new Error("external root must be absolute");
  const checkout = realpathSync(repoRoot);
  const lexical = resolve(path);
  let canonical: string;
  try {
    const stat = lstatSync(lexical);
    if (stat.isSymbolicLink() || !stat.isDirectory()) throw new Error("external root is invalid");
    canonical = realpathSync(lexical);
    if (!samePath(lexical, canonical)) throw new Error("external root symlink aliases are forbidden");
    if (options.requireEmpty && readdirSync(canonical).length !== 0) throw new Error("external root must be empty");
  } catch (error) {
    if (!isMissing(error) || options.mustExist) throw error;
    const parent = resolve(lexical, "..");
    const parentStat = lstatSync(parent);
    const canonicalParent = realpathSync(parent);
    if (parentStat.isSymbolicLink() || !parentStat.isDirectory() || !samePath(parent, canonicalParent)) {
      throw new Error("external root parent is invalid");
    }
    canonical = resolve(canonicalParent, lexical.slice(parent.length + 1));
  }
  if (isWithin(checkout, canonical)) throw new Error("external root must be outside checkout");
  return canonical;
}

export function requireDistinctNonAncestorRoots(first: string, second: string): void {
  if (samePath(first, second) || isWithin(first, second) || isWithin(second, first)) {
    throw new Error("external roots must be distinct non-ancestors");
  }
}

export function canonicalExternalReportPath(path: string, repoRoot: string): { path: string; root: string } {
  if (!isAbsolute(path)) throw new Error("external report path must be absolute");
  const filename = basename(path);
  if (!/^[a-z0-9][a-z0-9._-]{0,127}\.json$/.test(filename)) throw new Error("external report filename is invalid");
  const root = canonicalExternalRoot(dirname(path), repoRoot, { mustExist: true });
  const canonical = join(root, filename);
  try {
    lstatSync(canonical);
    throw new Error("external report already exists");
  } catch (error) {
    if (!isMissing(error)) throw error;
  }
  return { path: canonical, root };
}

function isWithin(root: string, target: string): boolean {
  const fromRoot = relative(root, target);
  return fromRoot === "" || (!fromRoot.startsWith("..") && !isAbsolute(fromRoot));
}

function samePath(left: string, right: string): boolean {
  if (process.platform === "win32") return left.toLowerCase() === right.toLowerCase();
  return left === right;
}

function isMissing(error: unknown): boolean {
  return typeof error === "object" && error !== null && "code" in error && (error as { code?: unknown }).code === "ENOENT";
}
