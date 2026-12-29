import { FlagButton } from "./Interactions";
import { useEffect, useState } from "react";
import {
  ArrowLeft,
  Award,
  Camera,
  Church,
  Copy,
  Eye,
  Globe,
  Lock,
  UserRound,
} from "lucide-react";
import { pillars } from "./pillars";
import { TreePortrait } from "./TreeArt";
import "./social.css";

type Card = {
  handle: string;
  name: string;
  bio: string;
  photo: string;
  church: string;
  pillars: string[];
  badges: string[];
  level: number;
  tree: number;
  public: boolean;
  requests?: boolean;
};
type Rewards = {
  level: number;
  badges: { name: string; value: number; target: number }[];
};
const empty: Card = {
  handle: "",
  name: "",
  bio: "",
  photo: "",
  church: "",
  pillars: [],
  badges: [],
  level: 0,
  tree: 0,
  public: false,
};
const zone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;
const post = (data: unknown, method = "POST") => ({
  method,
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(data),
});
const toggle = (items: string[], value: string) =>
  items.includes(value) ? items.filter((v) => v !== value) : [...items, value];

async function portrait(file: File) {
  if (
    !["image/jpeg", "image/png", "image/webp"].includes(file.type) ||
    file.size > 5 * 1024 * 1024
  )
    throw Error();
  const img = await createImageBitmap(file);
  try {
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 256;
    const ctx = canvas.getContext("2d")!;
    ctx.fillStyle = "white";
    ctx.fillRect(0, 0, 256, 256);
    const side = Math.min(img.width, img.height);
    ctx.drawImage(
      img,
      (img.width - side) / 2,
      (img.height - side) / 2,
      side,
      side,
      0,
      0,
      256,
      256,
    );
    return canvas.toDataURL("image/jpeg", 0.82);
  } finally {
    img.close();
  }
}

function ProfileCard({ card }: { card: Card }) {
  return (
    <div className="social-card">
      <div className="social-cover" />
      <div className="social-avatar">
        {card.photo ? (
          <img alt={"Foto de " + card.name} src={card.photo} />
        ) : (
          <UserRound size={42} />
        )}
      </div>
      <div className="social-copy">
        <h2>{card.name.trim() || "Nome de exibição"}</h2>
        <div className="social-handle">
          @{card.handle.trim().toLowerCase() || "usuario"}
        </div>
        {card.bio && <p>{card.bio}</p>}
        {card.church && (
          <div className="social-church">
            <Church size={16} />
            {card.church}
          </div>
        )}
        {!!card.pillars.length && (
          <div className="social-pills">
            {pillars
              .filter(([key]) => card.pillars.includes(key))
              .map(([id, label, Icon]) => (
                <span key={id}>
                  <Icon size={15} />
                  {label}
                </span>
              ))}
          </div>
        )}
        {!!card.level && (
          <div className="social-level">Nível {card.level} de 7</div>
        )}
        {!!card.badges.length && (
          <div className="social-pills social-medals">
            {card.badges.map((name) => (
              <span key={name}>
                <Award size={16} />
                {name}
              </span>
            ))}
          </div>
        )}
        {!!card.tree && <TreePortrait stage={card.tree} />}
      </div>
    </div>
  );
}

function Share({ handle }: { handle: string }) {
  const link = location.origin + location.pathname + "#@" + handle;
  const [notice, setNotice] = useState("");
  return (
    <div className="social-share">
      <a href={"#@" + handle}>
        <Eye size={17} />
        Abrir perfil público
      </a>
      <input
        aria-label="Link do perfil"
        value={link}
        readOnly
        onFocus={(e) => e.target.select()}
      />
      <button
        type="button"
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(link);
            setNotice("Link copiado.");
          } catch {
            setNotice("Selecione e copie o endereço acima.");
          }
        }}
      >
        <Copy size={16} />
        Copiar link
      </button>
      <small role="status">{notice}</small>
    </div>
  );
}

export function Social({ onExpired }: { onExpired: () => void }) {
  const visiting = location.hash.startsWith("#@");
  const [saved, setSaved] = useState<Card>();
  const [draft, setDraft] = useState<Card>();
  const [rewards, setRewards] = useState<Rewards>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [photoError, setPhotoError] = useState("");
  const [missing, setMissing] = useState(false);
  const earned =
    rewards?.badges.filter((b) => b.value >= b.target).map((b) => b.name) ?? [];

  async function load() {
    setError("");
    try {
      const response = await fetch(
        visiting ? "/api/social/view" : "/api/social",
        visiting
          ? post({ handle: location.hash.slice(2) })
          : { cache: "no-store" },
      );
      if (response.status === 401) return onExpired();
      if (visiting && response.status === 404) {
        setMissing(true);
        return;
      }
      if (!response.ok) throw Error();
      const card: Card | null = await response.json();
      setSaved(card ?? undefined);
      setDraft(card ?? empty);
      if (visiting) return;
      const res = await fetch("/api/habits/rewards", post({ zone: zone() }));
      if (res.status === 401) return onExpired();
      if (!res.ok) throw Error();
      const progress: Rewards = await res.json();
      setRewards(progress);
    } catch {
      setError("Não foi possível carregar todos os dados. Tente novamente.");
    }
  }
  useEffect(() => {
    void load();
  }, []);

  function update(change: Partial<Card>) {
    setDraft((prev) => prev && { ...prev, ...change });
    setError("");
    setNotice("");
  }
  async function save(action: "save" | "hide" | "remove") {
    if (!draft || busy) return;
    if (
      action === "remove" &&
      !confirm(
        "Excluir o perfil social e liberar o nome de usuário? Sua conta e seus registros pessoais serão mantidos.",
      )
    )
      return;
    setBusy(true);
    setError("");
    setNotice("");
    try {
      const response = await fetch(
        action === "hide" ? "/api/social/hide" : "/api/social",
        action === "save"
          ? post({ zone: zone(), card: draft }, "PUT")
          : { method: action === "hide" ? "POST" : "DELETE" },
      );
      if (response.status === 401) return onExpired();
      if (response.status === 409) {
        setError("Esse nome de usuário já está em uso. Escolha outro.");
        return;
      }
      if (response.status === 400) {
        setError("Confira os campos e selecione apenas destaques disponíveis.");
        return;
      }
      if (!response.ok) throw Error();
      if (action === "remove") {
        setPhotoError("");
        setSaved(undefined);
        setDraft(empty);
        setNotice("Perfil social excluído. Sua conta foi mantida.");
        return;
      }
      if (action === "hide") {
        setSaved((prev) => prev && { ...prev, public: false, requests: false });
        setDraft({ ...draft, public: false, requests: false });
        setNotice("Perfil privado. O link está desativado.");
        return;
      }
      const card: Card = await response.json();
      setSaved(card);
      setDraft(card);
      setNotice(
        card.public ? "Perfil publicado no 7 Lives." : "Perfil privado salvo.",
      );
    } catch {
      setError(
        "Não foi possível confirmar a alteração. Confira o perfil antes de tentar novamente.",
      );
    } finally {
      setBusy(false);
    }
  }
  if (missing)
    return (
      <div className="social-visit">
        <h1>Perfil indisponível</h1>
        <p>O perfil é privado ou não existe.</p>
        <a href="#hoje">Voltar para Hoje</a>
      </div>
    );
  if (!draft)
    return error ? (
      <div className="day-error" role="alert">
        {error}
        <button onClick={() => void load()}>Tentar novamente</button>
      </div>
    ) : (
      <p role="status">Carregando perfil social…</p>
    );
  if (visiting)
    return (
      <div className="social-visit">
        <a href="#hoje">
          <ArrowLeft size={17} />
          Voltar para Hoje
        </a>
        <ProfileCard card={draft} />
        <FlagButton kind="profile" handle={draft.handle} expire={onExpired} />
        <a href={"#posts/" + draft.handle}>Ver publicações</a>
        <a href={"#conexoes/" + draft.handle}>Gerenciar conexão</a>
      </div>
    );
  const options = Array.from(new Set([...earned, ...draft.badges]));
  const warning = error && (
    <p className="error" role="alert">
      {error}
    </p>
  );
  return (
    <div className="social">
      <a href="#perfil">
        <ArrowLeft size={17} />
        Meu perfil
      </a>
      <div className="social-heading">
        <h1>Perfil social</h1>
        <span>
          {saved?.public ? (
            <>
              <Globe size={16} />
              Público no 7 Lives
            </>
          ) : (
            <>
              <Lock size={16} />
              {saved ? "Privado" : "Opcional e privado por padrão"}
            </>
          )}
        </span>
      </div>
      {saved && <a href={"#posts/" + saved.handle}>Minhas publicações</a>}
      {saved && (
        <a className="connections-link" href="#conexoes">
          Conexões e pedidos →
        </a>
      )}
      <div className="social-layout">
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void save("save");
          }}
        >
          <fieldset disabled={busy}>
            <h2>Sua identidade</h2>
            <p>
              Escolha como aparecer na comunidade. Seu cadastro pessoal continua
              separado.
            </p>
            <div className="social-photo">
              <label>
                <Camera size={17} />
                {draft.photo ? "Trocar foto" : "Adicionar foto"}
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    if (!file) return;
                    e.target.value = "";
                    setPhotoError("");
                    setNotice("");
                    setBusy(true);
                    try {
                      update({ photo: await portrait(file) });
                    } catch {
                      setPhotoError(
                        "Use uma foto JPG, PNG ou WebP de até 5 MB.",
                      );
                    } finally {
                      setBusy(false);
                    }
                  }}
                />
              </label>
              {draft.photo && (
                <button
                  type="button"
                  onClick={() => {
                    setPhotoError("");
                    update({ photo: "" });
                  }}
                >
                  Remover foto
                </button>
              )}
              {photoError && (
                <p role="alert" className="error">
                  {photoError}
                </p>
              )}
              <small>JPG, PNG ou WebP até 5 MB. Corte quadrado central.</small>
            </div>
            <label>
              Nome de exibição
              <input
                required
                maxLength={60}
                placeholder="Como quer ser chamado?"
                value={draft.name}
                onChange={(e) => update({ name: e.target.value })}
              />
            </label>
            <label>
              Nome de usuário
              <input
                required
                minLength={3}
                maxLength={24}
                pattern="[a-zA-Z0-9_]{3,24}"
                autoCapitalize="none"
                autoComplete="off"
                placeholder="seu_usuario"
                aria-describedby="handle-tip"
                value={draft.handle}
                onChange={(e) =>
                  update({ handle: e.target.value.toLowerCase() })
                }
              />
            </label>
            <small id="handle-tip">
              De 3 a 24 letras sem acentos, números ou sublinhados. Alterar o
              nome muda o link.
            </small>
            <label>
              Biografia (opcional)
              <textarea
                rows={3}
                maxLength={240}
                value={draft.bio}
                onChange={(e) => update({ bio: e.target.value })}
              />
            </label>
            <label>
              Igreja a exibir (opcional)
              <input
                maxLength={120}
                value={draft.church}
                onChange={(e) => update({ church: e.target.value })}
              />
            </label>
            <h3>Pilares favoritos</h3>
            <div className="social-pills">
              {pillars.map(([id, label, Icon]) => (
                <button
                  key={id}
                  type="button"
                  aria-pressed={draft.pillars.includes(id)}
                  onClick={() => update({ pillars: toggle(draft.pillars, id) })}
                >
                  <Icon size={16} />
                  {label}
                </button>
              ))}
            </div>
          </fieldset>
          <fieldset disabled={busy}>
            <h2>Destaques opcionais</h2>
            <p>
              Ao salvar, você compartilha apenas o que selecionar. O cartão não
              acompanha mudanças futuras automaticamente.
            </p>
            {(["level", "tree"] as const).map((key) => (
              <label className="social-check" key={key}>
                <input
                  type="checkbox"
                  checked={!!draft[key]}
                  disabled={!rewards && !draft[key]}
                  onChange={(e) =>
                    update({ [key]: e.target.checked ? rewards?.level : 0 })
                  }
                />
                {key === "level"
                  ? "Mostrar meu nível"
                  : "Mostrar minha Árvore da Vida"}
              </label>
            ))}
            <small>
              A ilustração revela a fase da árvore. Os dados dos ramos e o
              histórico continuam privados.
            </small>
            <h3>Medalhas em destaque</h3>
            {options.length ? (
              <>
                <p>Selecione até três medalhas conquistadas.</p>
                <div className="social-pills">
                  {options.map((b) => (
                    <button
                      key={b}
                      type="button"
                      aria-pressed={draft.badges.includes(b)}
                      disabled={
                        !draft.badges.includes(b) && draft.badges.length >= 3
                      }
                      onClick={() =>
                        update({ badges: toggle(draft.badges, b) })
                      }
                    >
                      <Award size={16} />
                      {b}
                    </button>
                  ))}
                </div>
              </>
            ) : (
              <p>Suas medalhas aparecerão aqui quando forem conquistadas.</p>
            )}
            {rewards &&
            ((draft.level && draft.level !== rewards.level) ||
              (draft.tree && draft.tree !== rewards.level) ||
              draft.badges.some((b) => !earned.includes(b))) ? (
              <button
                type="button"
                className="social-sync"
                onClick={() =>
                  update({
                    level: draft.level ? rewards.level : 0,
                    tree: draft.tree ? rewards.level : 0,
                    badges: draft.badges.filter((b) => earned.includes(b)),
                  })
                }
              >
                Atualizar destaques para o progresso atual
              </button>
            ) : null}
          </fieldset>
          <fieldset disabled={busy}>
            <h2>Visibilidade</h2>
            <label className="social-check">
              <input
                type="checkbox"
                checked={draft.public}
                onChange={(e) => update({ public: e.target.checked })}
              />
              Tornar público no 7 Lives
            </label>
            <p>
              {draft.public
                ? "Seu cartão ficará acessível por link e na busca pelo nome ou @usuário."
                : saved?.public
                  ? "Ao tornar privado, você remove seguidores e pedidos anteriores."
                  : "Somente seguidores aprovados podem ver o cartão privado."}
            </p>
            {!draft.public && (
              <>
                <label className="social-check">
                  <input
                    type="checkbox"
                    checked={!!draft.requests}
                    onChange={(e) => update({ requests: e.target.checked })}
                  />
                  Receber pedidos de seguidores
                </label>
                <p>
                  Quem buscar seu @usuário exato verá seu nome social e poderá
                  pedir acesso ao cartão. Desativar esta opção remove seus
                  seguidores e pedidos recebidos.
                </p>
              </>
            )}
            {warning}
            {notice && <p role="status">{notice}</p>}
            <button className="primary" type="submit">
              {draft.public
                ? saved?.public
                  ? "Atualizar perfil público"
                  : "Publicar perfil"
                : "Salvar perfil privado"}
            </button>
            {saved && (
              <div className="social-actions">
                {saved.public && (
                  <button type="button" onClick={() => void save("hide")}>
                    Tornar privado agora
                  </button>
                )}
                <button type="button" onClick={() => void save("remove")}>
                  Excluir perfil social
                </button>
              </div>
            )}
          </fieldset>
        </form>
        <div className="social-preview">
          <h2>
            <Eye size={19} />
            Prévia do cartão
          </h2>
          <ProfileCard card={draft} />
          {saved?.public && <Share key={saved.handle} handle={saved.handle} />}
        </div>
      </div>
    </div>
  );
}
