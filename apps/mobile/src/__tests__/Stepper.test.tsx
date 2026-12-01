import React from "react";
import { fireEvent, render, screen } from "@testing-library/react-native";
import { ThemeProvider } from "../theme/ThemeProvider";
import { Stepper } from "../ui/Stepper";

jest.mock("@expo/vector-icons", () => ({ Ionicons: () => null }));

function setup(value: number, onChange = jest.fn()) {
  render(
    <ThemeProvider>
      <Stepper format={(v) => `${v} km`} label="Distance" max={20} min={5} onChange={onChange} step={5} value={value} />
    </ThemeProvider>
  );
  return onChange;
}

describe("Stepper", () => {
  it("shows the formatted value and steps within bounds", () => {
    const onChange = setup(10);
    expect(screen.getByText("10 km")).toBeTruthy();
    fireEvent.press(screen.getByLabelText("Augmenter Distance"));
    expect(onChange).toHaveBeenLastCalledWith(15);
    fireEvent.press(screen.getByLabelText("Diminuer Distance"));
    expect(onChange).toHaveBeenLastCalledWith(5);
  });

  it("disables the decrement at the minimum", () => {
    const onChange = setup(5);
    fireEvent.press(screen.getByLabelText("Diminuer Distance"));
    expect(onChange).not.toHaveBeenCalled();
  });
});
