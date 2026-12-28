# Validar o acesso local

1. Execute `docker compose up -d --build` e aguarde o Keycloak ficar saudável.
2. Abra http://localhost:5173 e aguarde a entrada automática no Keycloak e escolha **Cadastre-se**. Use um endereço fictício novo em example.org e nomes fictícios.
3. Abra http://localhost:8025 no mesmo navegador e siga o link de confirmação. Defina uma senha de teste de 6 a 128 caracteres com minúscula, maiúscula e símbolo.
4. Confira o e-mail no portal, recarregue a página e confirme que a sessão continua ativa. Saia, confirme a saída no Keycloak e entre novamente. Teste também a recuperação de senha pelo Mailpit.
5. Execute `docker compose run --rm test-identity` e `docker compose run --rm --build e2e`.

O ambiente local usa HTTP, cookies sem Secure e uma caixa de entrada compartilhada. Para produção configure HTTPS, COOKIE_SECURE=true, credenciais próprias, URLs de retorno, SMTP privado e Keycloak em modo de produção.

Consulte o [projeto do tema 7 Lives](../../keycloak/README.md) para atualizar um realm local existente e validar a apresentação por cliente.
