import { render } from "@solidjs/testing-library";
import { createSignal, flush } from "solid-js";
import { describe, expect, it } from "vitest";
import { usePageTitle } from "./pageTitle";

const Page = (props: { title: string }) => {
  usePageTitle(() => props.title);
  return null;
};

describe("usePageTitle", () => {
  it.each([
    {
      name: "a page title",
      input: "Monedas",
      want: "Monedas | Budismo Camino del Diamante Perú",
    },
    {
      name: "Unicode",
      input: "Configuración ñ",
      want: "Configuración ñ | Budismo Camino del Diamante Perú",
    },
    { name: "empty", input: "", want: "Budismo Camino del Diamante Perú" },
  ])("names the browser tab after the page: $name", ({ input, want }) => {
    render(() => <Page title={input} />);
    flush();

    expect(document.title).toBe(want);
  });

  it("follows a title that changes", () => {
    const [title, setTitle] = createSignal("Formularios");
    render(() => <Page title={title()} />);

    setTitle("Curso de Verano");
    flush();

    expect(document.title).toBe(
      "Curso de Verano | Budismo Camino del Diamante Perú",
    );
  });
});
