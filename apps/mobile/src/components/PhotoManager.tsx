import React, { useState } from "react";
import { ActivityIndicator, Pressable, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { useSetPhotos } from "../api/hooks";
import { profileApi } from "../api/profile";
import type { Photo } from "../api/types";
import { pickPhoto } from "../lib/device";
import { useTheme } from "../theme/ThemeProvider";
import { ActionSheet, RemoteImage, Text, toast, type SheetAction } from "../ui";

export const MAX_PHOTOS = 6;

/** 3x2 grid to add, replace, reorder (make main) and delete photos. */
export function PhotoManager({ photos }: { photos: Photo[] }) {
  const t = useTheme();
  const setPhotos = useSetPhotos();
  const [busySlot, setBusySlot] = useState<number | null>(null);
  const [selected, setSelected] = useState<Photo | null>(null);

  const run = async (slot: number, action: () => Promise<Photo[] | null>) => {
    setBusySlot(slot);
    try {
      const next = await action();
      if (next) {
        setPhotos(next);
      }
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const add = (slot: number) =>
    run(slot, async () => {
      const image = await pickPhoto();
      return image ? profileApi.uploadPhoto(image) : null;
    });

  const actionsFor = (photo: Photo): SheetAction[] => [
    ...(photo.position > 0
      ? [
          {
            label: "Make main photo",
            onPress: () =>
              void run(photo.position, () =>
                profileApi.reorderPhotos([photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)])
              )
          }
        ]
      : []),
    {
      label: "Replace",
      onPress: () =>
        void run(photo.position, async () => {
          const image = await pickPhoto();
          return image ? profileApi.replacePhoto(photo.id, image) : null;
        })
    },
    {
      label: "Delete",
      destructive: true,
      onPress: () => void run(photo.position, () => profileApi.deletePhoto(photo.id))
    }
  ];

  return (
    <View style={{ flexDirection: "row", flexWrap: "wrap", gap: t.spacing.sm }}>
      {Array.from({ length: MAX_PHOTOS }).map((_, slot) => {
        const photo = photos[slot];
        const canAdd = !photo && slot === photos.length;
        return (
          <Pressable
            key={photo?.id ?? `empty-${slot}`}
            accessibilityRole="button"
            accessibilityLabel={photo ? `Photo ${slot + 1}, options` : canAdd ? "Add a photo" : "Empty photo slot"}
            disabled={busySlot !== null || (!photo && !canAdd)}
            onPress={() => (photo ? setSelected(photo) : void add(slot))}
            testID={canAdd ? "photo-add" : undefined}
            style={({ pressed }) => ({
              width: "31%",
              aspectRatio: 4 / 5,
              borderRadius: t.radii.md,
              overflow: "hidden",
              backgroundColor: t.colors.surfaceMuted,
              borderWidth: photo ? 0 : 1.5,
              borderStyle: "dashed",
              borderColor: canAdd ? t.colors.primary : t.colors.border,
              alignItems: "center",
              justifyContent: "center",
              opacity: pressed ? 0.85 : 1
            })}
          >
            {photo ? <RemoteImage path={photo.url} style={{ width: "100%", height: "100%" }} /> : null}
            {!photo && canAdd ? <Ionicons name="add" size={28} color={t.colors.primary} /> : null}
            {photo && slot === 0 ? (
              <View
                style={{
                  position: "absolute",
                  left: 6,
                  bottom: 6,
                  backgroundColor: t.colors.primary,
                  borderRadius: t.radii.pill,
                  paddingHorizontal: 8,
                  paddingVertical: 2
                }}
              >
                <Text variant="caption" style={{ color: t.colors.onPrimary, fontWeight: "700" }}>
                  Main
                </Text>
              </View>
            ) : null}
            {busySlot === slot ? (
              <View
                style={{
                  position: "absolute",
                  inset: 0,
                  backgroundColor: t.colors.scrim,
                  alignItems: "center",
                  justifyContent: "center",
                  width: "100%",
                  height: "100%"
                }}
              >
                <ActivityIndicator color="#FFFFFF" />
              </View>
            ) : null}
          </Pressable>
        );
      })}
      <ActionSheet
        visible={selected !== null}
        title="Photo"
        message={photos.length === 1 ? "This is your only photo: keep at least one to stay visible." : undefined}
        actions={selected ? actionsFor(selected) : []}
        onClose={() => setSelected(null)}
      />
    </View>
  );
}
