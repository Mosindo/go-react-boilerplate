import React, { useState } from "react";
import { ScrollView, View, useWindowDimensions } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { discoveryApi, profileApi } from "../../api/endpoints";
import type { SwipeAction } from "../../api/types";
import { distanceLabel } from "../../lib/format";
import { genderLabels, goalLabels } from "../../lib/labels";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient, queryKeys } from "../../state/queryClient";
import { useTheme } from "../../theme";
import { Button, Chip, ErrorState, IconButton, Loading, ProfilePhoto, Text, showToast } from "../../ui";
import { BlockDialog, ReportDialog } from "../safety/SafetyDialogs";

export function ProfileDetailScreen({ navigation, route }: RootScreenProps<"ProfileDetail">) {
  const { userId, fromDiscovery } = route.params;
  const { colors, spacing, radii } = useTheme();
  const { width } = useWindowDimensions();
  const card = useQuery({ queryKey: queryKeys.card(userId), queryFn: () => profileApi.getCard(userId) });
  const [dialog, setDialog] = useState<"report" | "block" | null>(null);
  const [busy, setBusy] = useState(false);

  const act = async (action: SwipeAction) => {
    setBusy(true);
    try {
      const result = await discoveryApi.swipe(userId, action);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
      if (result.matched && result.match) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        showToast(`C'est un match avec ${result.match.partner.firstName} !`, "success");
        navigation.replace("Chat", { matchId: result.match.id });
        return;
      }
      navigation.goBack();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setBusy(false);
    }
  };

  if (card.isLoading) {
    return <Loading />;
  }
  if (card.isError || !card.data) {
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: colors.background }}>
        <IconButton icon="chevron-back" label="Retour" onPress={() => navigation.goBack()} />
        <ErrorState message={errorMessage(card.error, "Ce profil n'est plus disponible.")} />
      </SafeAreaView>
    );
  }
  const p = card.data;
  const photoWidth = Math.min(width, 640);
  const distance = distanceLabel(p.distanceKm);

  return (
    <SafeAreaView edges={["bottom"]} style={{ flex: 1, backgroundColor: colors.background }}>
      <ScrollView contentContainerStyle={{ paddingBottom: spacing.xxl }}>
        <View style={{ alignSelf: "center", width: photoWidth }}>
          {p.photos.map((photo, i) => (
            <ProfilePhoto
              accessibilityLabel={`Photo ${i + 1} de ${p.firstName}`}
              key={photo.id}
              photo={photo}
              style={{ width: photoWidth, height: (photoWidth * 5) / 4, marginBottom: i === 0 ? 0 : 4 }}
            />
          ))}
          <SafeAreaView edges={["top"]} style={{ position: "absolute", top: 0, left: 8 }}>
            <IconButton background="rgba(0,0,0,0.35)" color="#FFFFFF" icon="chevron-down" label="Fermer" onPress={() => navigation.goBack()} />
          </SafeAreaView>
        </View>
        <View style={{ padding: spacing.lg, gap: spacing.lg, maxWidth: 640, width: "100%", alignSelf: "center" }}>
          <View style={{ gap: 4 }}>
            <Text serif variant="display">
              {p.firstName}, {p.age}
            </Text>
            <Text tone="muted">
              {[genderLabels[p.gender], p.occupation, p.city, distance].filter(Boolean).join(" · ")}
            </Text>
          </View>
          <View style={{ backgroundColor: colors.primarySoft, borderRadius: radii.md, padding: spacing.md, gap: 4 }}>
            <Text tone="primary" variant="overline">
              Recherche
            </Text>
            <Text variant="heading">{goalLabels[p.relationshipGoal]}</Text>
          </View>
          {p.bio ? (
            <View style={{ gap: 6 }}>
              <Text tone="muted" variant="overline">
                À propos
              </Text>
              <Text>{p.bio}</Text>
            </View>
          ) : null}
          {p.interests.length > 0 ? (
            <View style={{ gap: spacing.xs }}>
              <Text tone="muted" variant="overline">
                Centres d’intérêt
              </Text>
              <View style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }}>
                {p.interests.map((i) => (
                  <Chip highlight={p.sharedInterests.includes(i.slug)} key={i.slug} label={i.label} />
                ))}
              </View>
            </View>
          ) : null}
          <View style={{ gap: 4, borderTopWidth: 1, borderTopColor: colors.border, paddingTop: spacing.md }}>
            <Button icon="flag-outline" label={`Signaler ${p.firstName}`} onPress={() => setDialog("report")} variant="ghost" />
            <Button icon="ban-outline" label={`Bloquer ${p.firstName}`} onPress={() => setDialog("block")} variant="ghost" />
          </View>
        </View>
      </ScrollView>
      {fromDiscovery ? (
        <View style={{ flexDirection: "row", gap: spacing.sm, paddingHorizontal: spacing.lg, paddingTop: spacing.sm, maxWidth: 640, width: "100%", alignSelf: "center" }}>
          <Button disabled={busy} icon="close" label="Passer" onPress={() => act("pass")} style={{ flex: 1 }} variant="secondary" />
          <Button icon="heart" label="J'aime" loading={busy} onPress={() => act("like")} style={{ flex: 1 }} />
        </View>
      ) : null}
      <ReportDialog firstName={p.firstName} onClose={() => setDialog(null)} onDone={() => navigation.popToTop()} userId={userId} visible={dialog === "report"} />
      <BlockDialog firstName={p.firstName} onClose={() => setDialog(null)} onDone={() => navigation.popToTop()} userId={userId} visible={dialog === "block"} />
    </SafeAreaView>
  );
}
