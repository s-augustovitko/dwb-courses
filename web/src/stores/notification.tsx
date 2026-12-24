import {
  createContext,
  createStore,
  createUniqueId,
  type ParentProps,
  useContext,
} from "solid-js";

type NotificationItem = {
  id: string;
  title: string;
  type: "info" | "warning" | "error";
};

const VISIBLE_MS = 5000;

function createNotificationStore() {
  const [items, setItems] = createStore<NotificationItem[]>([]);

  function removeItem(id: string) {
    setItems((list) => list.filter((item) => item.id !== id));
  }

  function addItem(title: string, type: NotificationItem["type"]) {
    const id = createUniqueId();
    setItems((list) => {
      list.push({ id, title, type });
    });
    setTimeout(() => removeItem(id), VISIBLE_MS);
    return id;
  }

  return {
    getItems(): NotificationItem[] {
      return items;
    },
    removeItem,
    info: (title: string) => addItem(title, "info"),
    warning: (title: string) => addItem(title, "warning"),
    error: (title: string) => addItem(title, "error"),
  };
}

export type NotificationStore = ReturnType<typeof createNotificationStore>;

const NotificationContext = createContext<NotificationStore>();

export function NotificationProvider(props: ParentProps) {
  const store = createNotificationStore();

  return (
    <NotificationContext value={store}>{props.children}</NotificationContext>
  );
}

export function useNotifications(): NotificationStore {
  return useContext(NotificationContext);
}
