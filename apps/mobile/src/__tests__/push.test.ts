import { pushTarget } from "../push/target";

const mockApi = { registerPushToken: jest.fn(async (_token: string) => undefined) };
const mockNotifications = {
  AndroidImportance: { HIGH: 4 },
  setNotificationHandler: jest.fn(),
  setNotificationChannelAsync: jest.fn(async () => null),
  getPermissionsAsync: jest.fn(),
  requestPermissionsAsync: jest.fn(),
  getExpoPushTokenAsync: jest.fn(async (_options: { projectId: string }) => ({ data: "ExponentPushToken[abc]" })),
  addNotificationResponseReceivedListener: jest.fn((_listener: (response: unknown) => void) => ({ remove: jest.fn() })),
  getLastNotificationResponse: jest.fn((): unknown => null),
  clearLastNotificationResponse: jest.fn()
};
let mockProjectId = "project";

jest.mock("expo-notifications", () => mockNotifications);
jest.mock("../api/endpoints", () => ({ notificationsApi: mockApi }));
jest.mock("../config", () => ({
  get EAS_PROJECT_ID() {
    return mockProjectId;
  }
}));

// Required, not imported: the mocks above must be initialised first.
const { onPushOpened, pushStatus, registerPush } = jest.requireActual<typeof import("../push")>("../push");

const conversationId = "0f8fad5b-d9cb-469f-a165-70867728950e";
const response = (data: unknown) => ({ notification: { request: { content: { data } } } });

beforeEach(() => {
  jest.clearAllMocks();
  mockProjectId = "project";
  mockNotifications.getLastNotificationResponse.mockReturnValue(null);
});

describe("pushTarget", () => {
  it("opens the conversation or the likes", () => {
    expect(pushTarget({ type: "message.new", conversationId })).toEqual({ screen: "Chat", conversationId });
    expect(pushTarget({ type: "match.new", conversationId })).toEqual({ screen: "Chat", conversationId });
    expect(pushTarget({ type: "like.received" })).toEqual({ screen: "Likes" });
  });

  it("ignores anything unexpected", () => {
    for (const data of [null, undefined, "x", {}, { type: "message.new" }, { type: "message.new", conversationId: "../me" }]) {
      expect(pushTarget(data)).toBeNull();
    }
  });
});

describe("registerPush", () => {
  it("does nothing without an EAS project", async () => {
    mockProjectId = "";
    expect(await registerPush({ ask: true })).toBe("unsupported");
    expect(mockNotifications.getPermissionsAsync).not.toHaveBeenCalled();
  });

  it("does not prompt unless asked to", async () => {
    mockNotifications.getPermissionsAsync.mockResolvedValue({ granted: false, canAskAgain: true });
    expect(await registerPush()).toBe("askable");
    expect(mockNotifications.requestPermissionsAsync).not.toHaveBeenCalled();
    expect(mockApi.registerPushToken).not.toHaveBeenCalled();
  });

  it("sends the token once allowed", async () => {
    mockNotifications.getPermissionsAsync.mockResolvedValue({ granted: false, canAskAgain: true });
    mockNotifications.requestPermissionsAsync.mockResolvedValue({ granted: true, canAskAgain: true });
    expect(await registerPush({ ask: true })).toBe("granted");
    expect(mockNotifications.getExpoPushTokenAsync).toHaveBeenCalledWith({ projectId: "project" });
    expect(mockApi.registerPushToken).toHaveBeenCalledWith("ExponentPushToken[abc]");
  });

  it("never prompts again after a definitive refusal, and survives failures", async () => {
    mockNotifications.getPermissionsAsync.mockResolvedValue({ granted: false, canAskAgain: false });
    expect(await registerPush({ ask: true })).toBe("blocked");
    expect(mockNotifications.requestPermissionsAsync).not.toHaveBeenCalled();

    const warn = jest.spyOn(console, "warn").mockImplementation(() => undefined);
    mockNotifications.getPermissionsAsync.mockResolvedValue({ granted: true, canAskAgain: true });
    mockApi.registerPushToken.mockRejectedValueOnce(new Error("offline"));
    expect(await registerPush()).toBe("granted");
    mockNotifications.getPermissionsAsync.mockRejectedValueOnce(new Error("no native module"));
    expect(await pushStatus()).toBe("unsupported");
    warn.mockRestore();
  });
});

describe("onPushOpened", () => {
  it("handles the push that launched the app once, then the next ones", () => {
    mockNotifications.getLastNotificationResponse.mockReturnValue(response({ type: "like.received" }));
    const open = jest.fn();
    onPushOpened(open);
    expect(open).toHaveBeenCalledWith({ screen: "Likes" });
    expect(mockNotifications.clearLastNotificationResponse).toHaveBeenCalledTimes(1);

    mockNotifications.addNotificationResponseReceivedListener.mock.calls[0]![0](response({ type: "message.new", conversationId }));
    expect(open).toHaveBeenLastCalledWith({ screen: "Chat", conversationId });
  });

  it("stops listening on cleanup", () => {
    onPushOpened(jest.fn())();
    expect(mockNotifications.addNotificationResponseReceivedListener.mock.results[0]!.value.remove).toHaveBeenCalled();
  });
});
