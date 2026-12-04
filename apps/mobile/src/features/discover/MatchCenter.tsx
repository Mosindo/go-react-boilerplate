import React, { createContext, useCallback, useContext, useRef, useState, type ReactNode } from "react";
import type { MatchSummary } from "../../api/types";
import { navigationRef } from "../../navigation/navigationRef";
import { useRealtimeEvent } from "../../realtime/RealtimeProvider";
import { useMyProfile } from "../profile/hooks";
import { MatchOverlay } from "./MatchOverlay";

const MatchCenterContext = createContext<(match: MatchSummary) => void>(() => undefined);

/**
 * Shows the "it's a match" overlay exactly once per match, whether the match
 * comes from my own swipe or from the other person liking me back (realtime).
 */
export function MatchCenter({ children }: { children: ReactNode }) {
  const myProfile = useMyProfile();
  const [current, setCurrent] = useState<MatchSummary | null>(null);
  const seen = useRef(new Set<string>());

  const show = useCallback((match: MatchSummary) => {
    if (seen.current.has(match.id)) return;
    seen.current.add(match.id);
    setCurrent(match);
  }, []);

  useRealtimeEvent((event) => {
    if (event.type === "match.created") {
      show(event.data);
    }
  });

  const profile = myProfile.data?.profile;
  return (
    <MatchCenterContext.Provider value={show}>
      {children}
      <MatchOverlay
        match={current}
        myName={profile?.firstName ?? ""}
        myPhotoUrl={profile?.photos[0]?.url}
        onClose={() => setCurrent(null)}
        onMessage={(match) => {
          setCurrent(null);
          if (navigationRef.isReady()) {
            navigationRef.navigate("Chat", { conversationId: match.conversationId });
          }
        }}
      />
    </MatchCenterContext.Provider>
  );
}

export function useShowMatch() {
  return useContext(MatchCenterContext);
}
