import { test, expect } from "vitest";
import { destinationPath } from "./auth";
test("retorna apenas para rotas internas", () => {
  expect(destinationPath("#coletivos/abc")).toBe("/#coletivos/abc");
  expect(destinationPath("//example.org")).toBe("/");
});
