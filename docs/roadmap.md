# Plano de evolução do 7 Lives

As [entregas 001 a 016](../specs/README.md) cobrem o portal e o backend até a moderação do feed. Antes de liberar o feed ao público, [designar responsáveis pela fila de denúncias](../backend/business/feed/README.md). A ordem das próximas entregas é uma proposta para discussão.

## Fase 4 — Gamificação e evolução visual

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 008 | Gamificação e conquistas | Mostrar XP, sete níveis, medalhas e progresso pessoal com base nos registros já existentes. |
| 009 | Árvore da Vida | Mostrar a evolução da árvore pelos sete níveis e representar os oito pilares em ramos. |

## Fase 5 — Identidade social e compartilhamento

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 010 | Perfil social | Escolher foto, nome de usuário, biografia e visibilidade. Mostrar igreja e pilares favoritos apenas por escolha explícita. |
| 011 | Seguidores e conexões | Buscar pessoas, seguir, gerenciar pedidos privados, remover seguidores e bloquear ou desbloquear contas. |
| 012 | Feed e publicações | Início com textos, foto e eventos confirmados. Mural por seguidores, denúncias e revisão manual. Ver [spec 012](../specs/012-feed/spec.md). |
| 013 | Interações | Curtir, incentivar, comentar, sinalizar apoio em oração, salvar e compartilhar respeitando o público original. |
| 014 | Central de notificações | Reunir solicitações, interações e convites, com controle por categoria. |
| 015 | Compartilhamento de conquistas | Gerar um cartão, mostrar uma prévia e pedir confirmação do conteúdo e do público antes de publicar. |

## Fase 6 — Proteção, lembretes e evolução pessoal

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 016 | Denúncias e moderação | Denunciar perfis e conteúdo e permitir que moderadores analisem denúncias. |
| 017 | Lembretes personalizados | Escolher horários para hábitos, oração, descanso, início de desafios e resumo semanal. |
| 018 | Painel de evolução pessoal | Comparar meses e avaliações dos oito pilares, visualizar consistência no calendário e rever conquistas. |
| 019 | Planejamento semanal | Escolher em quais dias cumprir cada hábito e considerar esses dias nas metas e sequências. |
| 020 | Diário de bem-estar e humor | Registrar e rever em privado como a pessoa se sentiu ao longo da semana. |
| 021 | Missões diárias e semanais | Propor metas curtas de consistência e variedade de pilares. |

O painel depende de guardar avaliações sucessivas. A [avaliação atual](../specs/005-avaliacao/spec.md) conserva apenas a última confirmação.

## Fase 7 — Saúde e espiritualidade

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 022 | Devocional diário | Ler um versículo, uma reflexão e uma proposta de ação para o dia. |
| 023 | Dica de saúde do dia | Consultar uma orientação curta, revisada e acompanhada da fonte. |
| 024 | Receitas saudáveis e vegetarianas | Buscar receitas e consultar ingredientes, porções e modo de preparo. |
| 025 | Biblioteca dos oito remédios naturais | Explorar conteúdos revisados por pilar e salvar favoritos. |
| 026 | Diário de gratidão e oração | Escrever e revisitar anotações pessoais em espaço privado. |

## Fase 8 — Comunidades e gestão

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 027 | Organizadores e permissões | Conceder e revogar autorização para publicar campanhas pela igreja sem editar o banco manualmente. |
| 028 | Cadastro e gestão de igrejas | Compartilhar o catálogo entre web e Android. Priorizar busca por nome, cidade ou proximidade e seleção no mapa integrado. Avaliar API ou exportação autorizada da DSA, importação sob demanda e sincronização periódica. Manter distrito e fuso. Preservar a participação por convite ou catálogo da decisão 014. Ver [decisões 025 a 027](decisoes.md). |
| 029 | Comunidades e grupos | Criar espaços para igrejas, jovens, famílias, amigos e grupos de interesse, com convites, publicações e desafios. |
| 030 | Eventos e ações de saúde | Divulgar encontros, caminhadas e outras ações e confirmar presença. |
| 031 | Painel administrativo | Reunir gestão de permissões, moderação e revisão de conteúdo com acesso por função. |

## Ideia para avaliar mais adiante

Rankings voluntários entre amigos, grupos ou participantes de desafios, sem classificação global ou espiritual.

## Antes de iniciar o Android

A proposta de navegação reúne Início, Hoje, Desafios, Notificações e Perfil. A pessoa deve conseguir continuar usando os hábitos sem criar um perfil social. Hábitos, avaliações, histórico, diários e progresso permanecem privados. Publicar uma conquista exige uma ação explícita.

Ao detalhar cada item, identificar o que pertence ao portal, ao Android e ao backend. As regras de negócio são compartilhadas. O planejamento do Android pode começar após a revisão deste plano, sem depender da implementação de todas as fases no portal.
