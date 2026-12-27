import { useEffect, useState } from "react";
import {
  ArrowLeft,
  ArrowRight,
  Check,
  Compass,
  LockKeyhole,
  Pencil,
  RotateCcw,
} from "lucide-react";
import { pillars } from "./pillars";
import "./assessment.css";

type Props = { onExpired: () => void; onResolved: () => void };
type Pillar = (typeof pillars)[number][0];
type Answer = { pillar: Pillar; days: number };
type Result = { completedAt: string | null; answers: Answer[] };
type Draft = Partial<Record<Pillar, number>>;
const questions: Record<Pillar, string> = {
  food: "você comeu frutas?",
  water: "você seguiu sua rotina de hidratação?",
  sun: "você passou tempo à luz do dia?",
  exercise: "você praticou atividade física?",
  air: "você frequentou ambientes ao ar livre?",
  rest: "você acordou se sentindo descansado?",
  balance: "você praticou moderação em um hábito escolhido por você?",
  faith: "você reservou tempo para oração ou reflexão?",
};
const frequency = (days: number | undefined) =>
  days === undefined ? "Sem resposta" : days === 1 ? "1 dia" : days + " dias";

function useDismiss({ onExpired, onResolved }: Props) {
  const [pending, setPending] = useState(false);
  const [failed, setFailed] = useState(false);
  async function dismiss() {
    setPending(true);
    setFailed(false);
    try {
      const response = await fetch("/api/assessment/dismiss", {
        method: "POST",
      });
      if (response.status === 401) {
        onExpired();
        return;
      }
      if (!response.ok) throw Error();
      onResolved();
      location.hash = "hoje";
    } catch {
      setFailed(true);
    } finally {
      setPending(false);
    }
  }
  return { dismiss, pending, failed };
}

export function Invitation(props: Props) {
  const { dismiss, pending, failed } = useDismiss(props);
  return (
    <div className="invite">
      <Compass size={25} />
      <div>
        <b>Como foi sua última semana?</b>
        <p>
          Reflita sobre os oito pilares em uma avaliação opcional e privada.
        </p>
        {failed && (
          <p role="alert" className="error">
            Não foi possível dispensar o convite. Tente de novo.
          </p>
        )}
      </div>
      <a href="#avaliacao">
        Iniciar avaliação <ArrowRight size={16} />
      </a>
      <button disabled={pending} onClick={dismiss}>
        Agora não
      </button>
    </div>
  );
}

export function Assessment(props: Props) {
  const [result, setResult] = useState<Result>();
  const [step, setStep] = useState(0);
  const [draft, setDraft] = useState<Draft>({});
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const { dismiss, pending, failed } = useDismiss(props);
  const busy = pending || saving;
  const review = pillars.length;
  const answers = pillars.flatMap(([pillar]) =>
    draft[pillar] === undefined ? [] : [{ pillar, days: draft[pillar] }],
  );

  async function request(confirm = false) {
    setError("");
    setSaving(true);
    try {
      const response = await fetch(
        "/api/assessment",
        confirm
          ? {
              method: "PUT",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ answers }),
            }
          : { cache: "no-store" },
      );
      if (response.status === 401) {
        props.onExpired();
        return;
      }
      if (!response.ok) throw Error();
      const latest: Result = await response.json();
      setResult(latest);
      if (latest.completedAt) {
        props.onResolved();
        setStep(-1);
      }
    } catch {
      setError(
        confirm
          ? "Não foi possível confirmar. Suas escolhas continuam aqui."
          : "Não foi possível carregar sua avaliação.",
      );
    } finally {
      setSaving(false);
    }
  }
  useEffect(() => {
    void request();
  }, []);
  if (!result)
    return error ? (
      <div className="load-error">
        <p role="alert">{error}</p>
        <button onClick={() => request()}>Tentar novamente</button>
      </div>
    ) : (
      <p role="status">Carregando avaliação…</p>
    );

  function edit() {
    setDraft(
      Object.fromEntries(result!.answers.map((a) => [a.pillar, a.days])),
    );
    setError("");
    setStep(0);
  }
  const [key, title, Icon] = pillars[step] ?? pillars[0];
  const warning =
    error ||
    (failed && "Não foi possível dispensar o convite. Tente novamente.");
  return (
    <div className="assessment">
      <div className="assessment-heading">
        <div>
          <div className="eyebrow">Oito pilares</div>
          <h1>{step < 0 ? "Meu panorama" : "Avaliação pessoal"}</h1>
        </div>
        <span>
          <LockKeyhole size={16} /> Só você vê as respostas
        </span>
      </div>
      {step < 0 ? (
        <Panorama result={result} edit={edit} />
      ) : (
        <>
          <div className="quiz-layout">
            <div className="quiz-card">
              {step === review ? (
                <>
                  <h2>Revise suas respostas</h2>
                  <p>
                    Selecione um pilar para ajustar a resposta antes de
                    confirmar.
                  </p>
                  <div className="review-list">
                    {pillars.map(([id, label, Mark], index) => (
                      <button
                        key={id}
                        disabled={busy}
                        onClick={() => setStep(index)}
                      >
                        <Mark size={18} />
                        {label}
                        <span>{frequency(draft[id])}</span>
                        <Pencil size={14} />
                      </button>
                    ))}
                  </div>
                  {answers.length === 0 ? (
                    <p>
                      Sem respostas para salvar. Você pode voltar ou sair sem
                      alterar seu panorama.
                    </p>
                  ) : (
                    result.completedAt && (
                      <p>
                        Ao confirmar, estas respostas substituirão a avaliação
                        anterior.
                      </p>
                    )
                  )}
                  <div className="quiz-actions">
                    <button disabled={busy} onClick={() => setStep(review - 1)}>
                      <ArrowLeft size={17} />
                      Voltar
                    </button>
                    {answers.length > 0 && (
                      <button
                        className="primary"
                        disabled={busy}
                        onClick={() => request(true)}
                      >
                        {saving ? "Salvando…" : "Confirmar avaliação"}
                        <Check size={18} />
                      </button>
                    )}
                  </div>
                </>
              ) : (
                <>
                  <div className="quiz-count">Pergunta {step + 1} de 8</div>
                  <div className="quiz-progress" aria-hidden="true">
                    {pillars.map(([id], i) => (
                      <i
                        key={id}
                        data-active={i === step}
                        data-filled={draft[id] !== undefined}
                      />
                    ))}
                  </div>
                  <div className="quiz-symbol">
                    <Icon size={32} />
                  </div>
                  <div aria-live="polite">
                    <h2>{title}</h2>
                    <p className="question" id="question">
                      Em quantos dos últimos sete dias completos{" "}
                      {questions[key]}
                    </p>
                  </div>
                  <div
                    role="group"
                    aria-labelledby="question"
                    className="options"
                  >
                    {Array.from({ length: 8 }, (_, i) => (
                      <button
                        key={i}
                        disabled={busy}
                        aria-label={frequency(i)}
                        aria-pressed={draft[key] === i}
                        onClick={() => setDraft({ ...draft, [key]: i })}
                      >
                        {i}
                      </button>
                    ))}
                  </div>
                  <div className="scale-labels">
                    <span>Nenhum dia</span>
                    <span>Todos os dias</span>
                  </div>
                  <div className="quiz-actions">
                    <button
                      disabled={!step || busy}
                      onClick={() => setStep(step - 1)}
                    >
                      <ArrowLeft size={17} /> Voltar
                    </button>
                    <button
                      disabled={busy}
                      onClick={() => {
                        setDraft({ ...draft, [key]: undefined });
                        setStep(step + 1);
                      }}
                    >
                      Pular
                    </button>
                    <button
                      className="primary"
                      disabled={draft[key] === undefined || busy}
                      onClick={() => setStep(step + 1)}
                    >
                      {step === 7 ? "Revisar" : "Próxima"}
                      <ArrowRight size={17} />
                    </button>
                  </div>
                </>
              )}
              {warning && (
                <p role="alert" className="error">
                  {warning}
                </p>
              )}
            </div>
            <div className="quiz-guide">
              <h2>Seu ritmo, suas escolhas</h2>
              <p>
                Conte os sete dias até ontem. Se você não praticou a atividade,
                marque zero. Se preferir não responder, pule a pergunta.
              </p>
              <p>Suas escolhas só são salvas na confirmação.</p>
              {step !== review && (
                <button disabled={busy} onClick={() => setStep(review)}>
                  Revisar respostas <ArrowRight size={16} />
                </button>
              )}
              {result.completedAt ? (
                <button disabled={busy} onClick={() => setStep(-1)}>
                  Cancelar edição
                </button>
              ) : (
                <button disabled={busy} onClick={dismiss}>
                  Pular avaliação
                </button>
              )}
            </div>
          </div>
        </>
      )}
    </div>
  );
}

function Panorama({ result, edit }: { result: Result; edit: () => void }) {
  const values: Draft = Object.fromEntries(
    result.answers.map((a) => [a.pillar, a.days]),
  );
  const skipped = pillars.filter(([id]) => values[id] === undefined);
  return (
    <>
      <div className="result-top">
        <p>
          Concluída em{" "}
          {new Date(result.completedAt!).toLocaleDateString("pt-BR")} ·{" "}
          {result.answers.length === 1
            ? "1 pilar respondido"
            : result.answers.length + " pilares respondidos"}
        </p>
        <button onClick={edit}>
          <RotateCcw size={16} />
          Refazer avaliação
        </button>
      </div>
      <div className="results">
        <div className="quiz-card">
          <h2>Frequência por pilar</h2>
          <Radar values={values} />
          <p>
            O anel interno indica zero dias e o externo, sete. Pilares sem resposta
            ficam sem marcador.
          </p>
        </div>
        <div className="quiz-card">
          <h2>Da menor à maior frequência</h2>
          <ol>
            {result.answers.map(({ pillar, days }) => {
              const [, label, Mark] = pillars.find(([id]) => id === pillar)!;
              return (
                <li key={pillar}>
                  <Mark size={18} />
                  {label}
                  <strong>{frequency(days)}</strong>
                </li>
              );
            })}
          </ol>
          {skipped.length > 0 && (
            <div className="omissions">
              <h3>Sem resposta ({skipped.length})</h3>
              <p>{skipped.map(([, label]) => label).join(" · ")}</p>
            </div>
          )}
        </div>
      </div>
      <p className="reflection">
        Qual desses hábitos você gostaria de cultivar na próxima semana?
      </p>
    </>
  );
}

function Radar({ values }: { values: Draft }) {
  const point = (i: number, r: number) => {
    const angle = (i * Math.PI) / 4;
    return { x: 220 + Math.sin(angle) * r, y: 172 - Math.cos(angle) * r };
  };
  const polygon = (r: (i: number) => number) =>
    pillars
      .map((_, i) => {
        const { x, y } = point(i, r(i));
        return x + "," + y;
      })
      .join(" ");
  const radius = (days: number) => 14 + days * 16;
  const complete = pillars.every(([id]) => values[id] !== undefined);
  return (
    <svg className="radar" viewBox="0 0 440 344" aria-hidden="true">
      {[0, 1, 2, 3, 4, 5, 6, 7].map((r) => (
        <polygon
          key={r}
          points={polygon(() => radius(r))}
          fill="none"
          stroke="#d4e3da"
        />
      ))}
      {pillars.map(([id, label], i) => {
        const end = point(i, 126),
          pos = point(i, i === 2 || i === 6 ? 174 : 154);
        return (
          <g key={id}>
            <line x1={220} y1={172} x2={end.x} y2={end.y} stroke="#ccded4" />
            <text
              x={pos.x}
              y={pos.y}
              textAnchor="middle"
              dominantBaseline="middle"
              fill={values[id] === undefined ? "#647970" : "#124e40"}
              fontSize={13}
            >
              {label}
            </text>
          </g>
        );
      })}
      {complete && (
        <polygon
          points={polygon((i) => radius(values[pillars[i][0]]!))}
          fill="#31876533"
          stroke="#176454"
          strokeWidth={2}
        />
      )}
      {pillars.map(([id], i) => {
        const days = values[id];
        if (days === undefined) return null;
        const { x, y } = point(i, radius(days));
        return (
          <circle
            key={id}
            cx={x}
            cy={y}
            r={5}
            stroke="white"
            strokeWidth={1.5}
            fill="#11644e"
          />
        );
      })}
    </svg>
  );
}
