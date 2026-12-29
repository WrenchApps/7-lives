# 016 — Denúncias e moderação

## Histórias e requisitos de aceitação

- P1 / FR-001 Denunciar perfil, publicação ou comentário inadequado. Evitar denúncias próprias e repetidas.
- P2 / FR-002 Restringir a fila aos moderadores designados. Mostrar conteúdo denunciado e motivo sem identificar o denunciante.
- P3 / FR-003 Manter ou ocultar o conteúdo e registrar responsável e data. Restringir perfil social sem afetar hábitos ou acesso pessoal.

## Escopo e entidades

Fila web com revisão de texto e foto. Denúncia, permissão de moderação e decisão auditável. Portal e backend nesta etapa. Depende de sessão válida e do acesso social da 011 e 012. Android fica para outra etapa.

## Casos de borda e critérios de sucesso

SC-001 Validar P1 e P2 em sessões distintas. SC-002 Recarregar após P3 e verificar persistência. SC-003 Sessão expirada exige novo acesso. Uma tentativa sem autorização não altera dados nem revela conteúdo privado.
