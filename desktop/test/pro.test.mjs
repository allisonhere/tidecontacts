// Run with: node --test desktop/test
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

// Pro.js is a QML library; drop the pragma and load it as a plain script.
const source = readFileSync(new URL('../src/Pro.js', import.meta.url), 'utf8').replace(/^\.pragma library\s*$/m, '');
const Pro = new Function(`${source}; return { money, scalar, label, delta, rows, scalarList };`)();

test('amounts keep exact minor units and the currency exponent', () => {
  assert.equal(Pro.money(123456, 'USD'), 'USD 1,234.56');
  assert.equal(Pro.money('9007199254740993', 'USD'), 'USD 90,071,992,547,409.93');
  assert.equal(Pro.money(-5, 'USD'), 'USD \u22120.05');
  assert.equal(Pro.money(1800000, 'JPY'), 'JPY 1,800,000');
  assert.equal(Pro.money(12500500, 'KWD'), 'KWD 12,500.500');
  assert.equal(Pro.money(250, 'XYZ'), '250 XYZ minor units');
});

test('missing or inexact values are labelled, never guessed', () => {
  assert.equal(Pro.money(null, 'USD'), 'Not recorded');
  assert.equal(Pro.money(1.5, 'USD'), 'Exact amount unavailable');
  assert.equal(Pro.money(2 ** 60, 'USD'), 'Exact amount unavailable');
  assert.equal(Pro.scalar(null, 'next_action', ''), 'Not recorded');
  assert.equal(Pro.scalar('0001-01-01T00:00:00Z', 'last_won', ''), 'Not recorded');
  assert.equal(Pro.scalar(undefined, 'win_rate_bp', ''), 'Not available');
});

test('basis points, tenths and comparisons are not mixed up', () => {
  assert.equal(Pro.scalar(3333, 'win_rate_bp', ''), '33.33%');
  assert.equal(Pro.scalar(145, 'average_days_to_close_tenths', ''), '14.5');
  assert.equal(Pro.delta({ available: true, kind: 'points', delta: 310 }), '3.1 percentage points');
  assert.equal(Pro.delta({ available: true, kind: 'days', delta: -40 }), '-4 days');
  assert.equal(Pro.delta({ available: true, kind: 'percent', change_bp: 1240 }), '12.4%');
  assert.equal(Pro.delta({ available: false, reason: 'no booked value in one of the periods' }), 'no booked value in one of the periods');
});

test('lists show a title, the opening id only when allowed, and exact facts', () => {
  const data = [{ id: 'opp-1', title: 'Harbor workshop', currency: 'EUR', status: 'open', amount_minor: 1840000,
    pipeline: { name: 'Consulting' }, stage: { name: 'Proposal' } }];
  const open = Pro.rows('opportunities', data, true, false);
  assert.deepEqual(open[0], { kind: 'title', depth: 0, text: 'Harbor workshop', openId: 'opp-1' });
  assert.ok(open.some((r) => r.label === 'Estimated deal value' && r.value === 'EUR 18,400.00'));
  assert.equal(Pro.rows('opportunities', data, false, false)[0].openId, '');
  assert.equal(Pro.rows('opportunities', [], true, false).length, 0);
});

test('nested results inherit the nearest currency and never add currencies together', () => {
  const data = { currencies: [{ currency: 'EUR', active: { total_minor: 2674000, count: 2, opportunity_ids: ['8ba62b1b-fb33-4671-bd81-515a876b19ae', 'f358e7c5-ed23-4555-906f-d7b732fe9f26'] } },
                              { currency: 'GBP', active: { total_minor: 2310000, count: 2 } }],
                 open_pipeline_minor: { EUR: 100, GBP: 200 } };
  const flat = Pro.rows('renewals', data, false, false); // no curated layout: the generic renderer
  const values = flat.filter((r) => r.kind === 'fact').map((r) => `${r.label}=${r.value}`);
  assert.ok(values.includes('Total=EUR 26,740.00'));
  assert.ok(values.includes('Total=GBP 23,100.00'));
  assert.ok(values.includes('EUR=EUR 1.00') && values.includes('GBP=GBP 2.00'));
  assert.ok(values.includes('Opportunity ids=2 records'));
  assert.ok(flat.every((r) => !/NaN|undefined|\[object/.test(`${r.text ?? ''}${r.value ?? ''}`)));
});

const pulse = {
  period: { label: 'This month', from: '2026-11-01', to: '2026-11-26' }, compared_with: { from: '2026-10-01', to: '2026-10-26' },
  currencies: [{
    currency: 'EUR', active: { total_minor: 2674000, count: 2, unknown_value_count: 0 }, weighted_minor: 1681800, unknown_probability_count: 0,
    booked: { total_minor: 320000, count: 1, unknown_value_count: 0 }, lost: { total_minor: 970000, count: 2, unknown_value_count: 1 },
    win_rate_bp: 3333, average_deal_minor: 320000, average_cycle_days_tenths: 140,
    expected_next_30_days: { total_minor: 2674000, count: 2, unknown_value_count: 0 }, expected_overdue: { total_minor: 0, count: 0, unknown_value_count: 0 },
    booked_mrr_minor: 0, booked_arr_minor: 0, recurring_contracts: 0,
    changes: {
      active: { available: true, kind: 'percent', delta: 1704000, change_bp: 17567 },
      win_rate: { available: false, reason: 'no closed outcomes in one of the periods', kind: 'points' },
      cycle: { available: true, kind: 'days', delta: -40 }
    }
  }]
};

test('Pulse tiles keep exact values, separate currencies and only claim comparisons the service made', () => {
  const out = Pro.rows('pulse', pulse, false, false);
  assert.equal(out[0].kind, 'edition');
  assert.match(out[0].range, /2026-11-01 to 2026-11-26 · Previous: 2026-10-01 to 2026-10-26/);
  assert.deepEqual(out[1], { kind: 'currency', text: 'EUR' });
  const tiles = Object.fromEntries(out[2].items.map((t) => [t.label, t]));
  assert.equal(tiles['Active pipeline'].value, 'EUR 26,740.00');
  assert.match(tiles['Active pipeline'].sub, /2 deals · 0 without a known value\n\+175.67% vs previous period/);
  assert.match(tiles['Lost deal value in period'].sub, /2 deals · 1 without a known value/);
  assert.equal(tiles['Win rate'].value, '33.33%');
  assert.equal(tiles['Win rate'].sub, 'no closed outcomes in one of the periods');
  assert.equal(tiles['Average sales cycle'].value, '14 days');
  assert.equal(tiles['Average sales cycle'].sub, '-4 days vs previous period');
  assert.equal(tiles['Booked annual recurring rate'].value, 'EUR 0.00');
});

test('Pulse shows "Not available" for rates that were never computed', () => {
  const sparse = JSON.parse(JSON.stringify(pulse));
  Object.assign(sparse.currencies[0], { win_rate_bp: null, average_deal_minor: null, average_cycle_days_tenths: null, changes: {} });
  const tiles = Object.fromEntries(Pro.rows('pulse', sparse, false, false)[2].items.map((t) => [t.label, t.value]));
  assert.equal(tiles['Win rate'], 'Not available');
  assert.equal(tiles['Average booked deal'], 'Not recorded');
  assert.equal(tiles['Average sales cycle'], 'Not available');
});

test('Forecast builds per-currency sections, exact tables with proportional bars, and the method notes', () => {
  const forecast = {
    as_of: '2026-11-26', closed_from: '2026-08-28', closed_to: '2026-11-26', notes: ['Each currency is reported separately; no conversion is applied.'],
    currencies: [{
      currency: 'GBP', active: { count: 2, total_minor: 2310000, weighted_minor: 867000, unknown_value_count: 0, unknown_probability_count: 0 },
      expected_by_month: [{ period: '2026-12', count: 2, total_minor: 2310000, weighted_minor: 867000, unknown_value: 0 },
                          { period: '2027-01', count: 1, total_minor: 1155000, weighted_minor: 500000, unknown_value: 1 }],
      by_stage: [{ pipeline: 'Software', stage: 'Demonstration', count: 1, total_minor: 1440000, weighted_minor: 432000, unknown_value: 0 }],
      closed_won: { count: 0, value_minor: 0, unknown_value_count: 0 }
    }]
  };
  const out = Pro.rows('forecast', forecast, false, false);
  assert.match(out[0].range, /As of 2026-11-26 · Closed from 2026-08-28 · Closed to 2026-11-26/);
  assert.equal(out.filter((r) => r.kind === 'currency').length, 1);
  const table = out.find((r) => r.kind === 'table' && r.columns[0] === 'Month');
  assert.deepEqual(table.rows[0].cells, ['2026-12', '2', 'GBP 23,100.00', 'GBP 8,670.00', '0']);
  assert.equal(table.rows[0].bar, 1);
  assert.equal(table.rows[1].bar, 0.5);
  assert.deepEqual(out.find((r) => r.kind === 'table' && r.columns[0] === 'Pipeline / stage').rows[0].cells.slice(0, 3), ['Software / Demonstration', '1', 'GBP 14,400.00']);
  assert.equal(out.at(-1).kind, 'note');
});

test('Pulse and Forecast without currency groups fall back to the generic view', () => {
  const out = Pro.rows('pulse', { period: { label: 'This month' }, currencies: [] }, false, false);
  assert.ok(out.length > 0 && out.every((r) => r.kind !== 'metrics'));
});
