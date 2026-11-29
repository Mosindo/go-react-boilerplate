import React from "react";
import { fireEvent, render, screen } from "@testing-library/react-native";
import { ThemeProvider } from "../theme";
import { Button, EmptyState } from "../ui";

jest.mock("@expo/vector-icons/Ionicons", () => "Ionicons");

describe("ui", () => {
  it("Button fires onPress and is disabled while loading", () => {
    const onPress = jest.fn();
    const { rerender } = render(
      <ThemeProvider>
        <Button label="Continuer" onPress={onPress} />
      </ThemeProvider>
    );
    fireEvent.press(screen.getByRole("button", { name: "Continuer" }));
    expect(onPress).toHaveBeenCalledTimes(1);
    rerender(
      <ThemeProvider>
        <Button label="Continuer" onPress={onPress} loading />
      </ThemeProvider>
    );
    fireEvent.press(screen.getByRole("button", { name: "Continuer" }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });

  it("EmptyState renders its action", () => {
    const onAction = jest.fn();
    render(
      <ThemeProvider>
        <EmptyState icon="heart-outline" title="Pas encore de like" actionLabel="Découvrir" onAction={onAction} />
      </ThemeProvider>
    );
    expect(screen.getByText("Pas encore de like")).toBeTruthy();
    fireEvent.press(screen.getByRole("button", { name: "Découvrir" }));
    expect(onAction).toHaveBeenCalled();
  });
});
