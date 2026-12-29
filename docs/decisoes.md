# Histórico de decisões do 7 Lives

## 001 — Organização do monorepo

O aplicativo de saúde para a comunidade adventista e seu backend compartilham o mesmo repositório. O app Android fica em [android/](../android/) e os serviços ficam em [backend/](../backend/).

## 002 — Especificações com GitHub Spec Kit

Usamos o GitHub Spec Kit com o Codex. Cada funcionalidade tem uma especificação em português em `specs/`, compartilhada pelo app e pelo backend quando envolver os dois componentes.

## 003 — Linguagem do backend

O backend do 7 Lives será desenvolvido em Go (Golang).

## 004 — Portal web

O 7 Lives também terá um portal web. A estrutura da decisão 001 passa a incluir [web/](../web/) para manter o frontend do portal separado do aplicativo Android e do backend em Go.

## 005 — Tecnologias dos aplicativos e arquitetura compartilhada

O aplicativo Android será nativo, em Kotlin com Jetpack Compose e Material 3, para facilitar a integração com recursos do dispositivo. Usaremos MVVM, Retrofit para HTTP, Room para persistência local, Hilt para injeção de dependências e Kotlin Coroutines com Flow para operações assíncronas e fluxos de dados.

O portal usará TypeScript com React e Vite. A interface combinará Tailwind CSS e shadcn/ui. Usaremos React Router para navegação, TanStack Query para consultas e cache, React Hook Form e Zod para formulários e validação, Vitest para testes automatizados e Playwright para testes de ponta a ponta.

A proposta inicial de uma API única foi substituída pela decisão 006. Permanecem Go, REST, JSON, OpenAPI, PostgreSQL e a centralização das regras de negócio no backend.

## 006 — Aplicações de negócio e entradas por cliente

O backend terá duas camadas. Esta decisão substitui apenas a parte da decisão 005 que previa uma API única para os dois clientes.

- **Business Layer** (`backend/business/`) reúne as aplicações de negócio organizadas por domínio. Cada aplicação concentra as regras, as validações de domínio e os casos de uso que os clientes compartilham.
- **Entrypoint Layer** (`backend/entrypoint/`) reúne os projetos que atendem cada cliente. O projeto `android/` atenderá o aplicativo Android e o projeto `web/` atenderá o portal. Cada um receberá requisições REST, acionará os casos de uso necessários e adaptará as respostas JSON ao seu cliente.

Assim, os formatos de entrada e saída podem evoluir por cliente sem duplicar regras de negócio. A camada de negócio independe dos projetos de entrada. A divisão em pastas deixa em aberto como as aplicações serão implantadas.

## 007 — GoWrench obrigatório nos BFFs

Toda aplicação BFF (Backend for Frontend) da camada de entrada deve usar o [GoWrench](https://github.com/WrenchApps/GoWrench). A decisão abrange os BFFs do Android e do portal web e qualquer BFF futuro. A obrigatoriedade não se estende às aplicações de negócio.

A versão e a forma de integração serão definidas posteriormente, considerando a documentação do GoWrench.

## 008 — Arquitetura interna das aplicações de negócio

Cada aplicação em `backend/business/` terá um módulo Go próprio. Adotamos Clean Architecture para orientar as dependências, Vertical Slice para organizar os casos de uso e DDD para modelar o domínio. Cada caso de uso terá um handler e definirá as interfaces pequenas de que precisar. A infraestrutura implementará essas interfaces e o bootstrap injetará as dependências por construtores.

Essa organização permite testar as regras e os casos de uso sem banco de dados ou serviços externos. O [guia técnico da Business Layer](arquitetura-business.md) detalha a estrutura, as restrições e os testes. Os BFFs continuam seguindo a decisão 007.

## 009 — Simplicidade em primeiro lugar

Em todo o projeto, escolha a solução mais simples que atenda aos requisitos atuais e seja fácil de entender, testar e manter. Só adicione camadas, abstrações ou dependências quando houver uma necessidade concreta.

## 010 — Portal web primeiro

O primeiro ciclo prioriza o portal web e o backend. Cada [especificação](../specs/README.md) cobre a experiência no portal, as responsabilidades do BFF web e as regras de negócio. O aplicativo Android fica para um ciclo posterior.

## 011 — Pull requests prontos para revisão

Ao concluir cada ajuste, o Codex deve validar e publicar as mudanças da tarefa, abrir um PR para `main` se ainda não houver um para o ajuste e enviar o link ao usuário. Se já existir um PR aberto para o mesmo trabalho, atualize-o e envie o mesmo link. Essa autorização dispensa nova confirmação para o envio e a abertura do PR. O merge continua sendo uma decisão separada.

Abra os pull requests do 7 Lives prontos para revisão por padrão. Use o modo rascunho (Draft) apenas quando solicitado explicitamente.

## 012 — Nome do projeto

O nome público passa a ser **7 Lives** para permitir a escolha de um domínio disponível. O repositório fica em [WrenchApps/7-lives](https://github.com/WrenchApps/7-lives) e o pacote web usa o identificador `seven-lives`.

## 013 — Senha de cadastro

A senha deve ter 6 a 128 caracteres, com pelo menos uma letra minúscula, uma maiúscula e um símbolo ou sinal de pontuação. Números são opcionais. Esta regra substitui o mínimo de 15 caracteres da especificação 001 e preserva o login de contas existentes.

## 014 — Visibilidade de desafios coletivos

O organizador escolhe PUBLIC para listar o desafio no catálogo de contas autenticadas ou PRIVATE para exigir um link de convite compartilhável. A inscrição é voluntária e independe da igreja do perfil. A autorização para publicar em nome de uma igreja continua separada. O progresso e as medalhas são privados.

## 015 — Planejamento dos próximos ciclos

O [plano de evolução](roadmap.md) reúne as funcionalidades sociais e as propostas anteriores de evolução pessoal, saúde, espiritualidade e gestão. Vamos revisar o conjunto antes de iniciar o Android. A ordem das entregas permanece em discussão.

## 016 — Gamificação antes da rede social

Ajusta a sequência proposta na decisão 015. Começar pela 008 com XP, níveis e conquistas privadas, seguida da 009 com a Árvore da Vida. A rede social e o compartilhamento voluntário vêm depois. As demais propostas permanecem no [plano](roadmap.md).

## 017 — Árvore da Vida pessoal

A árvore acompanha os sete níveis de XP da decisão 016. Os oito ramos crescem de forma independente com os hábitos cumpridos de cada pilar. A inatividade preserva o progresso. Correções nos registros atualizam a visualização. A árvore é privada e as prévias de fases não alteram o saldo.

## 018 — Perfil social opcional

O perfil social começa privado e é independente do cadastro pessoal. A pessoa escolhe nome de exibição, identificador, foto, biografia, igreja, pilares favoritos e destaques. A publicação é voluntária, com prévia e link compartilhável. A decisão 017 permanece válida para a árvore pessoal. O titular pode exibir a ilustração da fase sem publicar dados dos ramos, o histórico ou o saldo de XP.

## 019 — Keycloak como provedor de identidade

O portal usa o Keycloak e o Android seguirá o mesmo provedor. A autenticação local da spec 001 foi substituída. A política da decisão 013 passa ao Keycloak. Cada par de emissor e sujeito identifica uma conta interna do 7 Lives, que mantém dados de negócio e permissões. Sem migração de contas ou associação por e-mail. No Compose local, o Keycloak usa uma base separada no PostgreSQL e o Mailpit recebe os e-mails de teste.

## 020 — Login com Google planejado

Oferecer o Google como opção de entrada por meio do Keycloak. Portal e Android continuarão usando o mesmo emissor. A ativação futura exige configurar o cliente OAuth no Google, cadastrar o retorno do provedor e fornecer as credenciais ao Keycloak fora do repositório.

## 021 — Entrada direta e tema por cliente

O portal inicia a autenticação no Keycloak quando a sessão está ausente ou expirada e após a saída. O destino original é preservado durante o login. Falhas permitem uma nova tentativa manual para evitar redirecionamentos em ciclo.

O projeto `keycloak/` usa Keycloakify, React, TypeScript, Vite e Tailwind. O mesmo tema no realm seven compartilha formulários e escolhe a apresentação pelo cliente informado pelo Keycloak. O seven-web é responsivo até no celular. O seven-android usa um layout compacto. O identificador do cliente serve para apresentação e não concede permissões.

## 022 — Mensagens de validação e conclusão do cadastro (planejado)

Complementa a decisão 021. As mensagens de erro dos campos do Keycloak devem aparecer em português do Brasil. Ao concluir o cadastro, a pessoa deve poder abrir a página inicial do 7 Lives por um link explícito.

## 023 — Seguidores e conexões

A [011](../specs/011-conexoes/spec.md) complementa a decisão 018. A busca usa nome social e identificador. Perfis públicos permitem seguir imediatamente. Perfis privados podem habilitar pedidos pelo identificador exato e aprovar cada seguidor. O cartão compartilhado mantém a seleção da pessoa. Bloquear desfaz relações e pedidos nas duas direções. O feed continua na 012.

## 024 — Integridade referencial por domínio

Complementa as decisões 006 e 008. Manter chaves estrangeiras entre tabelas do mesmo domínio. Entre domínios independentes, usar identificadores lógicos e atribuir à aplicação a validação da referência e o tratamento da exclusão. Hoje a fronteira acompanha as aplicações de negócio em `backend/business/`. As tabelas sociais pertencem a Identidade e as campanhas pertencem a Hábitos.

A migração 013 retira as três referências físicas de Hábitos para Identidade. O objetivo é reduzir o acoplamento do esquema. Não há ganho de desempenho medido. Escolher índices conforme as consultas, revisar o volume das exclusões em cascata e investigar gargalos com planos de execução antes de flexibilizar outras garantias.

## 025 — Identificação das igrejas no catálogo (planejado)

Na entrega 028, cada igreja terá um `id` interno permanente e um `external_id` único com o slug da página no [Encontre uma Igreja](https://igrejas.adventistas.org/pt/). Por exemplo, na [ficha da Central de São Paulo](https://igrejas.adventistas.org/igreja/central-paulistana), o slug é `central-paulistana`. O perfil usará `church_id` como referência lógica ao ID interno, conforme a decisão 024.

Ao reencontrar o mesmo slug, atualizar nome, endereço, cidade, estado e coordenadas disponíveis no registro existente. Preservar o ID e os vínculos. Se a fonte alterar o slug, confirmar a correspondência antes de substituir o identificador externo. A primeira versão dispensa hash de nome e endereço.

Consultar primeiro o catálogo local no PostgreSQL. A importação sob demanda depende de confirmar um meio autorizado de obter os dados da fonte oficial. A escolha da igreja continua opcional, privada por padrão e sem comprovação de membresia.

## 026 — Acesso ao mapa oficial de igrejas (planejado)

Complementa a decisão 025. Como alternativa temporária até a integração prevista na decisão 027, oferecer a ação **Buscar no mapa oficial** junto à seleção de igreja. Abrir o [mapa do Encontre uma Igreja](https://igrejas.adventistas.org/#mapa) em nova aba, mantendo o formulário do 7 Lives aberto e os dados preenchidos.

O site oficial respondeu com `X-Frame-Options: SAMEORIGIN`, que impede sua incorporação por iframe no domínio do 7 Lives. O link serve para consulta. Ao voltar, a pessoa seleciona a igreja no catálogo local. O clique no mapa externo não transfere nome ou endereço ao portal. Reavaliar a incorporação e o retorno da seleção se a fonte oferecer integração autorizada.

## 027 — Mapa integrado e catálogo compartilhado de igrejas (proposta para a entrega 028)

Esta proposta substitui a prioridade original da decisão 026. A experiência preferida é pesquisar e selecionar a igreja dentro do 7 Lives. O link externo permanece como alternativa temporária.

- **Catálogo compartilhado.** Criar o domínio `backend/business/churches/` em Go com PostgreSQL. O portal e o futuro aplicativo Android consultarão o mesmo catálogo por seus respectivos BFFs.
- **Fonte oficial.** Investigar com a Divisão Sul-Americana (DSA) a disponibilidade de uma API ou exportação e a autorização para consultar, armazenar, atualizar e exibir os dados. A disponibilidade e as condições de uso ainda precisam ser confirmadas.
- **Atualização.** Consultar primeiro a base local. Se a fonte autorizada permitir, importar sob demanda igrejas ausentes e sincronizar periodicamente os registros conforme a decisão 025. Se a fonte estiver indisponível, manter a pesquisa local.
- **Mapa web.** Avaliar Leaflet com um provedor de mapas baseado em OpenStreetMap, respeitando as condições de uso e atribuição. Permitir pesquisar por nome ou cidade, localizar igrejas próximas com permissão da pessoa e selecionar um marcador para conferir nome e endereço antes de confirmar.

## 028 — Feed inicial e armazenamento de fotos

A [spec 012](../specs/012-feed/spec.md) torna o feed a tela inicial e mantém Hoje para hábitos. O mural reúne publicações próprias e de perfis seguidos. O compartilhamento de eventos exige seleção e confirmação. A audiência começa em seguidores e o perfil privado impede compartilhamento público. Bloqueios valem também para fotos.

O serviço de feed usa o contrato de armazenamento do GoWrench. Iniciar em volume privado local e permitir configurar S3 sem mudar as regras de negócio. As fotos das publicações ficam fora do PostgreSQL. A migração de objetos existentes deve ser planejada separadamente da troca de provedor. Os avatares da 010 continuam no formato atual.

## 029 — Interações, notificações, conquistas e moderação

Entregar as specs 013 a 016 juntas no portal e backend. Elas ampliam a decisão 028. As interações e os links respeitam o público atual da publicação. O cartão de conquista exige confirmação explícita. A central consulta os eventos ainda visíveis no PostgreSQL e permite desativar categorias.

A revisão pelo portal substitui a consulta manual da fila da 012. A permissão é explícita por conta e limitada à análise de denúncias. A suspensão de um perfil social preserva o acesso pessoal aos hábitos.
