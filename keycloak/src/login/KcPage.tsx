import type { KcContext } from "keycloakify/login/KcContext";
import DefaultPage from "keycloakify/login/DefaultPage";
import UserProfileFormFields from "keycloakify/login/UserProfileFormFields";
import { useI18n } from "./i18n";
import Template from "keycloakify/login/Template";
import { Leaf } from "lucide-react";
import "@fontsource-variable/dm-sans";
import "@fontsource/lora/500.css";
import "./theme.css";

export default function KcPage({ kcContext }: { kcContext: KcContext }) {
  const { i18n } = useI18n({ kcContext });
  const android = kcContext.client?.clientId === "seven-android";
  return (
    <main data-layout={android ? "android" : "web"}>
      <aside>
        <div className="flex items-center gap-2 text-3xl font-bold tracking-tight">
          <span className="brand">
            <Leaf size={24} />
          </span>
          7 Lives
        </div>
        {!android && (
          <p>
            Pequenos hábitos.
            <br />
            Uma vida em equilíbrio.
          </p>
        )}
      </aside>
      <article>
        <DefaultPage
          {...{ kcContext, i18n, Template, UserProfileFormFields }}
          doUseDefaultCss={false}
          doMakeUserConfirmPassword={true}
        />
      </article>
    </main>
  );
}
