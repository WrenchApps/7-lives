# 015 — Cartões de conquistas

## Histórias e requisitos de aceitação

- P1 / FR-001 Partir de Minhas conquistas para escolher uma conquista real e visualizar o cartão.
- P2 / FR-002 Conferir texto, imagem opcional e público antes de confirmar. Cancelar sem publicar.
- P3 / FR-003 Validar no envio e compartilhar somente a conquista escolhida. Impedir exposição automática de hábitos, respostas ou XP.

## Escopo e entidades

Prévia no editor e cartão no feed. Cartão renderizado a partir do evento verificado da 012. Portal e backend nesta etapa. Depende de sessão válida e do acesso social da 011 e 012. Android fica para outra etapa.

## Casos de borda e critérios de sucesso

SC-001 Validar P1 e P2 em sessões distintas. SC-002 Recarregar após P3 e verificar persistência. SC-003 Sessão expirada exige novo acesso. Uma tentativa sem autorização não altera dados nem revela conteúdo privado.
