import type { ToolBar } from '../../api/envelope';
import type { Sla } from '../../api/serviceability';

export type ToolBarCardinality =
  | 'absent'
  | 'single'
  | 'ambiguous'
  | 'malformed';

export interface ResolvedToolBarSla {
  cardinality: ToolBarCardinality;
  sla: Sla | null;
}

/**
 * Resolves the one Home ToolBar without inventing repeated-card precedence.
 *
 * The value and unit are already server display strings. They are concatenated verbatim:
 * spacing belongs in those strings, so the client never parses, trims, pluralises, or
 * converts an ETA.
 */
export function resolveToolBarSla(
  toolBars: readonly ToolBar[],
  occurrenceCount: number = toolBars.length
): ResolvedToolBarSla {
  if (occurrenceCount === 0 && toolBars.length === 0) {
    return { cardinality: 'absent', sla: null };
  }

  if (
    !Number.isInteger(occurrenceCount) ||
    occurrenceCount < 0 ||
    occurrenceCount !== toolBars.length
  ) {
    return { cardinality: 'malformed', sla: null };
  }

  if (toolBars.length !== 1) {
    return { cardinality: 'ambiguous', sla: null };
  }

  const value = toolBars[0].value.sla;
  if (!value) return { cardinality: 'single', sla: null };

  const text = `${value.value_ ?? ''}${value.unit ?? ''}`;
  return {
    cardinality: 'single',
    sla: text ? { text } : null,
  };
}

/**
 * Unscoped/legacy pages may omit ToolBar and keep the session-authored SLA. Once a
 * ToolBar occurrence exists, its result owns the masthead; malformed or repeated values
 * therefore hide the ETA instead of falling back to unrelated state.
 */
export function applyToolBarSla(
  base: Sla | null,
  toolBars: readonly ToolBar[],
  occurrenceCount: number = toolBars.length
): Sla | null {
  const resolved = resolveToolBarSla(toolBars, occurrenceCount);
  return resolved.cardinality === 'absent' ? base : resolved.sla;
}
