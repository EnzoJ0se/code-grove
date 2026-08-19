# Comandos

## `codegrove`

Sem argumentos, abre o menu interativo.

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
- Substitui `/` por `-` para preservar workspace como filho direto de `workspacesRoot`.
- Descobre projetos nos search roots configurados.
- Usa `fzf` para selecao quando `--project` nao e informado.
- Resolve branch base conforme `git.baseBranchPriority`.
- Monta e exibe um execution plan antes de executar.
- Cria worktrees com `git worktree add`.
- Escreve metadata em `.workspace/config.json` sem sobrescrever metadata existente.
- Executa hooks `workspace.created`.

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
- Le `.workspace/config.json` quando existir.
- Usa `workBranch` da metadata como branch de trabalho preferencial.
- Usa `baseBranch` da metadata como branch base preferencial, exceto quando `--base` e informado.
- Descobre projetos nos search roots configurados.
- Ignora projetos que ja existem no workspace durante selecao interativa.
- Monta e exibe um add plan antes de executar.
- Cria worktrees com `git worktree add`.
- Atualiza `.workspace/config.json` com os projetos adicionados.
- Executa hooks `project.added` para projetos criados.
- Enquanto `codegrove bootstrap` nao estiver implementado, bloqueia quando `bootstrap.onAdd=true`, a menos que `--no-bootstrap` seja informado.

## Comandos Planejados

- `codegrove edit [workspace]`
- `codegrove remove-project [workspace]`
- `codegrove bootstrap [workspace]`
- `codegrove remove [workspace]`
- `codegrove info [workspace]`
- `codegrove hook run <event> [workspace]`
