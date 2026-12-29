import { test } from 'node:test';
import assert from 'node:assert/strict';
import { pageOf } from './pages.ts';

test('a page is its route without the groups, its parameters kept as they are named', () => {
	assert.equal(pageOf('/(app)/events/[id]/judge'), '/events/[id]/judge');
	assert.equal(pageOf('/(app)/check-in/[[registration]]'), '/check-in/[[registration]]');
	assert.equal(pageOf('/tasks'), '/tasks');
	assert.equal(pageOf('/(app)'), '/');
	assert.equal(pageOf('/'), '/');
});
