import { pillars } from "./pillars";

export type Pillar = (typeof pillars)[number][0];
export type Growth = { total: number; months: Record<string, number> };
export type Tree = {
  month: string;
  stages: string[];
  branches: Record<Pillar, Growth>;
};
export const milestones = [1, 3, 7, 14, 30, 60];
// Anchor of the control, tip of the bough and its origin on the trunk.
const points = [
  [72, 266, 159, 259, 329],
  [102, 150, 182, 192, 288],
  [189, 78, 239, 140, 248],
  [278, 45, 287, 110, 207],
  [362, 45, 353, 110, 207],
  [451, 78, 401, 140, 248],
  [538, 150, 458, 192, 288],
  [568, 266, 481, 259, 329],
];
const colors = ["#377f63", "#68a45c", "#92bc62", "#bad774", "#4b9660"];
const range = (n: number) => Array.from({ length: n }, (_, i) => i);

function Leaf({
  x,
  y,
  angle,
  size,
  fill,
}: {
  x: number;
  y: number;
  angle: number;
  size: number;
  fill: string;
}) {
  return (
    <g transform={`translate(${x} ${y}) rotate(${angle}) scale(${size})`}>
      <path d="M0 0Q-23-18 0-48Q24-22 0 0" fill={fill} />
      <path
        d="M0-1Q-2-18 0-36"
        fill="none"
        stroke="#f3f7be"
        strokeWidth="1.4"
        opacity=".65"
      />
    </g>
  );
}

function Blossom({ fruit = false }: { fruit?: boolean }) {
  return fruit ? (
    <g>
      <path d="M0 1q-2-10 4-15" stroke="#774825" strokeWidth="2" fill="none" />
      <circle r="10" fill="#e47738" />
      <circle cx="-2" cy="-2" r="8" fill="#ffac42" />
      <circle cx="-4" cy="-5" r="2" fill="#fff0a5" />
    </g>
  ) : (
    <g>
      {range(5).map((i) => (
        <ellipse
          key={i}
          cy="-6"
          rx="4.5"
          ry="6"
          transform={`rotate(${72 * i})`}
          fill="#fff5d5"
        />
      ))}
      <circle r="4.5" fill="#ed9756" />
    </g>
  );
}

function Landscape() {
  return (
    <>
      <defs>
        <linearGradient id="tree-sky" x2="0" y2="1">
          <stop stopColor="#cdebe6" />
          <stop offset=".73" stopColor="#fff5d5" />
        </linearGradient>
        <linearGradient id="tree-wood">
          <stop stopColor="#6a4230" />
          <stop offset=".55" stopColor="#a66b40" />
          <stop offset="1" stopColor="#66432b" />
        </linearGradient>
        <linearGradient id="tree-lawn" x2="0" y2="1">
          <stop stopColor="#a7c973" />
          <stop offset="1" stopColor="#498973" />
        </linearGradient>
      </defs>
      <rect width="640" height="470" fill="url(#tree-sky)" />
      <circle cx="478" cy="221" r="90" fill="#fffbe0" opacity=".44" />
      <circle cx="478" cy="221" r="64" fill="#fffbe0" />
      <path
        d="M0 145q23-19 41-16 31-50 79-8 36-2 49 24M458 180q17-18 56-13 35-41 67-6 35-8 59 19"
        fill="#fff"
        opacity=".6"
      />
      <path
        d="M28 77q8-2 14 5 5-10 14-10M59 58q5-1 10 4 4-8 10-8M552 69q9-3 16 6 5-11 16-10"
        stroke="#69968a"
        strokeWidth="2.4"
        strokeLinecap="round"
        fill="none"
      />
      <path
        d="M0 222Q94 241 200 318Q304 365 467 270T640 219V470H0"
        fill="#a5c9a4"
      />
      <path d="M0 275Q86 270 240 331T640 254V470H0" fill="#6da990" />
      <path d="M0 357Q212 303 436 365Q510 386 640 320V470H0" fill="#bdd689" />
      <path d="M0 423Q280 308 640 385V470H0" fill="url(#tree-lawn)" />
      <path
        d="M0 367Q70 368 209 470H0M640 382Q555 380 403 470H640"
        fill="#377c68"
        opacity=".68"
      />
      {range(42).map((i) => (
        <g
          key={i}
          transform={`translate(${(i * 137) % 639} ${402 + ((i * 41) % 69)}) scale(${0.5 + (i % 5) * 0.17})`}
        >
          <path
            d="M0 0q-12-5-13-16Q-5-14 0 0q2-13 11-20Q11-7 0 0"
            fill={i % 2 ? "#286f56" : "#bad583"}
          />
          {i % 3 === 0 && <circle cy="-13" r="3.2" fill="#ffedb2" />}
        </g>
      ))}
      <ellipse
        cx="320"
        cy="388"
        rx="118"
        ry="15"
        fill="#285c46"
        opacity=".23"
      />
    </>
  );
}

function Sapling({ stage }: { stage: number }) {
  return (
    <g>
      <path d="M229 393Q268 353 317 362Q375 358 407 393Z" fill="#895736" />
      <path d="M248 383q77-39 138 1" fill="#b17745" />
      {stage === 1 ? (
        <g>
          {range(9).map((i) => (
            <path
              key={i}
              d="M320 304v-16"
              stroke="#e1aa45"
              strokeWidth="4"
              strokeLinecap="round"
              transform={`rotate(${i * 22 - 88} 320 354)`}
            />
          ))}
          <path
            d="M304 373C275 343 318 315 344 317C354 356 337 380 304 373"
            fill="#905328"
            stroke="#fff3c0"
            strokeWidth="4"
          />
          <path d="M308 368Q303 338 338 323Q318 337 308 368" fill="#ecb75c" />
        </g>
      ) : (
        <>
          <path
            d={
              stage === 2
                ? "M320 373Q327 328 312 299"
                : "M320 374Q295 300 327 210"
            }
            stroke="#447846"
            strokeWidth={stage === 2 ? 8 : 12}
            fill="none"
            strokeLinecap="round"
          />
          <Leaf x={318} y={324} angle={-62} size={1.55} fill="#40865a" />
          <Leaf x={318} y={307} angle={53} size={1.8} fill="#7aaf4e" />
          <Leaf x={315} y={299} angle={-19} size={1.17} fill="#a2c956" />
          {stage === 3 && (
            <>
              <Leaf x={315} y={274} angle={-60} size={1.75} fill="#68a449" />
              <Leaf x={319} y={250} angle={47} size={1.6} fill="#398058" />
              <Leaf x={326} y={226} angle={-13} size={1.15} fill="#8db846" />
            </>
          )}
        </>
      )}
    </g>
  );
}

function Crown({ stage }: { stage: number }) {
  const lush = stage === 7;
  return (
    <g>
      {points.map(([, , x, y], i) => (
        <g
          key={i}
          transform={`translate(${x} ${y}) scale(${lush ? 1.17 : stage === 4 ? 0.84 : 1})`}
        >
          {range(9).map((j) => (
            <circle
              key={j}
              cx={Math.cos(j * 2.4) * 34}
              cy={Math.sin(j * 2.4) * 30}
              r={32 + (j % 4) * 4}
              fill={colors[(i + j) % 5]}
            />
          ))}
        </g>
      ))}
      <path
        d="M241 393C325 374 296 328 309 267Q318 217 315 142Q345 225 332 298C328 356 356 380 400 393Q350 391 330 380L310 397L305 381Q276 394 241 393"
        fill="url(#tree-wood)"
      />
      {points.map(([, , x, y, start], i) => {
        const sign = i < 4 ? -1 : 1;
        return (
          <g key={i}>
            <path
              d={`M320 ${start} C${320 + sign * 33} ${start - 48} ${x - sign * 35} ${y + 65} ${x} ${y} C${x - sign * 42} ${y + 45} ${320 + sign * 40} ${start - 63} 320 ${start - 24}`}
              fill="#835236"
            />
            {range(lush ? 17 : 12).map((j) => {
              const a = j * 2.4 + i;
              return (
                <Leaf
                  key={j}
                  x={x + Math.cos(a) * 33}
                  y={y + Math.sin(a) * 28}
                  angle={a * 57 + 90}
                  size={0.47 + (j % 4) * 0.14}
                  fill={colors[(i + j + 2) % 5]}
                />
              );
            })}
            {stage >= 5 &&
              range(lush ? 5 : 3).map((j) => (
                <g
                  key={j}
                  transform={`translate(${x + Math.cos(j * 2.4 + i) * 39} ${y + Math.sin(j * 2.4 + i) * 31}) scale(.78)`}
                >
                  <Blossom fruit={stage >= 6 && j % 2 === 0} />
                </g>
              ))}
          </g>
        );
      })}
    </g>
  );
}

export function TreePortrait({ stage }: { stage: number }) {
  return (
    <svg
      role="img"
      aria-label={"Árvore da Vida na fase " + stage}
      viewBox="0 0 640 470"
    >
      <Landscape />
      {stage <= 3 ? <Sapling stage={stage} /> : <Crown stage={stage} />}
    </svg>
  );
}

export function TreeArt({
  tree,
  stage,
  selected,
  select,
  earned,
}: {
  tree: Tree;
  stage: number;
  selected: Pillar;
  select: (p: Pillar) => void;
  earned: string[];
}) {
  return (
    <div className="life-scene">
      <svg viewBox="0 0 640 470" aria-hidden="true">
        <Landscape />
        {stage < 4 &&
          points.map(([x, y], i) => (
            <path
              key={i}
              d={`M${x} ${y} Q${x} ${305 - (i % 2) * 24} 320 358`}
              stroke="#589270"
              strokeWidth="2.5"
              strokeDasharray="2 9"
              strokeLinecap="round"
              opacity=".42"
              fill="none"
            />
          ))}
        <g key={stage} className="life-grow">
          {stage <= 3 ? <Sapling stage={stage} /> : <Crown stage={stage} />}
        </g>
        {points.map(([x, y, tx, ty], i) => {
          const id = pillars[i][0];
          const growth = milestones.filter(
            (n) => tree.branches[id].total >= n,
          ).length;
          const sign = i < 4 ? -1 : 1;
          const endX = stage < 4 ? x - sign * 36 : tx,
            endY = stage < 4 ? y + 53 : ty;
          return (
            <g key={id} onClick={() => select(id)} className="life-limb">
              {stage >= 4 && (
                <circle cx={tx} cy={ty} r={50} fill="transparent" />
              )}
              <path
                d={`M${x} ${y}Q${x} ${endY} ${endX} ${endY}`}
                fill="none"
                stroke={selected === id ? "#eaae43" : "#52815a"}
                strokeWidth={selected === id ? 7 : 4}
                opacity={growth || stage >= 4 ? 1 : 0}
              />
              {range(growth).map((j) => (
                <Leaf
                  key={j}
                  x={x - sign * (15 + j * 7)}
                  y={y + 30 + ((endY - y - 30) * j) / 6}
                  angle={sign * (j % 2 ? 110 : -43)}
                  size={0.72}
                  fill={j % 2 ? "#21674c" : "#99c84e"}
                />
              ))}
            </g>
          );
        })}
        {earned.map((name, i) => (
          <g
            key={name}
            transform={`translate(${320 + (i - (earned.length - 1) / 2) * 32} 410)`}
          >
            <Blossom fruit={stage >= 6} />
          </g>
        ))}
      </svg>
      {pillars.map(([id, label, Icon], i) => (
        <button
          key={id}
          type="button"
          aria-label={label}
          title={label}
          aria-pressed={selected === id}
          onClick={() => select(id)}
          style={{
            left: points[i][0] / 6.4 + "%",
            top: points[i][1] / 4.7 + "%",
          }}
        >
          <Icon size={22} />
        </button>
      ))}
    </div>
  );
}
