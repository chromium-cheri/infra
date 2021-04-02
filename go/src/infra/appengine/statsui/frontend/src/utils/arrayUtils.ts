export function merge<T>(...arrays: T[][]): T[] {
  const ret: T[] = [];
  arrays.forEach((array) => ret.push(...array.filter((v) => !ret.includes(v))));
  return ret;
}

export function removeFrom<T>(from: T[], ...sets: T[][]): T[] {
  const set = merge(...sets);
  return from.filter((i) => !set.includes(i));
}
