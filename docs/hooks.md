# Hooks

Hooks sao comandos externos executados em eventos do CodeGrove.

Eles existem para manter tmux, opencode, editores e scripts pessoais fora do core.

## Eventos

- `workspace.creating`
- `workspace.created`
- `workspace.opened`
- `workspace.removing`
- `workspace.removed`
- `project.adding`
- `project.added`
- `project.removing`
- `project.removed`
- `project.bootstrap`

## Ordem De Execucao

- `workspace.creating` roda no `codegrove create` depois da confirmacao do plano e antes de criar diretorios, worktrees ou metadata.
- `workspace.created` roda no `codegrove create` depois da criacao bem-sucedida do workspace.
- `project.adding` roda no `codegrove add` depois da confirmacao do plano e antes do `git worktree add`, somente para projetos que serao criados ou reutilizarao branch existente.
- `project.added` roda no `codegrove add` depois da criacao bem-sucedida de cada worktree.
- `workspace.removing` e `project.removing` rodam antes das remocoes correspondentes.
- `workspace.removed` e `project.removed` rodam somente apos remocoes bem-sucedidas.

Quando um hook falha e nao usa `continueOnError=true`, a acao correspondente e abortada antes da proxima etapa.

## Exemplo

```yaml
hooks:
  workspace.opened:
    - command: ~/.scripts/tmux/tmux-setup-env
      args:
        - --workspace
        - "{{ workspace.path }}"
```

## Variaveis De Template

- `{{ workspace.name }}`
- `{{ workspace.path }}`
- `{{ workspace.branch }}`
- `{{ workspace.baseBranch }}`
- `{{ project.name }}`
- `{{ project.path }}`
- `{{ project.source }}`
- `{{ project.baseBranch }}`
- `{{ project.workBranch }}`

## Variaveis De Ambiente

- `CODEGROVE_WORKSPACE_NAME`
- `CODEGROVE_WORKSPACE_PATH`
- `CODEGROVE_PROJECT_NAME`
- `CODEGROVE_PROJECT_PATH`
- `CODEGROVE_PROJECT_SOURCE`
- `CODEGROVE_BASE_BRANCH`
- `CODEGROVE_WORK_BRANCH`
