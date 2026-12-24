import {
  action,
  createContext,
  createSignal,
  onSettled,
  type ParentProps,
  refresh,
  useContext,
} from "solid-js";
import {
  isApiError,
  Method,
  request,
  runAction,
  UNAUTHORIZED_EVENT,
} from "~/utils";
import { useNotifications } from "./notification";

type Permission = "READ" | "WRITE" | "ADMIN";

type ValidateResponse = {
  id: string;
  permissions: Permission[];
};

async function checkSession(): Promise<ValidateResponse | null> {
  try {
    return await request<ValidateResponse>("auth/validate", Method.GET);
  } catch (err) {
    if (isApiError(err, "UNAUTHORIZED")) return null;
    throw err;
  }
}

function createSessionStore() {
  const notifications = useNotifications();

  // auth/validate itself answers 401 when logged out: a 401 met while it runs is no expiry.
  let checking = false;
  const [session, setSession] = createSignal(
    async () => {
      checking = true;
      try {
        return await checkSession();
      } finally {
        checking = false;
      }
    },
    { name: "session" },
  );

  // Only the first check suspends the page; a refresh keeps it on screen.
  const refetch = () => {
    refresh(session);
  };

  // A 401 means the session expired: check again so the login form shows.
  onSettled(() => {
    const onUnauthorized = () => {
      if (!checking) refetch();
    };
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
  });

  const hasPermission = (permission: Permission) =>
    session()?.permissions.includes(permission) ?? false;

  const logOut = action(function* () {
    yield request<null>("auth/logout", Method.DELETE);
    setSession(null);
  });

  return {
    isLoggedIn: (): boolean => Boolean(session()),
    userId: (): string | undefined => session()?.id,
    canWrite: (): boolean => hasPermission("WRITE"),
    canAdmin: (): boolean => hasPermission("ADMIN"),
    logOut: (onSuccess: () => void) =>
      runAction({ action: logOut, notify: notifications, onSuccess }),
    refetch,
  };
}

type SessionStore = ReturnType<typeof createSessionStore>;

const SessionContext = createContext<SessionStore>();

export function SessionProvider(props: ParentProps) {
  const store = createSessionStore();

  return <SessionContext value={store}>{props.children}</SessionContext>;
}

export function useSession(): SessionStore {
  return useContext(SessionContext);
}
