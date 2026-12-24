import { type Component, For, Show } from "solid-js";
import {
  EditButton,
  EmptyTableText,
  RemoveButton,
  SortHeader,
} from "~/components/global";
import { roleMap, type User } from "~/models";
import { formatDate, type SortDir } from "~/utils";

type SortKey = keyof User;

type Props = {
  users: User[];
  currentUserId?: string;
  emptyText: string;

  sortKey: SortKey | "";
  sortDir: SortDir;
  onSort: (key: SortKey) => void;

  onUpdateRole: (user: User) => void;
  onDelete: (user: User) => void;
};

const columns: { key: SortKey; label: string }[] = [
  { key: "name", label: "Nombre" },
  { key: "email", label: "Correo" },
  { key: "role", label: "Rol" },
  { key: "createdAt", label: "Creado" },
];

export const UserTable: Component<Props> = (props) => (
  <div class="table-container">
    <table class="table is-fullwidth is-hoverable mb-0">
      <thead>
        <tr>
          <For each={columns}>
            {(column) => (
              <SortHeader
                label={column.label}
                column={column.key}
                sortKey={props.sortKey}
                sortDir={props.sortDir}
                onSort={props.onSort}
              />
            )}
          </For>
          <th>Acciones</th>
        </tr>
      </thead>

      <tbody>
        <For each={props.users}>
          {(user) => (
            <tr>
              <td>{user.name}</td>
              <td>{user.email}</td>
              <td>
                <span
                  class={["tag is-info", { "is-light": user.role !== "ADMIN" }]}
                >
                  {roleMap[user.role]}
                </span>
              </td>
              <td>{formatDate(user.createdAt)}</td>
              <td>
                <Show when={user.id !== props.currentUserId}>
                  <div class="buttons">
                    <EditButton
                      name={`rol de ${user.name}`}
                      title="Editar rol"
                      onClick={() => props.onUpdateRole(user)}
                    />
                    <RemoveButton
                      verb="Eliminar"
                      name={user.name}
                      onClick={() => props.onDelete(user)}
                    />
                  </div>
                </Show>
              </td>
            </tr>
          )}
        </For>
      </tbody>
    </table>
    <EmptyTableText empty={props.users.length === 0} text={props.emptyText} />
  </div>
);
