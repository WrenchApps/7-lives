# Funcionalidades do portal web

Consulte o [plano de evolução do 7 Lives](../docs/roadmap.md) para as propostas a partir da 008.

Cada especificação cobre a jornada no portal, o BFF web e as regras de negócio. As prioridades P1, P2 e P3 ordenam as histórias dentro de cada funcionalidade. As fases abaixo são uma proposta de entrega.

| Entrega | Especificação | Qualidade |
| --- | --- | --- |
| MVP | [001 — Cadastro e autenticação](001-acesso/spec.md) | [Revisão](001-acesso/checklists/requirements.md) |
| MVP | [002 — Perfil e preferências](002-perfil/spec.md) | [Revisão](002-perfil/checklists/requirements.md) |
| MVP | [003 — Hábitos e metas diárias](003-habitos/spec.md) | [Revisão](003-habitos/checklists/requirements.md) |
| MVP | [004 — Histórico e evolução](004-historico/spec.md) | [Revisão](004-historico/checklists/requirements.md) |
| Fase 2 | [005 — Avaliação inicial dos oito pilares](005-avaliacao/spec.md) | [Revisão](005-avaliacao/checklists/requirements.md) |
| Fase 2 | [006 — Desafios individuais](006-desafios-individuais/spec.md) | [Revisão](006-desafios-individuais/checklists/requirements.md) |
| Fase 3 | [007 — Desafios coletivos por igreja](007-desafios-igreja/spec.md) | [Revisão](007-desafios-igreja/checklists/requirements.md) |
| Fase 4 | [008 — Gamificação pessoal](008-gamificacao/spec.md) | [Revisão](008-gamificacao/checklists/requirements.md) |
| Fase 4 | [009 — Árvore da Vida](009-arvore-da-vida/spec.md) | [Revisão](009-arvore-da-vida/checklists/requirements.md) |
| Fase 5 | [010 — Perfil social](010-perfil-social/spec.md) | [Revisão](010-perfil-social/checklists/requirements.md) |
| Fase 5 | [011 — Seguidores e conexões](011-conexoes/spec.md) | [Revisão](011-conexoes/checklists/requirements.md) |
| Fase 5 | [012 — Feed de eventos e publicações](012-feed/spec.md) | [Revisão](012-feed/checklists/requirements.md) |
| Fase 5 | [013 — Interações sociais](013-interacoes/spec.md) | [Revisão](013-interacoes/checklists/requirements.md) |
| Fase 5 | [014 — Central de notificações](014-notificacoes/spec.md) | [Revisão](014-notificacoes/checklists/requirements.md) |
| Fase 5 | [015 — Cartões de conquistas](015-cartoes/spec.md) | [Revisão](015-cartoes/checklists/requirements.md) |
| Fase 6 | [016 — Denúncias e moderação](016-moderacao/spec.md) | [Revisão](016-moderacao/checklists/requirements.md) |

Comece pelo acesso. Perfil e hábitos podem avançar em paralelo depois dele. O histórico usa os registros de hábitos. A avaliação é opcional e independe dos desafios.

Ao planejar, aplique a [constituição](../.specify/memory/constitution.md) e o [guia da Business Layer](../docs/arquitetura-business.md). Para cada operação do portal, identifique a alteração no contrato OpenAPI do BFF web com GoWrench e o caso de uso responsável. Os contratos detalhados pertencem ao plano.
