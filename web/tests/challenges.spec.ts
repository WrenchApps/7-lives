import { test, expect } from "@playwright/test";

const url = process.env.PORTAL_URL || "http://localhost:5173";

test("desafios privados, adesão, registro em Hoje e desistência", async ({
  page,
  request,
}) => {
  const email = crypto.randomUUID() + "@example.org",
    password = "Conta!Teste";
  const data = { email, password, confirmation: password };
  const api = page.request;
  expect(
    (
      await request.post(url + "/api/habits/challenges", {
        data: { zone: "UTC" },
      })
    ).status(),
  ).toBe(401);
  expect((await api.post(url + "/api/register", { data })).status()).toBe(200);
  expect(
    (
      await api.post(url + "/api/login", { data: { email, password } })
    ).status(),
  ).toBe(200);
  await page.goto(url + "/#desafios");
  const water = page.getByRole("article").filter({ hasText: "Hidratação" });
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  await expect(page.getByRole("article")).toHaveCount(4);
  expect((await water.boundingBox())!.width).toBeGreaterThan(350);
  await water.getByRole("button", { name: "Criar hábito" }).click();
  await expect(page.getByLabel("Pilar")).toHaveValue("water");
  await page.getByLabel("Nome do hábito").fill("Beber água");
  await page
    .getByRole("dialog")
    .getByText("Criar hábito", { exact: true })
    .click();
  await button("Participar a partir de hoje").click();
  await expect(water).toContainText("0 de 7 dias");
  await water.getByText("Registrar em Hoje").click();
  await button("Concluir Beber água").click();
  await expect(button("Desmarcar Beber água")).toBeVisible();
  await page.getByRole("link", { name: "Desafios" }).click();
  await expect(water).toContainText("1 de 7 dias");
  await page.setViewportSize({ width: 360, height: 760 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  page.once("dialog", (dialog) => dialog.dismiss());
  await button("Desistir").click();
  await expect(button("Desistir")).toBeVisible();
  page.once("dialog", (dialog) => dialog.accept());
  await button("Desistir").click();
  await expect(page.getByText("Desistência")).toBeVisible();
  await page.reload();
  await expect(page.getByText("Participação", { exact: true })).toBeVisible();
  await expect(page.getByText("Conclusão", { exact: true })).toHaveCount(0);
  await expect(button("Participar a partir de hoje")).toBeVisible();
});
