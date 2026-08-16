import { mkdir, readFile, rename, rm, writeFile, chmod } from "node:fs/promises";
import path from "node:path";

export class SecretStore {
  constructor(privateRoot) {
    this.root = path.join(privateRoot, "secrets");
  }

  async init() {
    await mkdir(this.root, { recursive: true, mode: 0o700 });
    await privateMode(this.root, 0o700);
  }

  async read(name) {
    assertName(name);
    return (await readFile(path.join(this.root, name), "utf8")).trim();
  }

  async readPath(file) {
    if (!path.isAbsolute(file)) throw new Error("secret input paths must be absolute");
    return (await readFile(file, "utf8")).trim();
  }

  async write(name, value) {
    assertName(name);
    const file = path.join(this.root, name);
    const temporary = `${file}.${process.pid}.tmp`;
    await writeFile(temporary, `${String(value).trim()}\n`, { mode: 0o600 });
    await privateMode(temporary, 0o600);
    await rename(temporary, file);
    await privateMode(file, 0o600);
    return file;
  }

  async writePath(file, value) {
    if (!path.isAbsolute(file)) throw new Error("secret output paths must be absolute");
    const temporary = `${file}.${process.pid}.tmp`;
    await writeFile(temporary, `${String(value).trim()}\n`, { mode: 0o600 });
    await privateMode(temporary, 0o600);
    await rename(temporary, file);
    await privateMode(file, 0o600);
    return file;
  }

  async has(name) {
    try {
      await this.read(name);
      return true;
    } catch (error) {
      if (error?.code === "ENOENT") return false;
      throw error;
    }
  }

  async remove(name) {
    assertName(name);
    await rm(path.join(this.root, name), { force: true });
  }
}

function assertName(name) {
  if (!/^[a-z0-9][a-z0-9_.-]{0,79}$/i.test(name)) throw new Error("invalid private secret name");
}

async function privateMode(file, mode) {
  try {
    await chmod(file, mode);
  } catch (error) {
    if (process.platform !== "win32") throw error;
  }
}
