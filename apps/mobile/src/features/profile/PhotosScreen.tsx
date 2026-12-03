import React from "react";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useMe } from "../../auth/AuthProvider";
import type { MainStackParamList } from "../../navigation/types";
import { AppText, Header, LoadingState, Screen } from "../../ui";
import { PhotoManager } from "./PhotoManager";

type Props = NativeStackScreenProps<MainStackParamList, "Photos">;

export default function PhotosScreen({ navigation }: Props) {
  const me = useMe().data;
  return (
    <Screen edges={["top", "bottom"]} scroll>
      <Header onBack={navigation.goBack} title="Mes photos" />
      {me ? (
        <>
          <AppText tone="muted">Jusqu’à 6 photos. JPEG ou PNG, 10 Mo maximum. Les métadonnées sont supprimées.</AppText>
          <PhotoManager photos={me.photos} />
        </>
      ) : (
        <LoadingState />
      )}
    </Screen>
  );
}
