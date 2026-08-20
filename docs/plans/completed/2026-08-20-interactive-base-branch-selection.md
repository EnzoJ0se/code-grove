# Plano De Selecao Interativa De Branch Base

Status: concluido
Criado em: 2026-08-20
Concluido em: 2026-08-20
Responsavel: operador

## Objetivo

Permitir escolher a branch base de forma clara nos fluxos interativos de criacao e edicao/adicao de projetos, sem depender exclusivamente da flag `--base`.

O comportamento deve contemplar:

- `codegrove create`
- `codegrove add`
- `codegrove edit` na acao `Add projects`, que reutiliza o fluxo de add

## Problema Atual

Hoje a branch base pode ser definida explicitamente somente por flag:

```sh
codegrove create task-123 --base main
codegrove add task-123 --base develop
```

Quando `--base` nao e informado, o CodeGrove detecta automaticamente a branch base usando `git.baseBranchPriority`.

Isso deixa o fluxo interativo incompleto: o operador seleciona projetos e confirma o plano, mas nao tem uma etapa clara para decidir se quer usar a branch detectada/preferida ou informar uma branch customizada antes do plano ser montado.

## Resultado

- `codegrove create` passou a perguntar a estrategia de branch base quando os projetos sao selecionados interativamente e `--base` nao foi informado.
- `codegrove add` passou a perguntar a estrategia de branch base quando os projetos sao selecionados interativamente e `--base` nao foi informado.
- `codegrove edit -> Add projects` herda o comportamento por reutilizar `runAdd`.
- `--base` continua pulando o prompt e funcionando como override direto.
- Fluxos com `--project`, `--json` ou `interactive.enabled=false` preservam comportamento nao interativo e nao ganham prompt novo.
- `add` agora consegue auto-detectar por projeto ignorando temporariamente `metadata.Workspace.BaseBranch` quando o operador escolhe essa opcao.
- A metadata existente foi mantida sem campo novo; `baseBranch` do workspace e `projects[].baseBranch` continuam registrando a branch efetiva.
- Documentacao de comandos e metadata foi atualizada.

## Escopo

- Adicionar uma etapa interativa de decisao de branch base em `create` quando `--base` nao for informado.
- Adicionar a mesma decisao em `add` quando `--base` nao for informado.
- Garantir que `edit -> Add projects` herde o comportamento, pois ele chama `runAdd`.
- Manter `--base` como override nao interativo e sem prompt adicional.
- Preservar `--yes` como skip apenas de confirmacao final, nao como substituto de dados ausentes em fluxo interativo.
- Preservar `--json` sem texto humano extra no stdout.
- Atualizar documentacao de comandos e configuracao quando implementado.

## Fora De Escopo

- Escolher branch base diferente para cada projeto nesta etapa.
- Listar branches reais do Git em um seletor nesta etapa.
- Alterar a regra de branch de trabalho (`workBranch`).
- Alterar regras de seguranca de criacao, add ou remocao.
- Mudar a semantica da flag `--base`.

## Comportamento Proposto

### `codegrove create`

Quando o operador nao passar `--base`, apos selecionar os projetos e antes de montar o plano, perguntar:

```text
Base Branch

1. Auto-detect per project
2. Use one branch for all selected projects
3. Cancel
```

Se escolher `Auto-detect per project`:

- manter comportamento atual
- `baseOverride` permanece vazio
- cada projeto usa `git.DetectBaseBranch`

Se escolher `Use one branch for all selected projects`:

- pedir input:

```text
Base branch: develop
```

- montar o plano com esse valor como `baseOverride`
- validar durante `BuildCreatePlan` se a branch existe localmente ou no remote configurado
- itens sem branch valida continuam aparecendo no plano como `skip-no-base`

Se cancelar:

- encerrar com `Cancelled.` sem criar workspace

### `codegrove add`

Quando o operador nao passar `--base`, apos selecionar os projetos e antes de montar o add plan, perguntar:

```text
Base Branch

1. Use workspace base branch: main
2. Auto-detect per project
3. Use one branch for selected projects
4. Cancel
```

Quando o workspace nao tiver `baseBranch` salvo na metadata, omitir a opcao `Use workspace base branch` ou exibir como indisponivel.

Se escolher `Use workspace base branch`:

- usar `metadata.Workspace.BaseBranch` como `baseOverride` efetivo
- manter comportamento previsivel para novos projetos adicionados ao mesmo workspace

Se escolher `Auto-detect per project`:

- ignorar temporariamente a branch base salva na metadata para essa operacao
- cada projeto usa `git.DetectBaseBranch`

Se escolher `Use one branch for selected projects`:

- pedir input da branch
- usar esse valor como `baseOverride` efetivo

Se cancelar:

- encerrar com `Cancelled.` sem adicionar projetos

## Avaliacao Da Metadata Do Workspace

A metadata atual ja possui:

```json
{
  "baseBranch": "main",
  "projects": [
    {
      "baseBranch": "main"
    }
  ]
}
```

Campos atuais relevantes:

- `metadata.Workspace.BaseBranch`: branch base comum do workspace, quando existe uma branch comum entre os projetos criados/adicionados.
- `metadata.Project.BaseBranch`: branch base usada por projeto.

### Recomendacao Inicial

Reutilizar `metadata.Workspace.BaseBranch` como a preferencia efetiva do workspace para futuras adicoes.

Motivos:

- evita mudar o schema sem necessidade
- preserva compatibilidade com `.workspace/config.json` existente
- ja atende o principal objetivo: facilitar `edit -> Add projects` e `codegrove add`
- o campo por projeto continua registrando a branch realmente usada em cada projeto

### Quando Atualizar `metadata.Workspace.BaseBranch`

Em `create`:

- se o operador escolher uma branch unica e todos os projetos executaveis usarem essa branch, salvar como `baseBranch`
- se usar auto-detect e houver branch comum, manter comportamento atual de salvar branch comum
- se houver branches diferentes, manter `baseBranch=null` e confiar em `projects[].baseBranch`

Em `add`:

- se o operador escolher `Use workspace base branch`, manter o valor atual
- se escolher uma branch customizada unica e ela for comum aos projetos adicionados, avaliar atualizar `metadata.Workspace.BaseBranch` para essa nova preferencia
- se escolher auto-detect e resultar em branch comum diferente, nao atualizar automaticamente sem nova decisao do operador

### Campo Novo Nao Recomendado Agora

Nao adicionar inicialmente campos como:

```json
{
  "baseBranchSelectionMode": "auto|workspace|custom"
}
```

Motivos:

- adiciona complexidade de schema e migracao sem necessidade imediata
- a decisao mais importante e a branch efetivamente usada, ja registrada hoje
- se no futuro for necessario auditar a origem da decisao, o campo pode ser adicionado em uma versao de metadata posterior

## Implementacao Planejada

- Criar helper no pacote `internal/app` para resolver a branch base interativamente.
- O helper deve receber contexto, config, prompter, workspace opcional e `baseOverride` atual.
- Se `baseOverride` ja estiver definido por flag, retornar esse valor sem perguntar.
- No fluxo de `create`, chamar o helper apos selecionar projetos e antes de `BuildCreatePlan`.
- No fluxo de `add`, chamar o helper apos selecionar projetos e antes de `BuildAddPlan`.
- No fluxo de `edit -> Add projects`, nao duplicar logica; apenas garantir que `runAdd` cubra o comportamento.
- Usar `interactive.ErrCancelled` para cancelamento limpo.
- Garantir que prompts interativos nao aparecam quando `interactive.enabled=false`.
- Garantir que `--json` nao receba texto humano no stdout.

## UX Proposta

Para create:

```text
Base Branch

1. Auto-detect per project
2. Use one branch for all selected projects
3. Cancel
```

Para add/edit:

```text
Base Branch

1. Use workspace base branch: main
2. Auto-detect per project
3. Use one branch for selected projects
4. Cancel
```

Input customizado:

```text
Base branch: develop
```

Plano deve continuar exibindo a coluna `BASE`, para o operador revisar antes de confirmar.

## Regras Para Modo Nao Interativo

- `--base <branch>` continua sendo a forma recomendada de escolher branch em scripts.
- Quando `interactive.enabled=false`, `create` e `add` nao devem perguntar branch base.
- Sem `--base`, manter comportamento atual de auto-detect/preferencia de metadata.
- `--yes` nao deve escolher branch automaticamente alem do comportamento ja existente; ele apenas pula confirmacao final.

## Testes Planejados

- `create` com `--base` nao pergunta branch base.
- `create` interativo permite escolher auto-detect.
- `create` interativo permite informar branch unica.
- `create` interativo cancela sem criar plano quando operador cancela.
- `add` com metadata `baseBranch` permite usar branch do workspace.
- `add` permite ignorar metadata e auto-detectar por projeto.
- `add` permite informar branch customizada.
- `edit -> Add projects` herda o fluxo de `add` sem implementacao duplicada.
- `interactive.enabled=false` preserva comportamento nao interativo atual.
- `--json` nao mistura prompts/texto humano em stdout.

## Documentacao A Atualizar Na Implementacao

- `docs/commands.md`
- `docs/configuration.md`, na secao de metadata do workspace
- `README.md`, se o guia rapido ou configuracao resumida precisar mencionar a escolha interativa

## Criterios De Conclusao

- `codegrove create` oferece escolha interativa de branch base quando aplicavel.
- `codegrove add` oferece escolha interativa de branch base quando aplicavel.
- `codegrove edit -> Add projects` herda a mesma escolha.
- `--base` continua funcionando como override direto.
- `.workspace/config.json` continua registrando a branch base efetiva sem schema novo nesta etapa.
- Cancelamento e `--json` permanecem consistentes.
- Testes automatizados cobrem os novos caminhos.

## Validacao

Executado com sucesso:

```sh
go test ./...
go run ./cmd/codegrove create --help
go run ./cmd/codegrove add --help
go run ./cmd/codegrove edit --help
git diff --check
```
