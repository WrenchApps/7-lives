# 001 — Cadastro e autenticação com Keycloak
Quero acessar o meu espaço no portal com uma conta confirmada.
## Histórias e critérios de aceitação
### P1 — Cadastro e entrada
Ao clicar em Entrar ou Criar conta, vou para o Keycloak. Confirmo o e-mail no primeiro cadastro, entro e retorno ao destino original, inclusive convites e perfis. Falhas ou cancelamento permitem recomeçar.
### P2 — Conta anterior
Uma identidade nova recebe uma conta independente, mesmo que exista uma conta local com o mesmo e-mail. Os dados antigos permanecem sem vínculo. Entradas posteriores usam o emissor e o identificador do usuário no Keycloak.
### P3 — Sair
Ao sair, a sessão do portal é revogada e o navegador segue para o encerramento no provedor. Ao voltar sem sessão, dados privados ficam ocultos.
## Requisitos
- FR-001 Usar o Keycloak para cadastro, confirmação, login e recuperação de senha. Manter a política da decisão 013 para senhas novas.
- FR-002 Validar o retorno antes de iniciar sessão. Não expor tokens de identidade ao portal. Impedir reaproveitamento e troca de conta por e-mail.
- FR-003 Restringir operações privadas ao titular. Preservar a conta interna e desativar as rotas antigas de cadastro e login.
- FR-004 No ambiente local, capturar e-mails de teste sem enviá-los pela internet. A integração Google é futura.
## Entidades e limites
Conta interna, identidade externa, autorização temporária e sessão. Portal, BFF e backend nesta etapa. Android e provisionamento de produção ficam para outro ciclo.
## Critérios de sucesso
SC-001 O retorno válido abre uma única conta. SC-002 Repetição, estado inválido ou e-mail sem confirmação não concedem acesso. SC-003 Após logout a sessão antiga não lê dados.
