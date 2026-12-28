# Tema 7 Lives

O Compose compila o projeto React, TypeScript, Vite e Tailwind com Keycloakify e inclui o JAR na imagem do Keycloak. Execute na raiz do monorepo

```sh
docker compose up -d --build --wait keycloak web
```

Em uma base nova, o [realm seven](../infrastructure/keycloak/seven-realm.json) já ativa o tema e os dois clientes. Se o realm local foi criado antes do tema, execute uma vez `./keycloak/atualizar-local.ps1` no PowerShell após o Keycloak estar saudável. O script usa o administrador local, seleciona o tema, configura pt-BR e adiciona seven-android se ausente. Se personalizou a senha inicial, informe a senha atual em `KC_BOOTSTRAP_ADMIN_PASSWORD` no ambiente do PowerShell.

## Clientes

O [componente de entrada](src/login/KcPage.tsx) usa o cliente do contexto do Keycloak. O [CSS](src/login/theme.css) adapta o layout à tela. Os formulários compartilhados são os do Keycloakify.

- `seven-web` mantém a ilustração também no navegador do celular.
- `seven-android` usa o layout compacto. A URI `org.sevenlives.android:/oauth2redirect` é provisória para desenvolvimento e deve ser alinhada ao aplicativo antes da integração nativa.

Para conferir os dois layouts e o fluxo de acesso, execute `docker compose run --rm --build e2e npm run e2e -- tests/access.spec.ts`. O teste do cliente Android abre a autorização no Chromium e exercita a recuperação de senha até a exibição do formulário.
