import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { ArrowRight, Leaf, LogOut, ShieldCheck } from "lucide-react";
import "@fontsource-variable/dm-sans";
import "@fontsource/lora/500.css";
import "./style.css";
import { Profile } from "./Profile";
import { Rewards } from "./Rewards";
import { Social } from "./Social";
import { Today } from "./Today";
import { Campaigns } from "./Campaigns";
import { Challenges } from "./Challenges";
import { History } from "./History";
import { Assessment, Invitation } from "./Assessment";
import { completeLogin, unavailable } from "./auth";

type Session = { email: string; expiresAt: string; inviteAssessment: boolean };

function Brand() {
  return (
    <div className="flex shrink-0 items-center gap-2 text-3xl font-bold tracking-tight">
      <span className="brand">
        <Leaf size={24} />
      </span>
      7 Lives
    </div>
  );
}

function App({ message }: { message: string }) {
  const [route, setRoute] = useState(location.hash);
  useEffect(() => {
    const navigate = () => setRoute(location.hash);
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);

  const [session, setSession] = useState<Session>();
  const [busy, setBusy] = useState(true);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [notice, setNotice] = useState(message);
  const generation = useRef(0);

  async function refresh() {
    const ticket = ++generation.current;
    try {
      const response = await fetch("/api/session", { cache: "no-store" });
      if (!response.ok && response.status !== 401) throw Error();
      const current: Session | undefined = response.ok
        ? await response.json()
        : undefined;
      if (ticket === generation.current) {
        setSession(current);
        if (current)
          document.getElementById("private")?.removeAttribute("hidden");
      }
    } catch {
      if (ticket === generation.current) {
        setSession(undefined);
        setErrors({ form: unavailable });
      }
    } finally {
      if (ticket === generation.current) setBusy(false);
    }
  }

  useEffect(() => {
    const conceal = () => {
      generation.current++;
      document.getElementById("private")?.setAttribute("hidden", "");
    };
    const resume = () => {
      if (document.hidden) conceal();
      else void refresh();
    };
    const restore = (ev: PageTransitionEvent) => {
      if (ev.persisted) resume();
    };
    void refresh();
    window.addEventListener("pagehide", conceal);
    window.addEventListener("pageshow", restore);
    document.addEventListener("visibilitychange", resume);
    return () => {
      window.removeEventListener("pagehide", conceal);
      window.removeEventListener("pageshow", restore);
      document.removeEventListener("visibilitychange", resume);
    };
  }, []);

  useEffect(() => {
    if (!session) return;
    const timer = window.setTimeout(
      () => {
        setSession(undefined);
        setNotice("Sua sessão expirou. Entre novamente.");
      },
      Date.parse(session.expiresAt) - Date.now(),
    );
    return () => clearTimeout(timer);
  }, [session]);

  async function enter(register: boolean) {
    setBusy(true);
    setErrors({});
    try {
      const res = await fetch("/api/auth/start", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ register }),
      });
      if (!res.ok) throw Error();
      sessionStorage.setItem("returnTo", location.hash);
      location.assign((await res.json()).url);
    } catch {
      setErrors({ form: unavailable });
      setBusy(false);
    }
  }

  async function logout() {
    generation.current++;
    setBusy(true);
    try {
      const response = await fetch("/api/logout", { method: "POST" });
      if (!response.ok && response.status !== 401) throw Error();
      setSession(undefined);
      if (response.ok) location.assign((await response.json()).url);
      setNotice("Você saiu da sua conta.");
    } catch {
      setErrors({ form: "Não foi possível sair. Tente novamente." });
    } finally {
      setBusy(false);
    }
  }

  const Screen =
    route === "#social" || route.startsWith("#@")
      ? Social
      : route === "#perfil"
        ? Profile
        : route === "#conquistas" || route === "#arvore"
          ? Rewards
          : route === "#historico"
            ? History
            : route === "#avaliacao"
              ? Assessment
              : route === "#coletivos" || route.startsWith("#coletivos/")
                ? Campaigns
                : route === "#desafios"
                  ? Challenges
                  : Today;
  const assessmentProps = {
    onExpired: () => {
      setSession(undefined);
      setNotice("Sua sessão expirou. Entre novamente.");
    },
    onResolved: () =>
      setSession((current) =>
        current && current.email === session?.email
          ? { ...current, inviteAssessment: false }
          : current,
      ),
  };
  if (session)
    return (
      <div id="private">
        <header className="account-bar">
          <Brand />
          <nav aria-label="Meu espaço">
            <a
              href="#hoje"
              aria-current={
                Screen === Today || Screen === Rewards ? "page" : undefined
              }
            >
              Hoje
            </a>
            <a
              href="#historico"
              aria-current={Screen === History ? "page" : undefined}
            >
              Histórico
            </a>
            <a
              href="#avaliacao"
              aria-current={Screen === Assessment ? "page" : undefined}
            >
              Avaliação
            </a>
            <a
              href="#desafios"
              aria-current={
                Screen === Campaigns || Screen === Challenges
                  ? "page"
                  : undefined
              }
            >
              Desafios
            </a>
            <a
              href="#perfil"
              aria-current={
                Screen === Profile || Screen === Social ? "page" : undefined
              }
            >
              Perfil
            </a>
          </nav>
          <span>{session.email}</span>
          <button disabled={busy} onClick={logout}>
            Sair <LogOut size={17} />
          </button>
        </header>
        {errors.form && (
          <p role="alert" className="error">
            {errors.form}
          </p>
        )}
        {Screen === Today && session.inviteAssessment && (
          <Invitation {...assessmentProps} />
        )}
        <Screen
          showTree={route === "#arvore"}
          key={session.email + route}
          {...assessmentProps}
        />
      </div>
    );

  return (
    <main>
      <aside>
        <Brand />
        <div className="message">
          <p>
            Pequenos hábitos.
            <br />
            Uma vida em equilíbrio.
          </p>
        </div>
      </aside>
      <article>
        <section>
          <h1>Boas-vindas!</h1>
          <p className="subtitle">
            Entre para acompanhar seus hábitos e suas conquistas.
          </p>
          {notice && <p role="status">{notice}</p>}
          {errors.form && (
            <p role="alert" className="error">
              {errors.form}
            </p>
          )}
          <button
            className="primary"
            disabled={busy}
            onClick={() => void enter(false)}
          >
            Entrar <ArrowRight size={19} />
          </button>
          <p className="switch">
            Ainda não tem uma conta?{" "}
            <button disabled={busy} onClick={() => void enter(true)}>
              Criar conta
            </button>
          </p>
        </section>
        <footer>
          <ShieldCheck size={17} /> Acesso privado · 7 Lives
        </footer>
      </article>
    </main>
  );
}

void completeLogin().then((message) =>
  createRoot(document.getElementById("root")!).render(
    <App message={message} />,
  ),
);
