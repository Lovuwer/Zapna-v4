import { chmodSync, writeFileSync } from "node:fs";
import process from "node:process";

import { requireSyntheticInstanceID } from "./upload-rc-synthetic-contract.ts";

export type OperatorPhase = {
  phase_id: string;
  ok: boolean;
  exit_code: number;
};

export type OperatorReport = {
  schema_version: "v2-029.operator.v1";
  command: string;
  ok: boolean;
  failed_phase_ids: string[];
  phases: OperatorPhase[];
  synthetic_instance_id?: string;
};

type OperatorReportMetadata = {
  syntheticInstanceID?: string;
};

export function operatorReport(command: string, phases: OperatorPhase[], metadata: OperatorReportMetadata = {}): OperatorReport {
  const bounded = phases.slice(0, 32).map((phase) => ({
    phase_id: boundedIdentifier(phase.phase_id),
    ok: phase.ok === true,
    exit_code: Number.isSafeInteger(phase.exit_code) ? phase.exit_code : 1,
  }));
  const report: OperatorReport = {
    schema_version: "v2-029.operator.v1",
    command: boundedIdentifier(command),
    ok: bounded.length > 0 && bounded.every((phase) => phase.ok),
    failed_phase_ids: bounded.filter((phase) => !phase.ok).map((phase) => phase.phase_id),
    phases: bounded,
  };
  if (metadata.syntheticInstanceID !== undefined) {
    report.synthetic_instance_id = requireSyntheticInstanceID(metadata.syntheticInstanceID);
  }
  return report;
}

export function writeOperatorReportFile(path: string, report: OperatorReport): void {
  writeRefuseOverwriteJSONReport(path, report, 16 * 1024);
}

export function writeRefuseOverwriteJSONReport(path: string, report: unknown, maximumBytes: number): void {
  const serialized = `${JSON.stringify(report)}\n`;
  if (!Number.isSafeInteger(maximumBytes) || maximumBytes < 2 || Buffer.byteLength(serialized, "utf8") > maximumBytes) {
    throw new Error("operator report is too large");
  }
  writeFileSync(path, serialized, { encoding: "utf8", flag: "wx", mode: 0o600 });
  if (process.platform !== "win32") chmodSync(path, 0o600);
}

function boundedIdentifier(value: string): string {
  return /^[a-z0-9][a-z0-9._-]{0,63}$/.test(value) ? value : "invalid";
}
