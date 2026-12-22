import assert from 'node:assert/strict';
import { test } from 'node:test';

import { Counter } from './counter.ts';

test('tasks that add at the same time lose no addition', async () => {
    const counter = new Counter();
    await Promise.all(Array.from({ length: 1000 }, () => counter.add()));
    assert.equal(counter.value(), 1000);
});
