export function standardTime(locale, date) {
  if (!date) return;
  const absoluteTime = date.toLocaleString(locale, {
    weekday: 'short',
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
    timeZoneName: 'short',
  });
  const timeAgo = relativeTime(locale, date);
  const timeAgoBit = timeAgo ? ` (${timeAgo})` : '';
  return `${absoluteTime}${timeAgoBit}`;
}

export function standardTimeShort(locale, date) {
  if (!date) return;
  // For a "short" timestamp, display relative time or a short absolute time
  // if it's been a long time.
  const timeAgo = relativeTime(locale, date);
  if (timeAgo) return timeAgo;
  return date.toLocaleString(locale, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  });
}

export function relativeTime(locale, date) {
  if (!date) return;
  // TODO(zhangtiff): Add logic to dynamically re-compute relative time
  //   based on set intervals.
  let now = new Date();
  let secondDiff = Math.floor((now.getTime() - date.getTime()) / 1000);

  // Use different wording depending on whether the time is in the
  // future or past.
  let pastOrPresentSuffix = secondDiff < 0 ? 'from now' : 'ago';

  secondDiff = Math.abs(secondDiff);
  let minuteDiff = Math.floor(secondDiff / 60);
  let hourDiff = Math.floor(minuteDiff / 60);
  let dayDiff = Math.floor(hourDiff / 24);

  if (!minuteDiff) {
    // Less than a minute.
    return 'just now';
  } else if (!hourDiff) {
    // Less than an hour.
    if (minuteDiff === 1) {
      return `a minute ${pastOrPresentSuffix}`;
    }
    return `${minuteDiff} minutes ${pastOrPresentSuffix}`;
  } else if (!dayDiff) {
    // Less than an day.
    if (hourDiff === 1) {
      return `an hour ${pastOrPresentSuffix}`;
    }
    return `${hourDiff} hours ${pastOrPresentSuffix}`;
  } else if (dayDiff < 30) {
    // Less than a month.
    if (dayDiff === 1) {
      return `a day ${pastOrPresentSuffix}`;
    }
    return `${dayDiff} days ${pastOrPresentSuffix}`;
  }

  // Don't show relative time if it's been a long time ago.
  return '';
}
