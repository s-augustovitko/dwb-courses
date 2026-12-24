import dayjs from "dayjs";
import * as v from "valibot";
import { MAX_CENTS } from "./constants";
import { ISO_4217_CODES } from "./iso4217";
import { centsToDecimal, parseMoneyToCents } from "./money";

export const REQUIRED = "Este campo es requerido";

/** Backend `max=N` on text: counts code points, as Go counts runes. */
export const maxCodePoints = (max: number) =>
  v.check(
    (text: string) => [...text].length <= max,
    `Máximo ${max} caracteres`,
  );

/** Backend `min=N` on text: counts code points, as Go counts runes. */
export const minCodePoints = (
  min: number,
  message = `Mínimo ${min} caracteres`,
) => v.check((text: string) => [...text].length >= min, message);

// The white space Go's strings.Fields splits on (unicode.IsSpace).
const GO_SPACE = /[\t\n\v\f\r\u0085\p{Zs}\p{Zl}\p{Zp}]+/u;

// Rejects control characters, line/paragraph separators and bidi controls,
// like the backend singleline tag.
const isForbiddenChar = (char: string) => {
  const code = char.codePointAt(0) ?? 0;
  return (
    /[\p{Cc}\p{Zl}\p{Zp}]/u.test(char) ||
    (code >= 0x202a && code <= 0x202e) ||
    (code >= 0x2066 && code <= 0x2069)
  );
};

export const isSingleLine = (value: string) =>
  ![...value].some(isForbiddenChar);

const isMultiLine = (value: string) =>
  isSingleLine(value.replace(/[\t\n\r]/g, ""));

/** Backend `singleline`, without trimming (e.g. passwords). */
export const singleLine = () =>
  v.check(
    isSingleLine,
    "No puede contener saltos de línea ni caracteres especiales",
  );

/** Required single-line text (backend `required,trimmed,singleline`), trimmed on submit. */
export const requiredText = (max: number) =>
  v.pipe(
    v.string(),
    v.trim(),
    v.nonEmpty(REQUIRED),
    maxCodePoints(max),
    singleLine(),
  );

/** Optional single-line text (backend `trimmed,singleline`). */
export const optionalText = (max: number) =>
  v.pipe(v.string(), v.trim(), maxCodePoints(max), singleLine());

/** Search text (backend `max=N,trimmed,singleline,maxwords=M`), trimmed. */
export const searchText = (max: number, maxWords: number) =>
  v.pipe(
    optionalText(max),
    v.check(
      (text) => text.split(GO_SPACE).filter(Boolean).length <= maxWords,
      `Máximo ${maxWords} palabras`,
    ),
  );

/** Optional text that may span lines (backend `trimmed,multiline`). */
export const multilineText = (max: number) =>
  v.pipe(
    v.string(),
    v.trim(),
    maxCodePoints(max),
    v.check(isMultiLine, "Contiene caracteres no permitidos"),
  );

// Mirrors emailPattern in internal/validate/rules.go.
const EMAIL_PATTERN =
  /^[a-z0-9!#$%&'*+/=?^_`{|}~-]+(?:\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*@(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z](?:[a-z0-9-]*[a-z0-9])$/;
const INVALID_EMAIL = "Correo inválido";

/** Required email, trimmed and lowercased (backend `emailaddress,max=254`). */
export const emailField = () =>
  v.pipe(
    v.string(),
    v.trim(),
    v.toLowerCase(),
    v.nonEmpty(REQUIRED),
    maxCodePoints(254),
    v.regex(EMAIL_PATTERN, INVALID_EMAIL),
  );

export const optionalEmailField = () =>
  v.pipe(
    v.string(),
    v.trim(),
    v.toLowerCase(),
    maxCodePoints(254),
    v.check((text) => text === "" || EMAIL_PATTERN.test(text), INVALID_EMAIL),
  );

export const priceField = () =>
  v.pipe(
    v.string(),
    v.trim(),
    v.nonEmpty(REQUIRED),
    v.check((text) => parseMoneyToCents(text) !== null, moneyError(MAX_CENTS)),
  );

const moneyHint = (maxCents: number) =>
  `Máximo ${centsToDecimal(maxCents)}, hasta 2 decimales`;

export const moneyError = (maxCents: number) =>
  `Monto inválido. ${moneyHint(maxCents)}`;

export const amountField = (params: {
  maxCents: number;
  maxMessage: string;
  optional?: boolean;
}) => {
  const cents = (text: string) => parseMoneyToCents(text);
  const isEmptyOptional = (text: string) =>
    Boolean(params.optional) && text === "";

  return v.pipe(
    v.string(),
    v.trim(),
    v.check((text) => isEmptyOptional(text) || text !== "", REQUIRED),
    v.check(
      (text) => isEmptyOptional(text) || cents(text) !== null,
      moneyError(Math.min(params.maxCents, MAX_CENTS)),
    ),
    v.check(
      (text) => isEmptyOptional(text) || (cents(text) ?? 0) > 0,
      "Debe ser mayor a 0",
    ),
    v.check(
      (text) => isEmptyOptional(text) || (cents(text) ?? 0) <= params.maxCents,
      params.maxMessage,
    ),
  );
};

/** Whether trimmed text is empty or an amount from 0 up to maxCents. */
export function isOptionalMoney(text: string, maxCents: number): boolean {
  if (text === "") return true;
  const cents = parseMoneyToCents(text);
  return cents !== null && cents <= maxCents;
}

/** Empty, or an amount from 0 up to maxCents. */
export const optionalMoneyField = (maxCents: number) =>
  v.pipe(
    v.string(),
    v.trim(),
    v.check((text) => isOptionalMoney(text, maxCents), moneyError(maxCents)),
  );

/** Like inDateRange in internal/validate/rules.go: within a year and a day of now, either way. */
export function isInDateRange(value: string): boolean {
  const date = dayjs(value);
  const now = dayjs();
  return (
    !date.isBefore(now.subtract(1, "year").subtract(1, "day")) &&
    !date.isAfter(now.add(1, "year").add(1, "day"))
  );
}

export const DATE_RANGE_MESSAGE =
  "La fecha debe estar entre hace un año y dentro de un año";

export const isValidDate = (value: string) => dayjs(value).isValid();

/** Required date in that window (backend `validate.CheckDate`); the edited item may keep its saved one. */
export const requiredDate = (savedDate = "") =>
  v.pipe(
    v.string(),
    v.nonEmpty(REQUIRED),
    v.check(isValidDate, "Fecha inválida"),
    v.check(
      (value) => value === savedDate || isInDateRange(value),
      DATE_RANGE_MESSAGE,
    ),
  );

/** Backend `iso4217`: an active ISO 4217 code, e.g. PEN. */
export const currencyCode = (message?: string) =>
  v.pipe(
    v.string(),
    v.check((code) => ISO_4217_CODES.has(code), message),
  );

/** Ids of the chosen sessions or meals (backend `unique,max=100`). */
export const itemIdsField = () =>
  v.pipe(
    v.array(v.string()),
    v.maxLength(100, "Máximo 100 elementos"),
    v.check((ids) => new Set(ids).size === ids.length, "No se pueden repetir"),
  );
