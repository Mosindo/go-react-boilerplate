import React from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import { listBlocks, unblockUser } from "../../api/safety";
import { LocationControl } from "../../features/profile/LocationControl";
import { useMyProfile, useSavePrivacy } from "../../hooks/useProfile";
import { useTheme } from "../../theme";
import { Button, ErrorState, InlineError, Loading, Screen, SectionTitle, Text, Toggle } from "../../shared/ui";
import { formatListTime } from "../../utils/format";

export default function PrivacyScreen() {
  const { spacing, colors } = useTheme();
  const queryClient = useQueryClient();
  const profileQuery = useMyProfile();
  const savePrivacy = useSavePrivacy();
  const blocksQuery = useQuery({ queryKey: queryKeys.blocks, queryFn: listBlocks });
  const unblock = useMutation({
    mutationFn: (userId: string) => unblockUser(userId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
    }
  });

  if (profileQuery.isPending) {
    return <Loading />;
  }
  if (profileQuery.isError || !profileQuery.data) {
    return <ErrorState message={profileQuery.isError ? errorMessage(profileQuery.error) : "Profile unavailable."} onRetry={() => void profileQuery.refetch()} />;
  }

  const profile = profileQuery.data;
  const privacy = profile.privacy;

  return (
    <Screen scroll edges={[]}>
      <SectionTitle>Visibility</SectionTitle>
      <Toggle
        label="Show me in Discover"
        description="Turn off to take a break. Existing matches can still message you."
        value={privacy.isVisible}
        disabled={savePrivacy.isPending}
        onValueChange={(isVisible) => savePrivacy.mutate({ ...privacy, isVisible })}
        testID="privacy-visible-toggle"
      />
      <Toggle
        label="Show my distance"
        description="Others see a rounded distance, never your exact position."
        value={privacy.showDistance}
        disabled={savePrivacy.isPending}
        onValueChange={(showDistance) => savePrivacy.mutate({ ...privacy, showDistance })}
        testID="privacy-distance-toggle"
      />
      <InlineError message={savePrivacy.isError ? errorMessage(savePrivacy.error) : null} />

      <SectionTitle>Location</SectionTitle>
      <LocationControl hasLocation={profile.hasLocation} testID="privacy-location-button" />

      <SectionTitle>Blocked people</SectionTitle>
      {blocksQuery.isPending ? (
        <Loading />
      ) : blocksQuery.isError ? (
        <InlineError message={errorMessage(blocksQuery.error)} />
      ) : blocksQuery.data.length === 0 ? (
        <Text tone="muted">You haven&apos;t blocked anyone.</Text>
      ) : (
        blocksQuery.data.map((block) => (
          <View key={block.userId} style={[styles.row, { borderBottomColor: colors.border, paddingVertical: spacing.sm }]}>
            <View style={styles.flex}>
              <Text variant="label">{block.firstName || "Former member"}</Text>
              <Text variant="caption" tone="muted">
                Blocked {formatListTime(block.createdAt)}
              </Text>
            </View>
            <Button
              label="Unblock"
              variant="secondary"
              compact
              loading={unblock.isPending && unblock.variables === block.userId}
              onPress={() => unblock.mutate(block.userId)}
            />
          </View>
        ))
      )}
      <Text variant="caption" tone="subtle" style={{ marginTop: spacing.xl }}>
        Blocking hides you from each other everywhere and ends any match. Reporting someone also blocks them.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 12, borderBottomWidth: StyleSheet.hairlineWidth },
  flex: { flex: 1 }
});
