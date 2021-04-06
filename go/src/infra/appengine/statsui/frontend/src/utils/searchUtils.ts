export function search(text: string, query: string): boolean {
  if (query === '') {
    return true;
  }
  text = text.toLowerCase();
  return query
    .toLowerCase()
    .split(' ')
    .every((term) => text.includes(term));
}
