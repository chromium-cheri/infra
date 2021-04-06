export enum Period {
  Undefined = '',
  Day = 'day',
  Week = 'week',
  Month = 'month',
}

const dayMs = 1000 * 60 * 60 * 24;

export function toTzDate(date: string): Date {
  const utcDate = new Date(date);
  return new Date(
    utcDate.getUTCFullYear(),
    utcDate.getUTCMonth(),
    utcDate.getUTCDate()
  );
}

export function calculateValidDates(
  date: Date | string,
  period: Period,
  periodsBefore = 0,
  periodsAfter = 0,
  includeDate = true
): string[] {
  const now = new Date().getTime();

  let periodDate = new Date(date);
  if (date instanceof Date) {
    // Change date to UTC so there aren't TZ issues on the date math
    periodDate = new Date(date.getFullYear(), date.getMonth(), date.getDate());
  }

  switch (period) {
    case Period.Week: {
      let daysAway = periodDate.getUTCDay() - 1; // First day is Monday
      if (daysAway < 0) {
        daysAway = 6;
      }
      periodDate.setTime(periodDate.getTime() + -daysAway * dayMs);
      break;
    }
    case Period.Month: {
      periodDate.setUTCDate(1);
      break;
    }
  }

  const dates: string[] = [];
  const mutableDate = new Date();
  for (let i = periodsBefore; i > 0; i--) {
    switch (period) {
      case Period.Day:
        mutableDate.setTime(periodDate.getTime() + -i * dayMs);
        break;
      case Period.Week:
        mutableDate.setTime(periodDate.getTime() + -i * dayMs * 7);
        break;
      case Period.Month:
        mutableDate.setTime(periodDate.getTime());
        mutableDate.setUTCMonth(periodDate.getUTCMonth() - i);
    }
    if (mutableDate.getTime() < now) {
      dates.push(mutableDate.toISOString().slice(0, 10));
    }
  }
  if (includeDate) {
    dates.push(periodDate.toISOString().slice(0, 10));
  }
  for (let i = 1; i <= periodsAfter; i++) {
    switch (period) {
      case Period.Day:
        mutableDate.setTime(periodDate.getTime() + i * dayMs);
        break;
      case Period.Week:
        mutableDate.setTime(periodDate.getTime() + i * dayMs * 7);
        break;
      case Period.Month:
        mutableDate.setTime(periodDate.getTime());
        mutableDate.setUTCMonth(periodDate.getUTCMonth() + i);
        break;
    }
    if (mutableDate.getTime() < now) {
      dates.push(mutableDate.toISOString().slice(0, 10));
    }
  }

  return dates;
}
