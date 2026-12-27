# Verificação local
Na raiz, execute `docker compose up --build -d`. Entre em uma conta fictícia e abra [Avaliação](http://localhost:5173/#avaliacao). Pule todas as perguntas e confirme que Hoje continua disponível. Volte pelo menu. Responda com zero em um pilar, revise e confirme. Confira um valor e sete itens sem resposta. Refazer e cancelar deve manter o resultado anterior.

Execute `docker compose run --rm test-identity` e `docker compose run --rm --build e2e`.
