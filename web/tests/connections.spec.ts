import { expect, test, type Page } from "@playwright/test";
import { signup } from "./oidc";
const url = process.env.PORTAL_URL || "http://localhost:5173";
test("seguir, aprovar, remover e bloquear com duas contas", async ({
  page,
  browser,
  request,
}) => {
  const other = await browser.newPage({
    viewport: { width: 360, height: 760 },
  });
  const click = (p: Page, name: string) =>
    p.getByRole("button", { name, exact: true }).click();
  const handles = ["ana_", "bia_"].map(
    (prefix) => prefix + crypto.randomUUID().slice(0, 8),
  );
  expect(
    (
      await request.post(url + "/api/social/connections", {
        data: { list: "followers" },
      })
    ).status(),
  ).toBe(401);
  for (const [i, p] of [page, other].entries()) {
    await signup(p, undefined, url + "/#social");
    await p.getByLabel("Nome de exibição").fill(i ? "Bia Teste" : "Ana Teste");
    await p.getByLabel("Nome de usuário").fill(handles[i]);
    await p
      .getByLabel(
        i ? "Tornar público no 7 Lives" : "Receber pedidos de seguidores",
      )
      .check();
    await click(p, i ? "Publicar perfil" : "Salvar perfil privado");
    await p.getByRole("link", { name: /Conexões e pedidos/ }).click();
  }
  const search = async (p: Page, handle: string) => {
    await p.getByLabel("Nome social ou @usuário").fill("@" + handle);
    await click(p, "Pesquisar");
  };
  await search(page, handles[1]);
  await click(page, "Seguir");
  await click(page, "Deixar de seguir");
  await search(other, handles[0]);
  await click(other, "Solicitar acesso");
  await expect(other.getByText("Pedido enviado.")).toBeVisible();
  const view = async () =>
    (
      await other.request.post(url + "/api/social/view", {
        data: { handle: handles[0] },
      })
    ).status();
  expect(await view()).toBe(404);
  await click(page, "Pedidos recebidos");
  await click(page, "Aceitar");
  await expect(page.getByText("Pedido aceito.")).toBeVisible();
  await click(other, "Seguindo");
  await expect(
    other.getByRole("link", { name: "@" + handles[0] }),
  ).toBeVisible();
  expect(await view()).toBe(200);
  expect(await other.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
  await click(page, "Seguidores");
  await click(page, "Remover seguidor");
  await expect(page.getByText("Seguidor removido.")).toBeVisible();
  expect(await view()).toBe(404);
  await click(page, "Buscar");
  await search(page, handles[1]);
  page.once("dialog", (d) => d.accept());
  await click(page, "Bloquear");
  await click(page, "Bloqueados");
  await expect(page.getByText("Bia Teste")).toBeVisible();
  await click(other, "Buscar");
  await search(other, handles[0]);
  await expect(other.getByText("Nenhum perfil encontrado.")).toBeVisible();
  await click(page, "Desbloquear");
  await expect(page.getByText("Perfil desbloqueado.")).toBeVisible();
  await other.close();
});
