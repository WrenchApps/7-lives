import { Invite } from "./CommunityCenter";
import { useEffect, useState } from "react";
import { Award, Copy, Globe, Lock, Plus, Trophy, Users } from "lucide-react";
import {
  ChallengeTabs,
  Heading,
  statusText,
  date,
  type Challenge,
} from "./Challenges";
import { HabitDialog } from "./Today";
import "./campaigns.css";

type Host = { id: number; church: string; zone: string; today: string };
type Campaign = {
  invite: string;
  church: string;
  zone: string;
  pillar: string;
  visibility: "PUBLIC" | "PRIVATE";
  start: string;
  end: string;
  open: boolean;
  count?: number;
  mine?: {
    habit: string;
    completed: number;
    status: keyof typeof statusText | "registered";
    medal: boolean;
  };
};
type Community = {
  date: string;
  hosts: Host[];
  catalog: Challenge[];
  habits: { id: number; name: string; pillar: string }[];
  campaigns: Campaign[];
};
type Send = (action: string, fields: Record<string, unknown>) => Promise<void>;

function tomorrow(day: string) {
  const d = new Date(day + "T00:00:00Z");
  d.setUTCDate(d.getUTCDate() + 1);
  return d.toISOString().slice(0, 10);
}

function Publisher({
  board,
  busy,
  send,
}: {
  board: Community;
  busy: boolean;
  send: Send;
}) {
  const [host, setHost] = useState(board.hosts[0]);
  const [visibility, setVisibility] = useState("PRIVATE");
  return (
    <details className="publisher">
      <summary>Publicar desafio</summary>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const form = new FormData(e.currentTarget);
          void send("publish", {
            hostId: host.id,
            pillar: form.get("pillar"),
            start: form.get("start"),
            visibility,
          });
        }}
      >
        <label>
          Igreja organizadora
          <select
            value={host.id}
            onChange={(e) =>
              setHost(board.hosts.find((h) => h.id === Number(e.target.value))!)
            }
          >
            {board.hosts.map((h) => (
              <option key={h.id} value={h.id}>
                {h.church}
              </option>
            ))}
          </select>
        </label>
        <label>
          Desafio
          <select name="pillar">
            {board.catalog.map((c) => (
              <option value={c.pillar} key={c.pillar}>
                {c.title} · {c.days} dias
              </option>
            ))}
          </select>
        </label>
        <label>
          Início
          <input type="date" name="start" required min={tomorrow(host.today)} />
        </label>
        <label>
          Visibilidade
          <select
            value={visibility}
            onChange={(e) => setVisibility(e.target.value)}
          >
            <option value="PRIVATE">Privado</option>
            <option value="PUBLIC">Público</option>
          </select>
        </label>
        <p>
          {visibility === "PRIVATE"
            ? "Qualquer pessoa com o link pode entrar com sua conta. O desafio fica fora do catálogo público."
            : "Qualquer pessoa com uma conta pode encontrar e aceitar o desafio no catálogo público."}{" "}
          As inscrições terminam à meia-noite do início, no fuso {host.zone}.
        </p>
        <button disabled={busy} className="primary">
          Publicar e gerar convite
        </button>
      </form>
    </details>
  );
}

function Share({ invite }: { invite: string }) {
  const link = location.origin + location.pathname + "#coletivos/" + invite;
  const [notice, setNotice] = useState("");
  return (
    <div className="campaign-link">
      <input
        aria-label="Link de convite"
        readOnly
        value={link}
        onFocus={(e) => e.target.select()}
      />
      <button
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(link);
            setNotice("Link copiado.");
          } catch {
            setNotice("Selecione e copie o link acima.");
          }
        }}
      >
        <Copy size={16} />
        Copiar link
      </button>
      {notice && <small role="status">{notice}</small>}
    </div>
  );
}

export function Campaigns({ onExpired }: { onExpired: () => void }) {
  const invite = location.hash.split("/").slice(1).join("/");
  const [board, setBoard] = useState<Community>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [creating, setCreating] = useState("");
  const [published, setPublished] = useState("");
  async function send(
    action = "campaigns",
    fields: Record<string, unknown> = {},
  ) {
    setBusy(true);
    setError("");
    try {
      const response = await fetch("/api/habits/" + action, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          zone: Intl.DateTimeFormat().resolvedOptions().timeZone,
          ...(action === "campaigns"
            ? { invite }
            : action === "publish"
              ? {}
              : { date: board?.date }),
          ...fields,
        }),
      });
      if (response.status === 401) return onExpired();
      if (response.status === 409 || response.status === 400) {
        setError(
          action === "publish"
            ? "Confira a autorização e escolha uma data futura no fuso da igreja."
            : "Confira os dados, o prazo e o hábito escolhido. Atualize antes de tentar novamente.",
        );
        return;
      }
      if (!response.ok) throw Error();
      if (action === "create") {
        setCreating("");
        return await send();
      }
      const next: Community = await response.json();
      setBoard(next);
      if (action === "publish") setPublished(next.campaigns[0].invite);
    } catch {
      setError(
        "Não foi possível confirmar a operação. Atualize para conferir.",
      );
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void send();
  }, []);
  const warning = error && (
    <div className="day-error" role="alert">
      {error}
      <button
        disabled={busy}
        onClick={() => {
          setCreating("");
          void send();
        }}
      >
        Atualizar
      </button>
    </div>
  );
  if (!board)
    return warning || <p role="status">Carregando desafios coletivos…</p>;
  const focus = published || invite;
  const featured = board.campaigns.filter((c) => c.invite === focus);
  const others = board.campaigns.filter((c) => c.invite !== focus);
  function section(title: string, items: Campaign[]) {
    if (!items.length) return null;
    return (
      <section>
        <h2>{title}</h2>
        <div className="challenge-grid">
          {items.map((c) => {
            const model = board!.catalog.find((x) => x.pillar === c.pillar)!;
            const habits = board!.habits.filter((h) => h.pillar === c.pillar);
            const mine = c.mine;
            const canLeave =
              mine && ["registered", "active", "pending"].includes(mine.status);
            return (
              <article key={c.invite}>
                <Heading challenge={model} />
                <div className="campaign-owner">
                  {c.visibility === "PRIVATE" ? (
                    <>
                      <Lock size={15} />
                      Privado
                    </>
                  ) : (
                    <>
                      <Globe size={15} />
                      Público
                    </>
                  )}{" "}
                  · {c.church}
                </div>
                <p>
                  {date(c.start)} a {date(c.end)} · {c.zone}
                </p>
                {c.count !== undefined && (
                  <strong>
                    {c.count === 1 ? "1 inscrição" : c.count + " inscrições"}
                  </strong>
                )}
                {mine ? (
                  <>
                    <div className="challenge-line">
                      <strong>{mine.habit}</strong>
                      {mine.status === "registered"
                        ? "Inscrição confirmada"
                        : statusText[mine.status]}
                    </div>
                    {mine.medal && (
                      <>
                        <strong>
                          {mine.completed} de {model.days} dias
                        </strong>
                        <progress
                          aria-label="Meu progresso"
                          value={mine.completed}
                          max={model.days}
                        />
                        <div className="medals">
                          <span>
                            <Award size={16} />
                            Participação
                          </span>
                          {mine.status === "completed" && (
                            <span>
                              <Trophy size={16} />
                              Conclusão
                            </span>
                          )}
                        </div>
                      </>
                    )}
                    {canLeave && (
                      <div className="challenge-line">
                        <a href="#hoje">Ver meus hábitos</a>
                        <button
                          disabled={busy}
                          onClick={() => {
                            if (
                              confirm(
                                "Sair do desafio? Você mantém seus hábitos, mas não poderá se inscrever novamente nesta edição.",
                              )
                            )
                              void send("leave", { invite: c.invite });
                          }}
                        >
                          Sair do desafio
                        </button>
                      </div>
                    )}
                  </>
                ) : c.open ? (
                  <>
                    <p>
                      Cumpra a meta do hábito todos os dias. Só você vê o
                      progresso e as medalhas. A organização vê apenas o total
                      de inscrições.
                    </p>
                    {habits.length ? (
                      <form
                        onSubmit={(e) => {
                          e.preventDefault();
                          void send("enroll", {
                            invite: c.invite,
                            id: Number(
                              new FormData(e.currentTarget).get("habit"),
                            ),
                          });
                        }}
                      >
                        <label>
                          Hábito para acompanhar
                          <select
                            name="habit"
                            required
                            defaultValue={
                              habits.length === 1 ? habits[0].id : ""
                            }
                          >
                            {habits.length > 1 && (
                              <option value="">Escolha um hábito</option>
                            )}
                            {habits.map((h) => (
                              <option value={h.id} key={h.id}>
                                {h.name}
                              </option>
                            ))}
                          </select>
                        </label>
                        <button className="primary" disabled={busy}>
                          Confirmar inscrição
                        </button>
                      </form>
                    ) : (
                      <button
                        className="create-choice"
                        disabled={busy}
                        onClick={() => setCreating(c.pillar)}
                      >
                        <Plus size={16} /> Criar hábito
                      </button>
                    )}
                  </>
                ) : (
                  <p>Inscrições encerradas</p>
                )}
                {c.open && <Share invite={c.invite} />}
                {c.open && c.count !== undefined && (
                  <Invite invite={c.invite} expire={onExpired} />
                )}
              </article>
            );
          })}
        </div>
      </section>
    );
  }
  const available = others.filter((c) => !c.mine && c.count === undefined);
  return (
    <main className="challenges campaigns">
      <ChallengeTabs collective />
      <div className="welcome">
        <div className="eyebrow flex items-center gap-2">
          <Users size={16} />
          Em comunidade
        </div>
        <h1>Desafios coletivos</h1>
        <p>
          Escolha um desafio público ou abra o link de um desafio privado. Você
          pode participar independentemente da sua igreja.
        </p>
      </div>
      {board.hosts.length > 0 && (
        <Publisher key={published} board={board} busy={busy} send={send} />
      )}
      {!creating && warning}
      {focus && !featured.length && (
        <p role="alert">Convite inválido ou indisponível.</p>
      )}
      {section(published ? "Desafio publicado" : "Seu convite", featured)}
      {section(
        "Minhas inscrições",
        others.filter((c) => c.mine),
      )}
      {section(
        "Organizados por mim",
        others.filter((c) => !c.mine && c.count !== undefined),
      )}
      {section("Desafios públicos", available)}
      {!available.length && !board.campaigns.length && (
        <div className="campaign-empty">
          <Globe size={28} />
          <h2>Nenhum desafio público aberto</h2>
          <p>
            Quando uma igreja publicar um desafio, ele aparecerá aqui. Se
            recebeu um convite privado, abra o link para participar.
          </p>
        </div>
      )}
      {creating && (
        <HabitDialog
          editor={{ action: "create", pillar: creating }}
          busy={busy}
          blocked={busy}
          close={() => {
            setCreating("");
            setError("");
          }}
          save={(_, fields) => void send("create", fields)}
        >
          {warning}
        </HabitDialog>
      )}
    </main>
  );
}
