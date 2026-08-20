# Comandos

## `codegrove`

Sem argumentos, abre o menu interativo.

O menu inclui a opcao `Pull base projects`, que reutiliza o fluxo de `codegrove pull-bases` sem exigir workspace selecionado.

O selector padrao e `fzf`. Quando `fzf` nao esta disponivel, o menu usa o fallback built-in numerado. Tambem e possivel forcar esse fallback com `interactive.selector: builtin`.

Quando um comando recebe `[workspace]`, o valor precisa resolver para um filho direto de `workspacesRoot`. Paths absolutos sao aceitos apenas quando apontam para um workspace direto dentro desse root. Workspaces symlink sao recusados.

## `codegrove init`

Cria ou imprime a config global.

Exemplos:

```sh
codegrove init
codegrove init --print
```

## `codegrove config path`

Imprime o caminho de `~/.config/codegrove/config.yaml`.

## `codegrove config show`

Imprime a config carregada com defaults aplicados.

## `codegrove list`

Lista workspaces em `workspacesRoot`.

Alias planejado: `ls`.

## `codegrove discover`

Lista repositorios Git encontrados em `projectSearchRoots`.

## `codegrove pull-bases`

Atualiza projetos-base selecionados com `git pull --ff-only --prune`.

Exemplos:

```sh
codegrove pull-bases
codegrove pull-bases --project backend
codegrove pull-bases --project backend --project frontend --yes
codegrove pull-bases --project backend --json --yes
```

Flags principais:

- `--project <name>`: atualiza projeto por nome sem selecao interativa. Pode repetir.
- `--yes`: pula confirmacao.
- `--json`: imprime resultado em JSON. Deve ser usado com `--project` para evitar selecao interativa.

Comportamento:

- Descobre projetos nos search roots configurados.
- Usa o selector configurado para selecao quando `--project` nao e informado.
- Recusa selecao interativa quando `--json` e usado sem `--project`.
- Quando `interactive.enabled=false`, exige `--project` e `--yes` para evitar prompts.
- Atua no diretorio do projeto-base descoberto, nao em workspaces existentes.
- Nao escolhe branch e nao troca branch; atualiza apenas a branch atualmente checked out no projeto-base.
- Antes do pull, valida que o path e um Git worktree e que `git status --porcelain` esta limpo.
- Projetos sujos sao pulados com status `skipped`.
- Executa somente `git pull --ff-only --prune`.
- Nao executa merge, rebase, stash, autostash ou force update.
- Continua processando os demais projetos quando um pull falha, mas retorna erro ao final se houver failures.
- Monta e exibe um plano antes de executar.

## `codegrove create [name]`

Cria um workspace e adiciona projetos selecionados como Git worktrees.

Exemplos:

```sh
codegrove create
codegrove create task_123
codegrove create task_123 --base main
codegrove create task_123 --project backend --project frontend
```

Flags principais:

- `--base <branch>`: usa a mesma branch base para os projetos selecionados.
- `--project <name>`: adiciona projeto por nome sem selecao interativa. Pode repetir.
- `--yes`: pula confirmacao.
- `--no-bootstrap`: desativa bootstrap nesta execucao.
- `--open`: executa hooks `workspace.opened` apos criar.
- `--json`: imprime o resultado em JSON.

Comportamento:

- Sanitiza o nome do workspace para uso seguro como path e branch.
- Rejeita nomes invalidos como `.`, `..` ou paths vazios apos sanitizacao.
- Substitui `/` por `-` para preservar workspace como filho direto de `workspacesRoot`.
- Descobre projetos nos search roots configurados.
- Usa o selector configurado para selecao quando `--project` nao e informado.
- Quando `--base` e informado, usa essa branch base para os projetos selecionados.
- Quando `--base` nao e informado no fluxo interativo, pergunta se deve detectar a branch base por projeto ou usar uma branch unica informada pelo operador.
- Em modo nao interativo, sem `--base`, resolve branch base conforme `git.baseBranchPriority`.
- Monta e exibe um execution plan antes de executar.
- Executa hooks `workspace.creating` apos confirmacao e antes de criar worktrees ou metadata.
- Cria worktrees com `git worktree add`.
- Escreve metadata em `.workspace/config.json` sem sobrescrever metadata existente.
- Cria `AGENTS.md` estatico no workspace quando `workspaceHarness.agentsFile.enabled=true`, respeitando `overwrite`, com instrucoes genericas para agentes e descoberta de skills/harness.
- Executa hooks `workspace.created`.
- Executa bootstrap dos projetos criados quando `bootstrap.onCreate=true`, exceto quando `--no-bootstrap` e informado.

## `codegrove open [workspace]`

Resolve um workspace e executa o hook `workspace.opened`.

Se nao houver hook, imprime o path.

## `codegrove add [workspace]`

Adiciona projetos a um workspace existente.

Exemplos:

```sh
codegrove add
codegrove add task_123
codegrove add task_123 --project backend
codegrove add task_123 --project backend --base main --no-bootstrap
```

Flags principais:

- `--base <branch>`: usa a mesma branch base para os projetos selecionados.
- `--project <name>`: adiciona projeto por nome sem selecao interativa. Pode repetir.
- `--yes`: pula confirmacao.
- `--no-bootstrap`: desativa bootstrap nesta execucao.
- `--json`: imprime o resultado em JSON.

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Recusa workspace fora de `workspacesRoot` ou workspace symlink.
- Le `.workspace/config.json` quando existir.
- Usa `workBranch` da metadata como branch de trabalho preferencial.
- Quando `--base` e informado, usa essa branch base para os projetos selecionados.
- Quando `--base` nao e informado no fluxo interativo, pergunta se deve usar `baseBranch` da metadata, detectar a branch base por projeto ou usar uma branch unica informada pelo operador.
- Em modo nao interativo, sem `--base`, usa `baseBranch` da metadata como branch base preferencial e cai para deteccao conforme `git.baseBranchPriority` quando necessario.
- Descobre projetos nos search roots configurados.
- Ignora projetos que ja existem no workspace durante selecao interativa.
- Monta e exibe um add plan antes de executar.
- Executa hooks `project.adding` apos confirmacao e antes de criar worktrees, apenas para itens que serao executados.
- Cria worktrees com `git worktree add`.
- Atualiza `.workspace/config.json` com os projetos adicionados.
- Executa hooks `project.added` para projetos criados.
- Executa bootstrap dos projetos adicionados quando `bootstrap.onAdd=true`, exceto quando `--no-bootstrap` e informado.

## `codegrove edit [workspace]`

Abre um submenu interativo para editar um workspace.

Exemplos:

```sh
codegrove edit
codegrove edit task_123
codegrove edit task_123 --no-bootstrap
```

Flags principais:

- `--yes`: pula confirmacao nas acoes suportadas.
- `--no-bootstrap`: desativa bootstrap nas acoes suportadas.

Submenu atual:

```text
Add projects
Remove projects
Bootstrap projects
Show info
Back
```

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Recusa workspace fora de `workspacesRoot` ou workspace symlink.
- A opcao `Add projects` reutiliza o fluxo de `codegrove add`.
- A opcao `Add projects` tambem reutiliza a escolha interativa de branch base do fluxo de add.
- A opcao `Remove projects` reutiliza o fluxo de `codegrove remove-project`.
- A opcao `Bootstrap projects` reutiliza o fluxo de `codegrove bootstrap`.
- A opcao `Show info` reutiliza o fluxo de `codegrove info`.

## `codegrove bootstrap [workspace]`

Executa bootstrap dos projetos dentro de um workspace.

Exemplos:

```sh
codegrove bootstrap
codegrove bootstrap task_123
codegrove bootstrap task_123 --only backend --only frontend
codegrove bootstrap task_123 --dry-run
```

Flags principais:

- `--only <project>`: executa bootstrap apenas no projeto informado. Pode repetir.
- `--dry-run`: imprime acoes planejadas sem copiar arquivos ou executar comandos.
- `--json`: imprime resultado em JSON.

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Encontra projetos Git filhos diretos do workspace.
- Resolve o projeto-base usando `git rev-parse --path-format=absolute --git-common-dir`.
- Aplica `copyRules` da config global, sem sobrescrever destinos existentes.
- Recusa `copyRules` com paths absolutos, vazios, `.` ou segmentos `..`.
- Recusa copiar symlinks.
- Executa `bootstrapCommands` quando as condicoes `when.files` e `when.missingFiles` forem atendidas.
- Executa comandos no diretorio do projeto do workspace.
- Continua processando projetos e comandos apos falhas, mas retorna erro ao final se houver failures.
- Executa hooks `project.bootstrap` apos bootstrap real de cada projeto.

## `codegrove remove-project [workspace]`

Remove projetos selecionados de um workspace.

Exemplos:

```sh
codegrove remove-project
codegrove remove-project task_123
codegrove remove-project task_123 --project backend
codegrove remove-project task_123 --project backend --yes
```

Flags principais:

- `--project <name>`: remove por nome de projeto sem selecao interativa. Pode repetir.
- `--yes`: pula confirmacao somente depois das checagens de seguranca passarem.
- `--json`: imprime resultado em JSON.

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Recusa workspace fora de `workspacesRoot` ou workspace symlink.
- Seleciona worktrees Git vinculados quando `--project` nao e informado.
- Bloqueia remocao quando um projeto selecionado esta sujo e `safety.blockRemoveWithDirtyProjects=true`.
- Recusa remover clones Git normais ou conteudo que nao seja linked worktree.
- Executa hooks `project.removing` antes da remocao.
- Remove worktrees com `git worktree remove`.
- Atualiza `.workspace/config.json` removendo os projetos apagados.
- Executa hooks `project.removed` apos remocoes bem-sucedidas.

## `codegrove remove [workspace]`

Remove um workspace inteiro com seguranca.

Exemplos:

```sh
codegrove remove
codegrove remove task_123
codegrove rm task_123
codegrove remove task_123 --yes
```

Flags principais:

- `--yes`: pula a confirmacao principal somente depois das checagens de seguranca passarem.
- `--json`: imprime resultado em JSON.

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Recusa workspace fora de `workspacesRoot` ou workspace symlink.
- Encontra projetos Git filhos diretos do workspace.
- Bloqueia linked worktrees sujos quando `safety.blockRemoveWithDirtyProjects=true`.
- Trata clones Git normais e conteudo nao-Git como conteudo restante.
- Executa hook `workspace.removing` antes da remocao.
- Remove linked worktrees com `git worktree remove`.
- Remove metadata `.workspace`.
- Se sobrar conteudo nao-worktree, exige confirmacao separada quando `safety.confirmLeftoverDeletion=true`.
- Executa hook `workspace.removed` somente quando o diretorio do workspace for removido.

## `codegrove info [workspace]`

Mostra metadata do workspace e status dos projetos filhos diretos.

Exemplos:

```sh
codegrove info
codegrove info task_123
codegrove info task_123 --json
```

Flags principais:

- `--json`: imprime resultado em JSON.

Comportamento:

- Resolve o workspace informado ou seleciona um workspace interativamente.
- Le `.workspace/config.json` quando existir.
- Lista projetos Git filhos diretos, indicando se sao linked worktrees e se estao sujos.
- Lista conteudo restante que nao e linked worktree.

## `codegrove hook run <event> [workspace]`

Executa hooks configurados manualmente.

Exemplos:

```sh
codegrove hook run workspace.opened task_123
codegrove hook run project.bootstrap task_123 --project backend --dry-run
```

Flags principais:

- `--project <name>`: fornece contexto de projeto para hooks de projeto.
- `--dry-run`: imprime comandos renderizados sem executar.

## Comandos Planejados

- `codegrove remove-project` com suporte explicito a `--force`, se aprovado futuramente.

## Build E Instalacao Local

O processo local usa `make` e nao precisa de `sudo`.

Comandos principais:

- `make tools`: instala `goimports`, `golangci-lint` e `govulncheck` via `go install`, sem Homebrew.
- `make fmt`: aplica `gofmt` e `goimports` em `cmd` e `internal`.
- `make fmt-check`: valida formatacao/imports sem modificar arquivos.
- `make test`: executa `go test ./...`.
- `make vet`: executa `go vet ./...`.
- `make lint`: executa `golangci-lint run ./...`.
- `make lint-fix`: executa `golangci-lint run --fix ./...`.
- `make vuln`: executa `govulncheck ./...`.
- `make check`: executa `fmt-check`, `test`, `vet` e `lint`.
- `make build`: gera `dist/codegrove` para a plataforma atual.
- `make build-all`: gera binarios para macOS e Linux em `dist/`.
- `make install`: instala `~/.local/bin/codegrove` e cria o alias `~/.local/bin/cg`.
- `make uninstall`: remove `~/.local/bin/codegrove` e remove `~/.local/bin/cg` quando o alias aponta para o binario instalado.
- `make clean`: remove somente `dist/`.

Os binarios instalados por `make tools` ficam no diretorio configurado pelo Go, normalmente `$(go env GOPATH)/bin`. Esse diretorio precisa estar no `PATH` para executar os targets `fmt`, `lint`, `lint-fix` e `vuln` sem informar caminhos customizados.

Para usar `codegrove` ou `cg` em qualquer terminal, `~/.local/bin` precisa estar no `PATH`.

O alias `cg` e um symlink local para `codegrove`. A instalacao nao sobrescreve um arquivo `cg` existente que nao pertenca ao CodeGrove.
