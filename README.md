# CodeGrove

CLI em Go para gerenciar Git worktrees e workspaces de desenvolvimento.

## Status

MVP inicial funcional.

Comandos ja disponiveis:

- `codegrove init`
- `codegrove config path`
- `codegrove config show`
- `codegrove list`
- `codegrove discover`
- `codegrove create`
- `codegrove add`
- `codegrove edit`
- `codegrove bootstrap`
- `codegrove open`
- `codegrove remove-project`
- `codegrove remove`
- `codegrove info`
- `codegrove hook run`

## Desenvolvimento

```sh
go test ./...
go run ./cmd/codegrove --help
```

## Configuracao

A configuracao global fica em:

```text
~/.config/codegrove/config.yaml
```

Para imprimir a config padrao:

```sh
go run ./cmd/codegrove init --print
```

## Interatividade

O selector padrao e `fzf`. Se `fzf` nao estiver instalado, o CodeGrove usa automaticamente o fallback built-in numerado.

Para forcar o fallback sem tentar `fzf`:

```yaml
interactive:
  enabled: true
  selector: builtin
```

## Seguranca

Workspaces informados por argumento precisam resolver para filhos diretos de `workspacesRoot`; symlinks sao recusados. `copyRules` de bootstrap tambem sao confinadas ao projeto-base e ao projeto do workspace.
