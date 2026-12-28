# Plano 001 — Keycloak
Usar o GoWrench como BFF e o serviço de identidade como cliente OIDC. O navegador recebe um redirecionamento, devolve código e estado pelo BFF e mantém a sessão opaca atual. O backend valida o ID token com go-oidc e troca o código com oauth2 e PKCE. PostgreSQL separa a base do Keycloak da base de negócio. Mailpit local.
## Constituição
Manter sessões opacas e criar vínculos por emissor e sujeito. Um handler por operação com interfaces do consumidor. Sem documentos de saúde ou tokens nos registros. Testar conta nova, isolamento e logout.
Gerar o tema Keycloakify no build do Compose, configurar o realm e testar os dois clientes com Playwright. Reutilizar a autorização OIDC existente.
