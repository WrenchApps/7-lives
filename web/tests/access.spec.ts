import { test, expect } from "@playwright/test";

const url = process.env.PORTAL_URL || "http://localhost:5173";
import { signup, signin, signout } from "./oidc";
test("cadastro, confirmação, saída e retorno pelo Keycloak", async ({
  page,
}) => {
  for (const path of ["login", "register"])
    expect((await page.request.post(url + "/api/" + path)).status()).toBe(404);
  const email = await signup(page);
  await page.reload();
  await expect(page.getByText(email)).toBeVisible();
  expect(
    (await page.context().cookies()).find((c) => c.name === "seven_session")
      ?.httpOnly,
  ).toBe(true);
  await signout(page);
  expect((await page.request.get(url + "/api/session")).status()).toBe(401);
  await signin(page, email);
});
test("expiração oculta dados mesmo sem interação em tela pequena", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 740 });
  const email = "movel@example.org";
  await page.route("**/api/profile", (route) =>
    route.fulfill({
      json: {
        name: "Ana",
        birthDate: "",
        church: "",
        district: "",
        goals: [],
        reminders: false,
      },
    }),
  );
  await page.route("**/api/session", (route) =>
    route.fulfill({
      json: { email, expiresAt: new Date(Date.now() + 1500).toISOString() },
    }),
  );
  await page.goto(url + "/#perfil");
  await expect(page.getByText(email)).toBeVisible();
  await expect(page.locator("#username")).toBeVisible();
  await expect(page.locator("main")).toHaveAttribute("data-layout", "web");
  await expect(page.getByText(email)).toHaveCount(0);
  await expect(page.getByText("Olá, Ana!")).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    360,
  );
});

test("layout do Android depende do cliente e permite recuperar a senha", async ({
  page,
}) => {
  await page.goto(url);
  await expect(page.locator("#username")).toBeVisible();
  await expect(page.locator("#kc-login")).toHaveValue("Entrar");
  const auth = new URL(page.url());
  auth.searchParams.set("client_id", "seven-android");
  auth.searchParams.set(
    "redirect_uri",
    "org.sevenlives.android:/oauth2redirect",
  );
  await page.goto(auth.href);
  await expect(page.locator("main")).toHaveAttribute("data-layout", "android");
  await page.locator('a[href*="reset-credentials"]').click();
  await expect(page.locator("#kc-reset-password-form")).toBeVisible();
});
test("retorno cancelado deixa tentar novamente sem ciclo", async ({ page }) => {
  await page.goto(url + "/auth/callback#error=access_denied");
  await page.getByRole("button", { name: "Tentar novamente" }).click();
  await expect(page.locator("#username")).toBeVisible();
});
