import { useEffect, useRef } from "react";
import type { ProfileCard } from "../../api/types";
import type { SwipeDirection } from "./SwipeDeck";

type Handler = (profile: ProfileCard, direction: SwipeDirection) => void;

const listeners = new Set<Handler>();

/** Lets the full-profile screen like/pass on behalf of the deck. */
export function emitDiscoverSwipe(profile: ProfileCard, direction: SwipeDirection): void {
  listeners.forEach((l) => l(profile, direction));
}

export function useDiscoverEvents(handler: Handler): void {
  const ref = useRef(handler);
  ref.current = handler;
  useEffect(() => {
    const l: Handler = (p, d) => ref.current(p, d);
    listeners.add(l);
    return () => {
      listeners.delete(l);
    };
  }, []);
}
