import { useEffect, useState } from "react";
import { Award, Trophy, Plus, ArrowRight, Flag } from "lucide-react";
import { HabitDialog } from "./Today";
import { pillars } from "./pillars";
import "./challenges.css";

export type Challenge = { pillar: string; title: string; days: number };
export const statusText = {
  active: "Em andamento",
  pending: "Aguardando fechamento",
  completed: "Concluído",
  incomplete: "Encerrado com dias pendentes",
  withdrawn: "Desistência",
};
type Entry = {
  id: number;
  pillar: string;
  habit: string;
  start: string;
  end: string;
  completed: number;
  status: keyof typeof statusText;
};
type Board = {
  date: string;
  catalog: Challenge[];
  habits: { id: number; name: string; pillar: string }[];
  entries: Entry[];
};
const active = (e: Entry) => e.status === "active" || e.status === "pending";
export const date = (value: string) => value.split("-").reverse().join("/");

export function Challenges({ onExpired }: { onExpired: () => void }) {
  const [board, setBoard] = useState<Board>();
  const [creating, setCreating] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function send(
    action = "challenges",
    fields: Record<string, unknown> = {},
  ) {
    setBusy(true);
    setError("");
    const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
    try {
      const response = await fetch("/api/habits/" + action, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          zone,
          date: action === "challenges" ? undefined : board?.date,
          ...fields,
        }),
      });
      if (response.status === 401) return onExpired();
      if (response.status === 409 || response.status === 404) {
        setCreating("");
        setError("O dia ou a rotina mudou. Atualize os desafios.");
        return;
      }
      if (!response.ok) throw Error();
      if (action === "create") {
        setCreating("");
        return await send();
      }
      setBoard(await response.json());
    } catch {
      setError(
        "Não foi possível confirmar os dados. Atualize os desafios para conferir.",
      );
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    void send();
  }, []);
  const warning = error && (
    <div role="alert" className="day-error">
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
  if (!board) return warning || <p role="status">Carregando desafios…</p>;
  const available = board.catalog.filter(
    (c) => !board.entries.some((e) => active(e) && e.pillar === c.pillar),
  );
  function section(title: string, entries: Entry[]) {
    if (!entries.length) return null;
    return (
      <section>
        <h2>{title}</h2>
        <div className="challenge-grid">
          {entries.map((e) => {
            const c = board!.catalog.find((c) => c.pillar === e.pillar)!;
            return (
              <article key={e.id}>
                <Heading challenge={c} />
                <p>
                  <strong>{e.habit}</strong> · {date(e.start)} a {date(e.end)}
                </p>
                <div className="challenge-line">
                  <strong>
                    {e.completed} de {c.days} dias
                  </strong>
                  <span>{statusText[e.status]}</span>
                </div>
                <progress
                  aria-label={"Progresso de " + c.title}
                  max={c.days}
                  value={e.completed}
                />
                <div className="medals">
                  <span>
                    <Award size={17} /> Participação
                  </span>
                  {e.status === "completed" && (
                    <span>
                      <Trophy size={17} /> Conclusão
                    </span>
                  )}
                </div>
                {active(e) && (
                  <div className="challenge-line">
                    <a href="#hoje">
                      Registrar em Hoje <ArrowRight size={16} />
                    </a>
                    <button
                      disabled={busy}
                      onClick={() => {
                        if (
                          window.confirm(
                            "Desistir de " +
                              c.title +
                              "? Você mantém a medalha de participação, mas não poderá receber a de conclusão nesta tentativa.",
                          )
                        )
                          void send("withdraw", { id: e.id });
                      }}
                    >
                      Desistir
                    </button>
                  </div>
                )}
              </article>
            );
          })}
        </div>
      </section>
    );
  }
  return (
    <main className="challenges">
      <ChallengeTabs collective={false} />
      <div className="welcome">
        <div className="eyebrow flex gap-2 items-center">
          <Flag size={16} /> Compromissos pessoais
        </div>
        <h1>Desafios individuais</h1>
        <p>
          Alcance a meta do hábito todos os dias para ganhar a medalha de
          conclusão. Seus registros em Hoje já contam.
        </p>
      </div>
      {!creating && warning}
      {section("Meus desafios", board.entries.filter(active))}
      {!!available.length && (
        <section>
          <h2>Escolha um desafio</h2>
          <div className="challenge-grid">
            {available.map((c) => {
              const choices = board.habits.filter((h) => h.pillar === c.pillar);
              return (
                <article key={c.pillar}>
                  <Heading challenge={c} />
                  {choices.length ? (
                    <form
                      onSubmit={(event) => {
                        event.preventDefault();
                        void send("join", {
                          id: Number(
                            new FormData(event.currentTarget).get("habit"),
                          ),
                          pillar: c.pillar,
                        });
                      }}
                    >
                      <label>
                        Hábito para acompanhar
                        <select
                          name="habit"
                          required
                          defaultValue={
                            choices.length === 1 ? choices[0].id : ""
                          }
                        >
                          {choices.length > 1 && (
                            <option value="">Escolha um hábito</option>
                          )}
                          {choices.map((h) => (
                            <option key={h.id} value={h.id}>
                              {h.name}
                            </option>
                          ))}
                        </select>
                      </label>
                      <button className="primary" disabled={busy}>
                        Participar a partir de hoje <ArrowRight size={17} />
                      </button>
                    </form>
                  ) : (
                    <>
                      <p>Crie um hábito deste pilar para participar.</p>
                      <button
                        className="create-choice"
                        disabled={busy}
                        onClick={() => setCreating(c.pillar)}
                      >
                        <Plus size={17} /> Criar hábito
                      </button>
                    </>
                  )}
                </article>
              );
            })}
          </div>
        </section>
      )}
      {section(
        "Desafios anteriores",
        board.entries.filter((e) => !active(e)),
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

export function ChallengeTabs({ collective }: { collective: boolean }) {
  return (
    <nav aria-label="Tipo de desafio" className="challenge-tabs">
      <a href="#desafios" aria-current={!collective ? "page" : undefined}>
        Individuais
      </a>
      <a href="#coletivos" aria-current={collective ? "page" : undefined}>
        Coletivos
      </a>
    </nav>
  );
}
export function Heading({ challenge: c }: { challenge: Challenge }) {
  const [, label, Icon] = pillars.find(([key]) => key === c.pillar)!;
  return (
    <header>
      <span className={"habit-icon " + c.pillar}>
        <Icon size={24} />
      </span>
      <div>
        <small>{label}</small>
        <h3>{c.title}</h3>
      </div>
      <strong>{c.days} dias</strong>
    </header>
  );
}
