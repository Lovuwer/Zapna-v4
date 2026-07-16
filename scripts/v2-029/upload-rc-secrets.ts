import { closeSync, fsyncSync, linkSync, lstatSync, openSync, readFileSync, readSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { isAbsolute, posix, relative, resolve, win32 } from "node:path";
import process from "node:process";

const maximumAttendedInputBytes = 64 * 1024;
const secretGrammar = /^[A-Za-z0-9._+\/=:-]{16,4096}$/;

export type AttendedOpenBaoInput = {
  unseal_shares: string[];
  initial_root_token: string;
};

export function parseAttendedOpenBaoInput(source: string): AttendedOpenBaoInput {
  if (Buffer.byteLength(source, "utf8") > maximumAttendedInputBytes) throw new Error("attended input is too large");
  let value: unknown;
  try {
    value = JSON.parse(source);
  } catch {
    throw new Error("attended input is invalid");
  }
  if (!isObject(value) || !Array.isArray(value.unseal_shares) || value.unseal_shares.length < 1 || value.unseal_shares.length > 10) {
    throw new Error("attended input is invalid");
  }
  const keys = Object.keys(value).sort();
  if (JSON.stringify(keys) !== JSON.stringify(["initial_root_token", "unseal_shares"])) throw new Error("attended input is invalid");
  const shares = value.unseal_shares;
  if (!shares.every((share): share is string => typeof share === "string" && secretGrammar.test(share))) throw new Error("attended input is invalid");
  if (typeof value.initial_root_token !== "string" || !secretGrammar.test(value.initial_root_token)) throw new Error("attended input is invalid");
  return { unseal_shares: [...shares], initial_root_token: value.initial_root_token };
}

export function readAttendedOpenBaoInput(): AttendedOpenBaoInput {
  return parseAttendedOpenBaoInput(readBoundedAttendedInput());
}

export function readBoundedAttendedInput(read: typeof readSync = readSync): string {
  const buffer = Buffer.allocUnsafe(maximumAttendedInputBytes + 1);
  let offset = 0;
  while (offset < buffer.length) {
    const count = read(0, buffer, offset, buffer.length - offset, null);
    if (count === 0) break;
    offset += count;
  }
  if (offset > maximumAttendedInputBytes) throw new Error("attended input is too large");
  return buffer.toString("utf8", 0, offset);
}

export function readOpenBaoRuntimeToken(path: string): string {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 16 || stat.size > 4098) throw new Error("runtime token input is invalid");
  const source = readFileSync(path, "utf8");
  const token = source.endsWith("\r\n") ? source.slice(0, -2) : source.endsWith("\n") ? source.slice(0, -1) : source;
  if (!secretGrammar.test(token) || source !== token && source !== `${token}\n` && source !== `${token}\r\n`) throw new Error("runtime token input is invalid");
  return token;
}

export function validateDeploymentSecretPath(path: string, repoRoot: string): string {
  if (!isAbsolute(path)) throw new Error("deployment secret path must be absolute");
  const target = resolve(path);
  const root = resolve(repoRoot);
  const fromRoot = relative(root, target);
  if (fromRoot === "" || (!fromRoot.startsWith("..") && !isAbsolute(fromRoot))) throw new Error("deployment secret path must be outside checkout");
  return target;
}

type SecretPersistenceDependencies = {
  platform: NodeJS.Platform;
  realpath(path: string): string;
  open(path: string, flags: string, mode?: number): number;
  writeFile(descriptor: number, value: string): void;
  fsync(descriptor: number): void;
  close(descriptor: number): void;
  link(source: string, target: string): void;
  remove(path: string, options?: { force?: boolean }): void;
};

const defaultSecretPersistenceDependencies: SecretPersistenceDependencies = {
  platform: process.platform,
  realpath: realpathSync,
  open: openSync,
  writeFile: (descriptor, value) => writeFileSync(descriptor, value, { encoding: "utf8" }),
  fsync: fsyncSync,
  close: closeSync,
  link: linkSync,
  remove: rmSync,
};

export function writeSecretAtomic(path: string, value: string, dependencies: SecretPersistenceDependencies = defaultSecretPersistenceDependencies): void {
  const paths = dependencies.platform === "win32" ? win32 : posix;
  const resolvedPath = paths.resolve(path);
  const directory = paths.dirname(resolvedPath);
  const canonicalDirectory = dependencies.realpath(directory);
  const canonicalPath = paths.join(canonicalDirectory, paths.basename(resolvedPath));
  if (canonicalPath !== resolvedPath) throw new Error("secret persistence path is not canonical");
  const temporaryPath = `${canonicalPath}.tmp-${process.pid}`;
  let descriptor: number | undefined;
  let targetLinked = false;
  try {
    descriptor = dependencies.open(temporaryPath, "wx", 0o600);
    dependencies.writeFile(descriptor, value);
    dependencies.fsync(descriptor);
    dependencies.close(descriptor);
    descriptor = undefined;
    dependencies.link(temporaryPath, canonicalPath);
    targetLinked = true;
    fsyncSecretDirectory(directory, dependencies);
    dependencies.remove(temporaryPath);
    fsyncSecretDirectory(directory, dependencies);
  } catch (error) {
    if (descriptor !== undefined) safeFilesystemAction(() => dependencies.close(descriptor!));
    safeFilesystemAction(() => dependencies.remove(temporaryPath, { force: true }));
    if (targetLinked) safeFilesystemAction(() => dependencies.remove(canonicalPath, { force: true }));
    safeFilesystemAction(() => fsyncSecretDirectory(directory, dependencies));
    throw error;
  }
}

export function removeSecret(path: string): void {
  rmSync(path, { force: true });
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function fsyncSecretDirectory(directory: string, dependencies: SecretPersistenceDependencies): void {
  if (dependencies.platform === "win32") return;
  let descriptor: number | undefined;
  try {
    descriptor = dependencies.open(directory, "r");
    dependencies.fsync(descriptor);
  } catch (error) {
    if (!isUnsupportedDirectorySync(error)) throw error;
  } finally {
    if (descriptor !== undefined) dependencies.close(descriptor);
  }
}

function isUnsupportedDirectorySync(error: unknown): boolean {
  if (typeof error !== "object" || error === null || !("code" in error)) return false;
  return ["EINVAL", "ENOTSUP", "EISDIR", "EBADF"].includes(String((error as { code?: unknown }).code));
}

function safeFilesystemAction(action: () => void): void {
  try {
    action();
  } catch {
    // Preserve the original persistence failure while exhausting cleanup.
  }
}
