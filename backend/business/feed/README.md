# Comunidade

O [contrato do BFF](../../../specs/012-feed/contracts/openapi.yaml) oferece mural pessoal e consultas por identificador de perfil. A aplicação Go lê sessões e relações sociais no PostgreSQL compartilhado. A migração 014 cria uma referência lógica por perfil e impede a herança de publicações ao reutilizar um nome. O acesso é recalculado também na leitura de cada foto. As opções de evento vêm do serviço de hábitos e são conferidas novamente no envio. Só o texto confirmado do evento é armazenado.

## Armazenamento

O módulo usa [GoWrench storage](https://github.com/WrenchApps/GoWrench/tree/b462edb26ac17b54fcbc0f391e35580aaf8a659a/storage) fixado no go.mod. O Compose usa `MEDIA_PROVIDER=local` e um volume privado `feed-media` montado em /media-feed. A aplicação usa o subdiretório objects. Inclua o volume e a base no backup.

Para S3, configure `MEDIA_PROVIDER=s3`, `MEDIA_BUCKET`, `MEDIA_REGION` e, se necessário, `MEDIA_ENDPOINT` e `MEDIA_PATH_STYLE=true`. Forneça as credenciais por identidade de execução ou variáveis AWS externas ao repositório. Use bucket privado com acesso aos objetos do prefixo posts. Antes de trocar de provedor, copie os objetos com Get e Put do GoWrench preservando as chaves. O formato local contém um cabeçalho próprio. A troca por configuração não transfere dados existentes.

O navegador reduz a foto a JPEG de até 1280 px. O backend aceita JPEG de até 1 MiB e 1600 px por lado, decodifica e regrava a imagem descartando metadados. O BFF transporta base64 em JSON. A tabela guarda a chave, e o navegador solicita a imagem sob demanda. A remoção revoga o acesso imediatamente. A cada minuto o serviço tenta limpar até 100 mídias excluídas, sem perfil ou com upload interrompido há uma hora. Falhas de remoção são tentadas novamente.

## Interações e notificações

Cada pessoa pode trocar ou retirar sua reação. Excluir um comentário remove suas respostas. Salvos e links continuam sujeitos às permissões atuais. A central mostra até 100 eventos recentes ainda disponíveis, filtrados pelas preferências. Marcar como lida grava a data de leitura da central. Não há envio por push ou e-mail.

## Moderação pelo portal

Nenhuma conta recebe permissão automaticamente. Antes da abertura pública, designe responsáveis. No banco da aplicação, um administrador pode conceder acesso após o primeiro login. Substitua o emissor e o identificador do usuário pelos valores confirmados no Keycloak do ambiente.

```sql
INSERT INTO feed_moderators(account_id)
SELECT account_id FROM external_identities
WHERE issuer='http://localhost:8080/realms/seven' AND subject='<ID do usuário>'
ON CONFLICT DO NOTHING;
```

Acesse [Moderação no portal local](http://localhost:5173/#moderacao). A fila exibe até 30 denúncias pendentes por vez. O moderador não revisa o próprio conteúdo nem a denúncia que enviou. Manter ou ocultar encerra as denúncias abertas do mesmo alvo e registra a decisão, a conta responsável e a data. Ocultar um perfil restringe a participação social.

Para revogar a permissão, use o mesmo par de identificadores.

```sql
DELETE FROM feed_moderators WHERE account_id IN (
  SELECT account_id FROM external_identities
  WHERE issuer='http://localhost:8080/realms/seven' AND subject='<ID do usuário>'
);
```
