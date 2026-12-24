import {
  action,
  type Component,
  createOptimisticStore,
  createSignal,
  Loading,
  onFlush,
  refresh,
  Show,
} from "solid-js";
import {
  ActiveConfirmModal,
  ActiveTabs,
  useActiveParam,
} from "~/components/global";
import {
  CreateUpdateIdTypeModal,
  type CreateUpdateIdTypeSchema,
  IdTypeTable,
} from "~/components/idtypes";
import { AdminWrapper, PageSkeleton } from "~/components/layout";
import type { IdType } from "~/models";
import { useNotifications, useSession } from "~/stores";
import { Method, request, runAction } from "~/utils";

const AdminIdTypesView: Component = () => {
  const { canAdmin, canWrite } = useSession();
  const notifications = useNotifications();

  const isActive = useActiveParam("active");
  const [idTypes, setIdTypes] = createOptimisticStore(
    () =>
      request<IdType[]>("id-type", Method.GET, {
        query: {
          active: String(isActive()),
        },
      }),
    [],
  );

  const [createOpen, setCreateOpen] = createSignal(false);
  const [updateIdType, setUpdateIdType] = createSignal<IdType | null>(null);
  const [activeConfirm, setActiveConfirm] = createSignal<{
    target: IdType;
    active: boolean;
  } | null>(null);

  // Modals close right away, not when the request they started settles.
  function closeModal() {
    onFlush(() => {
      setCreateOpen(false);
      setUpdateIdType(null);
    });
  }

  const createIdType = action(function* (values: CreateUpdateIdTypeSchema) {
    if (isActive()) {
      setIdTypes((list) => {
        list.push({
          ...values,
          id: crypto.randomUUID(),
          sortOrder: list.length + 1,
        });
      });
    }
    yield request<IdType>("id-type", Method.POST, { body: values });
    refresh(idTypes);
  });

  const updateIdTypeById = action(function* (
    id: string,
    values: CreateUpdateIdTypeSchema,
  ) {
    setIdTypes((list) => {
      const item = list.find((idType) => idType.id === id);
      if (item) Object.assign(item, values);
    });
    yield request<null>(`id-type/${id}`, Method.PUT, { body: values });
    refresh(idTypes);
  });

  const reorderIdTypes = action(function* (values: IdType[]) {
    setIdTypes(() => values);
    yield request<null>("id-type/order", Method.PATCH, {
      body: {
        items: values.map((item, idx) => ({ id: item.id, order: idx + 1 })),
      },
    });
    refresh(idTypes);
  });

  const setIdTypeActive = action(function* (id: string, active: boolean) {
    setIdTypes((list) => list.filter((idType) => idType.id !== id));
    yield request<null>(`id-type/${id}/active`, Method.PATCH, {
      body: {
        active,
      },
    });
    refresh(idTypes);
  });

  function handleCreate(values: CreateUpdateIdTypeSchema) {
    closeModal();
    return runAction({
      action: () => createIdType(values),
      successMessage: "Tipo de identificación creado",
      notify: notifications,
    });
  }

  function handleUpdate(values: CreateUpdateIdTypeSchema) {
    const target = updateIdType();
    if (!target) {
      return;
    }

    closeModal();
    return runAction({
      action: () => updateIdTypeById(target.id, values),
      successMessage: "Tipo de identificación actualizado",
      notify: notifications,
    });
  }

  function handleReorder(values: IdType[]) {
    return runAction({
      action: () => reorderIdTypes(values),
      notify: notifications,
    });
  }

  async function handleSetActive() {
    const confirm = activeConfirm();
    if (!confirm) {
      return;
    }
    const { target, active } = confirm;

    onFlush(() => setActiveConfirm(null));
    await runAction({
      action: () => setIdTypeActive(target.id, active),
      successMessage: `Tipo de identificación ${active ? "habilitado" : "deshabilitado"}`,
      notify: notifications,
    });
  }

  return (
    <Loading fallback={<PageSkeleton />}>
      <AdminWrapper
        title="Tipos de identificación"
        right={
          <Show when={canWrite()}>
            <button
              type="button"
              class="button is-primary"
              onClick={() => setCreateOpen(true)}
            >
              Agregar tipo de identificación
            </button>
          </Show>
        }
      >
        <ActiveTabs param="active" label="Tipos de identificación" />

        <IdTypeTable
          idTypes={idTypes}
          canAdmin={canAdmin()}
          canWrite={canWrite()}
          isActive={isActive()}
          onUpdate={setUpdateIdType}
          onSetActive={(target, active) => setActiveConfirm({ target, active })}
          onReorder={handleReorder}
        />

        <CreateUpdateIdTypeModal
          open={createOpen() || Boolean(updateIdType())}
          idType={updateIdType()}
          onClose={() => {
            setCreateOpen(false);
            setUpdateIdType(null);
          }}
          onSubmit={updateIdType() ? handleUpdate : handleCreate}
        />

        <ActiveConfirmModal
          noun="tipo de identificación"
          pending={activeConfirm()}
          name={activeConfirm()?.target.label ?? ""}
          onCancel={() => setActiveConfirm(null)}
          onConfirm={handleSetActive}
        />
      </AdminWrapper>
    </Loading>
  );
};

export default AdminIdTypesView;
