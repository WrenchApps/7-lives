import { test, expect } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";
test("convite, omissões, zero, revisão, cancelamento e nova avaliação", async ({
  page,
  request,
}) => {
  const api = page.request;
  const path = url + "/api/assessment";
  const email = crypto.randomUUID() + "@example.org",
    password = "Somente para testes! 555";
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  const click = async (name: string) => button(name).click();
  const assessment = () =>
    page.getByRole("link", { name: "Avaliação", exact: true }).click();
  expect((await request.get(path)).status()).toBe(401);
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
  await page.goto(url);
  await page.getByRole("link", { name: "Iniciar avaliação" }).click();
  for (let i = 0; i < 8; i++) await click("Pular");
  await expect(button("Confirmar avaliação")).toHaveCount(0);
  await click("Pular avaliação");
  await expect(
    page.getByRole("heading", { name: "Hoje", exact: true }),
  ).toBeVisible();
  await page.reload();
  await expect(button("Criar primeiro hábito")).toBeVisible();
  await expect(button("Agora não")).toHaveCount(0);
  expect(await (await api.get(path)).json()).toEqual({
    answers: [],
    completedAt: null,
  });
  await assessment();
  await click("0 dias");
  await click("Próxima");
  await click("Voltar");
  await expect(button("0 dias")).toHaveAttribute("aria-pressed", "true");
  await click("Revisar respostas");
  await click("Confirmar avaliação");
  await expect(page.getByText("Sem resposta (7)")).toBeVisible();
  const items = page.locator(".results li");
  await expect(items).toHaveCount(1);
  await expect(items.first()).toContainText("0 dias");
  await click("Refazer avaliação");
  await click("Pular");
  await click("5 dias");
  await click("Próxima");
  await click("Pular");
  await click("2 dias");
  await click("Revisar respostas");
  await click("Confirmar avaliação");
  await expect(items).toHaveCount(2);
  await expect(items.first()).toContainText("Exercício físico");
  await click("Refazer avaliação");
  await click("Revisar respostas");
  await page.getByRole("button", { name: /Exercício físico/ }).click();
  await click("6 dias");
  await click("Cancelar edição");
  await expect(items.first()).toContainText("2 dias");
  await click("Refazer avaliação");
  await click("Revisar respostas");
  await page.getByRole("button", { name: /Exercício físico/ }).click();
  await click("6 dias");
  await click("Revisar respostas");
  await click("Confirmar avaliação");
  await expect(items.first()).toContainText("Água");
  await page.setViewportSize({ width: 360, height: 760 });
  await page.reload();
  await expect(items.last()).toContainText("6 dias");
  await expect(items).toHaveCount(2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  const saved = await (await api.get(path)).json();
  for (const answers of [
    [],
    [{ pillar: "water", days: 1.5 }],
    [{ pillar: "water", days: 8 }],
    [{ pillar: "air" }],
    [
      { pillar: "air", days: 0 },
      { pillar: "air", days: 1 },
    ],
  ]) {
    // O portal limita o IP compartilhado pela suíte a cinco chamadas por segundo.
    await new Promise((resolve) => setTimeout(resolve, 250));
    expect((await api.put(path, { data: { answers } })).status()).toBe(400);
  }
  expect(await (await api.get(path)).json()).toEqual(saved);
});
