import { test, expect } from "vitest";
import { validate } from "./validation";

test("aceita caixa mista e espaços externos", () => {
  expect(validate(" TESTE@example.org ", "senha")).toEqual({});
});
test("indica campos inválidos antes do envio", () => {
  expect(Object.keys(validate("invalido", "curta", "outra"))).toEqual([
    "email",
    "password",
    "confirmation",
  ]);
});

test("regras de senha valem somente no cadastro", () => {
  const email = "teste@example.org";
  expect(validate(email, "Ábcde!", "Ábcde!")).toEqual({});
  for (const p of ["Abcd!", "abcde!", "ABCDE!", "Abcde1", "Abcde ", "Aa!" + "a".repeat(126)]) {
    expect(validate(email, p, p).password).toBeTruthy();
    expect(validate(email, p)).toEqual({});
  }
});
