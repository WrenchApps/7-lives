# Verificação

Execute `docker compose up -d --build`, `docker compose run --rm test-identity` e `docker compose run --rm --build e2e`. Em dois navegadores com contas fictícias, salve perfis sociais. Em Perfil social, abra Conexões. Teste busca pública, pedido privado, aprovação, remoção e bloqueio. Confira que um link privado não dá acesso antes da aprovação.
