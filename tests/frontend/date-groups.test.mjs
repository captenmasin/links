import { test } from 'node:test';
import assert from 'node:assert/strict';
import { groupBySavedDate } from '../../resources/js/date-groups.ts';

test('groups by calendar day across midnight, not elapsed hours', () => {
    const groups = groupBySavedDate(
        [{ created_at: '2026-12-04T23:59:00Z' }, { created_at: '2026-12-05T00:00:00Z' }],
        new Date('2026-12-05T00:01:00Z'),
    );
    assert.deepEqual(
        groups.map(({ key, label }) => [key, label]),
        [
            ['2026-12-05', 'Today'],
            ['2026-12-04', 'Yesterday'],
        ],
    );
});
test('uses local calendar boundaries around daylight saving and year changes', () => {
    assert.equal(
        groupBySavedDate([{ created_at: '2026-03-29T23:45:00+01:00' }], new Date('2026-03-30T00:30:00+01:00'))[0].label,
        'Yesterday',
    );
    assert.equal(
        groupBySavedDate([{ created_at: '2025-12-31T23:50:00Z' }], new Date('2026-01-01T00:05:00Z'))[0].label,
        'Yesterday',
    );
});
test('keeps old offline downloads with no date in an earlier group', () => {
    assert.equal(groupBySavedDate([{}], new Date('2026-12-05T12:00:00Z'))[0].label, 'Earlier');
});
