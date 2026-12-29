import { useEffect, useState } from "react";
import { ArrowLeft, Search, UsersRound, Lock } from "lucide-react";
import "./connections.css";

const groups = {
  search: "Buscar",
  followers: "Seguidores",
  following: "Seguindo",
  incoming: "Pedidos recebidos",
  sent: "Pedidos enviados",
  blocked: "Bloqueados",
};
type List = keyof typeof groups;
type Contact = {
  handle: string;
  name: string;
  public: boolean;
  following: boolean;
  pending: boolean;
};
const messages = {
  follow: "Conexão atualizada.",
  unfollow: "Conexão desfeita.",
  accept: "Pedido aceito.",
  decline: "Pedido recusado.",
  remove: "Seguidor removido.",
  block: "Perfil bloqueado.",
  unblock: "Perfil desbloqueado.",
};
type Action = keyof typeof messages;
function post(path: string, data: unknown) {
  return fetch("/api/social/" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
}
export function Connections({ onExpired }: { onExpired: () => void }) {
  const initial = location.hash.split("/")[1] || "";
  const [list, setList] = useState<List>("search");
  const [term, setTerm] = useState(initial);
  const [query, setQuery] = useState(initial);
  const [people, setPeople] = useState<Contact[]>([]);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  async function load(group: List, text = "", message = "") {
    setBusy(true);
    setList(group);
    setQuery(text);
    setError("");
    setNotice("");
    setPeople([]);
    try {
      if (group === "search" && !text) return;
      const res = await post("connections", { list: group, query: text });
      if (res.status === 401) return onExpired();
      if (res.status === 404)
        return setError("Salve seu perfil social para usar as conexões.");
      if (!res.ok) throw Error();
      setPeople(await res.json());
      setNotice(message);
    } catch {
      setError("Não foi possível carregar as conexões. Tente novamente.");
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    if (location.hash === "#conexoes/pedidos/recebidos") void load("incoming");
    else if (initial) void load("search", initial);
  }, []);
  async function change(person: Contact, action: Action) {
    if (
      action === "block" &&
      !confirm(
        "Bloquear @" +
          person.handle +
          "? Os vínculos e pedidos de vocês serão removidos.",
      )
    )
      return;
    setBusy(true);
    setNotice("");
    setError("");
    try {
      const res = await post("change", { handle: person.handle, action });
      if (res.status === 401) return onExpired();
      if (res.status === 404) {
        await load(list, query, "Esta conexão não está mais disponível.");
        return;
      }
      if (!res.ok) throw Error();
      await load(
        list,
        query,
        action === "follow" && !person.public
          ? "Pedido enviado."
          : messages[action],
      );
    } catch {
      setError("Não foi possível confirmar a alteração. Atualize a lista.");
    } finally {
      setBusy(false);
    }
  }
  const valid = term.trim().replace(/^@/, "").length >= 2;
  return (
    <div className="connections">
      <a href="#social">
        <ArrowLeft size={17} />
        Perfil social
      </a>
      <h1>Conexões</h1>
      <p>
        Ao seguir alguém ou enviar um pedido, você compartilha seu nome social e
        @usuário com essa pessoa.
      </p>
      <div
        role="group"
        aria-label="Listas de conexões"
        className="connection-tabs"
      >
        {(Object.keys(groups) as List[]).map((key) => (
          <button
            key={key}
            aria-pressed={key === list}
            disabled={busy}
            onClick={() => void load(key)}
          >
            {groups[key]}
          </button>
        ))}
      </div>
      <div className="connection-panel" aria-busy={busy}>
        {list === "search" ? (
          <form
            onSubmit={(e) => {
              e.preventDefault();
              if (valid && !busy) void load("search", term.trim());
            }}
          >
            <label htmlFor="people">Nome social ou @usuário</label>
            <div>
              <input
                id="people"
                type="search"
                value={term}
                maxLength={60}
                placeholder="Digite pelo menos 2 caracteres"
                onChange={(e) => setTerm(e.target.value)}
              />
              <button disabled={!valid || busy} className="primary">
                <Search size={18} />
                Pesquisar
              </button>
            </div>
            <small>
              Para encontrar um perfil privado que aceita pedidos, digite o
              @usuário completo.
            </small>
          </form>
        ) : (
          <h2>{groups[list]}</h2>
        )}
        {error && (
          <p role="alert">
            {error}{" "}
            <button onClick={() => void load(list, query)}>
              Tentar novamente
            </button>
          </p>
        )}
        <p role="status">{busy ? "Atualizando…" : notice}</p>
        {!busy && !error && !people.length && (list !== "search" || query) && (
          <div className="connection-empty">
            <UsersRound size={32} />
            {list === "search"
              ? "Nenhum perfil encontrado."
              : "Nenhum perfil nesta lista."}
          </div>
        )}
        <ul>
          {people.map((person) => {
            const button = (action: Action, label: string) => (
              <button
                disabled={busy}
                onClick={() => void change(person, action)}
              >
                {label}
              </button>
            );
            const canVisit =
              list !== "blocked" && (person.public || person.following);
            return (
              <li key={person.handle}>
                <div>
                  <strong>{person.name}</strong>
                  {canVisit ? (
                    <a href={"#@" + person.handle}>@{person.handle}</a>
                  ) : (
                    <span>
                      <Lock size={14} />@{person.handle}
                    </span>
                  )}
                </div>
                <div className="connection-actions">
                  {list === "blocked" ? (
                    button("unblock", "Desbloquear")
                  ) : (
                    <>
                      {list === "incoming" ? (
                        <>
                          {button("accept", "Aceitar")}
                          {button("decline", "Recusar")}
                        </>
                      ) : list === "followers" ? (
                        button("remove", "Remover seguidor")
                      ) : person.following ? (
                        button("unfollow", "Deixar de seguir")
                      ) : person.pending ? (
                        button("unfollow", "Cancelar pedido")
                      ) : (
                        button(
                          "follow",
                          person.public ? "Seguir" : "Solicitar acesso",
                        )
                      )}
                      {button("block", "Bloquear")}
                    </>
                  )}
                </div>
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}
