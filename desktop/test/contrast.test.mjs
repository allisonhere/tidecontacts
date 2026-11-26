// WCAG 2.x contrast for the desktop palette. Run with: node --test desktop/test
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const source = readFileSync(new URL('../src/Ink.qml', import.meta.url), 'utf8');
const scheme = { light: {}, dark: {} };
for (const m of source.matchAll(/readonly property color (\w+): dark \? "(#[0-9a-f]{6})" : "(#[0-9a-f]{6})"/gi)) {
  scheme.dark[m[1]] = m[2];
  scheme.light[m[1]] = m[3];
}
// deskTheme supplies the accent; these are the built-in defaults (main.cpp) before it adapts to the desktop theme.
scheme.light.accent = '#31624e';
scheme.dark.accent = '#6fbf9f';

function luminance(hex) {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((v) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}
function ratio(a, b) {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const surfaces = ['paper', 'index', 'rail', 'selected'];
for (const name of ['light', 'dark']) {
  const s = scheme[name];
  test(`${name}: text colours reach 4.5:1 on every surface`, () => {
    for (const fg of ['ink', 'quiet', 'accent'])
      for (const bg of surfaces) assert.ok(ratio(s[fg], s[bg]) >= 4.5, `${fg} on ${bg} = ${ratio(s[fg], s[bg]).toFixed(2)}`);
    for (const fg of ['ochre', 'error']) assert.ok(ratio(s[fg], s.paper) >= 4.5, `${fg} on paper`);
  });
  test(`${name}: control borders and focus reach 3:1`, () => {
    for (const bg of surfaces) assert.ok(ratio(s.rule, s[bg]) >= 3, `rule on ${bg} = ${ratio(s.rule, s[bg]).toFixed(2)}`);
    for (const bg of surfaces) assert.ok(ratio(s.accent, s[bg]) >= 3, `accent on ${bg}`);
  });
}
