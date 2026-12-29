export async function request<T>(
  path: string,
  body: unknown,
  expire: () => void,
): Promise<T> {
  const res = await fetch("/api/feed/" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    cache: "no-store",
  });
  if (res.status === 401) expire();
  if (res.status === 403) throw Error("Você não tem permissão para esta ação.");
  if (res.status === 404)
    throw Error("Conteúdo indisponível ou ação já realizada.");
  if (res.status === 400 || res.status === 413)
    throw Error("Confira os dados e tente novamente.");
  if (!res.ok) throw Error("Serviço indisponível. Tente novamente.");
  return res.json();
}
export function failure(e: unknown) {
  return e instanceof Error && !(e instanceof TypeError)
    ? e.message
    : "Não foi possível conectar. Tente novamente.";
}
