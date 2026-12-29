import { useEffect, useState } from "react";
import {
  ArrowLeft,
  Award,
  Check,
  Compass,
  Droplets,
  Flame,
  HeartHandshake,
  Lock,
  Medal,
  Sprout,
  Trophy,
  Users,
} from "lucide-react";
import { LifeTree } from "./LifeTree";
import type { Tree } from "./TreeArt";
import "./rewards.css";

const icons = {
  first: Sprout,
  water: Droplets,
  streak: Flame,
  balance: Compass,
  challenges: Trophy,
  faith: HeartHandshake,
  community: Users,
};
type Progress = {
  tree: Tree;
  xp: number;
  level: number;
  name: string;
  minimum: number;
  next?: number;
  sources: { label: string; count: number; points: number }[];
  badges: {
    id: keyof typeof icons;
    name: string;
    goal: string;
    value: number;
    target: number;
  }[];
};
const number = (n: number) => n.toLocaleString("pt-BR");

export function Rewards({
  onExpired,
  showTree,
}: {
  onExpired: () => void;
  showTree?: boolean;
}) {
  const [data, setData] = useState<Progress>();
  const [failed, setFailed] = useState(false);
  async function load() {
    setFailed(false);
    try {
      const response = await fetch("/api/habits/rewards", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          zone: Intl.DateTimeFormat().resolvedOptions().timeZone,
        }),
      });
      if (response.status === 401) return onExpired();
      if (!response.ok) throw Error();
      setData(await response.json());
    } catch {
      setFailed(true);
    }
  }
  useEffect(() => {
    void load();
  }, []);
  if (failed)
    return (
      <div className="day-error" role="alert">
        Não foi possível carregar suas conquistas.
        <button onClick={() => void load()}>Tentar novamente</button>
      </div>
    );
  if (!data) return <p role="status">Carregando conquistas…</p>;
  const medals = data.badges.filter((b) => b.value >= b.target);
  if (showTree)
    return (
      <LifeTree
        tree={data.tree}
        level={data.level}
        xp={data.xp}
        earned={medals.map((b) => b.name)}
      />
    );
  const earned = medals.length;
  return (
    <div className="rewards">
      <a href="#hoje">
        <ArrowLeft size={17} /> Voltar para Hoje
      </a>
      <div className="reward-heading">
        <h1>Minhas conquistas</h1>
        <span>
          <Lock size={14} /> Só você vê este progresso
        </span>
      </div>
      <a className="share-achievement" href="#compartilhar">
        Compartilhar conquista →
      </a>
      <div className="welcome reward-level">
        <div className="level-seal">
          <Award size={54} strokeWidth={1.5} />
        </div>
        <div className="level-track">
          <div className="eyebrow">Nível {data.level} de 7</div>
          <div className="level-line">
            <h2>{data.name}</h2>
            <strong>{number(data.xp)} XP</strong>
          </div>
          <progress
            aria-label="Progresso no nível"
            max={data.next ? data.next - data.minimum : 1}
            value={data.next ? data.xp - data.minimum : 1}
          />
          <div>
            {data.next
              ? "Faltam " +
                number(data.next - data.xp) +
                " XP para o próximo nível."
              : "Você alcançou o último nível!"}
          </div>
        </div>
      </div>
      <a href="#arvore" className="mt-4">
        <Sprout size={19} />
        Árvore da Vida
      </a>
      <div className="reward-columns">
        <div>
          <h2>
            <Medal size={22} /> Medalhas{" "}
            <span>
              {earned} de {data.badges.length}
            </span>
          </h2>
          <ul className="badge-list">
            {data.badges.map((b) => {
              const Icon = icons[b.id] ?? Award;
              const done = b.value >= b.target;
              return (
                <li key={b.id} className={done ? "earned" : ""}>
                  <div className="badge-symbol">
                    <Icon size={24} />
                  </div>
                  <div>
                    <h3>{b.name}</h3>
                    <p>{b.goal}.</p>
                    {done ? (
                      <strong>
                        <Check size={16} />
                        Conquistada
                      </strong>
                    ) : (
                      <div className="badge-track">
                        <progress
                          aria-label={b.name}
                          max={b.target}
                          value={b.value}
                        />
                        <span>
                          {b.value} de {b.target}
                        </span>
                      </div>
                    )}
                  </div>
                </li>
              );
            })}
          </ul>
        </div>
        <div>
          <h2>Como ganhei XP</h2>
          <div className="xp-breakdown">
            <ul>
              {data.sources.map((s) => (
                <li key={s.label}>
                  <div>
                    {s.label}
                    <small>
                      {number(s.count)} × {s.points} XP
                    </small>
                  </div>
                  <strong>{number(s.count * s.points)} XP</strong>
                </li>
              ))}
            </ul>
            <p>
              Os pontos acompanham seus registros. Corrigir uma meta pode mudar
              o nível e as medalhas. Desafios contam após o último dia.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
