import { useCallback, useEffect, useRef, useState } from "react";
import { Image } from "expo-image";
import { errorMessage } from "../../api/client";
import { resolveMediaUrl } from "../../api/config";
import { discoveryApi } from "../../api/endpoints";
import type { ProfileCard } from "../../api/types";
import { onDeckReset } from "./deckEvents";

const REFILL_BELOW = 4;

/**
 * Local queue of candidates. The server excludes everything already swiped,
 * so refilling just sends the ids still waiting in the queue.
 */
export function useCandidateQueue() {
  const [queue, setQueue] = useState<ProfileCard[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const inFlight = useRef(false);
  const queueRef = useRef<ProfileCard[]>([]);
  queueRef.current = queue;

  const load = useCallback(async () => {
    if (inFlight.current) {
      return;
    }
    inFlight.current = true;
    setLoading(true);
    setError(null);
    try {
      const current = queueRef.current;
      const batch = await discoveryApi.candidates(current.map((c) => c.userId));
      const known = new Set(current.map((c) => c.userId));
      const fresh = batch.filter((c) => !known.has(c.userId));
      // Warm the image cache for the first photos of the new cards.
      fresh.forEach((c) => {
        const uri = resolveMediaUrl(c.photos[0]?.url);
        if (uri) {
          void Image.prefetch(uri);
        }
      });
      setQueue((q) => [...q, ...fresh]);
      setExhausted(fresh.length === 0);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      inFlight.current = false;
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!exhausted && !error && queue.length < REFILL_BELOW) {
      void load();
    }
  }, [queue.length, exhausted, error, load]);

  const remove = useCallback((userId: string) => {
    setQueue((q) => q.filter((c) => c.userId !== userId));
  }, []);

  const restore = useCallback((card: ProfileCard) => {
    setQueue((q) => (q.some((c) => c.userId === card.userId) ? q : [card, ...q]));
  }, []);

  useEffect(
    () =>
      onDeckReset(() => {
        queueRef.current = [];
        setQueue([]);
        setExhausted(false);
        setError(null);
      }),
    []
  );

  const refresh = useCallback(() => {
    setExhausted(false);
    setError(null);
    void load();
  }, [load]);

  return { queue, loading, error, exhausted, remove, restore, refresh };
}
