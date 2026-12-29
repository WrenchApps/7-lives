import { useEffect, useState } from "react";
import { Bell, ShieldCheck, ArrowLeft, CheckCheck } from "lucide-react";
import { reactions } from "./Interactions";
import { request, failure } from "./communityApi";
type Preferences = {
  requests: boolean;
  interactions: boolean;
  invites: boolean;
};
type Inbox = {
  preferences: Preferences;
  items: {
    kind: string;
    actor: string;
    created: string;
    post: number;
    invite: string;
    unread: boolean;
  }[];
};
type Case = {
  id: number;
  kind: string;
  reason: string;
  handle: string;
  text: string;
  photo: boolean;
  avatar?: string;
  created: string;
};
const labels = {
  requests: "Pedidos de seguidores",
  interactions: "Reações e comentários",
  invites: "Convites para desafios",
};
const descriptions: Record<string, string> = {
  request: "pediu para seguir você",
  invite: "convidou você para um desafio",
  comment: "comentou na sua publicação",
  reply: "respondeu ao seu comentário",
};
const types: Record<string, string> = {
  profile: "Perfil",
  post: "Publicação",
  comment: "Comentário",
};
type Expire = () => void;

export function Invite({ invite, expire }: { invite: string; expire: Expire }) {
  const [handle, setHandle] = useState(""),
    [message, setMessage] = useState("");
  return (
    <div className="invite-contact">
      <label>
        Convidar seguidor
        <input
          value={handle}
          placeholder="@usuário"
          maxLength={25}
          onChange={(e) => setHandle(e.target.value)}
        />
      </label>
      <button
        disabled={!handle.trim()}
        onClick={async () => {
          try {
            await request("invite", { invite, handle }, expire);
            setMessage("Convite enviado.");
            setHandle("");
          } catch {
            setMessage(
              "Confira se o perfil segue você e se já recebeu o convite.",
            );
          }
        }}
      >
        Enviar convite
      </button>
      {message && <small role="status">{message}</small>}
    </div>
  );
}

export function CommunityCenter({ onExpired }: { onExpired: Expire }) {
  const mod = location.hash === "#moderacao";
  const [inbox, setInbox] = useState<Inbox>(),
    [cases, setCases] = useState<Case[]>([]);
  const [busy, setBusy] = useState(false),
    [error, setError] = useState(""),
    [photo, setPhoto] = useState({ id: 0, data: "" });
  async function refresh(path = "", body = {}) {
    setBusy(true);
    setError("");
    try {
      if (path) await request(path, body, onExpired);
      if (mod) {
        setPhoto({ id: 0, data: "" });
        setCases(await request<Case[]>("queue", {}, onExpired));
      } else setInbox(await request<Inbox>("notifications", {}, onExpired));
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void refresh();
  }, []);
  return (
    <div className="feed community-center">
      <a href="#inicio">
        <ArrowLeft size={16} />
        Início
      </a>
      <div className="feed-title">
        <h1>{mod ? "Moderação" : "Notificações"}</h1>
        <button disabled={busy} onClick={() => void refresh()}>
          Atualizar
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
      {busy && <p role="status">Atualizando…</p>}
      {inbox && (
        <>
          <div className="feed-box">
            <h2>
              <Bell size={21} />O que você quer receber?
            </h2>
            <div className="social-row">
              {(Object.keys(labels) as (keyof Preferences)[]).map((k) => (
                <label key={k}>
                  <input
                    disabled={busy}
                    type="checkbox"
                    checked={inbox.preferences[k]}
                    onChange={(e) =>
                      void refresh("preferences", {
                        ...inbox.preferences,
                        [k]: e.target.checked,
                      })
                    }
                  />
                  {labels[k]}
                </label>
              ))}
            </div>
          </div>
          <div className="feed-title">
            <h2>
              Recentes · {inbox.items.filter((i) => i.unread).length} novas
            </h2>
            <button disabled={busy} onClick={() => void refresh("read")}>
              <CheckCheck size={17} />
              Marcar todas como lidas
            </button>
          </div>
          {!inbox.items.length && (
            <div className="feed-empty">Nenhuma notificação por enquanto.</div>
          )}
          {inbox.items.map((i, n) => (
            <a
              className="alert-item"
              data-new={i.unread}
              key={n}
              href={
                i.post
                  ? "#publicacao/" + i.post
                  : i.invite
                    ? "#coletivos/" + i.invite
                    : "#conexoes/pedidos/recebidos"
              }
            >
              <span>
                @{i.actor}{" "}
                {descriptions[i.kind] ||
                  "reagiu à sua publicação · " + reactions[i.kind]}
              </span>
              <small>{new Date(i.created).toLocaleString("pt-BR")}</small>
            </a>
          ))}
        </>
      )}
      {mod && (
        <>
          {!cases.length && !busy && !error && (
            <div className="feed-empty">Nenhuma denúncia pendente.</div>
          )}
          {cases.map((c) => (
            <article className="feed-box" key={c.id}>
              <h2>
                <ShieldCheck size={21} />
                {types[c.kind]} · @{c.handle}
              </h2>
              <small>
                {c.reason} · {new Date(c.created).toLocaleString("pt-BR")}
              </small>
              <p className="feed-text">{c.text}</p>
              {c.avatar && <img alt="Avatar em análise" src={c.avatar} />}
              {c.photo &&
                (photo.id === c.id ? (
                  <img
                    src={"data:image/jpeg;base64," + photo.data}
                    alt="Foto em análise"
                  />
                ) : (
                  <button
                    onClick={async () => {
                      try {
                        const r = await request<{ photo: string }>(
                          "evidence",
                          { id: c.id },
                          onExpired,
                        );
                        setPhoto({ id: c.id, data: r.photo });
                      } catch (e) {
                        setError(failure(e));
                      }
                    }}
                  >
                    Examinar foto
                  </button>
                ))}
              <div className="social-row">
                {["keep", "hide"].map((decision) => (
                  <button
                    key={decision}
                    disabled={busy}
                    onClick={() => {
                      if (
                        confirm(
                          decision === "hide"
                            ? "Ocultar para toda a comunidade?"
                            : "Encerrar a denúncia e manter o conteúdo?",
                        )
                      )
                        void refresh("review", { id: c.id, decision });
                    }}
                  >
                    {decision === "hide" ? "Ocultar" : "Manter"}
                  </button>
                ))}
              </div>
            </article>
          ))}
        </>
      )}
    </div>
  );
}
