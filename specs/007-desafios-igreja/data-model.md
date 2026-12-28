# Modelo
Uma autorização associa uma conta a uma igreja e um fuso. A campanha preserva os dados publicados, o organizador, a visibilidade e uma chave aleatória única. A inscrição é única por campanha e conta. A saída congela o resultado. O resumo conta somente adesões sem saída.

Pela [decisão 024](../../docs/decisoes.md), as contas de organizadores e participantes são referências lógicas. A autorização exige conta existente e a inscrição exige um hábito pertencente à conta da sessão. Remover a conta exige retirar suas autorizações e hábitos. As relações locais com campanha, autorização e hábito mantêm as chaves estrangeiras.
