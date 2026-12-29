# 014 — Central de notificações

## Histórias e requisitos de aceitação

- P1 / FR-001 Consultar pedidos de seguidores, reações, comentários e respostas pertinentes à própria conta em ordem recente.
- P2 / FR-002 Receber convites de desafio enviados pelo organizador a seguidores e abrir o destino correto.
- P3 / FR-003 Silenciar ou reativar categorias e marcar a central como lida. Omitir eventos revogados, ações próprias e bloqueios.

## Escopo e entidades

Central interna, sem envio externo. Preferências por conta, data de leitura e convite dirigido. Portal e backend nesta etapa. Depende de sessão válida e do acesso social da 011 e 012. Android fica para outra etapa.

## Casos de borda e critérios de sucesso

SC-001 Validar P1 e P2 em sessões distintas. SC-002 Recarregar após P3 e verificar persistência. SC-003 Sessão expirada exige novo acesso. Uma tentativa sem autorização não altera dados nem revela conteúdo privado.
