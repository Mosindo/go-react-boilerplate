import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError, errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { PublicProfile } from "../../api/types";

const BATCH = 10;
const REFILL_AT = 3;

/**
 * Client-side queue of discovery cards. Refills in the background when it
 * runs low and never shows a profile twice in a session (already processed
 * profiles are excluded server-side as well).
 */
export function useDiscoverQueue(resetKey: string) {
  const [queue, setQueue] = useState<PublicProfile[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const seen = useRef(new Set<string>());
  const inFlight = useRef(false);
  // Incremented on every reset: responses of older generations are ignored.
  const generation = useRef(0);
  const queueRef = useRef<PublicProfile[]>([]);
  queueRef.current = queue;

  const load = useCallback(async (reset = false) => {
    if (inFlight.current && !reset) {
      return;
    }
    if (reset) {
      generation.current += 1;
    }
    const gen = generation.current;
    inFlight.current = true;
    if (reset) {
      setStatus("loading");
      setExhausted(false);
    }
    try {
      const exclude = reset ? [] : queueRef.current.map((p) => p.id);
      const batch = await discoveryApi.feed(exclude, BATCH);
      if (gen !== generation.current) {
        return;
      }
      const fresh = batch.filter((p) => !seen.current.has(p.id) && !exclude.includes(p.id));
      setQueue((q) => (reset ? fresh : [...q, ...fresh.filter((p) => !q.some((x) => x.id === p.id))]));
      // Stop refilling when nothing new came back (avoids a stuck or looping refill).
      setExhausted(batch.length < BATCH || fresh.length === 0);
      setStatus("ready");
      setError(null);
    } catch (e) {
      if (gen !== generation.current) {
        return;
      }
      setError(errorMessage(e));
      setStatus((s) => (s === "loading" || reset ? "error" : s));
    } finally {
      if (gen === generation.current) {
        inFlight.current = false;
      }
    }
  }, []);

  // Reload from scratch on mount and whenever criteria or location change.
  useEffect(() => {
    seen.current.clear();
    void load(true);
  }, [load, resetKey]);

  useEffect(() => {
    if (status === "ready" && !exhausted && queue.length <= REFILL_AT) {
      void load();
    }
  }, [queue.length, status, exhausted, load]);

  const remove = useCallback((id: string) => {
    seen.current.add(id);
    setQueue((q) => q.filter((p) => p.id !== id));
  }, []);

  const restore = useCallback((profile: PublicProfile) => {
    seen.current.delete(profile.id);
    setQueue((q) => [profile, ...q.filter((p) => p.id !== profile.id)]);
  }, []);

  const reload = useCallback(() => load(true), [load]);

  return { queue, status, error, exhausted, reload, remove, restore };
}

export function isAlreadySwiped(e: unknown): boolean {
  return e instanceof ApiError && e.code === "already_swiped";
}
