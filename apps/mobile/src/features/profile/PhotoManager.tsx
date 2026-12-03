import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { photosApi, type LocalImage } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { Me, Photo } from "../../api/types";
import { MAX_PHOTOS } from "../../lib/validation";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, RemoteImage, confirmAction, showToast } from "../../ui";
import { usePhotoPicker } from "./usePhotoPicker";

type Action =
  | { kind: "upload"; image: LocalImage }
  | { kind: "replace"; id: string; image: LocalImage }
  | { kind: "remove"; id: string }
  | { kind: "reorder"; ids: string[] };

/** Grid of up to 6 photos: add, replace, delete, set as main photo. */
export function PhotoManager({ photos }: { photos: Photo[] }) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const pick = usePhotoPicker();
  const [selected, setSelected] = useState<string | null>(null);

  const mutation = useMutation({
    mutationFn: (action: Action) => {
      switch (action.kind) {
        case "upload":
          return photosApi.upload(action.image);
        case "replace":
          return photosApi.replace(action.id, action.image);
        case "remove":
          return photosApi.remove(action.id);
        case "reorder":
          return photosApi.reorder(action.ids);
      }
    },
    onSuccess: (next) => {
      queryClient.setQueryData<Me>(queryKeys.me, (me) =>
        me ? { ...me, photos: next, isComplete: !!me.profile && !!me.preferences && next.length > 0 } : me
      );
      setSelected(null);
    },
    onError: (e) => showToast(errorMessage(e), "error")
  });

  const add = async () => {
    const image = await pick();
    if (image) {
      mutation.mutate({ kind: "upload", image });
    }
  };

  const replace = async (id: string) => {
    const image = await pick();
    if (image) {
      mutation.mutate({ kind: "replace", id, image });
    }
  };

  const remove = async (id: string) => {
    if (
      await confirmAction("Supprimer cette photo ?", "Elle sera définitivement retirée de votre profil.", "Supprimer")
    ) {
      mutation.mutate({ kind: "remove", id });
    }
  };

  const makeMain = (id: string) => {
    const ids = [id, ...photos.filter((p) => p.id !== id).map((p) => p.id)];
    mutation.mutate({ kind: "reorder", ids });
  };

  const slots = Array.from({ length: MAX_PHOTOS }, (_, i) => photos[i] ?? null);

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {slots.map((photo, index) => {
          const key = photo?.id ?? `empty-${index}`;
          if (!photo) {
            const isNext = index === photos.length;
            return (
              <Pressable
                accessibilityLabel="Ajouter une photo"
                accessibilityRole="button"
                disabled={!isNext || mutation.isPending}
                key={key}
                onPress={add}
                style={[
                  styles.slot,
                  styles.empty,
                  { borderColor: isNext ? t.colors.primary : t.colors.border, backgroundColor: t.colors.surfaceAlt }
                ]}
                testID={isNext ? "photo-add" : undefined}
              >
                {isNext && mutation.isPending && mutation.variables?.kind === "upload" ? (
                  <ActivityIndicator color={t.colors.primary} />
                ) : (
                  <Ionicons color={isNext ? t.colors.primary : t.colors.textSubtle} name="add" size={28} />
                )}
              </Pressable>
            );
          }
          const isSelected = selected === photo.id;
          return (
            <Pressable
              accessibilityHint="Afficher les actions pour cette photo"
              accessibilityLabel={index === 0 ? "Photo principale" : `Photo ${index + 1}`}
              accessibilityRole="button"
              key={key}
              onPress={() => setSelected(isSelected ? null : photo.id)}
              style={[styles.slot, { borderColor: isSelected ? t.colors.primary : "transparent" }]}
              testID={`photo-${index}`}
            >
              <RemoteImage style={styles.image} url={photo.url} />
              {index === 0 ? (
                <View style={[styles.mainBadge, { backgroundColor: t.colors.primary }]}>
                  <AppText style={{ color: t.colors.onPrimary, fontSize: 10, fontWeight: "800" }}>PRINCIPALE</AppText>
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </View>
      {selected ? (
        <View style={styles.actions}>
          {photos[0]?.id !== selected ? (
            <ActionPill icon="star-outline" label="Principale" onPress={() => makeMain(selected)} />
          ) : null}
          <ActionPill icon="swap-horizontal" label="Remplacer" onPress={() => replace(selected)} />
          <ActionPill
            danger
            disabled={photos.length <= 1}
            icon="trash-outline"
            label="Supprimer"
            onPress={() => remove(selected)}
          />
        </View>
      ) : (
        <AppText tone="subtle" variant="caption">
          {photos.length === 0
            ? "Ajoutez au moins une photo où l'on voit bien votre visage."
            : "Touchez une photo pour la remplacer, la supprimer ou en faire votre photo principale."}
        </AppText>
      )}
      {mutation.isPending ? (
        <AppText tone="muted" variant="caption">
          Envoi en cours…
        </AppText>
      ) : null}
    </View>
  );
}

function ActionPill({
  icon,
  label,
  onPress,
  danger,
  disabled
}: {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  danger?: boolean;
  disabled?: boolean;
}) {
  const t = useTheme();
  const color = danger ? t.colors.danger : t.colors.text;
  return (
    <Pressable
      accessibilityLabel={label}
      accessibilityRole="button"
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [
        styles.pill,
        {
          backgroundColor: t.colors.surfaceAlt,
          borderColor: t.colors.border,
          opacity: disabled ? 0.4 : pressed ? 0.7 : 1
        }
      ]}
    >
      <Ionicons color={color} name={icon} size={16} />
      <AppText style={{ color }} variant="label">
        {label}
      </AppText>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 12 },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 10 },
  slot: { width: "31%", aspectRatio: 4 / 5, borderRadius: 16, overflow: "hidden", borderWidth: 2 },
  empty: { alignItems: "center", justifyContent: "center", borderStyle: "dashed" },
  image: { width: "100%", height: "100%" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, borderRadius: 8, paddingHorizontal: 6, paddingVertical: 2 },
  actions: { flexDirection: "row", gap: 8, flexWrap: "wrap" },
  pill: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingHorizontal: 12,
    paddingVertical: 8,
    borderRadius: 999,
    borderWidth: 1
  }
});
