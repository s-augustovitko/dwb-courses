import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it, vi } from "vitest";
import { PieChart } from "./PieChart";

// jsdom never lays out, so the chart gets its width from this observer.
class SizedObserver {
  constructor(private callback: ResizeObserverCallback) {}
  observe() {
    queueMicrotask(() =>
      this.callback(
        [{ contentRect: { width: 600 } } as ResizeObserverEntry],
        this as unknown as ResizeObserver,
      ),
    );
  }
  unobserve() {}
  disconnect() {}
}

describe("PieChart", () => {
  it.each([
    { name: "a light slice", text: "7", want: "var(--bulma-warning-invert)" },
    { name: "a dark slice", text: "3", want: "var(--bulma-link-invert)" },
  ])("contrasts the number with $name", async ({ text, want }) => {
    vi.stubGlobal("ResizeObserver", SizedObserver);
    render(() => (
      <PieChart
        title="Personas"
        slices={[
          { name: "Pendiente", color: "warning", value: 7 },
          { name: "Pagado", color: "success", value: 0 },
          { name: "Reembolso parcial", color: "link", value: 3 },
        ]}
      />
    ));

    const label = await screen.findByText(text);

    expect(label.style.getPropertyValue("--ct-label-color")).toBe(want);
  });
});
