# Tarefas 005
## Preparação
- [x] T001 Definir specs/005-avaliacao/contracts/openapi.yaml e rotas em web/default.conf
## Fundação
- [x] T002 Aplicar backend/business/identity/migrations/005.sql pelo compose.yaml
## P1 — Responder ou pular
- [x] T003 [US1] Implementar validação em backend/business/identity/internal/domain/assessment.go e gravação com sessão
- [x] T004 [P] [US1] Adicionar convite em web/src/App.tsx e questionário em web/src/Assessment.tsx
## P2 — Rever o panorama
- [x] T005 [US2] Implementar leitura privada e substituição em backend/business/identity/internal/infra/repositories/assessment.go
- [x] T006 [US2] Exibir radar e lista acessível em web/src/Assessment.tsx
## Verificação
- [x] T007 Cobrir limites, ordenação e isolamento no módulo backend/business/identity
- [x] T008 Validar navegação e regressões em web/tests/assessment.spec.ts
## Ordem
Depois da fundação, interface e handlers podem avançar em paralelo. Verificar primeiro as omissões e depois a substituição confirmada.
