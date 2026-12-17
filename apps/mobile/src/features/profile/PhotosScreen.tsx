import React from "react";
import { useMe, useSetMe } from "../../hooks/queries";
import type { AppScreenProps } from "../../navigation/types";
import { Header, LoadingState, Screen } from "../../ui";
import { PhotoGrid } from "./PhotoGrid";

export function PhotosScreen({ navigation }: AppScreenProps<"Photos">) {
  const me = useMe();
  const setMe = useSetMe();
  return (
    <Screen scroll>
      <Header title="Mes photos" onBack={() => navigation.goBack()} />
      {me.data ? <PhotoGrid photos={me.data.photos} onChange={(photos) => setMe({ ...me.data, photos })} /> : <LoadingState />}
    </Screen>
  );
}
