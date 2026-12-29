import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const css = readFileSync(new URL('./app.css', import.meta.url), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '');
const desktopAt = css.search(/@media \(min-width: 1024px\) \{\s*:root,/);
assert.ok(desktopAt > 0, 'the desktop part of app.css was not found');

/** The custom properties set for a theme by the :root blocks of a part of the file, in the order of the cascade. */
function tokens(part: string, light: boolean, into: Map<string, string>) {
	const blocks = [...part.matchAll(/^\t?(:root[^{]*?)\s*\{([^}]*)\}/gm)];
	for (const themed of [false, true])
		for (const [, selector, body] of blocks) {
			const own = selector.split(',').map((s) => s.trim());
			if (!own.includes(themed ? ":root[data-theme='light']" : ':root') || (themed && !light)) continue;
			for (const [, name, value] of body.matchAll(/(--[\w-]+):\s*([^;]+);/g)) into.set(name, value);
		}
}

type Color = [number, number, number, number];

function color(value: string, vars: Map<string, string>): Color {
	const v = value.trim();
	let m = /^var\((--[\w-]+)\)$/.exec(v);
	if (m) {
		const next = vars.get(m[1]);
		assert.ok(next, `${m[1]} is not set`);
		return color(next, vars);
	}
	if (/^#[0-9a-f]{3}$/i.test(v)) return color('#' + [...v.slice(1)].map((c) => c + c).join(''), vars);
	if (/^#[0-9a-f]{6}$/i.test(v)) return [1, 3, 5].map((i) => parseInt(v.slice(i, i + 2), 16)).concat(1) as Color;
	m = /^rgb\((\d+) (\d+) (\d+) \/ (\d+)%\)$/.exec(v);
	if (m) return [+m[1], +m[2], +m[3], +m[4] / 100];
	m = /^color-mix\(in srgb, (.+) (\d+)%, transparent\)$/.exec(v);
	if (m) {
		const [r, g, b, a] = color(m[1], vars);
		return [r, g, b, (a * +m[2]) / 100];
	}
	throw new Error(`a color this test cannot read: ${v}`);
}

const over = ([r, g, b, a]: Color, [R, G, B]: Color): Color => [r * a + R * (1 - a), g * a + G * (1 - a), b * a + B * (1 - a), 1];

function luminance([r, g, b]: Color) {
	const [x, y, z] = [r, g, b].map((c) => (c / 255 <= 0.04045 ? c / 255 / 12.92 : ((c / 255 + 0.055) / 1.055) ** 2.4));
	return 0.2126 * x + 0.7152 * y + 0.0722 * z;
}

function contrast(front: string, behind: string[], vars: Map<string, string>) {
	const surface = behind.map((n) => color(`var(${n})`, vars)).reduce((under, c) => over(c, under));
	const [a, b] = [luminance(over(color(`var(${front})`, vars), surface)), luminance(surface)];
	return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
}

const surfaces = [['--background'], ['--card'], ['--card-pressed'], ['--sheet'], ['--sheet-card'], ['--sheet-card-pressed']];

for (const light of [false, true])
	for (const desktop of [false, true]) {
		const vars = new Map<string, string>();
		tokens(css.slice(0, desktopAt), light, vars);
		if (desktop) tokens(css.slice(desktopAt), light, vars);
		const name = `${light ? 'light' : 'dark'}, ${desktop ? 'desktop' : 'phone'}`;

		// 4.5: WCAG AA for text; 3: for a mark or a figure's shape.
		test(`${name}: text reads on every surface, chart marks show`, () => {
			const pairs: [string, string[], number][] = [
				...surfaces.flatMap((s) => ['--foreground', '--muted-foreground', '--tint', '--destructive'].map((t): [string, string[], number] => [t, s, 4.5])),
				['--primary-foreground', ['--primary'], 4.5],
				['--primary-foreground', ['--destructive-fill'], 4.5],
				['--foreground', ['--background', '--chip'], 4.5],
				['--foreground', ['--background', '--fill'], 4.5],
				['--muted-foreground', ['--background', '--fill'], 4.5],
				['--foreground', ['--background', '--fill', '--fill-selected'], 4.5],
				['--tint', ['--card', '--tint-soft'], 4.5],
				['--foreground', ['--sidebar', '--here'], 4.5],
				['--muted-foreground', ['--sidebar'], 4.5],
				...['--chart-1', '--positive', '--negative'].map((t): [string, string[], number] => [t, ['--card'], 3])
			];
			const low = pairs.map(([t, s, min]) => ({ t, s, min, got: contrast(t, s, vars) })).filter((p) => p.got < p.min);
			assert.deepEqual(low.map((p) => `${p.t} on ${p.s.join(' + ')}: ${p.got.toFixed(2)}, under ${p.min}`), []);
		});

		if (!desktop)
			test(`${name}: the bars of Safari take the color of the page`, () => {
				const theme = readFileSync(new URL('./theme.svelte.ts', import.meta.url), 'utf8');
				const bar = new RegExp(`${light ? 'light' : 'dark'}: '(#[0-9a-f]{6})'`).exec(theme);
				assert.deepEqual(color(bar![1], vars), color('var(--background)', vars));
			});
	}
