import { useQuery } from "@tanstack/react-query";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../lib/queryKeys";

export function useMyProfile() {
  return useQuery({ queryKey: queryKeys.profile, queryFn: profileApi.mine });
}
