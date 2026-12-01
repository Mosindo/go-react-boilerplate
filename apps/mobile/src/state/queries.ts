import { useQuery } from "@tanstack/react-query";
import { listMatches } from "../api/matching";
import { listNotifications } from "../api/notifications";
import { getMyProfile, listInterests } from "../api/profile";
import { queryKeys } from "../api/queryKeys";
import { useRealtime } from "./realtime";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.myProfile, queryFn: getMyProfile });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: listInterests, staleTime: 60 * 60_000 });
}

/** Matches/conversations; polls only when the realtime channel is down. */
export function useMatches() {
  const { connected } = useRealtime();
  return useQuery({
    queryKey: queryKeys.matches,
    queryFn: () => listMatches(),
    refetchInterval: connected ? false : 20_000
  });
}

export function useNotifications() {
  const { connected } = useRealtime();
  return useQuery({
    queryKey: queryKeys.notifications,
    queryFn: () => listNotifications(),
    refetchInterval: connected ? false : 60_000
  });
}
