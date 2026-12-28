# Dados privados
Hábito pertence à conta e conserva nome, pilar e unidade. A unidade check indica sim ou não. As demais são copos, minutos e porções. O arquivamento guarda a primeira data inativa.
A meta mais recente com início até a data consultada determina o alvo. Uma chave única por hábito e início permite rever o alvo agendado. Cada hábito tem no máximo um total por data local. Ausência equivale a zero. A lista vazia tem percentual nulo.

Pela [decisão 024](../../docs/decisoes.md), a conta é uma referência lógica validada na criação. As metas, os totais e os desafios continuam ligados ao hábito por chaves estrangeiras. A exclusão de uma conta requer limpeza explícita dos hábitos pelo titular da operação de exclusão.
