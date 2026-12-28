# Identidade

O serviço atende exclusivamente ao BFF. A inicialização em cmd/api conecta as portas dos casos de uso de acesso e perfil ao PostgreSQL. O serviço exige DATABASE_URL e SESSION_TTL (duração Go). Configure OIDC_ISSUER com o emissor público, OIDC_INTERNAL com a URL interna do realm e PORTAL_URL com a origem do portal. O cookie usa Secure por padrão.

Veja o [contrato de acesso](../../../specs/001-acesso/contracts/openapi.yaml), o [contrato de perfil](../../../specs/002-perfil/contracts/openapi.yaml) e o [guia de testes](../../../specs/001-acesso/quickstart.md).

O [perfil social](../../../specs/010-perfil-social/spec.md) usa a migração 010 e o [contrato do BFF web](../../../specs/010-perfil-social/contracts/openapi.yaml). Configure HABITS_URL com a URL interna do serviço de hábitos para verificar os destaques durante a gravação. O Compose fornece esse valor. Ocultar e remover o cartão não dependem desse serviço. A visita exige uma sessão válida.

As [conexões](../../../specs/011-conexoes/contracts/openapi.yaml) usam a migração 012. A consulta de cartão também exige essa migração para conferir bloqueios e seguidores aprovados.
