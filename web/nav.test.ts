import assert from 'node:assert/strict';
import { test } from 'node:test';
import { currentItem } from './nav.ts';

const item = (href: string, under?: string[]) => ({ href, label: href, icon: '', under });
const home = item('/', ['/journal']);
const money = item('/hub/money', ['/accounts', '/billing']);
const quotes = item('/billing/quotes');
const items = [home, money, quotes];

test('a page belongs to the item with the longest address over it', () => {
	assert.equal(currentItem(items, '/'), home);
	assert.equal(currentItem(items, '/journal/3'), home);
	assert.equal(currentItem(items, '/hub/money'), money);
	assert.equal(currentItem(items, '/billing/invoices'), money);
	assert.equal(currentItem(items, '/billing/quotes/7'), quotes);
});

test('the home covers itself only, and an address covers whole segments', () => {
	assert.equal(currentItem(items, '/settings'), undefined);
	assert.equal(currentItem(items, '/accounts-old'), undefined);
});
