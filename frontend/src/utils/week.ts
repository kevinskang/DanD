import {
  startOfISOWeek,
  addWeeks,
  subWeeks,
  format,
  parseISO,
  differenceInCalendarDays,
  isWithinInterval,
  addDays,
} from 'date-fns';

/** Returns the ISO Monday of the week containing `date` (YYYY-MM-DD). */
export function currentWeekStart(date = new Date()): string {
  return format(startOfISOWeek(date), 'yyyy-MM-dd');
}

/** Returns the ISO Monday one week before `ws`. */
export function prevWeek(ws: string): string {
  return format(subWeeks(parseISO(ws), 1), 'yyyy-MM-dd');
}

/** Returns the ISO Monday one week after `ws`. */
export function nextWeek(ws: string): string {
  return format(addWeeks(parseISO(ws), 1), 'yyyy-MM-dd');
}

/** Returns array of 7 day labels (e.g. "5/11") for the week starting at `ws`. */
export function weekDays(ws: string): string[] {
  const monday = parseISO(ws);
  return Array.from({ length: 7 }, (_, i) => format(addDays(monday, i), 'M/d'));
}

/**
 * Returns 0-6 if today falls in the week starting at `ws`,
 * otherwise -1.
 */
export function todayIndex(ws: string): number {
  const monday = parseISO(ws);
  const sunday = addDays(monday, 6);
  const today = new Date();
  if (!isWithinInterval(today, { start: monday, end: sunday })) return -1;
  return differenceInCalendarDays(today, monday);
}

/** Returns "M월 W주차 (M.DD ~ M.DD)" label for the week. */
export function weekLabel(ws: string): string {
  const monday = parseISO(ws);
  const sunday = addDays(monday, 6);
  const month = format(monday, 'M');
  // ISO week number
  const weekNum = Math.ceil(parseInt(format(monday, 'd'), 10) / 7);
  return `${month}월 ${weekNum}주차 (${format(monday, 'M.dd')} ~ ${format(sunday, 'M.dd')})`;
}

/**
 * Returns D-day integer from today to `examDate` (YYYY-MM-DD).
 * Positive = days remaining, 0 = today, negative = past.
 */
export function dday(examDate: string): number | null {
  if (!examDate) return null;
  try {
    return differenceInCalendarDays(parseISO(examDate), new Date());
  } catch {
    return null;
  }
}

/** Formats D-day as "D-186" or "D+3" or "D-Day". */
export function ddayLabel(examDate: string): string {
  const d = dday(examDate);
  if (d === null) return '';
  if (d === 0) return 'D-Day';
  if (d > 0) return `D-${d}`;
  return `D+${Math.abs(d)}`;
}
