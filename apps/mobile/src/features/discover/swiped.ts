// Profiles already liked/passed during this app session, per account. Lets the
// discovery deck and the profile detail screen stay consistent without a
// round-trip (the server is the source of truth and never returns them again).
const swipedByUser = new Map<string, Set<string>>();

export function swipedSet(userId: string): Set<string> {
  let set = swipedByUser.get(userId);
  if (!set) {
    set = new Set();
    swipedByUser.set(userId, set);
  }
  return set;
}
