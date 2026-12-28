# Tarefas 001
T001 a T008 registram a entrega original. T009 a T012 substituem o acesso por senha local.

## Preparação
- [x] T001 Configurar serviços locais em compose.yaml e backend/entrypoint/web/config.yaml
## Fundação
- [x] T002 Definir persistência em backend/business/identity/migrations/001.sql e contrato em specs/001-acesso/contracts/openapi.yaml
## P1 — validar dez cadastros repetidos
- [x] T003 [US1] Implementar cadastro único em backend/business/identity/internal/usecases/register/handler.go
- [x] T004 [P] [US1] Criar formulário e validação em web/src/App.tsx
## P2 — entrar, sair e voltar
- [x] T005 [US2] Implementar entrada e sessão em backend/business/identity/internal/controllers/http.go
- [x] T006 [US2] Proteger a área pessoal em web/src/App.tsx
## Validação
- [x] T007 Verificar persistência em backend/business/identity/internal/infra/repositories/store_test.go
- [x] T008 Validar navegação em web/tests/access.spec.ts e atualizar specs/001-acesso/quickstart.md
## Dependências e estratégia
Preparação e fundação antes das histórias. T003 e T004 podem avançar em paralelo. Validar P1 antes da aceitação de P2. Concluir com a verificação integrada.

## Evolução para o Keycloak
- [x] T009 [US1] Preparar infraestrutura em compose.yaml e infrastructure/keycloak
- [x] T010 [US1] Validar OIDC no backend/business/identity e integrar web/src/App.tsx
- [x] T011 [US2] Isolar identidades com o mesmo e-mail em backend/business/identity
- [x] T012 [US3] Testar retorno, recuperação de sessão e saída em web/tests/access.spec.ts

## Tema e entrada direta
- [x] T013 [US4] Criar tema por cliente em keycloak/ e integrar ao compose.yaml
- [x] T014 [US4] Iniciar OIDC automaticamente em web/src/App.tsx e preservar retorno
- [x] T015 [US4] Validar layouts, falhas e sessão em web/tests/access.spec.ts

## Validação e conclusão do cadastro
- [ ] T016 [US5] Corrigir as mensagens de erro dos campos do Keycloak que ainda aparecem em inglês e testar a validação em pt-BR.
- [ ] T017 [US5] Incluir o link **Ir para a página inicial do 7 Lives** na tela de conclusão do cadastro e testar o destino.
