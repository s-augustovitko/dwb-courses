import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Toast } from "~/components/layout";
import {
  NotificationProvider,
  type NotificationStore,
  useNotifications,
} from "./notification";

function renderToasts() {
  let store: NotificationStore | undefined;
  const Capture = () => {
    store = useNotifications();
    return null;
  };
  render(() => (
    <NotificationProvider>
      <Capture />
      <Toast />
    </NotificationProvider>
  ));
  if (!store) throw new Error("store not provided");
  return store;
}

describe("notifications", () => {
  it.each([
    { name: "info", input: "info" as const, want: "is-info" },
    { name: "warning", input: "warning" as const, want: "is-warning" },
    { name: "error", input: "error" as const, want: "is-danger" },
  ])("shows a $name toast with its color", async ({ input, want }) => {
    const store = renderToasts();

    store[input]("Guardado");

    expect(await screen.findByRole("alert")).toHaveClass("notification", want);
    expect(screen.getByRole("alert")).toHaveTextContent("Guardado");
  });

  it("hides a toast after five seconds", async () => {
    vi.useFakeTimers();
    const store = renderToasts();

    store.info("Guardado");
    await vi.advanceTimersByTimeAsync(4999);
    expect(screen.getByRole("alert")).toBeInTheDocument();

    await vi.advanceTimersByTimeAsync(1);
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("removes a toast when clicked, keeping the others", async () => {
    const store = renderToasts();
    store.info("Primero");
    store.error("Segundo");

    await userEvent.click(await screen.findByText("Primero"));

    expect(screen.queryByText("Primero")).not.toBeInTheDocument();
    expect(screen.getByText("Segundo")).toBeInTheDocument();
  });
});
