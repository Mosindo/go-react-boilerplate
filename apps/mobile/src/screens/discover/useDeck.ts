import { useCallback, useEffect, useRef, useState } from "react";
import { Image } from "expo-image";
import { discoveryApi } from "../../api/endpoints";
import type { ProfileCard } from "../../api/types";

const BATCH = 10;
const REFILL_AT = 3;

type DeckState = {
  cards: ProfileCard[];
  loading: boolean;
  error: unknown;
  exhausted: boolean;
};

/**
 * Client-side deck: keeps a small buffer of recommendations, refills in the
 * background and never shows a profile twice in a session (the server also
 * excludes profiles that were already swiped).
 */
export function useDeck(enabled: boolean) {
  const [state, setState] = useState<DeckState>({ cards: [], loading: true, error: null, exhausted: false });
  const seen = useRef(new Set<string>());
  const inFlight = useRef(false);

  const load = useCallback(async (reset = false) => {
    if (inFlight.current) return;
    inFlight.current = true;
    if (reset) {
      setState((s) => ({ ...s, loading: true, error: null, exhausted: false }));
    }
    try {
      const batch = await discoveryApi.deck(BATCH);
      const fresh = batch.filter((c) => !seen.current.has(c.userId));
      fresh.forEach((c) => {
        seen.current.add(c.userId);
        c.photos.slice(0, 2).forEach((p) => void Image.prefetch(p.url));
      });
      setState((s) => ({
        cards: [...(reset ? [] : s.cards), ...fresh],
        loading: false,
        error: null,
        exhausted: fresh.length === 0
      }));
    } catch (error) {
      setState((s) => ({ ...s, loading: false, error }));
    } finally {
      inFlight.current = false;
    }
  }, []);

  useEffect(() => {
    if (enabled) void load(true);
  }, [enabled, load]);

  useEffect(() => {
    if (enabled && !state.loading && !state.exhausted && !state.error && state.cards.length <= REFILL_AT) {
      void load();
    }
  }, [enabled, load, state.cards.length, state.error, state.exhausted, state.loading]);

  const pop = useCallback((userId: string) => {
    setState((s) => ({ ...s, cards: s.cards.filter((c) => c.userId !== userId) }));
  }, []);

  const pushBack = useCallback((card: ProfileCard) => {
    setState((s) => ({ ...s, cards: [card, ...s.cards.filter((c) => c.userId !== card.userId)] }));
  }, []);

  const refresh = useCallback(() => {
    seen.current.clear();
    void load(true);
  }, [load]);

  return { ...state, pop, pushBack, refresh };
}
