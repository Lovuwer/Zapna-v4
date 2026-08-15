import { runProcess } from "./process.mjs";

export class AndroidGoldenDriver {
  constructor({ device, mode, secretStore }) {
    this.device = device;
    this.mode = mode;
    this.secretStore = secretStore;
  }

  async execute(app) {
    assertApp(app);
    const session = `phase1-${app.actor}`;
    await this.command(["open", app.package, "--platform", "android", "--device", this.device, "--session", session, "--relaunch"]);
    try {
      await this.command(["snapshot", "-i", "--session", session]);
      for (const step of app.steps) await this.step(session, step);
    } finally {
      await this.command(["close", "--session", session], [0, 1]);
    }
    return { actor: app.actor, package: app.package, outcome: app.expected_outcome };
  }

  async step(session, step) {
    if (step.action === "set_location") {
      const latitude = finiteCoordinate(step.latitude, -90, 90, "latitude");
      const longitude = finiteCoordinate(step.longitude, -180, 180, "longitude");
      await this.command([
        "settings", "location", "set", String(latitude), String(longitude),
        "--session", session,
      ]);
      return;
    }
    if (step.action === "grant_permission") {
      if (!["location", "notifications"].includes(step.permission)) {
        throw new Error("Android golden permission is not allowlisted");
      }
      await this.command([
        "settings", "permission", "grant", step.permission,
        "--session", session,
      ]);
      return;
    }
    if (step.action === "press") {
      await this.command(["press", selector(step.selector), "--settle", "--session", session]);
      return;
    }
    if (step.action === "press_if_present") {
      const target = selector(step.selector);
      const wait = await this.command([
        "wait", target, String(step.timeout_ms ?? 3_000), "--session", session,
      ], [0, 1]);
      if (wait.exitCode === 0) {
        await this.command(["press", target, "--settle", "--session", session]);
      }
      return;
    }
    if (step.action === "scroll") {
      if (!["up", "down", "top", "bottom"].includes(step.direction)) {
        throw new Error("Android golden scroll direction is invalid");
      }
      const args = ["scroll", step.direction];
      if (step.amount !== undefined) {
        if (
          typeof step.amount !== "number"
          || !Number.isFinite(step.amount)
          || step.amount <= 0
          || step.amount > 1
        ) {
          throw new Error("Android golden scroll amount is invalid");
        }
        args.push(String(step.amount));
      }
      args.push("--session", session);
      await this.command(args);
      return;
    }
    if (step.action === "fill") {
      let value = step.value;
      if (step.secret) {
        if (this.mode !== "demo") throw new Error("production secrets are never passed to agent-device");
        value = await this.secretStore.read(step.secret);
      } else if (step.secret_path) {
        if (this.mode !== "demo") throw new Error("production secrets are never passed to agent-device");
        value = await this.secretStore.readPath(step.secret_path);
      }
      await this.command(["fill", selector(step.selector), String(value), "--settle", "--session", session]);
      return;
    }
    if (step.action === "wait") {
      const timeout = String(step.timeout_ms ?? 10_000);
      if (step.text) await this.command(["wait", "text", step.text, timeout, "--session", session]);
      else await this.command(["wait", selector(step.selector), timeout, "--session", session]);
      return;
    }
    throw new Error(`unsupported Android golden action: ${step.action}`);
  }

  async command(args, allowExitCodes = [0]) {
    return await runProcess("agent-device", args, { capture: true, allowExitCodes });
  }
}

function finiteCoordinate(value, minimum, maximum, label) {
  if (typeof value !== "number" || !Number.isFinite(value) || value < minimum || value > maximum) {
    throw new Error(`Android golden ${label} is invalid`);
  }
  return value;
}

function selector(value) {
  if (typeof value !== "string" || !/^(?:id|label|role)=["'][^"'\r\n]{1,120}["']$/.test(value)) {
    throw new Error("Android steps require a durable id/label/role selector");
  }
  return value;
}

function assertApp(app) {
  if (!/^(customer|picker|rider)$/.test(app?.actor ?? "")) throw new Error("invalid Android golden actor");
  if (!/^com\.zapna\.(?:customer|picker|rider)$/.test(app?.package ?? "")) {
    throw new Error("invalid Android package");
  }
  if (!Array.isArray(app.steps) || app.steps.length === 0) throw new Error("Android golden app requires steps");
  if (typeof app.expected_outcome !== "string" || app.expected_outcome.trim() === "") {
    throw new Error("Android golden app requires a named outcome");
  }
}
