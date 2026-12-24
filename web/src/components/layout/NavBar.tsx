import { useLocation, useNavigate } from "@solidjs/router";
import {
  type Component,
  createSignal,
  createUniqueId,
  For,
  Show,
} from "solid-js";
import { IconPower } from "~/components/icons";
import { useSession } from "~/stores";

type Route =
  | { name: string; path: string }
  | { name: string; children: { path: string; name: string }[] };

type Props = {
  basePath: string;
  routes: Route[];
};

const joinPaths = (base: string, path: string) => {
  const fullPath = `${base}/${path}`.replace(/\/+/g, "/");
  return fullPath.length > 1 && fullPath.endsWith("/")
    ? fullPath.slice(0, -1)
    : fullPath;
};

type DropdownItem = { name: string; href: string };

/** A disclosure: the button opens its links; navigating or leaving it closes them. */
const NavDropdown: Component<{ name: string; items: DropdownItem[] }> = (
  props,
) => {
  const location = useLocation();
  const menuId = createUniqueId();
  const [open, setOpen] = createSignal((): boolean => {
    location.pathname;
    return false;
  });

  const isSelected = (href: string) => location.pathname === href;

  return (
    <div
      class={["navbar-item has-dropdown", { "is-active": open() }]}
      onFocusOut={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
          setOpen(false);
        }
      }}
    >
      <button
        type="button"
        class={[
          "navbar-link",
          { "is-selected": props.items.some((item) => isSelected(item.href)) },
        ]}
        aria-expanded={open() ? "true" : "false"}
        aria-controls={menuId}
        onClick={() => setOpen((v) => !v)}
      >
        {props.name}
      </button>

      {/* Bulma always shows a dropdown in the mobile menu; hidden there too while closed. */}
      <div
        id={menuId}
        class={["navbar-dropdown", { "is-hidden-touch": !open() }]}
      >
        <For each={props.items}>
          {(item) => (
            <a
              class={["navbar-item", { "is-selected": isSelected(item.href) }]}
              href={item.href}
            >
              {item.name}
            </a>
          )}
        </For>
      </div>
    </div>
  );
};

export const NavBar: Component<Props> = (props) => {
  const { logOut, isLoggedIn } = useSession();
  const location = useLocation();
  const navigate = useNavigate();

  // Derived from the path, so the burger menu closes on every navigation.
  const [navbarActive, setNavbarActive] = createSignal((): boolean => {
    location.pathname;
    return false;
  });

  const isSelected = (path: string) =>
    location.pathname === joinPaths(props.basePath, path);

  return (
    <nav class="navbar is-light" aria-label="Navegación principal">
      <div class="navbar-brand">
        <a class="navbar-item" href={joinPaths(props.basePath, "")}>
          <img src="/dwb-logo.webp" alt="Logo de Budismo Camino del Diamante" />
        </a>

        <button
          type="button"
          class={["navbar-burger", { "is-active": navbarActive() }]}
          aria-label="Menú"
          aria-expanded={navbarActive() ? "true" : "false"}
          data-target="navbarBasic"
          onClick={() => setNavbarActive((v) => !v)}
        >
          <span aria-hidden="true" />
          <span aria-hidden="true" />
          <span aria-hidden="true" />
          <span aria-hidden="true" />
        </button>
      </div>

      <div
        id="navbarBasic"
        class={["navbar-menu", { "is-active": navbarActive() }]}
      >
        <div class="navbar-end">
          <For each={props.routes}>
            {(item) =>
              "children" in item ? (
                <NavDropdown
                  name={item.name}
                  items={item.children.map((child) => ({
                    name: child.name,
                    href: joinPaths(props.basePath, child.path),
                  }))}
                />
              ) : (
                <a
                  class={[
                    "navbar-item",
                    { "is-selected": isSelected(item.path) },
                  ]}
                  href={joinPaths(props.basePath, item.path)}
                >
                  {item.name}
                </a>
              )
            }
          </For>

          <Show when={isLoggedIn()}>
            <button
              type="button"
              class="navbar-item"
              aria-label="Cerrar sesión"
              onClick={() => logOut(() => navigate(props.basePath))}
            >
              <span class="icon-text">
                <IconPower title="Cerrar sesión" class="has-text-danger" />
                <span class="is-hidden-desktop">Cerrar sesión</span>
              </span>
            </button>
          </Show>
        </div>
      </div>
    </nav>
  );
};
