import React from "react";
import { fireEvent, render, screen } from "@testing-library/react-native";
import SignUpScreen from "../SignUpScreen";
import type { AuthScreenProps } from "../../../navigation/types";

const mockSignUp = jest.fn();
jest.mock("../../../session/SessionProvider", () => ({ useSession: () => ({ signUp: mockSignUp }) }));
jest.mock("react-native-safe-area-context", () => {
  const { View } = jest.requireActual("react-native");
  return { SafeAreaView: View, useSafeAreaInsets: () => ({ top: 0, bottom: 0, left: 0, right: 0 }) };
});

const props = {
  navigation: { goBack: jest.fn() },
  route: { key: "SignUp", name: "SignUp" }
} as unknown as AuthScreenProps<"SignUp">;

describe("SignUpScreen", () => {
  beforeEach(() => mockSignUp.mockReset());

  it("validates the form locally before calling the API", () => {
    render(<SignUpScreen {...props} />);
    fireEvent.changeText(screen.getByTestId("signup-email"), "not-an-email");
    fireEvent.changeText(screen.getByTestId("signup-password"), "short");
    fireEvent.press(screen.getByTestId("signup-submit"));
    expect(screen.getByText("Adresse e-mail invalide.")).toBeTruthy();
    expect(screen.getByText("8 caractères minimum.")).toBeTruthy();
    expect(screen.getByText("Vous devez confirmer avoir 18 ans ou plus.")).toBeTruthy();
    expect(mockSignUp).not.toHaveBeenCalled();
  });

  it("submits a valid form", () => {
    mockSignUp.mockResolvedValue(undefined);
    render(<SignUpScreen {...props} />);
    fireEvent.changeText(screen.getByTestId("signup-email"), "lea@example.com");
    fireEvent.changeText(screen.getByTestId("signup-password"), "Password123");
    fireEvent.changeText(screen.getByTestId("signup-confirm"), "Password123");
    fireEvent.press(screen.getByTestId("signup-adult"));
    fireEvent.press(screen.getByTestId("signup-submit"));
    expect(mockSignUp).toHaveBeenCalledWith("lea@example.com", "Password123");
  });
});
