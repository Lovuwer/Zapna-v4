import { describe, expect, test } from 'bun:test';
import { TYPE_URLS, type ToolBar } from '../../../api/envelope';
import {
  applyToolBarSla,
  resolveToolBarSla,
} from '../homeMastheadController';

const toolBar = (
  value_: string | undefined,
  unit: string | undefined
): ToolBar => ({
  type_url: TYPE_URLS.toolBar,
  value: { sla: { value_, unit } },
});

describe('Home ToolBar masthead controller', () => {
  test('an absent ToolBar preserves the session-authored SLA', () => {
    const base = { text: 'Session SLA' };
    expect(resolveToolBarSla([])).toEqual({
      cardinality: 'absent',
      sla: null,
    });
    expect(applyToolBarSla(base, [])).toBe(base);
  });

  test('concatenates value and unit verbatim without parsing or inserting copy', () => {
    expect(resolveToolBarSla([toolBar('10–15', ' mins')])).toEqual({
      cardinality: 'single',
      sla: { text: '10–15 mins' },
    });
    expect(resolveToolBarSla([toolBar(' 10', 'mins ')])).toEqual({
      cardinality: 'single',
      sla: { text: ' 10mins ' },
    });
  });

  test('a present ToolBar with no SLA owns the address-only state', () => {
    const withoutSla: ToolBar = {
      type_url: TYPE_URLS.toolBar,
      value: { sla: null },
    };
    expect(applyToolBarSla({ text: 'Do not retain' }, [withoutSla])).toBeNull();
  });

  test('malformed and repeated occurrences hide ETA instead of choosing precedence', () => {
    expect(resolveToolBarSla([], 1)).toEqual({
      cardinality: 'malformed',
      sla: null,
    });
    expect(
      applyToolBarSla(
        { text: 'Do not retain' },
        [toolBar('first', ''), toolBar('second', '')]
      )
    ).toBeNull();
  });

  test('blank server strings do not create an empty masthead line', () => {
    expect(resolveToolBarSla([toolBar('', '')])).toEqual({
      cardinality: 'single',
      sla: null,
    });
  });
});
