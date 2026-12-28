import { expect, type Page } from "@playwright/test";
const url = process.env.PORTAL_URL || "http://localhost:5173";
const password = "Ficticio!123";
export async function signup(
  page: Page,
  email = crypto.randomUUID() + "@example.org",
  destination = url,
) {
  await page.goto(destination);
  await page.getByRole("button", { name: "Criar conta" }).click();
  await page.locator("#email").fill(email);
  for (const id of ["firstName", "lastName"])
    if (await page.locator("#" + id).count())
      await page.locator("#" + id).fill("Teste");
  await page.keyboard.press("Enter");
  const inbox = "http://localhost:8025/api/v1/";
  let id = "";
  await expect
    .poll(async () => {
      const result = await page.request.get(
        inbox + "search?query=" + encodeURIComponent("to:" + email),
      );
      id = (await result.json()).messages?.[0]?.ID;
      return Boolean(id);
    })
    .toBe(true);
  const mail = await (await page.request.get(inbox + "message/" + id)).json();
  const link = mail.Text.match(
    /http:\/\/localhost:8080\/realms\/seven\/login-actions\/[^\s<>]+/,
  )[0];
  await page.goto(link);
  await page.locator("#password-new").fill(password);
  await page.locator("#password-confirm").fill(password);
  await page.keyboard.press("Enter");

  await expect(page.getByText(email, { exact: true })).toBeVisible();
  return email;
}
export async function signin(
  page: Page,
  email: string,
  destination = url,
  secret = password,
) {
  await page.goto(destination);
  await page.getByRole("button", { name: "Entrar" }).click();
  await page.locator("#username").fill(email);
  await page.locator("#password").fill(secret);
  await page.keyboard.press("Enter");
  await expect(page.getByText(email, { exact: true })).toBeVisible();
}
export async function signout(page: Page) {
  await page.getByRole("button", { name: "Sair", exact: true }).click();
  await page.locator("#kc-logout").click();
  await expect(page.getByRole("button", { name: "Entrar" })).toBeVisible();
}
