# Plano de evolução do 7 Lives

As [entregas 001 a 007](../specs/README.md) já estão na branch principal. As próximas fases reúnem as duas propostas de produto. A numeração e a ordem são sugestões para discussão. Cada linha ainda precisa de uma especificação no GitHub Spec Kit antes da implementação.

## Fase 4 — Identidade social e proteção da comunidade

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 008 | Perfil social | Escolher foto, nome de usuário, biografia e visibilidade. Mostrar igreja e pilares favoritos apenas por escolha explícita. |
| 009 | Seguidores e conexões | Seguir, aceitar ou recusar pedidos em perfis privados e remover seguidores. |
| 010 | Bloqueio, denúncias e moderação | Bloquear contatos, denunciar perfis e conteúdo e permitir que moderadores analisem denúncias. |
| 011 | Feed e publicações | Publicar textos e fotos com público escolhido. Ver em ordem cronológica as publicações permitidas das contas seguidas. |
| 012 | Interações | Curtir, incentivar, comentar, sinalizar apoio em oração, salvar e compartilhar respeitando o público original. |
| 013 | Central de notificações | Reunir solicitações, interações e convites, com controle por categoria. |

## Fase 5 — Hábitos e evolução pessoal

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 014 | Lembretes personalizados | Escolher horários para hábitos, oração, descanso, início de desafios e resumo semanal. |
| 015 | Gamificação e conquistas | Reconhecer primeiros passos, consistência e desafios concluídos com pontos, níveis e medalhas pessoais. |
| 016 | Compartilhamento de conquistas | Gerar um cartão, mostrar uma prévia e pedir confirmação do conteúdo e do público antes de publicar. |
| 017 | Painel de evolução pessoal | Comparar meses e avaliações dos oito pilares, visualizar consistência no calendário e rever conquistas. |
| 018 | Planejamento semanal | Escolher em quais dias cumprir cada hábito e considerar esses dias nas metas e sequências. |
| 019 | Diário de bem-estar e humor | Registrar e rever em privado como a pessoa se sentiu ao longo da semana. |

O painel depende de passar a guardar avaliações sucessivas. A [avaliação atual](../specs/005-avaliacao/spec.md) conserva apenas a última confirmação. O histórico começará quando houver suporte a essa mudança.

## Fase 6 — Saúde e espiritualidade

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 020 | Devocional diário | Ler um versículo, uma reflexão e uma proposta de ação para o dia. |
| 021 | Dica de saúde do dia | Consultar uma orientação curta, revisada e acompanhada da fonte. |
| 022 | Receitas saudáveis e vegetarianas | Buscar receitas e consultar ingredientes, porções e modo de preparo. |
| 023 | Biblioteca dos oito remédios naturais | Explorar conteúdos revisados por pilar e salvar favoritos. |
| 024 | Diário de gratidão e oração | Escrever e revisitar anotações pessoais em espaço privado. |

## Fase 7 — Comunidades e gestão

| Nº | Funcionalidade | Primeira entrega proposta |
| --- | --- | --- |
| 025 | Organizadores e permissões | Conceder e revogar autorização para publicar campanhas pela igreja sem editar o banco manualmente. |
| 026 | Cadastro e gestão de igrejas | Manter nome, distrito e fuso das organizações. Preservar a participação por convite ou catálogo da [decisão 014](decisoes.md). |
| 027 | Comunidades e grupos | Criar espaços para igrejas, jovens, famílias, amigos e grupos de interesse, com convites, publicações e desafios. |
| 028 | Eventos e ações de saúde | Divulgar encontros, caminhadas e outras ações e confirmar presença. |
| 029 | Painel administrativo | Reunir gestão de permissões, moderação e revisão de conteúdo com acesso por função. |

## Antes de iniciar o Android

A proposta de navegação reúne Início, Hoje, Desafios, Notificações e Perfil. A pessoa deve conseguir continuar usando os hábitos sem criar um perfil social. Hábitos, avaliações, histórico, diários e progresso permanecem privados. Publicar uma conquista exige uma ação explícita.

Ao detalhar cada item, identificar o que pertence ao portal, ao Android e ao backend. As regras de negócio são compartilhadas. O planejamento do Android pode começar após a revisão deste plano, sem depender da implementação de todas as fases no portal.
