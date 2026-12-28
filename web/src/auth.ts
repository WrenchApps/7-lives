export const unavailable = "Não foi possível conectar. Tente novamente.";

export function destinationPath(destination: string) {
  return "/" + (destination.startsWith("#") ? destination : "");
}

export async function completeLogin() {
  if (location.pathname !== "/auth/callback") return "";

  const params = new URLSearchParams(location.hash.slice(1));

  const destination = sessionStorage.getItem("returnTo") || "";

  sessionStorage.removeItem("returnTo");

  history.replaceState(null, "", destinationPath(destination));

  if (!params.get("code") || !params.get("state"))
    return "Entrada cancelada. Tente novamente.";

  try {
    const res = await fetch("/api/auth/complete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        code: params.get("code"),
        state: params.get("state"),
      }),
    });

    return res.ok
      ? ""
      : "Não foi possível confirmar o acesso. Inicie a entrada novamente.";
  } catch {
    return unavailable;
  }
}
