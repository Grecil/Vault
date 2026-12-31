/** Days written as 2026-01-31. All math is in UTC, where every day has 24 hours. */
const write = (time: number) => new Date(time).toISOString().slice(0, 10)

export const addDays = (date: string, days: number) => write(Date.parse(date) + days * 24 * 60 * 60 * 1000)

/** The same day of another month, or that month's last day. */
export function addMonths(date: string, months: number) {
  const [year, month, day] = date.split('-').map(Number)
  const last = new Date(Date.UTC(year, month + months, 0)).getUTCDate()
  return write(Date.UTC(year, month - 1 + months, Math.min(day, last)))
}

/** The first day of the week a date is in. Weeks start on firstDay: 1 is Monday, 7 is Sunday. */
export const weekStart = (date: string, firstDay: number) => addDays(date, -((new Date(date).getUTCDay() - firstDay + 7) % 7))
