import { useState } from "react";
import {
  ArrowLeft,
  ChevronLeft,
  ChevronRight,
  Flower2,
  Lock,
} from "lucide-react";
import {
  TreeArt,
  milestones,
  type Tree,
  type Pillar,
  type Growth,
} from "./TreeArt";
import { pillars } from "./pillars";
import "./life-tree.css";

function monthKey(month: string, offset: number) {
  const [y, m] = month.split("-").map(Number);
  return new Date(Date.UTC(y, m - 1 + offset, 1)).toISOString().slice(0, 7);
}
function History({ branch, month }: { branch: Growth; month: string }) {
  const [offset, setOffset] = useState(0);
  const first = Object.keys(branch.months).sort()[0];
  if (!first)
    return (
      <p className="life-hint">
        Ao cumprir o primeiro hábito deste pilar, você verá aqui a evolução do
        ramo.
      </p>
    );
  const months = Array.from({ length: 6 }, (_, i) =>
    monthKey(month, offset + i - 5),
  );
  let sum = Object.entries(branch.months).reduce(
    (n, [k, v]) => (k < months[0] ? n + v : n),
    0,
  );
  return (
    <div className="life-history">
      <div>
        <strong>Histórico do ramo</strong>
        <button
          aria-label="Seis meses anteriores"
          disabled={first >= months[0]}
          onClick={() => setOffset(offset - 6)}
        >
          <ChevronLeft size={18} />
        </button>
        <button
          aria-label="Seis meses seguintes"
          disabled={!offset}
          onClick={() => setOffset(offset + 6)}
        >
          <ChevronRight size={18} />
        </button>
      </div>
      <ol>
        {months.map((key) => {
          sum += branch.months[key] ?? 0;
          const date = new Date(key + "-01T00:00:00Z");
          return (
            <li
              key={key}
              aria-label={
                date.toLocaleDateString("pt-BR", {
                  month: "long",
                  year: "numeric",
                  timeZone: "UTC",
                }) +
                ": " +
                sum
              }
            >
              <b>{sum}</b>
              <i
                style={{
                  height: sum ? Math.max(4, (42 * sum) / branch.total) : 2,
                }}
              />
              <span>
                {date
                  .toLocaleDateString("pt-BR", {
                    month: "short",
                    timeZone: "UTC",
                  })
                  .replace(".", "")}
                /{key.slice(2, 4)}
              </span>
            </li>
          );
        })}
      </ol>
      <p>Hábitos cumpridos até cada mês.</p>
    </div>
  );
}

export function LifeTree({
  tree,
  level,
  xp,
  earned,
}: {
  tree: Tree;
  level: number;
  xp: number;
  earned: string[];
}) {
  const [stage, setStage] = useState(level);
  const [selected, select] = useState<Pillar>("food");
  const branch = tree.branches[selected];
  const [, label, Icon] = pillars.find(([key]) => key === selected)!;
  const next = milestones.find((n) => n > branch.total);
  return (
    <div className="life">
      <a href="#hoje">
        <ArrowLeft size={17} /> Voltar para Hoje
      </a>
      <div className="life-title">
        <h1>Árvore da Vida</h1>
        <span>
          <Lock size={14} /> Só você vê sua árvore
        </span>
      </div>
      <div className="life-layout">
        <div className="life-panel">
          <TreeArt
            tree={tree}
            stage={stage}
            selected={selected}
            select={select}
            earned={earned}
          />
          <div className="life-caption" aria-live="polite">
            <Icon size={18} />
            {label} · {branch.total}{" "}
            {branch.total === 1 ? "conclusão" : "conclusões"}
          </div>
          <div className="life-phases">
            <button
              aria-label="Fase anterior"
              disabled={stage === 1}
              onClick={() => setStage(stage - 1)}
            >
              <ChevronLeft />
            </button>
            <div aria-live="polite">
              <strong>
                {stage === level ? "Nível atual" : "Prévia"} · {stage} de 7
              </strong>
              <h2>{tree.stages[stage - 1]}</h2>
            </div>
            <button
              aria-label="Próxima fase"
              disabled={stage === 7}
              onClick={() => setStage(stage + 1)}
            >
              <ChevronRight />
            </button>
          </div>
          {stage !== level ? (
            <button className="life-reset" onClick={() => setStage(level)}>
              Voltar ao meu nível
            </button>
          ) : (
            <p className="life-hint">
              Use as setas para conhecer as sete fases.
            </p>
          )}
        </div>
        <div className="life-panel life-detail">
          <div className="life-summary">
            <span>
              {xp.toLocaleString("pt-BR")} XP · {tree.stages[level - 1]}
            </span>
            <a href="#conquistas">Minhas conquistas</a>
          </div>
          <h2>Meus oito ramos</h2>
          <p>
            Escolha um ícone na árvore ou um pilar abaixo. Cada hábito cumprido
            faz o ramo crescer.
          </p>
          <div className="life-options">
            {pillars.map(([id, title, Mark]) => (
              <button
                key={id}
                aria-pressed={id === selected}
                onClick={() => select(id)}
              >
                <Mark size={17} />
                {title}
              </button>
            ))}
          </div>
          <div className="life-stats" aria-live="polite">
            <h3>
              <Icon size={20} />
              {label}
            </h3>
            <strong>
              {branch.total}{" "}
              {branch.total === 1 ? "hábito cumprido" : "hábitos cumpridos"}
            </strong>
            <div className="life-ticks" aria-hidden="true">
              {milestones.map((n) => (
                <i key={n} className={branch.total >= n ? "filled" : ""} />
              ))}
            </div>
            <p>
              {next
                ? "Próxima folha com " +
                  next +
                  (next === 1 ? " conclusão." : " conclusões.")
                : "Ramo completo. Cada novo hábito continua contando."}
            </p>
          </div>
          <History key={selected} branch={branch} month={tree.month} />
        </div>
      </div>
      <div className="life-note">
        <Flower2 size={22} />
        <div>
          <strong>
            {earned.length === 1 ? "1 medalha" : earned.length + " medalhas"}
          </strong>
          <p>
            Cada medalha acrescenta uma flor ao pé da árvore. A partir de
            Frutificar, elas viram frutos. A árvore mantém o crescimento durante
            as pausas.
          </p>
        </div>
      </div>
    </div>
  );
}
