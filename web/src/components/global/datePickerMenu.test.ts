import { describe, expect, it } from "vitest";
import { menuLeft, menuTop } from "./datePickerMenu";

const INPUT = { top: 300, bottom: 340 };

describe("menuTop", () => {
  it.each([
    {
      name: "room below",
      input: INPUT,
      height: 200,
      viewport: 800,
      want: { top: 340, maxHeight: undefined },
    },
    {
      name: "exactly fits below",
      input: INPUT,
      height: 452,
      viewport: 800,
      want: { top: 340, maxHeight: undefined },
    },
    {
      name: "one pixel past below goes above",
      input: { top: 500, bottom: 540 },
      height: 253,
      viewport: 800,
      want: { top: 247, maxHeight: undefined },
    },
    {
      name: "exactly fits above",
      input: { top: 500, bottom: 540 },
      height: 492,
      viewport: 800,
      want: { top: 8, maxHeight: undefined },
    },
    {
      name: "no room either way, more below, scrolls below",
      input: { top: 100, bottom: 140 },
      height: 500,
      viewport: 600,
      want: { top: 140, maxHeight: 452 },
    },
    {
      name: "no room either way, more above, scrolls above",
      input: INPUT,
      height: 500,
      viewport: 600,
      want: { top: 8, maxHeight: 292 },
    },
    {
      name: "no room either way, as much room each side, scrolls below",
      input: { top: 280, bottom: 320 },
      height: 500,
      viewport: 600,
      want: { top: 320, maxHeight: 272 },
    },
    {
      name: "not measured yet",
      input: INPUT,
      height: 0,
      viewport: 800,
      want: { top: 340, maxHeight: undefined },
    },
  ])("places the menu: $name", ({ input, height, viewport, want }) => {
    expect(menuTop(input, height, viewport)).toEqual(want);
  });
});

describe("menuLeft", () => {
  it.each([
    {
      name: "room on the right",
      left: 40,
      width: 320,
      viewport: 1024,
      want: 40,
    },
    { name: "exactly fits", left: 47, width: 320, viewport: 375, want: 47 },
    {
      name: "one pixel past the right edge moves left",
      left: 48,
      width: 320,
      viewport: 375,
      want: 47,
    },
    {
      name: "wider than the screen starts at the margin",
      left: 40,
      width: 400,
      viewport: 320,
      want: 8,
    },
  ])("places the menu: $name", ({ left, width, viewport, want }) => {
    expect(menuLeft(left, width, viewport)).toBe(want);
  });
});
