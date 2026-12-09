/** Appends items whose key is not already present (or excluded), preserving order. */
export function mergeUnique<T>(current: T[], incoming: T[], key: (item: T) => string, exclude: Set<string> = new Set()): T[] {
  const seen = new Set(current.map(key));
  const out = [...current];
  for (const item of incoming) {
    const k = key(item);
    if (!seen.has(k) && !exclude.has(k)) {
      seen.add(k);
      out.push(item);
    }
  }
  return out;
}

/** Moves the element at `from` to index `to` and returns a new array. */
export function move<T>(list: T[], from: number, to: number): T[] {
  if (from < 0 || from >= list.length || to < 0 || to >= list.length || from === to) {
    return list;
  }
  const out = [...list];
  const [item] = out.splice(from, 1);
  out.splice(to, 0, item);
  return out;
}
