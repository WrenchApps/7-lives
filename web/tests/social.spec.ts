import { test, expect } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";
test("perfil opcional, prévia, publicação por link e revogação", async ({
  page,
  browser,
}) => {
  const password = "Perfil!010";
  const owner = crypto.randomUUID() + "@example.org",
    other = crypto.randomUUID() + "@example.org";
  const api = page.request;
  const handle = "ana_" + crypto.randomUUID().slice(0, 8);
  for (const email of [owner, other]) {
    expect(
      (
        await api.post(url + "/api/register", {
          data: { email, password, confirmation: password },
        })
      ).status(),
    ).toBe(200);
  }
  expect(
    (
      await api.post(url + "/api/login", { data: { email: owner, password } })
    ).status(),
  ).toBe(200);
  expect(
    (
      await api.patch(url + "/api/profile", {
        data: {
          name: "Nome pessoal",
          church: "Igreja pessoal",
          district: "Teste",
        },
      })
    ).status(),
  ).toBe(200);
  const { date } = await (
    await api.post(url + "/api/habits/today", { data: { zone: "UTC" } })
  ).json();
  const { habits } = await (
    await api.post(url + "/api/habits/create", {
      data: {
        zone: "UTC",
        date,
        name: "Privado",
        unit: "check",
        pillar: "water",
        target: 1,
      },
    })
  ).json();
  await api.post(url + "/api/habits/record", {
    data: { zone: "UTC", date, id: habits[0].id, total: 1 },
  });
  await page.goto(url + "/#perfil");
  await page.getByRole("link", { name: "Perfil social" }).click();
  const click = (name: string) =>
    page.getByRole("button", { name, exact: true }).click();
  await expect(page.getByLabel("Nome de exibição")).toHaveValue("");
  await expect(page.getByLabel("Igreja a exibir")).toHaveValue("");
  await page.getByLabel("Nome de exibição").fill("Ana Silva");
  await page.getByLabel("Nome de usuário").fill(handle.toUpperCase());
  await page.getByLabel("Biografia").fill("Gosto de caminhar.");
  const png = await page.locator(".social-avatar").screenshot();
  await page
    .locator("input[type=file]")
    .setInputFiles({ name: "teste.png", mimeType: "image/png", buffer: png });
  await expect(page.locator(".social-avatar img")).toBeVisible();
  await click("Água");
  await click("Primeiros passos");
  await page.getByLabel("Mostrar minha Árvore da Vida").check();
  const publish = page.getByLabel("Tornar público no 7 Lives");
  await expect(publish).not.toBeChecked();
  await click("Salvar perfil privado");
  await expect(page.getByText("Perfil privado salvo.")).toBeVisible();
  const view = async () =>
    api.post(url + "/api/social/view", { data: { handle } });
  expect((await view()).status()).toBe(404);
  await publish.check();
  await click("Publicar perfil");
  const link = await page.getByLabel("Link do perfil").inputValue();
  expect(link).toBe(url + "/#@" + handle);
  const visitor = await browser.newPage({
    viewport: { width: 360, height: 780 },
  });
  await visitor.goto(link);
  await visitor.locator("#email").fill(other);
  await visitor.locator("#password").fill(password);
  await visitor.keyboard.press("Enter");
  const card = visitor.locator(".social-card");
  await expect(card).toContainText("Ana Silva");
  await expect(card).toContainText("Primeiros passos");
  await expect(card).toContainText("Água");
  await expect(card).not.toContainText("Nome pessoal");
  await expect(card).not.toContainText("Igreja pessoal");
  await expect(card.locator("img")).toBeVisible();
  await expect(card.getByRole("img", { name: /Árvore/ })).toBeVisible();
  expect(
    await visitor.evaluate(() => document.documentElement.scrollWidth),
  ).toBe(360);
  const result = await (
    await visitor.request.post(url + "/api/social/view", { data: { handle } })
  ).json();
  expect(Object.keys(result).sort()).toEqual([
    "badges",
    "bio",
    "church",
    "handle",
    "level",
    "name",
    "photo",
    "pillars",
    "public",
    "tree",
  ]);
  expect(result.level).toBe(0);
  expect(result.tree).toBe(1);
  expect(result.photo.startsWith("data:image/jpeg;base64,")).toBe(true);
  await click("Tornar privado agora");
  await expect(
    page.getByText("Perfil privado. O link está desativado."),
  ).toBeVisible();
  await visitor.reload();
  await expect(visitor.getByText("Perfil indisponível")).toBeVisible();
  await visitor.close();
  page.once("dialog", (d) => d.accept());
  await click("Excluir perfil social");
  await expect(
    page.getByText("Perfil social excluído. Sua conta foi mantida."),
  ).toBeVisible();
  expect((await (await api.get(url + "/api/profile")).json()).name).toBe(
    "Nome pessoal",
  );
});
