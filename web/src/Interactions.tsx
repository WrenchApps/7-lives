import { useState } from "react";
import {
  Heart,
  Bookmark,
  MessageCircle,
  Link2,
  Flag,
  Medal,
} from "lucide-react";
import type { Post } from "./Feed";
import { request, failure } from "./communityApi";
import "./community.css";

export const reactions: Record<string, string> = {
  like: "❤️ Curtir",
  clap: "👏 Parabéns",
  strength: "💪 Força",
  prayer: "🙏 Estou orando por você",
  inspire: "🌱 Você me inspira",
};
type Comment = {
  id: number;
  parent: number;
  handle: string;
  name: string;
  text: string;
  mine: boolean;
  created: string;
};
type Expire = () => void;

export function AchievementCard({ label }: { label: string }) {
  return (
    <div className="feed-medal achievement-card">
      <Medal size={32} />
      <div>
        <small>7 Lives · Minha conquista</small>
        <strong>{label}</strong>
      </div>
    </div>
  );
}

export function FlagButton({
  kind,
  id,
  handle,
  expire,
  done,
}: {
  kind: "post" | "comment" | "profile";
  id?: number;
  handle?: string;
  expire: Expire;
  done?: () => void;
}) {
  const [open, setOpen] = useState(false),
    [busy, setBusy] = useState(false),
    [notice, setNotice] = useState("");
  const [reason, setReason] = useState("Conteúdo inadequado");
  async function send() {
    setBusy(true);
    try {
      await request("flag", { kind, id, handle, reason }, expire);
      setOpen(false);
      setNotice("Denúncia enviada.");
      done?.();
    } catch (e) {
      setNotice(failure(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="flag-action">
      {open ? (
        <div className="social-row">
          <select
            aria-label="Motivo da denúncia"
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          >
            {[
              "Conteúdo inadequado",
              "Assédio ou ameaça",
              "Spam ou fraude",
              "Exposição de dados pessoais",
            ].map((r) => (
              <option key={r}>{r}</option>
            ))}
          </select>
          <button disabled={busy} onClick={() => void send()}>
            Enviar denúncia
          </button>
          <button onClick={() => setOpen(false)}>Cancelar</button>
        </div>
      ) : (
        <button onClick={() => setOpen(true)}>
          <Flag size={14} />
          Denunciar
          {kind === "profile"
            ? " perfil"
            : kind === "comment"
              ? " comentário"
              : ""}
        </button>
      )}
      {notice && <small role="status">{notice}</small>}
    </div>
  );
}

export function Actions({
  post,
  profile,
  expire,
  onUnsave,
}: {
  post: Post;
  profile: boolean;
  expire: Expire;
  onUnsave: () => void;
}) {
  const [reaction, setReaction] = useState(post.reaction),
    [saved, setSaved] = useState(post.saved);
  const [picking, setPicking] = useState(false),
    [busy, setBusy] = useState(false);
  const [count, setCount] = useState(post.comments);
  const [items, setItems] = useState<Comment[]>(),
    [message, setMessage] = useState(""),
    [link, setLink] = useState("");
  const [text, setText] = useState(""),
    [reply, setReply] = useState<Comment>(),
    [editing, setEditing] = useState(0);
  const total = post.reactions + Number(!!reaction) - Number(!!post.reaction);
  function reset() {
    setText("");
    setEditing(0);
    setReply(undefined);
  }
  async function load() {
    setBusy(true);
    try {
      const comments = await request<Comment[]>("thread", { id: post.id }, expire);
      setItems(comments);
      setCount(comments.length);
    } catch (e) {
      setMessage(failure(e));
    } finally {
      setBusy(false);
    }
  }
  async function change(action: string, value = "", comment = 0) {
    setMessage("");
    setBusy(true);
    try {
      await request(
        "interact",
        { id: post.id, action, text: value, comment, parent: reply?.id || 0 },
        expire,
      );
      if (action === "react") {
        setReaction(value);
        setPicking(false);
      } else if (action === "save" || action === "unsave") {
        setSaved(action === "save");
        if (action === "unsave") onUnsave();
      } else {
        reset();
        await load();
      }
    } catch (e) {
      setMessage(failure(e));
    } finally {
      setBusy(false);
    }
  }
  async function share() {
    const url = location.origin + "/#publicacao/" + post.id;
    try {
      await navigator.clipboard.writeText(url);
      setMessage(
        "Link copiado. O acesso continua restrito ao público original.",
      );
    } catch {
      setLink(url);
    }
  }
  return (
    <div className="interactions">
      <div className="social-row">
        <button
          disabled={!profile || busy}
          aria-expanded={picking}
          onClick={() => setPicking(!picking)}
        >
          {reaction ? (
            reactions[reaction]
          ) : (
            <>
              <Heart size={17} />
              Reagir
            </>
          )}{" "}
          · {total}
        </button>
        <button
          disabled={busy}
          aria-expanded={!!items}
          onClick={() => (items ? setItems(undefined) : void load())}
        >
          <MessageCircle size={17} />
          Comentários · {count}
        </button>
        {profile && (
          <button
            disabled={busy}
            aria-pressed={saved}
            onClick={() => void change(saved ? "unsave" : "save")}
          >
            <Bookmark size={17} fill={saved ? "currentColor" : "none"} />
            {saved ? "Salvo" : "Salvar"}
          </button>
        )}
        <button onClick={() => void share()}>
          <Link2 size={17} />
          Copiar link
        </button>
      </div>
      {picking && (
        <div className="social-row reaction-options">
          {Object.entries(reactions).map(([key, label]) => (
            <button
              key={key}
              disabled={busy}
              aria-pressed={reaction === key}
              onClick={() => void change("react", reaction === key ? "" : key)}
            >
              {label}
            </button>
          ))}
          {reaction && (
            <button onClick={() => void change("react")}>Retirar reação</button>
          )}
        </div>
      )}
      {link && (
        <input
          aria-label="Link da publicação"
          readOnly
          value={link}
          onFocus={(e) => e.target.select()}
        />
      )}
      {message && <small role="status">{message}</small>}
      {items && (
        <div className="thread">
          {!items.length && <small>Nenhum comentário ainda.</small>}
          {items.map((c) => (
            <div key={c.id} className={c.parent ? "reply" : ""}>
              <strong>{c.name}</strong>{" "}
              <small>
                @{c.handle} · {new Date(c.created).toLocaleDateString("pt-BR")}
              </small>
              <p>{c.text}</p>
              <div className="social-row">
                {profile && !c.parent && (
                  <button
                    onClick={() => {
                      reset();
                      setReply(c);
                    }}
                  >
                    Responder
                  </button>
                )}
                {c.mine ? (
                  <>
                    <button
                      onClick={() => {
                        reset();
                        setEditing(c.id);
                        setText(c.text);
                      }}
                    >
                      Editar comentário
                    </button>
                    <button
                      disabled={busy}
                      onClick={() => {
                        if (confirm("Excluir o comentário e suas respostas?"))
                          void change("delete", "", c.id);
                      }}
                    >
                      Excluir comentário
                    </button>
                  </>
                ) : (
                  <FlagButton
                    kind="comment"
                    id={c.id}
                    expire={expire}
                    done={() => void load()}
                  />
                )}
              </div>
            </div>
          ))}
          {profile ? (
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void change(editing ? "edit" : "comment", text, editing);
              }}
            >
              {(editing > 0 || reply) && (
                <div className="social-row">
                  {reply
                    ? "Em resposta a @" + reply.handle
                    : "Editando comentário"}
                  <button type="button" onClick={reset}>
                    Cancelar
                  </button>
                </div>
              )}
              <textarea
                aria-label="Comentário"
                placeholder="Escreva com carinho…"
                maxLength={600}
                value={text}
                onChange={(e) => setText(e.target.value)}
              />
              <button disabled={!text.trim() || busy} className="primary">
                {editing
                  ? "Salvar comentário"
                  : reply
                    ? "Enviar resposta"
                    : "Comentar"}
              </button>
            </form>
          ) : (
            <a href="#social">Crie seu perfil social para participar.</a>
          )}
        </div>
      )}
    </div>
  );
}
