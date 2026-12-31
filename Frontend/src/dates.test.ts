import { expect, test } from 'bun:test'
import { addDays, addMonths, weekStart } from './dates'

test('addDays', () => {
  expect([addDays('2026-12-31', 1), addDays('2028-03-01', -1)]).toEqual(['2027-01-01', '2028-02-29'])
})

test('addMonths', () => {
  expect([addMonths('2027-01-31', 1), addMonths('2026-12-15', 1), addMonths('2027-01-15', -1), addMonths('2028-02-29', 12)]).toEqual([
    '2027-02-28', '2027-01-15', '2026-12-15', '2029-02-28',
  ])
})

test('weekStart', () => {
  // A Sunday, a Monday and a Saturday.
  const days = ['2027-08-01', '2027-08-02', '2027-08-07']
  expect(days.map((day) => weekStart(day, 1))).toEqual(['2027-07-26', '2027-08-02', '2027-08-02'])
  expect(days.map((day) => weekStart(day, 7))).toEqual(['2027-08-01', '2027-08-01', '2027-08-01'])
})
