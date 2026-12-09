import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { photosApi } from "../api/endpoints";
import type { OwnProfileResponse, Photo as PhotoDTO } from "../api/types";
import { move } from "../lib/collections";
import { pickPhoto } from "../media/device";
import { queryClient, queryKeys } from "../state/queryClient";
import { radii, spacing, useTheme } from "../theme";
import { Button, Photo, Text, showToast } from "../ui";

export const MAX_PHOTOS = 6;

function updateCache(photos: PhotoDTO[]) {
  queryClient.setQueryData<OwnProfileResponse>(queryKeys.ownProfile, (old) => {
    if (!old) {
      return old;
    }
    const completion = {
      ...old.completion,
      photoCount: photos.length,
      isComplete: old.completion.hasProfile && old.completion.hasPreferences && photos.length > 0
    };
    return { ...old, photos, completion };
  });
}

/** Grid editor for up to six photos: add, replace, delete, reorder, set primary. */
export function PhotoManager({ photos }: { photos: PhotoDTO[] }) {
  const { colors } = useTheme();
  const [selected, setSelected] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  async function run(label: string, action: () => Promise<PhotoDTO[] | null>) {
    setBusy(label);
    try {
      const next = await action();
      if (next) {
        updateCache(next);
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(null);
    }
  }

  const add = () =>
    run("add", async () => {
      const uri = await pickPhoto();
      return uri ? photosApi.upload(uri) : null;
    });

  const index = photos.findIndex((p) => p.id === selected);
  const reorder = (to: number) => run("order", () => photosApi.reorder(move(photos, index, to).map((p) => p.id)));

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {Array.from({ length: MAX_PHOTOS }).map((_, slot) => {
          const photo = photos[slot];
          if (!photo) {
            const isNext = slot === photos.length;
            return (
              <Pressable
                accessibilityLabel="Ajouter une photo"
                accessibilityRole="button"
                disabled={!isNext || !!busy}
                key={`empty-${slot}`}
                onPress={add}
                style={[styles.slot, styles.empty, { borderColor: colors.border, backgroundColor: colors.surfaceAlt }]}
                testID={isNext ? "photo-add" : undefined}
              >
                {busy === "add" && isNext ? (
                  <ActivityIndicator color={colors.primary} />
                ) : (
                  <Ionicons color={isNext ? colors.primary : colors.textSubtle} name="add" size={28} />
                )}
              </Pressable>
            );
          }
          const isSelected = photo.id === selected;
          return (
            <Pressable
              accessibilityLabel={slot === 0 ? "Photo principale" : `Photo ${slot + 1}`}
              accessibilityState={{ selected: isSelected }}
              key={photo.id}
              onPress={() => setSelected(isSelected ? null : photo.id)}
              style={[styles.slot, { borderColor: isSelected ? colors.primary : "transparent" }]}
              testID={`photo-slot-${slot}`}
            >
              <Photo style={styles.image} uri={photo.url} />
              {slot === 0 ? (
                <View style={[styles.tag, { backgroundColor: colors.primary }]}>
                  <Text style={{ color: colors.onPrimary }} variant="caption">
                    Principale
                  </Text>
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </View>
      {index >= 0 ? (
        <View style={styles.actions}>
          <Button
            disabled={!!busy || index === 0}
            icon="star-outline"
            label="Principale"
            onPress={() => reorder(0)}
            size="sm"
            variant="secondary"
          />
          <Button
            disabled={!!busy || index === 0}
            icon="arrow-back"
            label="Avant"
            onPress={() => reorder(index - 1)}
            size="sm"
            variant="secondary"
          />
          <Button
            disabled={!!busy || index === photos.length - 1}
            icon="arrow-forward"
            label="Après"
            onPress={() => reorder(index + 1)}
            size="sm"
            variant="secondary"
          />
          <Button
            disabled={!!busy}
            icon="swap-horizontal"
            label="Remplacer"
            loading={busy === "replace"}
            onPress={() =>
              run("replace", async () => {
                const uri = await pickPhoto();
                return uri ? photosApi.replace(photos[index].id, uri) : null;
              })
            }
            size="sm"
            variant="secondary"
          />
          <Button
            disabled={!!busy}
            icon="trash-outline"
            label="Supprimer"
            loading={busy === "delete"}
            onPress={() =>
              run("delete", async () => {
                const next = await photosApi.remove(photos[index].id);
                setSelected(null);
                return next;
              })
            }
            size="sm"
            variant="danger"
          />
        </View>
      ) : (
        <Text tone="subtle" variant="caption">
          Touchez une photo pour la déplacer, la remplacer ou la supprimer. JPEG ou PNG, 10 Mo maximum. Les métadonnées (dont la
          position GPS) sont supprimées automatiquement.
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.sm },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  slot: {
    width: "31.5%",
    aspectRatio: 4 / 5,
    borderRadius: radii.md,
    overflow: "hidden",
    borderWidth: 2
  },
  empty: { borderStyle: "dashed", alignItems: "center", justifyContent: "center" },
  image: { width: "100%", height: "100%" },
  tag: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: radii.pill },
  actions: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
