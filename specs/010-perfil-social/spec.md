# 010 — Perfil social opcional

**Estado** Implementada e validada localmente · **Criada em** 2026-12-27

Quero escolher como apareço para outras pessoas no 7 Lives, preservando meu cadastro e os registros de saúde.

## Histórias e critérios de aceitação

### P1 — Criar a identidade social
Posso continuar usando Hoje sem perfil social. Ao abrir Perfil e escolher Perfil social, vejo um formulário privado por padrão. Informo nome de exibição e identificador único, com foto e biografia opcionais. Posso editar e excluir apenas o perfil social.

### P2 — Escolher o que mostrar
Posso informar igreja e pilares favoritos explicitamente, escolher até três medalhas conquistadas e incluir o nível e a ilustração da árvore separadamente. Vejo uma prévia antes de publicar. A árvore mostra a fase, sem histórico, totais ou progresso dos ramos.

### P3 — Compartilhar com controle
Ao salvar como público, recebo um link para outras contas do 7 Lives. O link preserva o destino durante o login. Ao tornar o perfil privado ou excluí-lo, visitas posteriores retornam a mesma mensagem de um perfil inexistente.

## Requisitos
- FR-001 Não criar perfil automaticamente. Um por conta. Identificador de 3 a 24 letras latinas sem acento, números ou sublinhados, sem distinguir maiúsculas. Nome de 1 a 60 caracteres, bio até 240 e igreja até 120. Impedir duplicatas inclusive em gravações concorrentes.
- FR-002 Iniciar privado com campos opcionais vazios. Permitir substituir e remover a foto. Não importar dados pessoais implicitamente. A edição social não altera o perfil pessoal.
- FR-003 Exibir somente os campos sociais escolhidos. Nunca expor e-mail, nascimento, distrito, avaliações, rotina, XP, histórico ou medalhas não selecionadas. Conferir conquistas ao salvar. Atualizar os destaques compartilhados somente ao salvar o perfil novamente.
- FR-004 Exigir sessão para visitas. A visibilidade pública alcança outras contas. O link por si só não concede acesso a perfis privados. A [011](../011-conexoes/spec.md) permite autorizar seguidores e bloqueia visitas nos dois sentidos. O titular pode revisar e revogar a publicação.
- FR-005 Tratar identificador ocupado, foto inválida, sessão expirada e falhas de rede. Manter o formulário disponível para correções.

## Entidades e dependências
Identidade social, visibilidade e destaques voluntários. Usa as entregas 001, 002, 008 e 009. Portal e backend neste ciclo. Seguidores e busca fazem parte da 011. Feed, Android e moderação ficam para ciclos posteriores.

## Critérios de sucesso
- SC-001 Duas contas disputando o mesmo identificador resultam em um único titular.
- SC-002 Uma segunda conta vê apenas a seleção publicada e perde acesso após a mudança para privado.
- SC-003 Excluir o perfil social mantém acesso, metas e cadastro pessoal. A tela funciona em 360 pixels.
