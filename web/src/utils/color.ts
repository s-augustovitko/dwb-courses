export type Color =
  | "info"
  | "danger"
  | "link"
  | "warning"
  | "success"
  | "primary"
  | "";

const validColors: Color[] = [
  "info",
  "danger",
  "link",
  "warning",
  "success",
  "primary",
  "",
];

export const colorClass = (options: {
  color?: Color;
  error?: string;
}): string => {
  if (options.error) return "is-danger";
  const color = options.color ?? "";
  return color && validColors.includes(color) ? `is-${color}` : "";
};
