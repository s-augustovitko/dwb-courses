import {
  action,
  type Component,
  createOptimisticStore,
  createSignal,
  onFlush,
  refresh,
  Show,
} from "solid-js";
import { ConfirmModal, Input, Pagination } from "~/components/global";
import { AccessDenied, AdminWrapper } from "~/components/layout";
import {
  CreateUserModal,
  type CreateUserSchema,
  UpdateRoleModal,
  type UpdateUserRoleSchema,
  UserTable,
} from "~/components/users";
import { roleMap, type User } from "~/models";
import { useNotifications, useSession } from "~/stores";
import {
  createLocalTable,
  emptyListText,
  Method,
  request,
  runAction,
} from "~/utils";

const AdminUsersView: Component = () => {
  const { canAdmin } = useSession();

  return (
    <Show when={canAdmin()} fallback={<AccessDenied title="Usuarios" />}>
      <AdminUsersContent />
    </Show>
  );
};

const AdminUsersContent: Component = () => {
  const notifications = useNotifications();
  const { userId } = useSession();

  const [users, setUsers] = createOptimisticStore(
    () => request<User[]>("user", Method.GET),
    [],
  );
  const table = createLocalTable(
    () => users,
    ["name", "email", (user) => roleMap[user.role]],
  );

  const [createOpen, setCreateOpen] = createSignal(false);
  const [updateUser, setUpdateUser] = createSignal<User | null>(null);
  const [deleteUser, setDeleteUser] = createSignal<User | null>(null);

  // The API sets the password and sends it by email, so the new row waits for its answer.
  const createUser = action(function* (values: CreateUserSchema) {
    const created: User = yield request<User>("auth/create-user", Method.POST, {
      body: values,
    });
    setUsers((list) => {
      list.push(created);
    });
    refresh(users);
  });

  const updateUserRole = action(function* (
    id: string,
    values: UpdateUserRoleSchema,
  ) {
    setUsers((list) => {
      const item = list.find((user) => user.id === id);
      if (item) item.role = values.role;
    });
    yield request<null>(`user/${id}/role`, Method.PATCH, {
      body: {
        role: values.role,
      },
    });
    refresh(users);
  });

  const deleteUserById = action(function* (id: string) {
    setUsers((list) => list.filter((user) => user.id !== id));
    yield request<null>(`user/${id}`, Method.DELETE);
    refresh(users);
  });

  async function handleCreateUserSubmit(values: CreateUserSchema) {
    await runAction({
      action: () => createUser(values),
      onSuccess: () => onFlush(() => setCreateOpen(false)),
      successMessage: "Usuario creado, se envió un correo con sus credenciales",
      notify: notifications,
    });
  }

  function handleUpdateRole(values: UpdateUserRoleSchema) {
    const target = updateUser();
    if (!target) {
      return;
    }

    onFlush(() => setUpdateUser(null));
    return runAction({
      action: () => updateUserRole(target.id, values),
      successMessage: "Rol actualizado",
      notify: notifications,
    });
  }

  async function handleDelete() {
    const target = deleteUser();
    if (!target) {
      return;
    }

    onFlush(() => setDeleteUser(null));
    await runAction({
      action: () => deleteUserById(target.id),
      successMessage: "Usuario eliminado",
      notify: notifications,
    });
  }

  return (
    <AdminWrapper
      title="Usuarios"
      left={
        <Input
          name="search"
          label="Buscar"
          type="text"
          value={table.search()}
          onInput={(e) => table.setSearch(e.currentTarget.value)}
        />
      }
      right={
        <button
          type="button"
          class="button is-primary"
          onClick={() => setCreateOpen(true)}
        >
          Crear usuario
        </button>
      }
    >
      <UserTable
        users={table.paged()}
        currentUserId={userId()}
        emptyText={emptyListText(table.search(), "No hay usuarios")}
        sortKey={table.sortKey()}
        sortDir={table.sortDir()}
        onSort={table.sortBy}
        onUpdateRole={setUpdateUser}
        onDelete={setDeleteUser}
      />

      <Pagination
        page={table.page()}
        totalPages={table.totalPages()}
        onPageChange={table.setPage}
      />

      <CreateUserModal
        open={createOpen()}
        onClose={() => setCreateOpen(false)}
        onSubmit={handleCreateUserSubmit}
      />

      <UpdateRoleModal
        open={Boolean(updateUser())}
        user={updateUser()}
        onClose={() => setUpdateUser(null)}
        onSubmit={handleUpdateRole}
      />

      <ConfirmModal
        open={Boolean(deleteUser())}
        title="Eliminar usuario"
        message={`¿Seguro que deseas eliminar a ${deleteUser()?.name ?? ""}?`}
        confirmLabel="Eliminar"
        danger
        onCancel={() => setDeleteUser(null)}
        onConfirm={handleDelete}
      />
    </AdminWrapper>
  );
};

export default AdminUsersView;
