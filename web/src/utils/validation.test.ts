import dayjs from "dayjs";
import * as v from "valibot";
import { describe, expect, it } from "vitest";
import {
  amountField,
  currencyCode,
  emailField,
  isSingleLine,
  maxCodePoints,
  minCodePoints,
  multilineText,
  optionalEmailField,
  optionalMoneyField,
  optionalText,
  priceField,
  REQUIRED,
  requiredDate,
  requiredText,
  searchText,
} from "./validation";

const firstError = (schema: v.GenericSchema, input: unknown) =>
  v.safeParse(schema, input).issues?.[0]?.message;

describe("isSingleLine", () => {
  it.each([
    { name: "plain text", input: "Hola mundo", want: true },
    { name: "accents", input: "Año ñandú", want: true },
    { name: "new line", input: "a\nb", want: false },
    { name: "tab", input: "a\tb", want: false },
    { name: "bidi override", input: "a\u202Eb", want: false },
    { name: "line separator", input: "a\u2028b", want: false },
  ])("$name", ({ input, want }) => {
    expect(isSingleLine(input)).toBe(want);
  });
});

describe("text fields", () => {
  it.each([
    { name: "valid", schema: requiredText(5), input: " DNI ", want: undefined },
    { name: "empty", schema: requiredText(5), input: "  ", want: REQUIRED },
    {
      name: "too long",
      schema: requiredText(3),
      input: "abcd",
      want: "Máximo 3 caracteres",
    },
    {
      name: "new line",
      schema: requiredText(10),
      input: "a\nb",
      want: "No puede contener saltos de línea ni caracteres especiales",
    },
    {
      name: "multiline allows new lines",
      schema: multilineText(10),
      input: "a\nb",
      want: undefined,
    },
    {
      name: "multiline rejects bidi",
      schema: multilineText(10),
      input: "a\u202Eb",
      want: "Contiene caracteres no permitidos",
    },
  ])("$name", ({ schema, input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });

  it("trims required text", () => {
    expect(v.parse(requiredText(5), " DNI ")).toBe("DNI");
  });
});

describe("maxCodePoints", () => {
  const schema = v.pipe(v.string(), maxCodePoints(3));

  it.each([
    { name: "empty", input: "", want: undefined },
    { name: "at the limit", input: "abc", want: undefined },
    { name: "one past the limit", input: "abcd", want: "Máximo 3 caracteres" },
    { name: "emoji at the limit", input: "😀😀😀", want: undefined },
    {
      name: "emoji one past the limit",
      input: "😀😀😀😀",
      want: "Máximo 3 caracteres",
    },
    // Go counts the letter and its combining accent as two runes.
    {
      name: "combining accents count apart",
      input: "e\u0301e\u0301",
      want: "Máximo 3 caracteres",
    },
  ])("$name", ({ input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });
});

describe("minCodePoints", () => {
  const schema = v.pipe(v.string(), minCodePoints(3));

  it.each([
    { name: "empty", input: "", want: "Mínimo 3 caracteres" },
    { name: "one below the limit", input: "ab", want: "Mínimo 3 caracteres" },
    { name: "at the limit", input: "abc", want: undefined },
    { name: "emoji at the limit", input: "😀😀😀", want: undefined },
    // Two emoji are four UTF-16 units but two code points.
    {
      name: "emoji below the limit",
      input: "😀😀",
      want: "Mínimo 3 caracteres",
    },
    {
      name: "combining accents count apart",
      input: "e\u0301e",
      want: undefined,
    },
  ])("$name", ({ input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });
});

describe("text lengths count code points", () => {
  const emoji = (count: number) => "😀".repeat(count);

  it.each([
    { name: "required at the limit", schema: requiredText(100), count: 100 },
    { name: "optional at the limit", schema: optionalText(100), count: 100 },
    { name: "multiline at the limit", schema: multilineText(100), count: 100 },
    { name: "search at the limit", schema: searchText(100, 10), count: 100 },
  ])("$name accepts emoji", ({ schema, count }) => {
    expect(firstError(schema, emoji(count))).toBeUndefined();
  });

  it.each([
    { name: "required", schema: requiredText(100) },
    { name: "optional", schema: optionalText(100) },
    { name: "multiline", schema: multilineText(100) },
    { name: "search", schema: searchText(100, 10) },
  ])("$name rejects one emoji past the limit", ({ schema }) => {
    expect(firstError(schema, emoji(101))).toBe("Máximo 100 caracteres");
  });
});

describe("searchText", () => {
  const schema = searchText(100, 10);
  const words = (count: number) => Array(count).fill("ñandú").join(" ");

  it.each([
    { name: "empty", input: "", want: undefined },
    { name: "only spaces", input: "   ", want: undefined },
    { name: "100 characters", input: "a".repeat(100), want: undefined },
    {
      name: "101 characters",
      input: "a".repeat(101),
      want: "Máximo 100 caracteres",
    },
    { name: "100 accented letters", input: "ñ".repeat(100), want: undefined },
    {
      name: "101 accented letters",
      input: "ñ".repeat(101),
      want: "Máximo 100 caracteres",
    },
    {
      name: "100 characters once trimmed",
      input: ` ${"a".repeat(100)} `,
      want: undefined,
    },
    { name: "10 words", input: words(10), want: undefined },
    { name: "11 words", input: words(11), want: "Máximo 10 palabras" },
    {
      name: "10 words with repeated spaces",
      input: `a  b   c d e f g h i j`,
      want: undefined,
    },
    // Go's strings.Fields doesn't split on a zero-width no-break space.
    {
      name: "10 words joined by zero-width no-break spaces",
      input: `${words(10)}\uFEFFb`,
      want: undefined,
    },
    {
      name: "11 words split by no-break spaces",
      input: Array(11).fill("a").join("\u00A0"),
      want: "Máximo 10 palabras",
    },
    {
      name: "new line",
      input: "ana\nmaría",
      want: "No puede contener saltos de línea ni caracteres especiales",
    },
  ])("$name", ({ input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });

  it("trims the text", () => {
    expect(v.parse(schema, "  ana  ")).toBe("ana");
  });
});

describe("email fields", () => {
  it("lowercases and trims an email", () => {
    expect(v.parse(emailField(), " Ana@Example.COM ")).toBe("ana@example.com");
  });

  it.each([
    { name: "required empty", schema: emailField(), input: "", want: REQUIRED },
    {
      name: "required invalid",
      schema: emailField(),
      input: "ana",
      want: "Correo inválido",
    },
    {
      name: "required not ascii",
      schema: emailField(),
      input: "ſ@example.com",
      want: "Correo inválido",
    },
    {
      name: "optional not ascii",
      schema: optionalEmailField(),
      input: "ſ@example.com",
      want: "Correo inválido",
    },
    {
      name: "optional empty",
      schema: optionalEmailField(),
      input: "",
      want: undefined,
    },
    {
      name: "optional invalid",
      schema: optionalEmailField(),
      input: "ana@",
      want: "Correo inválido",
    },
  ])("$name", ({ schema, input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });
});

// The same cases as TestEmailAddress in internal/validate/rules_test.go.
describe("email format", () => {
  it.each([
    { name: "simple", input: "ana@example.com", want: true },
    { name: "apostrophe", input: "o'brien@example.com", want: true },
    { name: "plus and dots", input: "ana.maria+x@mail.example.pe", want: true },
    {
      name: "hyphens in the domain",
      input: "ana@a--b.example.com",
      want: true,
    },
    { name: "punycode domain", input: "ana@example.xn--p1ai", want: true },
    { name: "no domain dot", input: "ana@example", want: false },
    { name: "one letter ending", input: "ana@example.c", want: false },
    { name: "numeric ending", input: "ana@127.0.0.1", want: false },
    { name: "two dots together", input: "ana..maria@example.com", want: false },
    { name: "leading dot", input: ".ana@example.com", want: false },
    { name: "domain starting with a hyphen", input: "ana@-a.com", want: false },
    { name: "underscore in the domain", input: "ana@a_b.com", want: false },
    { name: "quoted name", input: '"ana maria"@example.com', want: false },
    { name: "with a display name", input: "ana <a@example.com>", want: false },
    { name: "accent", input: "añá@example.com", want: false },
  ])("$name", ({ input, want }) => {
    expect(v.safeParse(emailField(), input).success).toBe(want);
    expect(v.safeParse(optionalEmailField(), input).success).toBe(want);
  });
});

describe("money fields", () => {
  const amount = amountField({ maxCents: 5000, maxMessage: "Máximo 50" });
  const optionalAmount = amountField({
    maxCents: 5000,
    maxMessage: "Máximo 50",
    optional: true,
  });

  it.each([
    {
      name: "price valid",
      schema: priceField(),
      input: "10.50",
      want: undefined,
    },
    { name: "price empty", schema: priceField(), input: "", want: REQUIRED },
    {
      name: "price invalid",
      schema: priceField(),
      input: "1.234",
      want: "Monto inválido. Máximo 1000000.00, hasta 2 decimales",
    },
    { name: "amount valid", schema: amount, input: "20", want: undefined },
    { name: "amount empty", schema: amount, input: "", want: REQUIRED },
    {
      name: "amount zero",
      schema: amount,
      input: "0",
      want: "Debe ser mayor a 0",
    },
    { name: "amount over max", schema: amount, input: "51", want: "Máximo 50" },
    {
      name: "optional amount empty",
      schema: optionalAmount,
      input: "",
      want: undefined,
    },
    {
      name: "optional money empty",
      schema: optionalMoneyField(100),
      input: "",
      want: undefined,
    },
    {
      name: "optional money zero",
      schema: optionalMoneyField(100),
      input: "0",
      want: undefined,
    },
    {
      name: "optional money over max",
      schema: optionalMoneyField(100),
      input: "2",
      want: "Monto inválido. Máximo 1.00, hasta 2 decimales",
    },
  ])("$name", ({ schema, input, want }) => {
    expect(firstError(schema, input)).toBe(want);
  });
});

describe("currencyCode", () => {
  it.each([
    { name: "three uppercase letters", input: "PEN", want: undefined },
    { name: "first code in the list", input: "AED", want: undefined },
    { name: "last code in the list", input: "ZWG", want: undefined },
    { name: "not an ISO 4217 code", input: "ABC", want: "Elige una" },
    { name: "withdrawn code", input: "PES", want: "Elige una" },
    { name: "empty", input: "", want: "Elige una" },
    { name: "lowercase", input: "pen", want: "Elige una" },
    { name: "two letters", input: "PE", want: "Elige una" },
    { name: "four letters", input: "PENS", want: "Elige una" },
    { name: "accented letter", input: "PÉN", want: "Elige una" },
    { name: "digits", input: "P3N", want: "Elige una" },
  ])("$name", ({ input, want }) => {
    expect(firstError(currencyCode("Elige una"), input)).toBe(want);
  });
});

describe("requiredDate", () => {
  it.each([
    { name: "today", input: dayjs().format("YYYY-MM-DD"), want: undefined },
    { name: "empty", input: "", want: REQUIRED },
    { name: "invalid", input: "no es fecha", want: "Fecha inválida" },
    {
      name: "two years ahead",
      input: dayjs().add(2, "year").format("YYYY-MM-DD"),
      want: "La fecha debe estar entre hace un año y dentro de un año",
    },
  ])("$name", ({ input, want }) => {
    expect(firstError(requiredDate(), input)).toBe(want);
  });

  it.each([
    { name: "the saved old date", input: "2020-01-02", want: undefined },
    {
      name: "another old date",
      input: "2020-01-03",
      want: "La fecha debe estar entre hace un año y dentro de un año",
    },
    { name: "empty", input: "", want: REQUIRED },
  ])("with a saved old date: $name", ({ input, want }) => {
    expect(firstError(requiredDate("2020-01-02"), input)).toBe(want);
  });
});
