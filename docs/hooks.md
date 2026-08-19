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
