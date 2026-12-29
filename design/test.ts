import assert from 'node:assert/strict';
import { mkdirSync } from 'node:fs';
import { after, before, test } from 'node:test';
import { chromium, type Browser, type Page } from 'playwright-core';
import { preview, type PreviewServer } from 'vite';

// The kit in the installed Chrome, on the build of the catalogue; the captures go to shots/.
const PAGES = ['/', '/controls', '/lists', '/lists/item', '/figures', '/messages'];
const SIZES = { phone: { width: 390, height: 844 }, desktop: { width: 1440, height: 900 } };

let server: PreviewServer, browser: Browser, base: string;
const problems: string[] = [];

before(async () => {
	mkdirSync('shots', { recursive: true });
	server = await preview({ preview: { port: 0, host: '127.0.0.1' }, logLevel: 'error' });
	base = server.resolvedUrls!.local[0].replace(/\/$/, '');
	browser = await chromium.launch({ channel: 'chrome' });
});
after(async () => {
	await browser?.close();
	await server?.close();
});

async function open(path: string, size: keyof typeof SIZES, scheme: 'dark' | 'light' = 'dark'): Promise<Page> {
	const context = await browser.newContext({ viewport: SIZES[size], colorScheme: scheme, isMobile: size === 'phone', hasTouch: size === 'phone' });
	const page = await context.newPage();
	page.setDefaultTimeout(5000);
	page.on('pageerror', (e) => problems.push(`${path}: ${e.message}`));
	page.on('console', (m) => m.type() === 'error' && problems.push(`${path}: ${m.text()}`));
	await page.goto(base + path);
	await page.locator('h1').waitFor();
	return page;
}

for (const size of ['phone', 'desktop'] as const)
	for (const scheme of ['dark', 'light'] as const)
		test(`${size}, ${scheme}: no page is wider than the screen, and a finger has its 44px`, async () => {
			for (const path of PAGES) {
				const page = await open(path, size, scheme);
				await page.evaluate(() => document.fonts.ready);
				assert.equal(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth), 0, `${path} is wider than the screen`);
				if (size === 'phone') {
					const small = await page.evaluate(() =>
						[...document.querySelectorAll<HTMLElement>('main :is(button, a, select, input, textarea, summary)')]
							.filter((e) => e.getClientRects().length > 0 && e.getBoundingClientRect().height < 44)
							.map((e) => e.textContent || e.getAttribute('aria-label'))
					);
					assert.deepEqual(small, [], path);
				}
				await page.screenshot({ path: `shots/${size}-${scheme}${path.replaceAll('/', '_')}.png`, fullPage: true });
				await page.context().close();
			}
			assert.deepEqual(problems, []);
		});

test('the font of a wide screen is served by the kit; a phone keeps its own', async () => {
	for (const size of ['phone', 'desktop'] as const) {
		const page = await open('/', size);
		await page.evaluate(() => document.fonts.ready);
		const loaded = await page.evaluate(() => [...document.fonts].some((f) => f.family.includes('Jakarta') && f.status === 'loaded'));
		assert.equal(loaded, size === 'desktop');
		await page.context().close();
	}
});

test('the sidebar folds to a strip, is remembered, answers the shortcut and is absent on a phone', async () => {
	const page = await open('/lists/item', 'desktop');
	const nav = page.getByRole('navigation', { name: 'Navigation' });
	const settle = (px: number) => page.waitForFunction((w) => Math.abs(document.querySelector('#kit-sidebar')!.getBoundingClientRect().width - w) < 1, px);
	await settle(256);
	assert.equal(await nav.locator('[aria-current]').textContent(), ' Lists', 'a page is under the item that leads to it');
	await page.getByRole('button', { name: 'Hide sidebar' }).click();
	await settle(57);
	await page.reload();
	await settle(57);
	assert.equal(await nav.getByRole('link', { name: 'Lists' }).count(), 1, 'folded, the names stay for a screen reader');
	await page.keyboard.press('Control+\\');
	await settle(256);
	await page.setViewportSize(SIZES.phone);
	assert.equal(await nav.isVisible(), false);
	assert.equal(await page.getByRole('navigation', { name: 'Tabs' }).isVisible(), true);
	await page.context().close();
});

test('a tab opens where it was left, and goes up when tapped again', async () => {
	const page = await open('/lists/item', 'phone');
	const tabs = page.getByRole('navigation', { name: 'Tabs' });
	await tabs.getByRole('link', { name: 'Figures' }).click();
	await page.waitForURL('**/figures');
	await tabs.getByRole('link', { name: 'Lists' }).click();
	await page.waitForURL('**/lists/item');
	await tabs.getByRole('link', { name: 'Lists' }).click();
	await page.waitForURL('**/lists');
	await page.context().close();
});

test('the choice of a theme outlives a reload', async () => {
	const page = await open('/', 'desktop', 'dark');
	await page.getByRole('button', { name: 'Light' }).click();
	await page.reload();
	assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), 'light');
	assert.equal(await page.getByRole('button', { name: 'Light' }).getAttribute('aria-pressed'), 'true');
	await page.context().close();
});

test('a sheet opens over the page and closes with Escape', async () => {
	for (const size of ['phone', 'desktop'] as const) {
		const page = await open('/messages', size);
		await page.getByRole('button', { name: 'New task' }).click();
		const sheet = page.getByRole('dialog', { name: 'New task' });
		await sheet.getByLabel('Title').fill('Call the plumber');
		await page.waitForTimeout(500);
		await page.screenshot({ path: `shots/${size}-dark-sheet.png` });
		await page.keyboard.press('Escape');
		await sheet.waitFor({ state: 'hidden' });
		await page.context().close();
	}
	assert.deepEqual(problems, []);
});
