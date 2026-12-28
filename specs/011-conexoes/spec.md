# 011 — Seguidores e conexões

Quero encontrar pessoas do 7 Lives, escolher quem acompanho e controlar quem vê meu cartão social.

## Histórias e critérios de aceitação

### P1 — Encontrar e seguir
Com um perfil social salvo, busco pelo nome social ou @usuário. Ao seguir um perfil público, ele aparece em Seguindo e eu apareço em Seguidores. Posso deixar de seguir.

### P2 — Aprovar pedidos
Um perfil privado fica fora da busca por padrão. Ao habilitar pedidos, quem conhece o @usuário exato pode solicitar acesso. Vejo os pedidos e posso aceitar ou recusar. Somente após aprovação o solicitante vê o cartão. Posso remover seguidores e o solicitante pode cancelar pedidos.

### P3 — Bloquear
Quando bloqueio alguém, as conexões e os pedidos nos dois sentidos são desfeitos. Nenhum dos dois pode visitar ou seguir o outro. Desbloquear não restaura vínculos.

## Casos de borda
Pedidos repetidos não duplicam vínculos. Impedir seguir a si mesmo. Ao tornar público um perfil, pedidos anteriores não são aceitos automaticamente. Tornar privado revoga seguidores anteriores. Desativar pedidos privados revoga o acesso compartilhado. Excluir o perfil elimina vínculos e pedidos.

## Requisitos
- FR-001 Exigir autenticação e perfil social nas conexões. Exibir apenas nome social e identificador como identificação nas listas. Nunca expor cadastro pessoal ou registros de saúde.
- FR-002 Buscar até 30 resultados públicos por termo de 2 a 60 caracteres. Permitir busca privada apenas pelo identificador completo com consentimento.
- FR-003 Manter listas pessoais de seguidores, seguindo, pedidos enviados, recebidos e bloqueios. Só o destinatário decide pedidos. Remoção e bloqueio valem na próxima consulta.
- FR-004 Preservar acesso aos hábitos sem adesão social. Tratar sessão expirada, indisponibilidade e falha de rede.

## Entidades e premissas
Perfil social opcional, vínculo direcionado, pedido e bloqueio. Depende de 001 e 010. Portal e backend agora. Aplicativo Android, feed e notificações ficam para depois.

## Critérios de sucesso
- SC-001 Duas contas conseguem seguir e desfazer o vínculo, inclusive em tela de 360 px.
- SC-002 Um visitante recebe o mesmo resultado de perfil inexistente antes da aprovação e depois da remoção.
- SC-003 Bloqueio impede novas conexões em ambos os sentidos, inclusive após recarregar.
