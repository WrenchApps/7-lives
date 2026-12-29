# Comunidade

O [contrato do BFF](../../../specs/012-feed/contracts/openapi.yaml) oferece mural pessoal e consultas por identificador de perfil. A aplicação Go lê sessões e relações sociais no PostgreSQL compartilhado. A migração 014 cria uma referência lógica por perfil e impede a herança de publicações ao reutilizar um nome. O acesso é recalculado também na leitura de cada foto. As opções de evento vêm do serviço de hábitos e são conferidas novamente no envio. Só o texto confirmado do evento é armazenado.

## Armazenamento

O módulo usa [GoWrench storage](https://github.com/WrenchApps/GoWrench/tree/b462edb26ac17b54fcbc0f391e35580aaf8a659a/storage) fixado no go.mod. O Compose usa `MEDIA_PROVIDER=local` e um volume privado `feed-media` montado em /media-feed. A aplicação usa o subdiretório objects. Inclua o volume e a base no backup.

Para S3, configure `MEDIA_PROVIDER=s3`, `MEDIA_BUCKET`, `MEDIA_REGION` e, se necessário, `MEDIA_ENDPOINT` e `MEDIA_PATH_STYLE=true`. Forneça as credenciais por identidade de execução ou variáveis AWS externas ao repositório. Use bucket privado com acesso aos objetos do prefixo posts. Antes de trocar de provedor, copie os objetos com Get e Put do GoWrench preservando as chaves. O formato local contém um cabeçalho próprio. A troca por configuração não transfere dados existentes.

O navegador reduz a foto a JPEG de até 1280 px. O backend aceita JPEG de até 1 MiB e 1600 px por lado, decodifica e regrava a imagem descartando metadados. O BFF transporta base64 em JSON. A tabela guarda a chave, e o navegador solicita a imagem sob demanda. A remoção revoga o acesso imediatamente. A cada minuto o serviço tenta limpar até 100 mídias excluídas, sem perfil ou com upload interrompido há uma hora. Falhas de remoção são tentadas novamente.

## Revisão administrativa local

A denúncia oculta a publicação para quem a enviou. Somente operadores autorizados devem revisar a fila no banco em ambiente restrito. Antes de liberar ao público, definir responsáveis e um fluxo de revisão das fotos. A interface de moderação fica na 016.

```sql
SELECT f.id, f.body, f.event, f.photo_key IS NOT NULL AS has_photo,
       count(*) AS reports, min(r.created_at) AS first_report
FROM feed_posts f JOIN feed_reports r ON r.post_id=f.id
WHERE f.state='live'
GROUP BY f.id ORDER BY first_report;
```

Para suspender o conteúdo para todos após revisão, use uma consulta parametrizada com o ID confirmado. A suspensão preserva os dados para revisão.

```sql
UPDATE feed_posts SET state='hidden' WHERE id=$1 AND state='live';
```

O autor pode excluir uma publicação suspensa pela API. Para restaurar após revisão, altere apenas o estado hidden para live. A denúncia continua a ocultar o conteúdo para quem denunciou.
