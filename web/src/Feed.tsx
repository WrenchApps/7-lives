import { request, failure } from "./communityApi";
import { Actions, AchievementCard, FlagButton } from "./Interactions";
import { Bell, Bookmark, ShieldCheck } from "lucide-react";
import { useEffect, useState, useRef } from "react";
import {
  ArrowRight,
  ImagePlus,
  Medal,
  UsersRound,
  RefreshCw,
  Lock,
  Globe,
  Leaf,
  X,
  Send,
  Compass,
} from "lucide-react";
import "./feed.css";

export type Post = {
  reaction: string;
  reactions: number;
  comments: number;
  saved: boolean;
  id: number;
  handle: string;
  name: string;
  text: string;
  event: string;
  audience: string;
  mine: boolean;
  photo: boolean;
  created: string;
};
type Page = {
  moderator: boolean;
  posts: Post[];
  next: number;
  profile: boolean;
  public: boolean;
};
type Achievement = { id: string; label: string };
const zone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;
async function jpeg(file: File) {
  if (
    !["image/jpeg", "image/png", "image/webp"].includes(file.type) ||
    file.size > 8 * 1024 * 1024
  )
    throw Error();
  const img = await createImageBitmap(file);
  try {
    const scale = Math.min(1, 1280 / Math.max(img.width, img.height));
    const canvas = document.createElement("canvas");
    canvas.width = Math.max(1, Math.round(img.width * scale));
    canvas.height = Math.max(1, Math.round(img.height * scale));
    const ctx = canvas.getContext("2d")!;
    ctx.fillStyle = "#fff";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
    for (const quality of [0.84, 0.68, 0.5]) {
      const data = canvas.toDataURL("image/jpeg", quality).split(",")[1];
      if (data && data.length < 1398100) return data;
    }
    throw Error();
  } finally {
    img.close();
  }
}
function Photo({ id, expire }: { id: number; expire: () => void }) {
  const ref = useRef<HTMLDivElement>(null);
  const [data, setData] = useState("");
  const [error, setError] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let active = true;
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry.isIntersecting) return;
      observer.disconnect();
      request<{ photo: string }>("photo", { id }, expire)
        .then((r) => {
          if (active) setData(r.photo);
        })
        .catch(() => {
          if (active) setError(true);
        });
    });
    observer.observe(ref.current!);
    return () => {
      active = false;
      observer.disconnect();
    };
  }, [attempt, id]);
  return (
    <div className="feed-picture" ref={ref}>
      {data ? (
        <img alt="Foto da publicação" src={"data:image/jpeg;base64," + data} />
      ) : error ? (
        <button
          onClick={() => {
            setError(false);
            setAttempt((a) => a + 1);
          }}
        >
          Tentar carregar a foto
        </button>
      ) : (
        "Carregando foto…"
      )}
    </div>
  );
}
type EditorProps = {
  post?: Post;
  isPublic: boolean;
  expire: () => void;
  done: () => void;
  cancel?: () => void;
};
function Editor({ post, isPublic, expire, done, cancel }: EditorProps) {
  const [text, setText] = useState(post?.text || "");
  const [audience, setAudience] = useState(
    isPublic && post ? post.audience : "followers",
  );
  const [photo, setPhoto] = useState("");
  const [options, setOptions] = useState<Achievement[]>();
  const [event, setEvent] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [preview, setPreview] = useState(false);
  useEffect(() => {
    if (!post && location.hash === "#compartilhar") void events();
  }, []);
  const eventLabel = post?.event || options?.find((o) => o.id === event)?.label;
  async function events() {
    if (options) {
      setOptions(undefined);
      setEvent("");
      return;
    }
    setBusy(true);
    setError("");
    try {
      setOptions(
        await request<Achievement[]>("events", { zone: zone() }, expire),
      );
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy(false);
    }
  }
  async function submit() {
    if (!post && eventLabel && !preview) {
      setPreview(true);
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (post) await request("edit", { id: post.id, text, audience }, expire);
      else
        await request(
          "create",
          { text, audience, photo, event, zone: zone() },
          expire,
        );
      setText("");
      setPhoto("");
      setOptions(undefined);
      setPreview(false);
      setEvent("");
      setAudience("followers");
      done();
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <form
      className="feed-editor"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      {preview && (
        <div className="preview-panel">
          <strong>Prévia da publicação</strong>
          <p>{text}</p>
          {photo && (
            <img src={"data:image/jpeg;base64," + photo} alt="Foto escolhida" />
          )}
          <AchievementCard label={eventLabel || ""} />
          <p>
            Visível para{" "}
            {audience === "public" ? "todos no 7 Lives" : "seus seguidores"}.
          </p>
          <div className="social-row">
            <button
              type="button"
              disabled={busy}
              onClick={() => setPreview(false)}
            >
              Voltar à edição
            </button>
            <button
              type="button"
              disabled={busy}
              onClick={() => {
                setEvent("");
                setPreview(false);
              }}
            >
              Cancelar compartilhamento
            </button>
            <button disabled={busy} className="primary">
              Confirmar publicação
            </button>
          </div>
        </div>
      )}
      <fieldset hidden={preview} disabled={busy || preview}>
        <textarea
          aria-label="Texto da publicação"
          maxLength={2000}
          placeholder="Que pequeno passo você deu hoje?"
          value={text}
          onChange={(e) => setText(e.target.value)}
        />
        {photo && (
          <div className="feed-preview">
            <img alt="Prévia da foto" src={"data:image/jpeg;base64," + photo} />
            <button
              type="button"
              aria-label="Remover foto"
              onClick={() => setPhoto("")}
            >
              <X size={18} />
            </button>
          </div>
        )}
        {options && (
          <label>
            Escolha uma conquista
            <select value={event} onChange={(e) => setEvent(e.target.value)}>
              <option value="">Sem conquista</option>
              {options.map((e) => (
                <option key={e.id} value={e.id}>
                  {e.label}
                </option>
              ))}
            </select>
          </label>
        )}
        {eventLabel && (
          <div className="feed-medal">
            <Medal />
            {eventLabel}
          </div>
        )}
        <div className="feed-tools">
          {!post && (
            <>
              <label className="feed-upload">
                <ImagePlus size={19} />
                Foto
                <input
                  type="file"
                  className="sr-only"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    e.target.value = "";
                    if (!file) return;
                    setBusy(true);
                    setError("");
                    setPhoto("");
                    try {
                      setPhoto(await jpeg(file));
                    } catch {
                      setError(
                        "Escolha uma foto JPG, PNG ou WebP de até 8 MB.",
                      );
                    } finally {
                      setBusy(false);
                    }
                  }}
                />
              </label>
              <button
                type="button"
                aria-pressed={!!options}
                onClick={() => void events()}
              >
                <Medal size={19} />
                Conquista
              </button>
            </>
          )}
          <label className="feed-audience">
            {audience === "public" ? <Globe size={16} /> : <Lock size={16} />}
            <select
              aria-label="Quem pode ver"
              value={audience}
              onChange={(e) => setAudience(e.target.value)}
            >
              <option value="followers">Seguidores</option>
              {isPublic && <option value="public">Público no 7 Lives</option>}
            </select>
          </label>
          {cancel && (
            <button type="button" onClick={cancel}>
              Cancelar
            </button>
          )}
          <button
            className="primary"
            disabled={
              busy || !(text.trim() || photo || eventLabel || post?.photo)
            }
          >
            <Send size={16} />
            {post ? "Salvar" : "Publicar"}
          </button>
        </div>
      </fieldset>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}

export function Feed({ onExpired }: { onExpired: () => void }) {
  const route = location.hash;
  const handle = route.startsWith("#posts/") ? route.slice(7) : "";
  const saved = route === "#salvos";
  const post = route.startsWith("#publicacao/") ? Number(route.slice(12)) : 0;
  const home = !saved && !post && !handle;
  const [page, setPage] = useState<Page>();
  const [editing, setEditing] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const more = useRef<HTMLButtonElement>(null);
  const ticket = useRef(0);
  async function load(before = 0) {
    const current = ++ticket.current;
    setBusy(true);
    setError("");
    try {
      const data = await request<Page>(
        "list",
        { before, handle, saved, post },
        onExpired,
      );
      if (current !== ticket.current) return;
      setPage((old) =>
        before && old
          ? { ...data, posts: [...old.posts, ...data.posts] }
          : data,
      );
    } catch (e) {
      if (current === ticket.current) setError(failure(e));
    } finally {
      if (current === ticket.current) setBusy(false);
    }
  }
  useEffect(() => {
    void load();
    return () => {
      ticket.current++;
    };
  }, []);
  useEffect(() => {
    if (!more.current || !page?.next || busy || error || editing) return;
    const observer = new IntersectionObserver(([entry]) => {
      if (entry.isIntersecting) {
        observer.disconnect();
        void load(page.next);
      }
    });
    observer.observe(more.current);
    return () => observer.disconnect();
  }, [page, busy, error, editing]);
  async function act(p: Post) {
    if (!confirm("Excluir esta publicação e sua foto?")) return;
    setError("");
    setNotice("");
    setBusy(true);
    try {
      await request("remove", { id: p.id }, onExpired);
      setPage(
        (old) =>
          old && {
            ...old,
            posts: old.posts.filter((post) => post.id !== p.id),
          },
      );
      setNotice("Publicação excluída.");
    } catch (e) {
      setError(failure(e));
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="feed">
      <div className="feed-banner">
        <div>
          <h1>
            {saved
              ? "Salvos"
              : post
                ? "Publicação"
                : handle
                  ? "@" + handle
                  : "Comunidade"}
          </h1>
          <p>
            {!home
              ? "Publicações disponíveis para você"
              : "Compartilhe o caminho com quem você segue."}
          </p>
        </div>
      </div>
      <div className="feed-grid">
        <div className="feed-column">
          {page &&
            home &&
            (page.profile ? (
              <Editor
                isPublic={page.public}
                expire={onExpired}
                done={() => {
                  setNotice("Publicação compartilhada.");
                  void load();
                }}
              />
            ) : (
              <div className="feed-box">
                <h2>Seu espaço na comunidade</h2>
                <p>
                  Crie um perfil social para publicar e acompanhar pessoas. Seus
                  hábitos continuam privados.
                </p>
                <a href="#social">
                  Criar perfil social <ArrowRight size={17} />
                </a>
              </div>
            ))}
          <div className="feed-title">
            <h2>{handle ? "Publicações" : "Mais recentes"}</h2>
            <button
              disabled={busy}
              onClick={() => {
                setNotice("");
                void load();
              }}
            >
              <RefreshCw size={16} />
              Atualizar
            </button>
          </div>
          {notice && <p role="status">{notice}</p>}
          {error && (
            <p role="alert">
              {error}{" "}
              <button onClick={() => void load()}>Tentar novamente</button>
            </p>
          )}
          {page?.posts.map((p) => (
            <article key={p.id} className="feed-box">
              <header>
                <span className="feed-initial">
                  {p.name.slice(0, 1).toUpperCase()}
                </span>
                <div>
                  <a href={p.mine ? "#social" : "#@" + p.handle}>{p.name}</a>
                  <small>
                    @{p.handle} ·{" "}
                    {new Date(p.created).toLocaleString("pt-BR", {
                      dateStyle: "short",
                      timeStyle: "short",
                    })}{" "}
                    · {p.audience === "public" ? "Público" : "Seguidores"}
                  </small>
                </div>
              </header>
              {editing === p.id ? (
                <Editor
                  post={p}
                  isPublic={!!page?.public}
                  expire={onExpired}
                  cancel={() => setEditing(0)}
                  done={() => {
                    setEditing(0);
                    setNotice("Publicação atualizada.");
                    void load();
                  }}
                />
              ) : (
                <>
                  {p.text && <p className="feed-text">{p.text}</p>}
                  {p.event && <AchievementCard label={p.event} />}
                  {p.photo && <Photo id={p.id} expire={onExpired} />}
                  <Actions
                    key={[
                      p.id,
                      p.saved,
                      p.reaction,
                      p.comments,
                      p.reactions,
                    ].join(":")}
                    post={p}
                    profile={!!page?.profile}
                    expire={onExpired}
                    onUnsave={() => {
                      if (saved)
                        setPage(
                          (old) =>
                            old && {
                              ...old,
                              posts: old.posts.filter((x) => x.id !== p.id),
                            },
                        );
                    }}
                  />
                  <div className="feed-actions">
                    {p.mine && (
                      <button onClick={() => setEditing(p.id)}>Editar</button>
                    )}
                    {p.mine ? (
                      <button disabled={busy} onClick={() => void act(p)}>
                        Excluir
                      </button>
                    ) : (
                      <FlagButton
                        kind="post"
                        id={p.id}
                        expire={onExpired}
                        done={() =>
                          setPage(
                            (old) =>
                              old && {
                                ...old,
                                posts: old.posts.filter((x) => x.id !== p.id),
                              },
                          )
                        }
                      />
                    )}
                  </div>
                </>
              )}
            </article>
          ))}
          {busy && <p role="status">Carregando…</p>}
          {!busy && !error && page && !page.posts.length && (
            <div className="feed-empty">
              <UsersRound size={32} />
              <h3>
                {!home
                  ? "Nenhuma publicação disponível"
                  : "Seu mural está começando"}
              </h3>
              <p>
                {!home
                  ? "Volte mais tarde para conferir as novidades."
                  : "Suas publicações e as de quem você segue aparecerão aqui."}
              </p>
            </div>
          )}
          {!!page?.next && (
            <button
              ref={more}
              disabled={busy}
              onClick={() => void load(page.next)}
            >
              Carregar anteriores
            </button>
          )}
        </div>
        <div className="feed-box feed-shortcuts">
          <h2>Meu espaço</h2>
          <a href="#notificacoes">
            <Bell size={18} />
            Notificações
          </a>
          <a href="#salvos">
            <Bookmark size={18} />
            Salvos
          </a>
          {page?.moderator && (
            <a href="#moderacao">
              <ShieldCheck size={18} />
              Moderação
            </a>
          )}
          {!home && (
            <a href="#inicio">
              <ArrowRight size={18} />
              Voltar ao início
            </a>
          )}
          {page?.profile && (
            <a href="#conexoes">
              <UsersRound size={18} />
              Encontrar pessoas
            </a>
          )}
          <a href="#social">
            <Compass size={18} />
            Perfil social
          </a>
          <a href="#hoje">
            <Leaf size={18} />
            Meus hábitos
          </a>
          <a href="#conquistas">
            <Medal size={18} />
            Minhas conquistas
          </a>
        </div>
      </div>
    </div>
  );
}
