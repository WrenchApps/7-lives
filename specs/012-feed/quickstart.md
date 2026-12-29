# Verificar o feed

Execute `docker compose up -d --build` e abra http://localhost:5173. Use duas contas fictícias e perfis sociais distintos. Publique uma foto e uma conquista para seguidores, confirme a ausência para a segunda conta, siga a primeira e atualize o início. Verifique edição, bloqueio, denúncia e exclusão. A aba Hoje continua acessível sem perfil social.

Execute `docker compose run --rm test-feed` para validar persistência, cursor, privacidade e limpeza. Execute `docker compose run --rm --build e2e` para os fluxos do portal. Veja o [guia do serviço](../../backend/business/feed/README.md) para configuração de mídia e moderação.
