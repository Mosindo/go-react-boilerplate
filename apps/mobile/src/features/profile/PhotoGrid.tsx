import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import React, { useState } from "react";
import { ActivityIndicator, Pressable, View } from "react-native";
import { errorMessage, mediaUrl } from "../../api/client";
import { photosApi } from "../../api/endpoints";
import type { Photo } from "../../api/types";
import { usePhotoPicker } from "../../hooks/usePhotoPicker";
import { useTheme } from "../../theme/ThemeProvider";
import { ActionSheet, Text, toast, type SheetAction } from "../../ui";

const SLOTS = 6;

type Props = {
  photos: Photo[];
  onChange: (photos: Photo[]) => void;
};

/** 3×2 photo manager: add, replace, delete, set as main, reorder. */
export function PhotoGrid({ photos, onChange }: Props) {
  const { colors, radii, spacing } = useTheme();
  const picker = usePhotoPicker(onChange);
  const [selected, setSelected] = useState<Photo | null>(null);
  const [width, setWidth] = useState(0);
  const gap = spacing.xs;
  const tile = width > 0 ? (width - gap * 2) / 3 : 0;

  const reorder = async (ids: string[]) => {
    try {
      onChange((await photosApi.reorder(ids)).photos);
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  const move = (photo: Photo, delta: number) => {
    const ids = photos.map((p) => p.id);
    const from = ids.indexOf(photo.id);
    const to = from + delta;
    if (to < 0 || to >= ids.length) return;
    [ids[from], ids[to]] = [ids[to], ids[from]];
    void reorder(ids);
  };

  const actions: SheetAction[] = selected
    ? [
        ...(selected.position > 0
          ? [
              {
                label: "Définir comme photo principale",
                icon: "star-outline" as const,
                onPress: () => void reorder([selected.id, ...photos.filter((p) => p.id !== selected.id).map((p) => p.id)])
              }
            ]
          : []),
        ...(selected.position > 0 ? [{ label: "Déplacer vers la gauche", icon: "arrow-back" as const, onPress: () => move(selected, -1) }] : []),
        ...(selected.position < photos.length - 1
          ? [{ label: "Déplacer vers la droite", icon: "arrow-forward" as const, onPress: () => move(selected, 1) }]
          : []),
        { label: "Remplacer", icon: "swap-horizontal" as const, onPress: () => void picker.replace(selected.id) },
        {
          label: "Supprimer",
          icon: "trash-outline" as const,
          destructive: true,
          onPress: async () => {
            try {
              onChange((await photosApi.remove(selected.id)).photos);
            } catch (error) {
              toast(errorMessage(error), "error");
            }
          }
        }
      ]
    : [];

  return (
    <View onLayout={(e) => setWidth(e.nativeEvent.layout.width)} style={{ gap: spacing.xs }}>
      <View style={{ flexDirection: "row", flexWrap: "wrap", gap }}>
        {Array.from({ length: SLOTS }).map((_, index) => {
          const photo = photos[index];
          const size = { width: tile, height: tile * 1.33, borderRadius: radii.md };
          if (photo) {
            return (
              <Pressable
                key={photo.id}
                accessibilityRole="button"
                accessibilityLabel={`Photo ${index + 1}, options`}
                onPress={() => setSelected(photo)}
                style={size}
              >
                <Image source={{ uri: mediaUrl(photo.url) }} style={[size, { backgroundColor: colors.surfaceAlt }]} contentFit="cover" transition={150} />
                {index === 0 ? (
                  <View
                    style={{
                      position: "absolute",
                      left: 6,
                      bottom: 6,
                      backgroundColor: colors.primary,
                      borderRadius: 6,
                      paddingHorizontal: 6,
                      paddingVertical: 2
                    }}
                  >
                    <Text variant="caption" style={{ color: colors.onPrimary, fontWeight: "700" }}>
                      Principale
                    </Text>
                  </View>
                ) : null}
              </Pressable>
            );
          }
          const isNext = index === photos.length;
          return (
            <Pressable
              key={`empty-${index}`}
              testID={isNext ? "photo-add" : undefined}
              accessibilityRole="button"
              accessibilityLabel="Ajouter une photo"
              disabled={!isNext || picker.busy}
              onPress={() => void picker.add()}
              style={[
                size,
                {
                  borderWidth: 1.5,
                  borderStyle: "dashed",
                  borderColor: isNext ? colors.primary : colors.border,
                  alignItems: "center",
                  justifyContent: "center",
                  backgroundColor: colors.surface
                }
              ]}
            >
              {isNext && picker.busy ? (
                <ActivityIndicator color={colors.primary} />
              ) : (
                <Ionicons name="add" size={28} color={isNext ? colors.primary : colors.textSubtle} />
              )}
            </Pressable>
          );
        })}
      </View>
      <Text variant="caption" tone="subtle">
        Jusqu&apos;à 6 photos. Touche une photo pour la déplacer, la remplacer ou la supprimer. Les métadonnées (dont la position GPS) sont supprimées.
      </Text>
      <ActionSheet visible={selected !== null} title="Photo" actions={actions} onClose={() => setSelected(null)} />
    </View>
  );
}
