# Roteiro de validação
Execute `docker compose up -d --build` e cadastre uma conta fictícia organizador@example.org. Para simular a permissão administrativa no banco local, use o SQL abaixo via `docker compose exec db psql -U seven`.

```sql
INSERT INTO campaign_hosts(account_id,church,zone)
SELECT id,'Igreja Exemplo','America/Sao_Paulo' FROM accounts JOIN external_identities ON accounts.id=external_identities.account_id
WHERE subject='SUBSTITUA_PELO_ID_DO_USUARIO_NO_KEYCLOAK' AND issuer='http://localhost:8080/realms/seven' FOR KEY SHARE OF accounts ON CONFLICT DO NOTHING;
```

Abra Desafios e escolha Coletivos. Publique uma campanha futura de cada tipo. Em outra sessão, confira o catálogo público e abra o link privado. Crie ou escolha um hábito compatível e confirme. Confira o total na conta organizadora e teste a saída. Execute `docker compose run --rm test-habits` e `docker compose run --rm --build e2e`.

Para incluir o teste completo de publicação no Playwright, defina TEST_HOST_EMAIL e TEST_HOST_PASSWORD no ambiente com as credenciais da conta fictícia autorizada. Execute `docker compose run --rm --build -e TEST_HOST_EMAIL -e TEST_HOST_PASSWORD e2e` em um banco de teste. Esse cenário cria campanhas de exemplo. Sem essas variáveis a suíte ainda verifica o fluxo de login via convite inválido e a ausência de publicação para contas comuns.
