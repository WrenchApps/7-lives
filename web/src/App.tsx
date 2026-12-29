import { CommunityCenter } from "./CommunityCenter";
import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { Leaf, LogOut } from "lucide-react";
import "@fontsource-variable/dm-sans";
import "@fontsource/lora/500.css";
import "./style.css";
import { Profile } from "./Profile";
import { Rewards } from "./Rewards";
import { Connections } from "./Connections";
import { Feed } from "./Feed";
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

function App({ message, callback }: { message: string; callback: boolean }) {
  const [route, setRoute] = useState(location.hash);
  useEffect(() => {
    const navigate = () => setRoute(location.hash);
    window.addEventListener("hashchange", navigate);
    return () => window.removeEventListener("hashchange", navigate);
  }, []);

  const [session, setSession] = useState<Session>();
  const [busy, setBusy] = useState(true);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const redirecting = useRef(false);
  const awaitingSession = useRef(callback);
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
        if (!current) {
          if (!awaitingSession.current) return void enter();
          if (!message)
            setErrors({
              form: "Não foi possível iniciar a sessão. Verifique se os cookies estão habilitados.",
            });
        } else awaitingSession.current = false;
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
        void enter();
      },
      Date.parse(session.expiresAt) - Date.now(),
    );
    return () => clearTimeout(timer);
  }, [session]);

  async function enter() {
    if (redirecting.current) return;
    redirecting.current = true;
    generation.current++;
    setBusy(true);
    setErrors({});
    try {
      const res = await fetch("/api/auth/start", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ register: false }),
      });
      if (!res.ok) throw Error();
      sessionStorage.setItem("returnTo", location.hash);
      location.replace((await res.json()).url);
    } catch {
      redirecting.current = false;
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
      if (response.ok) location.replace((await response.json()).url);
      else void enter();
    } catch {
      setErrors({ form: "Não foi possível sair. Tente novamente." });
    } finally {
      setBusy(false);
    }
  }

  const Screen =
    route === "#notificacoes" || route === "#moderacao"
      ? CommunityCenter
      : !route ||
          route === "#inicio" ||
          route.startsWith("#posts/") ||
          route === "#salvos" ||
          route === "#compartilhar" ||
          /^#publicacao\/[1-9]\d*$/.test(route)
        ? Feed
        : route === "#conexoes" || route.startsWith("#conexoes/")
          ? Connections
          : route === "#social" || route.startsWith("#@")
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
      void enter();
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
              href="#inicio"
              aria-current={
                Screen === Feed || Screen === CommunityCenter
                  ? "page"
                  : undefined
              }
            >
              Início
            </a>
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
                Screen === Profile ||
                Screen === Social ||
                Screen === Connections
                  ? "page"
                  : undefined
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

  if (busy || (!message && !errors.form)) return null;
  return (
    <article>
      <section>
        <Brand />
        <p role="alert" className="error">
          {errors.form || message}
        </p>
        <button className="primary" onClick={() => void enter()}>
          Tentar novamente
        </button>
      </section>
    </article>
  );
}

const callback = location.pathname === "/auth/callback";
void completeLogin().then((message) =>
  createRoot(document.getElementById("root")!).render(
    <App message={message} callback={callback} />,
  ),
);
