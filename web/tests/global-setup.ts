import { createServer, connect } from "node:net";
// Reproduz os endereços públicos do Compose dentro do navegador de teste.
export default async function setup() {
  if (!process.env.RELAY_LOCALHOST) return;
  const servers = [];
  for (const [port, host, remote] of [
    [5173, "web", 80],
    [8080, "keycloak", 8080],
    [8025, "mailpit", 8025],
  ] as const) {
    const server = createServer((client) => {
      const target = connect(remote, host);
      client.on("error", () => target.destroy());
      target.on("error", () => client.destroy());
      client.on("close", () => target.destroy());
      target.on("close", () => client.destroy());
      client.pipe(target).pipe(client);
    });
    await new Promise<void>((resolve, reject) =>
      server.once("error", reject).listen(port, () => resolve()),
    );
    servers.push(server);
  }
  return () => {
    for (const s of servers) s.close();
  };
}
