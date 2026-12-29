# 7 Lives

Monorepo de um aplicativo de saúde para a comunidade adventista.

**Simplicidade em primeiro lugar.** Escolha a solução mais simples que atenda aos requisitos atuais e seja fácil de entender, testar e manter.

## Estrutura

Para testar o acesso local, execute `docker compose up --build -d` na raiz e abra [o portal](http://localhost:5173). Consulte o [guia de execução e testes](specs/001-acesso/quickstart.md).

- [android/](android/) — aplicativo nativo em Kotlin com Jetpack Compose.
- [web/](web/) — portal em TypeScript com React e Vite.
- [backend/](backend/) — aplicações de negócio em Go com PostgreSQL e APIs REST para Android e web.
- [Histórico de decisões](docs/decisoes.md) — decisões sobre o projeto e o desenvolvimento.

O [feed](specs/012-feed/quickstart.md) abre na aba Início. Para publicar, crie um perfil social. A aba Hoje continua disponível sem perfil social. Veja o [guia de fotos e armazenamento](backend/business/feed/README.md).

## Como trabalhar com as especificações

Usamos o [GitHub Spec Kit](https://github.com/github/spec-kit) com o Codex. As especificações ficam em `specs/` e são escritas em português do Brasil.

1. Consulte a [constituição](.specify/memory/constitution.md) e o [índice das especificações do portal](specs/README.md).
2. Para cada funcionalidade, use `$speckit-specify` e descreva quem vai usá-la, o que precisa fazer e qual resultado espera.
3. Revise a especificação e esclareça dúvidas com `$speckit-clarify`.
4. Gere o plano com `$speckit-plan` e as tarefas com `$speckit-tasks`.
5. Confira a consistência com `$speckit-analyze` antes de executar `$speckit-implement`.

## Serviços locais

O [Compose](compose.yaml) inicia o PostgreSQL, executa as migrações e sobe os serviços de identidade, hábitos e feed, o BFF web com GoWrench e o portal. O serviço de migração termina após aplicar os scripts. Os serviços de testes ficam no perfil separado `test`.

- Para conferir os serviços configurados, execute `docker compose --profile test config --services`.
- Para conferir o estado dos contêineres, execute `docker compose ps -a`.

Execute `docker compose up -d --build`. Abra o [portal](http://localhost:5173), aguarde a entrada automática no Keycloak e escolha **Cadastre-se** e confirme um e-mail fictício no [Mailpit](http://localhost:8025) usando o mesmo navegador. Use localhost para que a URL coincida com o retorno cadastrado. Contas locais anteriores precisam de novo cadastro e os dados antigos ficam separados.

O [Keycloak](http://localhost:8080) usa uma base própria no PostgreSQL. O Compose importa o [realm seven](infrastructure/keycloak/seven-realm.json) quando ele ainda não existe. As credenciais iniciais locais são `admin` e `admin-local-only`. Para personalizar, defina `KC_BOOTSTRAP_ADMIN_PASSWORD` e `KC_DB_PASSWORD` antes da primeira execução. Use apenas dados fictícios. Veja o [roteiro de testes](specs/001-acesso/quickstart.md).

## Ambiente local

As skills do Codex ficam em `.agents/skills/`. Para reproduzir a instalação da CLI em PowerShell com Python 3.12, execute na raiz do repositório

```powershell
py -3.12 -m venv .venv
.\.venv\Scripts\python.exe -m pip install https://github.com/github/spec-kit/archive/refs/tags/v1.5.1.zip
.\.venv\Scripts\specify.exe integration list
```

A integração padrão é `codex`. Os scripts do projeto usam PowerShell.

Consulte o [projeto do tema 7 Lives](keycloak/README.md) para atualizar um realm local existente e validar a apresentação por cliente.
