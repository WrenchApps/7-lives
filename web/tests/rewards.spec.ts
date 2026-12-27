import { test, expect } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";

test("XP pessoal, correção e avaliação sem crédito repetido", async ({
  page,
  request,
}) => {
  const api = page.request;
  const email = crypto.randomUUID() + "@example.org",
    password = "Testes!008";
  const endpoint = url + "/api/habits/rewards";
  expect(
    (await request.post(endpoint, { data: { zone: "UTC" } })).status(),
  ).toBe(401);
  expect(
    (
      await api.post(url + "/api/register", {
        data: { email, password, confirmation: password },
      })
    ).status(),
  ).toBe(200);
  expect(
    (
      await api.post(url + "/api/login", { data: { email, password } })
    ).status(),
  ).toBe(200);
  expect(
    (await api.post(endpoint, { data: { zone: "UTC", account: 1 } })).status(),
  ).toBe(400);
  const link = (name: string) =>
    page.getByRole("link", { name, exact: true }).click();
  const click = (name: string) =>
    page.getByRole("button", { name, exact: true }).click();
  const score = page.locator(".level-line strong");
  await page.goto(url);
  await link("Minhas conquistas");
  await expect(score).toHaveText("0 XP");
  await link("Voltar para Hoje");
  await click("Criar primeiro hábito");
  await page.getByLabel("Nome do hábito").fill("Caminhar");
  await page.getByLabel("Pilar").selectOption("exercise");
  await page
    .getByRole("dialog")
    .getByText("Criar hábito", { exact: true })
    .click();
  await click("Concluir Caminhar");
  await expect(
    page.getByRole("button", { name: "Desmarcar Caminhar" }),
  ).toBeVisible();
  await link("Minhas conquistas");
  await expect(score).toHaveText("35 XP");
  await page.reload();
  await expect(score).toHaveText("35 XP");
  await expect(page.getByText("Conquistada", { exact: true })).toHaveCount(1);
  await page.setViewportSize({ width: 360, height: 780 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  await link("Árvore da Vida");
  const scene = page.locator(".life-scene");
  await expect(scene.getByRole("button")).toHaveCount(8);
  const exercise = scene.getByRole("button", { name: "Exercício físico" });
  await exercise.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".life-stats")).toContainText("1 hábito cumprido");
  await expect(page.locator(".life-history li").last()).toContainText("1");
  for (const stage of [
    "Broto",
    "Planta",
    "Árvore",
    "Florescer",
    "Frutificar",
    "Inspirar",
  ]) {
    await click("Próxima fase");
    await expect(page.locator(".life-phases h2")).toHaveText(stage);
  }
  await click("Voltar ao meu nível");
  await expect(page.locator(".life-phases h2")).toHaveText("Semente");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  await link("Voltar para Hoje");
  await click("Desmarcar Caminhar");
  await expect(
    page.getByRole("button", { name: "Concluir Caminhar" }),
  ).toBeVisible();
  await link("Minhas conquistas");
  await expect(score).toHaveText("0 XP");
  await link("Árvore da Vida");
  await exercise.click();
  await expect(page.locator(".life-stats")).toContainText(
    "0 hábitos cumpridos",
  );
  await link("Minhas conquistas");
  for (const days of [0, 4]) {
    expect(
      (
        await api.put(url + "/api/assessment", {
          data: { answers: [{ pillar: "water", days }] },
        })
      ).status(),
    ).toBe(200);
    await page.reload();
    await expect(score).toHaveText("30 XP");
  }
});
