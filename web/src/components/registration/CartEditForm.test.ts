import { describe, expect, it } from "vitest";
import { cartSelectionInput, selectionDiffers } from "./CartEditForm";
import { TEST_CART, TEST_FORM } from "./testdata";

const INCLUDED_FORM = {
  ...TEST_FORM,
  disableSessionSelection: true,
  disableMealSelection: true,
};
const [OPENING] = TEST_FORM.sessions;

describe("selectionDiffers", () => {
  // The cart holds s1 and m1; the form has s1, s2 and m1.
  it.each([
    { name: "the same picked items", form: TEST_FORM, want: false },
    {
      name: "an included session the cart lacks",
      form: INCLUDED_FORM,
      want: true,
    },
    {
      name: "the same included items",
      form: { ...INCLUDED_FORM, sessions: [OPENING] },
      want: false,
    },
    {
      name: "an included session without a price",
      form: {
        ...INCLUDED_FORM,
        sessions: [OPENING, { ...OPENING, id: "s3", prices: [] }],
      },
      want: false,
    },
    {
      name: "an included meal the form no longer has",
      form: { ...INCLUDED_FORM, sessions: [OPENING], meals: [] },
      want: true,
    },
  ])("compares the cart with $name", ({ form, want }) => {
    const input = cartSelectionInput(TEST_CART);

    expect(selectionDiffers(input, TEST_CART, form)).toBe(want);
  });
});
