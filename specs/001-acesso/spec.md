# 001 — Cadastro e autenticação com Keycloak
Quero acessar o meu espaço no portal com uma conta confirmada.
## Histórias e critérios de aceitação
### P1 — Cadastro e entrada
Ao abrir o portal sem sessão, vou direto ao Keycloak, onde posso entrar ou criar conta. Confirmo o e-mail no primeiro cadastro, entro e retorno ao destino original, inclusive convites e perfis. Falhas ou cancelamento permitem recomeçar.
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

### P4 — Acesso direto por cliente
- FR-005 Sem sessão, após expiração ou saída, abrir o Keycloak automaticamente. Em caso de falha, oferecer nova tentativa sem ciclo de redirecionamento.
- FR-006 Usar o tema 7 Lives em cadastro, entrada, recuperação, confirmação e erros. Identificar seven-web e seven-android pelo contexto do Keycloak. A tela web continua responsiva. A integração do app Android será posterior.
- SC-004 Verificar os dois clientes no mesmo navegador e o retorno a um convite após autenticação. Uma sessão válida abre o portal diretamente.

### P5 — Validação e conclusão do cadastro (pendente)
- FR-007 Exibir em português do Brasil os erros de validação junto aos campos do Keycloak, inclusive os retornados pelo servidor.
- FR-008 Após a conclusão do cadastro, exibir o link **Ir para a página inicial do 7 Lives**.
- SC-005 Ao deixar um campo obrigatório vazio, informar um e-mail inválido ou escolher uma senha fora da política, a pessoa vê a orientação em português. Ao concluir o cadastro e clicar no link, chega à página inicial do portal.
