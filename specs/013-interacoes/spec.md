# 013 — Interações sociais

## Histórias e requisitos de aceitação

- P1 / FR-001 Reagir com Curtir, Parabéns, Força, Estou orando por você ou Você me inspira. Trocar ou retirar a reação sem duplicar a contagem.
- P2 / FR-002 Comentar, responder em um nível, editar e apagar comentários próprios. Exibir totais e ocultar conteúdo bloqueado.
- P3 / FR-003 Salvar em uma lista pessoal ou copiar o link. Acesso ao link e aos salvos depende da permissão atual.

## Escopo e entidades

Interações no feed e tela de salvos. Reação por perfil, comentário com resposta e item salvo por publicação. Portal e backend nesta etapa. Depende de sessão válida e do acesso social da 011 e 012. Android fica para outra etapa.

## Casos de borda e critérios de sucesso

SC-001 Validar P1 e P2 em sessões distintas. SC-002 Recarregar após P3 e verificar persistência. SC-003 Sessão expirada exige novo acesso. Uma tentativa sem autorização não altera dados nem revela conteúdo privado.
