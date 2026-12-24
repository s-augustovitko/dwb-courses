import { type Component, Show } from "solid-js";
import { Modal, ModalFooter } from "~/components/global";
import { LinesSkeleton } from "./Skeleton";

type Props = {
  title: string;
  submitLabel: string;
  /** Skeleton lines while the modal's data loads. */
  lines: number;
  /** Spanish text of the load error, once it failed. */
  error?: string;
  onClose: () => void;
};

/** A modal whose data is still loading, or could not load. */
export const ModalPlaceholder: Component<Props> = (props) => (
  <Modal
    open
    title={props.title}
    onClose={props.onClose}
    footer={
      <ModalFooter
        submitLabel={props.submitLabel}
        disabled
        onCancel={props.onClose}
      />
    }
  >
    <Show when={props.error} fallback={<LinesSkeleton lines={props.lines} />}>
      <p>{props.error}</p>
    </Show>
  </Modal>
);
