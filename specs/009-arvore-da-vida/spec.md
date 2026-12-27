# 009 — Árvore da Vida

**Estado** Implementada e validada localmente · **Criada em** 2026-12-27

Quero reconhecer o crescimento da minha árvore e explorar os oito pilares em privado, sem perder progresso por ficar um tempo sem registrar atividades.

## Histórias e critérios de aceitação

### P1 — Ver a árvore
Em Hoje ou Minhas conquistas, abro a Árvore da Vida. Sem XP vejo uma semente no solo. Cada nível da 008 tem uma fase distinta, de Semente a Inspirar. Ao comparar fases, a prévia é identificada e posso voltar ao estado real sem alterar meu saldo.

### P2 — Explorar os oito ramos
Escolho um ramo por toque, mouse ou teclado. Vejo o pilar, quantos hábitos cumpri e o próximo marco. Dois hábitos de água cumpridos no mesmo dia contam dois, mesmo que cada um tenha vários registros. Corrigir um deles reduz só a contagem correspondente.

### P3 — Rever minha evolução
Consulto os totais acumulados por mês do ramo selecionado. Um mês sem lançamentos mantém a marca anterior. Se ainda não houver atividade, vejo uma orientação para começar.

## Requisitos

- FR-001 Usar nível e medalhas de [gamificação](../008-gamificacao/spec.md). Representar semente, broto, planta jovem, árvore, florescimento, frutos e copa madura. Cada medalha conquistada acrescenta uma flor ou fruto conforme a fase.
- FR-002 Representar os oito pilares desde o início. Cada ramo ganha folhagem com as conclusões do seu pilar, com marcos visuais de 1, 3, 7, 14, 30 e 60. Mostrar o total mesmo após o último marco.
- FR-003 Oferecer histórico visual acumulado dos ramos até o mês local atual. Considerar os registros anteriores, as metas vigentes e as correções. Não aplicar penalidades por inatividade.
- FR-004 Restringir os dados à sessão, permitir leitura textual, navegação por teclado e toque, respeitar redução de movimento. Sem publicação.

## Entidades e dependências

Árvore pessoal, fase, ramo por pilar e progresso mensal. Depende das entregas 003 e 008. Entrega no portal e backend. Android e compartilhamento ficam para outro ciclo.

## Critérios de sucesso

- SC-001 As sete fases podem ser visualizadas sem alterar XP ou hábitos.
- SC-002 Oito ramos acessíveis em tela de 360 pixels sem rolagem horizontal da página.
- SC-003 Uma conta nova apresenta oito totais zerados. Reabrir ou passar um mês sem registrar não reduz o total.
