# Plano De Melhorias Visuais E Comunicacao Das Acoes

Status: concluido
Criado em: 2026-08-19
Concluido em: 2026-08-19
Responsavel: operador

## Objetivo

Melhorar a clareza visual e a comunicacao das acoes do CodeGrove sem transformar a CLI em uma TUI completa.

O foco e tornar planos, resultados, confirmacoes, estados vazios, seletores e mensagens de erro mais consistentes, previsiveis e seguros para o operador.

## Motivacao

Hoje cada fluxo imprime informacoes de forma propria. Isso funciona, mas deixa a experiencia inconsistente e pode dificultar a leitura antes de acoes importantes como criacao, adicao, bootstrap e remocao.

Melhorias pequenas de formato e texto devem reduzir erro humano, facilitar revisao de planos e deixar a ferramenta mais confortavel para uso frequente.

## Resultado

- Criados helpers simples em `internal/app/output.go` para titulos, secoes, tabelas, chave/valor, cancelamento e labels de seletores.
- `codegrove list` passou a exibir tabela com titulo e total, preservando `--path` e `--json`.
- `codegrove info` passou a exibir blocos de workspace, projetos e conteudo restante.
- Planos e resultados de `create`, `add`, `remove-project`, `remove` e `bootstrap` foram padronizados visualmente.
- Confirmacoes de `create`, `add`, `remove-project` e `remove` passaram a incluir contexto da acao.
- Estados vazios de workspaces/projetos passaram a trazer mensagens mais acionaveis.
- Seletores builtin e fzf passaram a usar labels alinhados para workspaces e projetos.
- Adicionado `interactive.ErrCancelled` para distinguir cancelamento de erro real.
- Builtin selector passou a aceitar `q`/input vazio para cancelar e repetir prompts invalidos.
- Auto-bootstrap em `create --json` e `add --json` passou a executar sem imprimir texto humano no stdout.

## Principios

- Manter a CLI textual simples.
- Preferir ASCII para garantir compatibilidade com terminais simples.
- Preservar comportamento de seguranca existente.
- Nao misturar texto humano em stdout quando `--json` estiver ativo.
- Evitar dependencias visuais pesadas nesta etapa.
- Evitar cores inicialmente; se adicionadas no futuro, respeitar `NO_COLOR`, TTY e `--json`.

## Escopo Inicial

- Criar helpers simples de output para titulos, secoes, tabelas, status e cancelamento.
- Melhorar visualmente `codegrove list`.
- Melhorar visualmente `codegrove info`.
- Padronizar planos de `create`, `add`, `remove-project` e `remove`.
- Padronizar resultados de `create`, `add`, `bootstrap`, `remove-project` e `remove`.
- Melhorar confirmacoes com contexto da acao.
- Melhorar mensagens para estados vazios.
- Melhorar cancelamento para ser consistente e distinguivel de erro real.
- Melhorar labels usados pelos seletores `fzf` e `builtin`.
- Garantir que saidas `--json` continuem puras.

## Fora De Escopo

- Criar TUI com Bubble Tea, Lip Gloss ou similares.
- Adicionar cores nesta primeira etapa.
- Adicionar previews laterais no `fzf`.
- Calcular tamanho dos diretorios de workspace.
- Alterar regras de negocio de criacao, remocao, bootstrap ou hooks.
- Enfraquecer confirmacoes e validacoes de seguranca.

## Melhorias Planejadas

### 1. Helpers De Output

Criar uma camada pequena para padronizar impressoes humanas.

Possiveis helpers:

- `printTitle`
- `printSection`
- `printKeyValues`
- `printTable`
- `printStatus`
- `printCancelled`

Exemplo de padrao:

```text
Create Plan

Workspace
  Name: task-123
  Path: /Users/.../task-123

Projects
PROJECT    BASE    WORK_BRANCH    ACTION          DESTINATION
backend    main    task-123       create-branch   /...
```

### 2. `codegrove list`

Trocar saida simples por tabela alinhada quando `--json=false` e `--path=false`.

Exemplo:

```text
Workspaces

NAME          PATH
task-123      /Users/.../task-123
feature-api   /Users/.../feature-api

Total: 2
```

Manter `codegrove list --path` com saida somente de paths.

### 3. `codegrove info`

Transformar o output em blocos claros.

Exemplo:

```text
Workspace
  Name: task-123
  Path: /Users/.../task-123
  Metadata: yes
  Work branch: task-123
  Bootstrap on add: true

Projects
NAME       LINKED   DIRTY   WORK_BRANCH   PATH
backend    yes      no      task-123      /...
frontend   yes      yes     task-123      /...

Non-worktree Content
- /path/to/file
```

### 4. Planos E Resultados

Padronizar:

- `printCreatePlan`
- `printCreateResult`
- `printAddPlan`
- `printAddResult`
- `printRemoveProjectPlan`
- `printRemoveProjectResult`
- `printRemovePlan`
- `printRemoveResult`
- `printBootstrapResult`

Usar marcadores ASCII para status quando fizer sentido:

```text
[OK] Created backend
[SKIP] frontend already exists
[WARN] dirty worktree
[FAIL] api: branch not found
```

### 5. Confirmacoes Com Contexto

Substituir confirmacoes genericas por textos que indiquem claramente a acao.

Exemplos:

```text
Create workspace "task-123" with 3 projects? [y/N]:
Add 2 projects to workspace "task-123"? [y/N]:
Remove project "backend" from workspace "task-123"? [y/N]:
Remove workspace "task-123" at /path/task-123? [y/N]:
Delete remaining non-worktree content in "task-123"? [y/N]:
```

Para remocao de workspace, avaliar posteriormente uma confirmacao por digitacao do nome. Nao incluir nesta etapa sem nova decisao.

### 6. Estados Vazios

Trocar erros secos por mensagens acionaveis quando nao houver itens.

Exemplos:

```text
No workspaces found.
Create one with: codegrove create <name>
```

```text
No Git projects found.
Check projectSearchRoots in ~/.config/codegrove/config.yaml
```

```text
No projects available to add.
All discovered projects may already exist in this workspace.
```

### 7. Cancelamento Consistente

Criar comportamento consistente para cancelamento.

Comportamento desejado:

- `ESC` no `fzf` cancela sem erro confuso.
- `q` no builtin cancela.
- input vazio em selecoes builtin cancela quando nao houver default.
- confirmacao negada imprime `Cancelled.`.
- cancelamento interno deve ser distinguivel de erro real.

Possivel implementacao:

- Criar `interactive.ErrCancelled`.
- Ajustar `runMenu`, seletores e fluxos que chamam `Select`/`MultiSelect`.

### 8. Inputs Mais Claros

Melhorar principalmente `codegrove create` quando o nome do workspace e digitado interativamente.

Comportamento desejado:

```text
Workspace name: Task 123/new feature
Workspace will be created as: task-123-new-feature
Continue? [Y/n]:
```

Tambem considerar repetir prompt quando o nome ficar vazio apos sanitizacao.

### 9. Labels Dos Seletores

Melhorar labels usados nos seletores para ficarem alinhados e mais escaneaveis.

Workspaces:

```text
task-123          /Users/.../task-123
feature-auth      /Users/.../feature-auth
```

Projetos:

```text
backend           /Users/.../backend
frontend          /Users/.../frontend
```

Remove project:

```text
backend           clean   /Users/.../backend
frontend          dirty   /Users/.../frontend
```

### 10. `--json` Limpo

Revisar comandos com `--json` para garantir que stdout contenha somente JSON.

Mensagens humanas devem ser omitidas ou enviadas para stderr quando necessario.

## Ordem Recomendada

1. Criar helpers de output.
2. Melhorar `list` e `info`.
3. Melhorar confirmacoes com contexto.
4. Melhorar estados vazios e cancelamento.
5. Melhorar labels dos seletores.
6. Padronizar planos e resultados.
7. Revisar pureza de `--json`.

## Validacao

Executado com sucesso:

```sh
go test ./...
go run ./cmd/codegrove list
go run ./cmd/codegrove list --path
go run ./cmd/codegrove list --json
go run ./cmd/codegrove info --help
go run ./cmd/codegrove create --help
go run ./cmd/codegrove add --help
go run ./cmd/codegrove remove --help
go run ./cmd/codegrove remove-project --help
```

Tambem executado:

```sh
gofmt -w internal/app/output.go internal/app/root.go internal/app/create.go internal/app/add.go internal/app/info.go internal/app/remove.go internal/app/remove_project.go internal/app/bootstrap.go internal/app/edit.go internal/interactive/interactive.go internal/interactive/interactive_test.go
git diff --check
```

Validado durante a execucao:

- `list` mostra tabela alinhada com total.
- `list --path` continua imprimindo somente paths.
- `list --json` imprime somente JSON em stdout.
- Helps principais continuam funcionando.

Validar manualmente:

- `list` esta mais legivel e preserva `--path`.
- `info` esta organizado por blocos.
- planos de create/add/remove sao faceis de revisar.
- confirmacoes indicam claramente o que sera feito.
- estados vazios orientam o proximo passo.
- cancelamento nao aparece como erro inesperado.
- seletores mostram labels alinhados.
- comandos com `--json` imprimem somente JSON em stdout.

## Criterios De Conclusao

- Saidas humanas principais seguem um padrao visual consistente.
- `list` e `info` ficam legiveis sem flags extras.
- Confirmacoes de acoes importantes incluem contexto.
- Estados vazios tem mensagens acionaveis.
- Cancelamentos sao consistentes.
- Labels de seletores sao mais escaneaveis.
- `--json` continua adequado para automacao.
- Testes automatizados passam.
