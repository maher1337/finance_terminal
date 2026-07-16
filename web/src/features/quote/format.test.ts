import { describe, expect, it } from "vitest";
import {
  direction,
  formatAge,
  formatChange,
  formatPercent,
  formatPrice,
  formatVolume,
} from "./format";

describe("format", () => {
  it("formatPrice", () => {
    expect(formatPrice(150.2)).toBe("150.20");
    expect(formatPrice(1234567.891)).toBe("1,234,567.89");
    expect(formatPrice(0)).toBe("0.00");
  });

  it("formatChange", () => {
    expect(formatChange(2.25)).toBe("+2.25");
    expect(formatChange(-4.5)).toBe("-4.50");
    expect(formatChange(0)).toBe("0.00");
  });

  it("formatPercent", () => {
    expect(formatPercent(1.351)).toBe("+1.35%");
    expect(formatPercent(-4.5)).toBe("-4.50%");
    expect(formatPercent(0)).toBe("0.00%");
  });

  it("formatVolume", () => {
    expect(formatVolume(500)).toBe("500");
    expect(formatVolume(1234)).toBe("1.23K");
    expect(formatVolume(1234567)).toBe("1.23M");
    expect(formatVolume(2_500_000_000)).toBe("2.50B");
  });

  it("direction", () => {
    expect(direction(1)).toBe("up");
    expect(direction(-1)).toBe("down");
    expect(direction(0)).toBe("flat");
  });

  it("formatAge", () => {
    expect(formatAge(-100)).toBe("just now");
    expect(formatAge(400)).toBe("just now");
    expect(formatAge(5_000)).toBe("5s ago");
    expect(formatAge(90_000)).toBe("1m ago");
    expect(formatAge(3 * 60 * 60 * 1000)).toBe("3h ago");
  });
});
