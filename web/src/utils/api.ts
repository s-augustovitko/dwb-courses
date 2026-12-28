import { BASE_URL } from "./constants";

export enum Method {
  GET = "GET",
  POST = "POST",
  PUT = "PUT",
  PATCH = "PATCH",
  DELETE = "DELETE",
}

type ApiRes<T> = {
  data: T;
  success: boolean;
  message: string;
};

export const errorMessageMapping: Record<string, string> = {
  INVALID_LOGIN: "Correo o contraseña inválidos",
  BAD_REQUEST: "Datos del formulario inválidos, por favor revisa los campos",
  UNEXPECTED:
    "Ocurrió un error inesperado, por favor inténtalo de nuevo más tarde",
  UNAUTHORIZED: "Por favor inicia sesión para realizar esa acción",
  PERMISSION: "No tienes permisos para realizar esa acción",
  DUPLICATE: "Ya existe un elemento con esos datos",
  EMAIL_SEND:
    "No se pudo enviar el correo, por favor intenta enviarlo de nuevo",
  LAST_ADMIN: "No se puede modificar o eliminar al último administrador",
  NOT_FOUND: "El elemento solicitado no existe",
  CONFLICT:
    "No se puede realizar la acción en el estado actual. Actualiza la página e inténtalo de nuevo.",
  CART_CHANGED:
    "Los precios de tu inscripción cambiaron. Revisa el nuevo total y vuelve a intentarlo.",
  SELECTION_CHANGED:
    "Tu selección cambió porque el formulario se actualizó. Revisa tus sesiones, comidas y el nuevo total, y vuelve a intentarlo.",
  SELECTION_UNAVAILABLE:
    "Tu selección ya no está disponible (moneda o sesiones). Elige otra y vuelve a intentarlo.",
  RATE_LIMIT:
    "Se excedió el límite de intentos, espera e inténtalo de nuevo más tarde",
};

/** An error answered by the API: `type` is its error code, `message` the Spanish copy. */
export class ApiError extends Error {
  constructor(
    readonly type: string,
    message = errorMessageMapping[type] ?? errorMessageMapping.UNEXPECTED,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export const isApiError = (err: unknown, type: string): boolean =>
  err instanceof ApiError && err.type === type;

/** For `.catch` on a lookup by URL id or token: a malformed one is a 400, an unknown one a 404. */
export function undefinedIfNotFound(err: unknown): undefined {
  if (isApiError(err, "NOT_FOUND") || isApiError(err, "BAD_REQUEST")) {
    return undefined;
  }
  throw err;
}

/** Spanish text for a failed request; anything that is not an ApiError gets the generic copy. */
export const errorText = (err: unknown): string =>
  err instanceof ApiError ? err.message : errorMessageMapping.UNEXPECTED;

/** A query value; a list is sent as one repeated key per item (`?status=A&status=B`). */
export type Query = Record<string, string | string[]>;

export function toSearchParams(query: Query = {}): URLSearchParams {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query)) {
    for (const item of [value].flat()) params.append(key, item);
  }
  return params;
}

/** The URL of an API path, also for links the browser follows itself (downloads). */
export const apiUrl = (path: string, query?: Query) =>
  `${BASE_URL}/${path}?${toSearchParams(query)}`;

/** Dispatched on `window` when the API answers 401, so the session can check itself again. */
export const UNAUTHORIZED_EVENT = "api:unauthorized";

type RequestOptions = {
  query?: Query;
  body?: Record<string, unknown>;
  headers?: Record<string, string>;
};

export async function request<T>(
  path: string,
  method: Method,
  options: RequestOptions = {},
): Promise<T> {
  const init: RequestInit = {
    method,
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
  };

  if (
    options.body &&
    [Method.POST, Method.PUT, Method.PATCH].includes(method)
  ) {
    init.body = JSON.stringify(options.body);
  }

  let response: Response;
  try {
    response = await fetch(apiUrl(path, options.query), init);
  } catch {
    throw new ApiError("UNEXPECTED");
  }
  if (response.status === 401) {
    window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
  }

  let data: ApiRes<T>;
  try {
    data = await response.json();
  } catch {
    throw new ApiError("UNEXPECTED");
  }

  if (!data.success || !response.ok) {
    throw new ApiError(data.message);
  }

  return data.data;
}
