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
  const flat = Pro.rows('pulse', data, false, false);
  const values = flat.filter((r) => r.kind === 'fact').map((r) => `${r.label}=${r.value}`);
  assert.ok(values.includes('Total=EUR 26,740.00'));
  assert.ok(values.includes('Total=GBP 23,100.00'));
  assert.ok(values.includes('EUR=EUR 1.00') && values.includes('GBP=GBP 2.00'));
  assert.ok(values.includes('Opportunity ids=2 records'));
  assert.ok(flat.every((r) => !/NaN|undefined|\[object/.test(`${r.text ?? ''}${r.value ?? ''}`)));
});
