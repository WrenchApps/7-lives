# Especificação funcional — Perfil e preferências

**Identificador** `002-perfil` · **Criada em** 2026-12-21 · **Estado** Implementada e validada localmente · **Entrega** MVP

Quero personalizar meu espaço e decidir quais informações compartilhar com o portal.

## Cenários de uso e testes

### História 1 — Personalizar meu perfil (P1)

O nome permite personalizar o portal sem exigir afiliação religiosa.

**Teste independente.** Salvar apenas o nome e reabrir o perfil.

1. Dado um perfil vazio, quando salvo apenas meu nome, então a saudação usa esse nome e os demais campos permanecem vazios.
2. Dado dados já cadastrados, quando apago igreja e distrito e salvo, então nenhum dos dois reaparece ao entrar novamente.

### História 2 — Escolher objetivos e lembretes (P2)

Quero rever minhas escolhas sem perder os demais campos.

**Teste independente.** Editar um perfil existente e voltar em outra sessão.

1. Dado lembretes desativados, quando seleciono dois pilares como objetivos e ativo lembretes, então as escolhas persistem sem criar metas diárias.
2. Dado preferências salvas, quando desativo os lembretes, então os objetivos permanecem iguais.

### Casos de borda

- Nome só com espaços ou nascimento futuro deve impedir a gravação inteira e preservar a versão anterior.
- Se a gravação falhar, manter o formulário para correção e oferecer nova tentativa.

## Requisitos

### Requisitos funcionais

- **FR-001** Portal web — Permitir consultar, editar e remover campos opcionais. Explicar que nascimento serve para contextualizar a idade no perfil e igreja e distrito são referências pessoais.
- **FR-002** Portal web — Exibir os oito pilares da [avaliação](../005-avaliacao/spec.md) como opções independentes do questionário.
- **FR-003** Backend · BFF web — Entregar e alterar somente o perfil da conta autenticada. Rejeitar solicitações sobre outro titular sem revelar seus dados.
- **FR-004** Backend · domínio — Exigir nome ao salvar. Validar datas reais até hoje e aceitar igreja, distrito, nascimento e objetivos vazios.
- **FR-005** Backend · domínio — Manter lembretes desligados por padrão e preservar campos não alterados.

### Entidades principais

- Perfil privado — nome, nascimento opcional, igreja e distrito.
- Preferências — conjunto de pilares de interesse e escolha sobre lembretes.

## Critérios de sucesso

### Resultados mensuráveis

- **SC-001** É possível concluir a edição inicial preenchendo um único campo.
- **SC-002** Em todas as tentativas entre duas contas distintas, nenhum dado da outra conta é lido ou alterado.
- **SC-003** Após nova entrada, todas as escolhas salvas coincidem com a última edição.

## Premissas e dependências

Requer [acesso](../001-acesso/spec.md). O perfil é opcional. Guardar preferências não inclui enviar mensagens nem vincular a pessoa a uma igreja.

Escopo desta entrega restrito ao portal e ao backend. Android fica para outro ciclo.

## Evolução prevista na entrega 028

Conforme a [decisão 025](../../docs/decisoes.md), o campo livre de igreja dará lugar à seleção opcional de uma igreja do catálogo. O perfil guardará o ID interno da igreja. A pessoa poderá remover a seleção e alterações de nome ou endereço manterão o vínculo. A escolha permanece privada por padrão e não comprova membresia.

A [proposta 027](../../docs/decisoes.md) prioriza a seleção no mapa do 7 Lives. A pessoa poderá buscar por nome ou cidade, abrir um marcador, conferir nome e endereço e confirmar a igreja no formulário. Se permitir o uso da localização, poderá buscar igrejas próximas. Recusar a permissão mantém a busca manual disponível.

Como alternativa temporária da [decisão 026](../../docs/decisoes.md), **Buscar no mapa oficial** abrirá o [Encontre uma Igreja](https://igrejas.adventistas.org/#mapa) em nova aba. Ao retornar, a pessoa deverá encontrar o formulário preenchido como antes e poderá buscar e selecionar a igreja no catálogo local.
