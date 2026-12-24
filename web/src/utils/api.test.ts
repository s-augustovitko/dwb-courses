import { afterEach, describe, expect, it, vi } from "vitest";
import {
  ApiError,
  apiUrl,
  errorText,
  Method,
  type Query,
  request,
  UNAUTHORIZED_EVENT,
  undefinedIfNotFound,
} from "./api";

function stubFetch(status: number, body: unknown) {
  const fetchMock = vi.fn(() =>
    Promise.resolve(new Response(JSON.stringify(body), { status })),
  );
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => vi.unstubAllGlobals());

describe("request", () => {
  it("sends JSON and returns the data", async () => {
    const fetchMock = stubFetch(200, {
      success: true,
      message: "",
      data: { id: 1 },
    });

    await expect(
      request("id-type", Method.POST, {
        query: { active: "true" },
        body: { label: "DNI" },
      }),
    ).resolves.toEqual({ id: 1 });
    expect(fetchMock).toHaveBeenCalledWith("/api/v1/id-type?active=true", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: '{"label":"DNI"}',
    });
  });

  it("never sends a body on GET", async () => {
    const fetchMock = stubFetch(200, { success: true, message: "", data: [] });

    await request("id-type", Method.GET, { body: { ignored: true } });
    expect(fetchMock).toHaveBeenCalledWith("/api/v1/id-type?", {
      method: "GET",
      headers: { "Content-Type": "application/json" },
    });
  });

  it.each([
    {
      name: "API error code",
      input: () =>
        stubFetch(409, { success: false, message: "DUPLICATE", data: null }),
      want: "Ya existe un elemento con esos datos",
    },
    {
      name: "unknown code",
      input: () =>
        stubFetch(500, { success: false, message: "WHAT", data: null }),
      want: "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
    },
    {
      name: "network failure",
      input: () =>
        vi.stubGlobal("fetch", () => Promise.reject(new TypeError("offline"))),
      want: "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
    },
    {
      name: "non JSON answer",
      input: () =>
        vi.stubGlobal("fetch", () =>
          Promise.resolve(new Response("<html>", { status: 502 })),
        ),
      want: "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
    },
  ])(
    "throws an ApiError with the Spanish text: $name",
    async ({ input, want }) => {
      input();

      const err = await request("x", Method.GET).catch((e: unknown) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect(errorText(err)).toBe(want);
    },
  );

  it.each([
    { name: "401 announces it", input: 401, want: 1 },
    { name: "403 stays quiet", input: 403, want: 0 },
  ])("unauthorized event: $name", async ({ input, want }) => {
    stubFetch(input, { success: false, message: "UNAUTHORIZED", data: null });
    const onUnauthorized = vi.fn();
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);

    await expect(request("x", Method.GET)).rejects.toThrow(ApiError);
    window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    expect(onUnauthorized).toHaveBeenCalledTimes(want);
  });

  it("sends extra headers", async () => {
    const fetchMock = stubFetch(200, {
      success: true,
      message: "",
      data: null,
    });

    await request("x", Method.GET, { headers: { "X-Test": "1" } });
    expect(fetchMock).toHaveBeenCalledWith("/api/v1/x?", {
      method: "GET",
      headers: { "Content-Type": "application/json", "X-Test": "1" },
    });
  });
});

describe("apiUrl", () => {
  it.each<{ name: string; input?: Query; want: string }>([
    {
      name: "no query",
      input: undefined,
      want: "/api/v1/registration/export?",
    },
    {
      name: "query",
      input: { formId: "f1", q: "año" },
      want: "/api/v1/registration/export?formId=f1&q=a%C3%B1o",
    },
    {
      name: "repeated key",
      input: { status: ["PAID", "PENDING"], q: "a" },
      want: "/api/v1/registration/export?status=PAID&status=PENDING&q=a",
    },
    {
      name: "empty list",
      input: { status: [] },
      want: "/api/v1/registration/export?",
    },
  ])("$name", ({ input, want }) => {
    expect(apiUrl("registration/export", input)).toBe(want);
  });
});

describe("undefinedIfNotFound", () => {
  it.each([
    { name: "not found", input: new ApiError("NOT_FOUND") },
    { name: "bad request", input: new ApiError("BAD_REQUEST") },
  ])("turns $name into undefined", ({ input }) => {
    expect(undefinedIfNotFound(input)).toBeUndefined();
  });

  it("rethrows anything else", () => {
    const err = new ApiError("PERMISSION");
    expect(() => undefinedIfNotFound(err)).toThrow(err);
  });
});

describe("errorText", () => {
  it("uses the generic text for errors that are not from the API", () => {
    expect(errorText(new Error("boom"))).toBe(
      "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
    );
  });
});
