# Plano 005 — Avaliação dos oito pilares

## Resumo
Convite opcional em Hoje e acesso permanente pelo menu. O portal permite rever respostas antes de confirmar. O resultado combina radar, lista ordenada e itens sem resposta.

## Contexto técnico
React, TypeScript e SVG no portal, BFF GoWrench, Go e PostgreSQL na aplicação de identidade. [Contrato](contracts/openapi.yaml).

## Constitution Check
Antes e após o desenho, usar somente a conta autenticada. A avaliação não depende de perfil, não altera hábitos e não envia respostas a terceiros. Sem rascunho persistido, pontuação clínica ou comparação entre pessoas. Testes com dados fictícios.

## Estrutura
web/src/Assessment.tsx, backend/business/identity/internal e roteamento em web/default.conf. [Dados](data-model.md), [escolhas](research.md), [validação](quickstart.md).

## Complexidade
Nenhuma exceção. Reutilizar a sessão e o catálogo de pilares existentes.
