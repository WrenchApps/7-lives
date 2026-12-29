# 012 — Feed de eventos e publicações

Quero abrir o portal e acompanhar as pessoas que sigo, compartilhando somente o que escolher.

## Histórias e critérios de aceitação

### P1 — Início
Ao entrar vejo minhas publicações e as dos perfis seguidos em ordem da mais recente à mais antiga. A rolagem carrega páginas anteriores sem repetir itens. Posso abrir as publicações públicas de um perfil pelo cartão. Sem perfil social, posso criar um ou ir para Hoje sem publicar nada.

### P2 — Publicar
Escrevo até 2.000 caracteres, anexo uma foto opcional e escolho seguidores ou público no 7 Lives. Posso publicar só uma foto. Vejo a prévia antes de confirmar, edito o texto e o público ou excluo minha publicação. Perfil privado publica apenas para seguidores.

### P3 — Celebrar
Escolho uma medalha, a fase da árvore, uma sequência ou um desafio concluído entre conquistas reais. Vejo exatamente o evento antes de publicar. Nada é compartilhado automaticamente.

## Casos de borda
Sessão expirada exige novo login. Falhas permitem tentar novamente. Recusar foto inválida, vazia ou grande demais e publicação vazia. Excluir o perfil impede reaparecimento de conteúdo ao recriá-lo.

## Requisitos
- FR-001 Restringir cada leitura de texto e foto pela sessão, visibilidade atual, seguidores aceitos e bloqueios nos dois sentidos.
- FR-002 Apenas o autor edita ou exclui. Remover fotos ao excluir. Armazenar imagens sem metadados de localização.
- FR-003 Seguidores por padrão. Público significa contas autenticadas. Oferecer denúncia, ocultação para o denunciante e revisão administrativa antes da liberação pública.
- FR-004 Confirmar a conquista ao publicar. Não divulgar respostas de avaliação, registros, e-mail ou dados pessoais do cadastro.

## Entidades e premissas
Publicação, foto opcional, evento confirmado e denúncia. Portal e backend nesta entrega. Android e interações ficam para as próximas.

## Critérios de sucesso
- SC-001 Duas contas verificam acesso e revogação, inclusive à foto, após alteração de vínculo.
- SC-002 A segunda página não repete a primeira e novos itens aparecem ao atualizar.
- SC-003 Publicar, editar e excluir funciona em 360 px e uma conquista inventada é rejeitada.
