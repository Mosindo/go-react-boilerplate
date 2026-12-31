import type * as ExpoNotifications from "expo-notifications";
import { Platform } from "react-native";
import { notificationsApi } from "../api/endpoints";
import { EAS_PROJECT_ID } from "../config";
import { pushTarget, type PushTarget } from "./target";
import type { PushStatus } from "./types";

export type { PushStatus } from "./types";

let loaded: typeof ExpoNotifications | null = null;

/** Loaded on demand: merely importing the module fails in Expo Go on Android, where pushes do not exist. */
function load(): typeof ExpoNotifications {
  if (!loaded) {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- see above
    loaded = require("expo-notifications") as typeof ExpoNotifications;
    // The open app already shows what happens, in realtime.
    loaded.setNotificationHandler({
      handleNotification: async () => ({ shouldShowBanner: false, shouldShowList: false, shouldPlaySound: false, shouldSetBadge: false })
    });
  }
  return loaded;
}

function toStatus(permission: ExpoNotifications.NotificationPermissionsStatus): PushStatus {
  if (permission.granted) return "granted";
  return permission.canAskAgain ? "askable" : "blocked";
}

export async function pushStatus(): Promise<PushStatus> {
  if (!EAS_PROJECT_ID) return "unsupported";
  try {
    return toStatus(await load().getPermissionsAsync());
  } catch {
    return "unsupported";
  }
}

/**
 * Links this phone to the current session, if notifications are allowed. With
 * `ask`, the system prompt is shown when it still can be. Never throws: the app
 * works without pushes, and registration is tried again at the next launch.
 */
export async function registerPush({ ask = false }: { ask?: boolean } = {}): Promise<PushStatus> {
  if (!EAS_PROJECT_ID) return "unsupported";
  let status: PushStatus = "unsupported";
  try {
    const notifications = load();
    if (Platform.OS === "android") {
      // Android 13 only shows the prompt once a channel exists.
      await notifications.setNotificationChannelAsync("default", {
        name: "Matchs et messages",
        importance: notifications.AndroidImportance.HIGH
      });
    }
    status = toStatus(await notifications.getPermissionsAsync());
    if (status === "askable" && ask) {
      status = toStatus(await notifications.requestPermissionsAsync());
    }
    if (status === "granted") {
      const { data } = await notifications.getExpoPushTokenAsync({ projectId: EAS_PROJECT_ID });
      await notificationsApi.registerPushToken(data);
    }
  } catch (e) {
    if (__DEV__) console.warn("push registration failed", e);
  }
  return status;
}

/** Calls `open` when a push is tapped, including the one that launched the app. */
export function onPushOpened(open: (target: NonNullable<PushTarget>) => void): () => void {
  if (!EAS_PROJECT_ID) return () => undefined;
  try {
    const notifications = load();
    const handle = (response: ExpoNotifications.NotificationResponse) => {
      // Otherwise it would be handled again after the next sign-in.
      notifications.clearLastNotificationResponse();
      const target = pushTarget(response.notification.request.content.data);
      if (target) open(target);
    };
    const subscription = notifications.addNotificationResponseReceivedListener(handle);
    const launch = notifications.getLastNotificationResponse();
    if (launch) handle(launch);
    return () => subscription.remove();
  } catch {
    return () => undefined;
  }
}
