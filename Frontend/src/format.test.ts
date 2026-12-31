import { expect, test } from 'bun:test'
import { formatSize, kindOf } from './format'

test('formatSize', () => {
  expect([0, 1, 1023, 1024, 1536 * 1024, 100 * 1024 ** 2, 5000 * 1024 ** 4].map(formatSize)).toEqual([
    '0 B', '1 B', '1,023 B', '1 KB', '1.5 MB', '100 MB', '5,000 TB',
  ])
})

test('kindOf', () => {
  expect(
    ['image/png', 'text/csv', 'application/zip', 'application/pdf', '', 'application/octet-stream',
      'application/vnd.openxmlformats-officedocument.wordprocessingml.document'].map(kindOf),
  ).toEqual(['image', 'document', 'archive', 'document', 'other', 'other', 'document'])
})
