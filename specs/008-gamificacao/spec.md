# 008 — Gamificação pessoal

**Estado** Implementada e validada localmente · **Criada em** 2026-12-27

Quero reconhecer meu progresso sem repetir lançamentos nem comparar minha saúde ou fé com outras pessoas.

## Histórias e critérios de aceitação

### P1 — Entender meu XP
Em Hoje, abro Minhas conquistas. Sem registros, vejo zero XP e o nível Semente. Cumprir minha única meta do dia rende 35 XP. Reabrir ou repetir o registro mantém 35. Desmarcar devolve o total a zero. Vejo a contribuição de cada regra.

### P2 — Acompanhar os níveis
Com 95 XP estou a 5 XP de Broto. Ao chegar a 100, vejo Broto. No último nível vejo que alcancei o topo. Correções podem mudar o nível.

### P3 — Descobrir conquistas
Vejo nome, condição e avanço de cada medalha. Cumprir dois hábitos de água na mesma data avança um dia de hidratação. Uma conquista alcançada aparece uma única vez e pode ser revista se corrigir o registro.

## Requisitos

- FR-001 Somente a pessoa autenticada vê seus resultados, desde os primeiros registros até hoje no fuso local. Sem publicação automática.
- FR-002 Dar 10 XP por hábito cumprido por data e 25 por data com todas as metas cumpridas. Usar a meta vigente naquela data. Dias sem hábitos não pontuam e interrompem a sequência.
- FR-003 Somar 50 XP por bloco não sobreposto de sete dias consecutivos completos. Quatorze dias rendem dois bônus. Uma interrupção começa nova contagem.
- FR-004 Dar 100 XP por desafio individual concluído e 150 por coletivo concluído, após o encerramento. Excluir desistências. Somar 30 XP pela primeira avaliação confirmada. Refazer ou pular não gera pontos adicionais.
- FR-005 Níveis e XP mínimos propostos para o primeiro ciclo — Semente 0, Broto 100, Planta 300, Árvore 600, Florescer 1.000, Frutificar 1.500 e Inspirar 2.100.
- FR-006 Medalhas — Primeiros passos (um hábito cumprido), Cada gota conta (30 dias de água), Determinação (sete dias completos seguidos), Equilíbrio (oito pilares cumpridos ao longo da jornada), Superação (cinco desafios concluídos), Gratidão (sete dias de reflexão no pilar confiança em Deus) e Inspiração (primeiro desafio coletivo concluído).

## Entidades, dependências e limites

O progresso reúne XP por origem, nível e conquistas pessoais. Depende dos hábitos, da avaliação e dos desafios 003 a 007. Portal e backend nesta entrega. Árvore da Vida, missões, ranking, compartilhamento e Android ficam para outros ciclos.

## Critérios de sucesso

- SC-001 Sete dias consecutivos com um hábito por dia resultam em 295 XP sem outros eventos.
- SC-002 Repetir uma consulta não altera pontos ou duplica medalhas.
- SC-003 Nenhuma informação de uma conta aparece no progresso de outra.
