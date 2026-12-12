import { useQuery } from "@tanstack/react-query";
import { listNotifications } from "../api/notifications";
import { queryKeys } from "../api/queryKeys";
import { useRealtimeConnected } from "../realtime/state";

export function useNotifications() {
  const connected = useRealtimeConnected();
  return useQuery({
    queryKey: queryKeys.notifications,
    queryFn: () => listNotifications(),
    refetchInterval: connected ? false : 30_000
  });
}
