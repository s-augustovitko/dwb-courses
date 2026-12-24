import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { hideLocation } from "./location";

const TOKEN_PATH = "/registrations/tok?x=1";

describe("hideLocation", () => {
  let original = "";
  beforeEach(() => {
    original = window.location.href;
    window.history.replaceState({ key: "entry" }, "", TOKEN_PATH);
  });
  afterEach(() => {
    window.history.replaceState(null, "", original);
  });

  const shownPath = () => window.location.pathname + window.location.search;

  it("hides the token, then puts the URL back", () => {
    const restore = hideLocation();
    expect(shownPath()).toBe("/");

    restore();

    expect(shownPath()).toBe(TOKEN_PATH);
    expect(window.history.state).toEqual({ key: "entry" });
  });

  it("leaves the URL alone once the person went to another page", () => {
    const restore = hideLocation();
    window.history.replaceState(null, "", "/about");

    restore();

    expect(shownPath()).toBe("/about");
  });
});
