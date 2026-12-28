import { createRoot } from "react-dom/client";
import type { KcContext } from "keycloakify/login/KcContext";
import KcPage from "./login/KcPage";
declare global {
  interface Window {
    kcContext: KcContext;
  }
}
const { kcContext } = window;
createRoot(document.getElementById("root")!).render(
  <KcPage kcContext={kcContext} />,
);
