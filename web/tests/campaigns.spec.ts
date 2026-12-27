import { test, expect } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";
const password = "Ficticia!007";

test("convite antes da entrada e publicação restrita", async ({ page }) => {
  const email = crypto.randomUUID() + "@example.org";
  const api = page.request;
  expect(
    (
      await api.post(url + "/api/register", {
        data: { email, password, confirmation: password },
      })
    ).status(),
  ).toBe(200);
  await page.goto(url + "/#coletivos/invalido");
  await page.locator("#email").fill(email);
  await page.locator("#password").fill(password);
  await page.keyboard.press("Enter");
  await expect(
    page.getByText("Convite inválido ou indisponível."),
  ).toBeVisible();
  await expect(page.getByText("Publicar desafio", { exact: true })).toHaveCount(
    0,
  );
  await page.getByRole("link", { name: "Individuais" }).click();
  await page.getByRole("link", { name: "Coletivos", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Desafios coletivos" }),
  ).toBeVisible();
  await expect(page.getByText("Convite inválido ou indisponível.")).toHaveCount(
    0,
  );
});

if (process.env.TEST_HOST_EMAIL && process.env.TEST_HOST_PASSWORD) {
  test("publicação pública e privada, convite compartilhado e saída", async ({
    page,
    browser,
  }) => {
    const email = process.env.TEST_HOST_EMAIL;
    const api = page.request;
    expect(
      (
        await api.post(url + "/api/login", {
          data: { email, password: process.env.TEST_HOST_PASSWORD },
        })
      ).status(),
    ).toBe(200);
    await page.goto(url + "/#coletivos");
    const start = new Date(Date.now() + 3 * 86400000)
      .toISOString()
      .slice(0, 10);
    const publish = async (visibility: string) => {
      await page.getByText("Publicar desafio", { exact: true }).click();
      const select = page.getByLabel("Visibilidade");
      await expect(select).toHaveValue("PRIVATE");
      await select.selectOption(visibility);
      await page.getByLabel("Início").fill(start);
      await page
        .getByRole("button", { name: "Publicar e gerar convite" })
        .click();
      await expect(page.locator(".publisher")).not.toHaveAttribute("open", "");
      const card = page
        .locator("section")
        .filter({ hasText: "Desafio publicado" })
        .getByRole("article");
      await expect(
        card.getByText(visibility === "PRIVATE" ? /Privado/ : /Público/),
      ).toBeVisible();
      return card.getByLabel("Link de convite").inputValue();
    };
    const privateURL = await publish("PRIVATE");
    const publicURL = await publish("PUBLIC");
    const user = await browser.newPage({
      viewport: { width: 360, height: 780 },
    });
    const address = crypto.randomUUID() + "@example.org";
    await user.request.post(url + "/api/register", {
      data: { email: address, password, confirmation: password },
    });
    await user.goto(privateURL);
    await user.locator("#email").fill(address);
    await user.locator("#password").fill(password);
    await user.keyboard.press("Enter");
    const card = user.getByRole("article").filter({ hasText: "Privado" });
    await card.getByRole("button", { name: "Criar hábito" }).click();
    await user.getByLabel("Nome do hábito").fill("Minha água");
    await user
      .getByRole("dialog")
      .getByText("Criar hábito", { exact: true })
      .click();
    await card.getByRole("button", { name: "Confirmar inscrição" }).click();
    await expect(card).toContainText("Inscrição confirmada");
    expect(
      await user.evaluate(() => document.documentElement.scrollWidth),
    ).toBe(360);
    await page.reload();
    const hosted = page
      .getByRole("article")
      .filter({ has: page.locator('input[value="' + privateURL + '"]') });
    await expect(hosted).toContainText("1 inscrição");
    await expect(page.getByText("Minha água")).toHaveCount(0);
    user.once("dialog", (d) => d.accept());
    await card.getByText("Sair do desafio").click();
    await expect(card).toContainText("Desistência");
    const outsider = await browser.newPage();
    const other = crypto.randomUUID() + "@example.org";
    await outsider.request.post(url + "/api/register", {
      data: { email: other, password, confirmation: password },
    });
    await outsider.request.post(url + "/api/login", {
      data: { email: other, password },
    });
    await outsider.goto(url + "/#coletivos");
    await expect(
      outsider.getByRole("article").filter({ hasText: "Público" }).first(),
    ).toBeVisible();
    const links = await outsider
      .getByLabel("Link de convite")
      .evaluateAll((nodes) => nodes.map((n) => (n as HTMLInputElement).value));
    expect(links).toContain(publicURL);
    expect(links).not.toContain(privateURL);
    await outsider.close();
    await user.close();
  });
}
