import { test, expect, type Page } from "@playwright/test";
import { signup } from "./oidc";
const url = process.env.PORTAL_URL || "http://localhost:5173";
test("feed com foto, conquista e revogação entre duas contas", async ({
  page,
  browser,
  request,
}) => {
  const visitor = await browser.newPage();
  // As duas sessões compartilham o limite de cinco requisições por segundo.
  const post = async (p: Page, path: string, data: object) => {
    await new Promise((resolve) => setTimeout(resolve, 250));
    return p.request.post(url + "/api/" + path, { data });
  };
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  expect(
    (await request.post(url + "/api/feed/list", { data: {} })).status(),
  ).toBe(401);
  await page.setViewportSize({ width: 360, height: 760 });
  await signup(page);
  await expect(
    page.getByRole("link", { name: "Criar perfil social" }),
  ).toBeVisible();
  await signup(visitor);
  const handle = "luz_" + crypto.randomUUID().slice(0, 8);
  for (const [p, value] of [
    [page, handle],
    [visitor, "v_" + handle],
  ] as const) {
    expect(
      (
        await p.request.put(url + "/api/social", {
          data: { card: { name: "Exemplo", handle: value, public: true } },
        })
      ).ok(),
    ).toBe(true);
  }
  expect(
    (
      await post(page, "feed/create", {
        event: "badge:invented",
        zone: "UTC",
        audience: "followers",
      })
    ).status(),
  ).toBe(400);
  await page.reload();
  const text = page.getByLabel("Texto da publicação");
  await text.fill("Um dia de cada vez");
  const png = await page.locator(".feed-banner").screenshot();
  await page.locator(".feed-upload input").setInputFiles({
    name: "paisagem.png",
    mimeType: "image/png",
    buffer: png,
  });
  await expect(page.getByAltText("Prévia da foto")).toBeVisible();
  await button("Conquista").click();
  await page.getByLabel("Escolha uma conquista").selectOption({ index: 1 });
  await button("Publicar").click();
  expect(
    (await (await post(page, "feed/list", {})).json()).posts,
  ).toHaveLength(0);
  await button("Confirmar publicação").click();
  await expect(page.getByAltText("Foto da publicação")).toBeVisible();
  await expect(page.locator("article .feed-medal")).toContainText(
    "Árvore da Vida",
  );
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  const { posts } = await (await post(page, "feed/list", {})).json();
  const id = posts[0].id;
  expect(posts[0].audience).toBe("followers");
  expect((await post(visitor, "feed/photo", { id })).status()).toBe(404);
  expect((await post(visitor, "feed/remove", { id })).status()).toBe(404);
  expect(
    (await post(visitor, "social/change", { action: "follow", handle })).ok(),
  ).toBe(true);
  await visitor.reload();
  await expect(visitor.getByText("Um dia de cada vez")).toBeVisible();
  await visitor.locator("article .feed-picture").scrollIntoViewIfNeeded();
  await expect(visitor.getByAltText("Foto da publicação")).toBeVisible();
  const action = (name: RegExp) => visitor.getByRole("button", { name });
  await action(/Reagir/).click();
  await action(/Estou orando/).click();
  await expect(action(/Estou orando.*1/)).toBeVisible();
  await action(/^Salvar$/).click();
  await expect(action(/^Salvo$/)).toBeVisible();
  await action(/Comentários/).click();
  await visitor.getByLabel("Comentário", { exact: true }).fill("Que alegria!");
  await action(/^Comentar$/).click();
  await expect(visitor.getByText("Que alegria!")).toBeVisible();
  expect((await post(visitor, "feed/queue", {})).status()).toBe(403);
  await page.goto(url + "/#notificacoes");
  const alert = page.getByRole("link", { name: /comentou/ });
  await expect(alert).toBeVisible();
  await button("Marcar todas como lidas").click();
  await expect(page.getByText(/Recentes · 0 novas/)).toBeVisible();
  await alert.click();
  await expect(button("Comentários · 1")).toBeVisible();
  await page.goto(url + "/#inicio");
  await button("Editar").click();
  await page.locator("article textarea").fill("Caminho de esperança");
  await page.locator("article select").selectOption("public");
  await button("Salvar").click();
  await expect(page.getByText("Caminho de esperança")).toBeVisible();
  expect(
    (await post(visitor, "social/change", { action: "unfollow", handle })).ok(),
  ).toBe(true);
  expect(
    (await (await post(visitor, "feed/list", {})).json()).posts,
  ).toHaveLength(0);
  expect(
    (await (await post(visitor, "feed/list", { handle })).json()).posts,
  ).toHaveLength(1);
  expect(
    (await post(visitor, "social/change", { action: "block", handle })).ok(),
  ).toBe(true);
  for (const query of [{ saved: true }, { post: id }]) {
    expect(
      (await (await post(visitor, "feed/list", query)).json()).posts,
    ).toHaveLength(0);
  }
  expect((await post(visitor, "feed/photo", { id })).status()).toBe(404);
  expect(
    (await post(visitor, "social/change", { action: "unblock", handle })).ok(),
  ).toBe(true);
  expect((await post(visitor, "feed/report", { id })).ok()).toBe(true);
  expect((await post(visitor, "feed/photo", { id })).status()).toBe(404);
  page.once("dialog", (d) => d.accept());
  await button("Excluir").click();
  await expect(page.getByText("Publicação excluída.")).toBeVisible();
  expect((await post(page, "feed/photo", { id })).status()).toBe(404);
  await visitor.close();
});
