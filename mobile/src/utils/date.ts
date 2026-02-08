export function todayISODate(): string {
  return new Date().toISOString().slice(0, 10);
}

export function nowRFC3339(): string {
  return new Date().toISOString();
}

export function toRelativeDate(dateStr: string): string {
  const date = new Date(dateStr);
  return date.toLocaleString();
}
