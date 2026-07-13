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
};

export function operatorReport(command: string, phases: OperatorPhase[]): OperatorReport {
  const bounded = phases.slice(0, 16).map((phase) => ({
    phase_id: boundedIdentifier(phase.phase_id),
    ok: phase.ok === true,
    exit_code: Number.isSafeInteger(phase.exit_code) ? phase.exit_code : 1,
  }));
  return {
    schema_version: "v2-029.operator.v1",
    command: boundedIdentifier(command),
    ok: bounded.length > 0 && bounded.every((phase) => phase.ok),
    failed_phase_ids: bounded.filter((phase) => !phase.ok).map((phase) => phase.phase_id),
    phases: bounded,
  };
}

function boundedIdentifier(value: string): string {
  return /^[a-z0-9][a-z0-9._-]{0,63}$/.test(value) ? value : "invalid";
}
