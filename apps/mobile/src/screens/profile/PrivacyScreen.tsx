import React from "react";
import { View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { useBlocks, useMyProfile, useSafetyActions } from "../../api/hooks";
import { profileApi } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { MyProfile } from "../../api/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, LoadingState, Screen, Section, Text, ToggleRow, toast } from "../../ui";

export function PrivacyScreen() {
  const t = useTheme();
  const queryClient = useQueryClient();
  const profile = useMyProfile();
  const blocks = useBlocks();
  const { unblock } = useSafetyActions();

  if (!profile.data) {
    return <LoadingState />;
  }
  const p = profile.data;

  const update = async (isVisible: boolean, showDistance: boolean) => {
    queryClient.setQueryData<MyProfile>(queryKeys.profile, (cur) => (cur ? { ...cur, isVisible, showDistance } : cur));
    try {
      await profileApi.updatePrivacy(isVisible, showDistance);
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      void queryClient.invalidateQueries({ queryKey: queryKeys.profile });
    }
  };

  return (
    <Screen scroll edges={["bottom"]}>
      <Section title="Visibility">
        <ToggleRow
          label="Show me in discovery"
          description="Turn off to pause: you keep your matches and conversations, but nobody new sees you."
          value={p.isVisible}
          onChange={(v) => void update(v, p.showDistance)}
        />
        <ToggleRow
          label="Show my distance"
          description="Others see an approximate distance (rounded to the kilometre), never your position."
          value={p.showDistance}
          onChange={(v) => void update(p.isVisible, v)}
        />
      </Section>
      <Section title="Blocked people">
        {blocks.isLoading ? (
          <LoadingState />
        ) : (blocks.data ?? []).length === 0 ? (
          <Text tone="muted" style={{ padding: t.spacing.md }}>
            You haven’t blocked anyone.
          </Text>
        ) : (
          blocks.data?.map((b) => (
            <View
              key={b.user.userId}
              style={{
                flexDirection: "row",
                alignItems: "center",
                padding: t.spacing.md,
                borderBottomWidth: 1,
                borderBottomColor: t.colors.border
              }}
            >
              <Text style={{ flex: 1 }}>{b.user.firstName || "Former member"}</Text>
              <Button
                label="Unblock"
                size="sm"
                variant="secondary"
                onPress={() => unblock.mutate(b.user.userId, { onError: (e) => toast(errorMessage(e), "error") })}
              />
            </View>
          ))
        )}
      </Section>
      <Text variant="caption" tone="subtle" style={{ marginTop: t.spacing.md }}>
        Unblocking lets you see each other again in discovery. It does not restore a previous match.
      </Text>
    </Screen>
  );
}
