import { createRouter, memoryHistory } from "@solidjs/router";
import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import { useSearch } from "./search";

const Probe = () => {
  const [search, setSearch] = useSearch();
  return (
    <>
      <p>tags: {search().getAll("tag").join("|")}</p>
      <button type="button" onClick={() => setSearch({ tag: ["a", "b"] })}>
        Dos
      </button>
      <button type="button" onClick={() => setSearch({ tag: [] })}>
        Ninguna
      </button>
    </>
  );
};

function renderProbe(url: string) {
  const history = memoryHistory(url);
  const Router = createRouter({
    routes: [{ path: "/", component: Probe }],
    history,
  });
  render(() => <Router />);
  return history;
}

describe("useSearch", () => {
  it.each([
    { name: "no key", url: "/", want: "tags:" },
    { name: "one value", url: "/?tag=a", want: "tags: a" },
    { name: "repeated key", url: "/?tag=a&tag=b", want: "tags: a|b" },
    {
      name: "a comma is part of the value",
      url: "/?tag=a,b",
      want: "tags: a,b",
    },
    {
      name: "Unicode value",
      url: "/?tag=%C3%B1and%C3%BA",
      want: "tags: ñandú",
    },
  ])("reads $name", async ({ url, want }) => {
    renderProbe(url);

    expect(await screen.findByText(want)).toBeInTheDocument();
  });

  it.each([
    {
      name: "a list as one key per value",
      button: "Dos",
      want: "/?other=x&tag=a&tag=b",
    },
    { name: "an empty list as no key", button: "Ninguna", want: "/?other=x" },
  ])("writes $name", async ({ button, want }) => {
    const history = renderProbe("/?other=x&tag=z");

    await userEvent.click(await screen.findByRole("button", { name: button }));

    await waitFor(() => expect(history.get()).toBe(want));
  });

  it("reads and writes without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderProbe("/?tag=a");
        await userEvent.click(
          await screen.findByRole("button", { name: "Dos" }),
        );
        await screen.findByText("tags: a|b");
      },
      { scenario: "use-search" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
