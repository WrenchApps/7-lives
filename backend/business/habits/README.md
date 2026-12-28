# Hábitos

Aplicação interna do 7 Lives para a tela Hoje. A conta é obtida pela sessão vigente no PostgreSQL. O servidor calcula a data no fuso informado pelo navegador e recusa escritas de telas desatualizadas. Quantidades representam o total diário. A edição da meta e o arquivamento têm efeito no dia seguinte.

Consulte o [contrato do BFF](../../../specs/003-habitos/contracts/openapi.yaml) e o [roteiro de validação](../../../specs/003-habitos/quickstart.md).

O [histórico](../../../specs/004-historico/contracts/openapi.yaml) usa o alvo vigente em cada data. O percentual considera todas as metas do período, inclusive as que ficaram sem registro. Uma data sem meta não entra no denominador. A sequência atual sempre considera todos os pilares.

Os [desafios individuais](../../../specs/006-desafios-individuais/contracts/openapi.yaml) usam a migração 006 e a mesma rotina. A participação pertence ao titular do hábito. A consulta calcula as medalhas a partir do período e dos totais diários. Desistir congela o resultado daquela tentativa.

Os [desafios coletivos](../../../specs/007-desafios-igreja/contracts/openapi.yaml) usam a migração 007. O [roteiro local](../../../specs/007-desafios-igreja/quickstart.md) mostra como autorizar uma conta organizadora. Use um nome de igreja público e um fuso IANA válido. Remover a autorização impede novas publicações e consultas do total de inscrições por aquela conta. O link privado pode ser encaminhado e deve ser compartilhado somente com o público pretendido.

A [gamificação pessoal](../../../specs/008-gamificacao/contracts/openapi.yaml) calcula o XP na consulta com os registros existentes. As correções se refletem no saldo, nas medalhas e no nível. A consulta verifica apenas se a avaliação foi concluída, sem acessar as respostas.

## Contas e integridade

A [migração 013](migrations/013.sql) remove as FKs de `habits.account_id`, `campaign_hosts.account_id` e `campaign_members.account_id` para Identidade. Ela é reaplicável. Os índices por titular continuam disponíveis, inclusive o índice único por conta e igreja.

O serviço resolve a conta pela sessão. Enquanto os domínios compartilham o PostgreSQL, a criação de hábito confirma a conta na própria escrita com `FOR KEY SHARE`. A autorização de organizador segue o mesmo padrão no roteiro local. A inscrição exige um hábito do titular e mantém a FK para esse hábito. A separação física futura exigirá substituir as leituras compartilhadas de contas, sessões e avaliações.

### Exclusão de contas

O portal ainda não oferece exclusão de conta. Apagar diretamente uma linha de `accounts` pode deixar dados de Hábitos órfãos. Ao implementar a exclusão, na mesma transação, bloqueie primeiro a conta com `SELECT ... FOR UPDATE`, remova os hábitos e as autorizações de organizador do titular e só então remova a conta. As FKs locais removem metas, registros e inscrições e preservam campanhas com organizador nulo. Os testes aplicam essa sequência em `cleanupAccount`.

Para auditar referências sem alterar os dados, execute no banco da aplicação

```sql
SELECT 'habits' AS tabela, count(*) AS orfaos FROM habits h
WHERE NOT EXISTS (SELECT FROM accounts a WHERE a.id = h.account_id)
UNION ALL
SELECT 'campaign_hosts', count(*) FROM campaign_hosts h
WHERE NOT EXISTS (SELECT FROM accounts a WHERE a.id = h.account_id)
UNION ALL
SELECT 'campaign_members', count(*) FROM campaign_members m
WHERE NOT EXISTS (SELECT FROM accounts a WHERE a.id = m.account_id);
```
