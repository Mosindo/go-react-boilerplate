/**
 * Lets other screens keep the discovery deck in sync. The deck is local state
 * of DiscoverScreen, which stays mounted while other screens are open.
 */
export type DeckEvent =
  /** The person was answered, blocked or matched elsewhere: drop their card. */
  | { type: "removed"; userId: string }
  /** The user's own profile or preferences changed: fetch a new deck. */
  | { type: "stale" };

type Listener = (event: DeckEvent) => void;

const listeners = new Set<Listener>();

export function emitDeckEvent(event: DeckEvent) {
  listeners.forEach((listener) => listener(event));
}

export function onDeckEvent(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
