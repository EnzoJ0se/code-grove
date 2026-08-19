# CodeGrove

CLI em Go para gerenciar Git worktrees e workspaces de desenvolvimento.

## Status

Projeto em setup inicial.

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
- `codegrove hook run`

Comandos planejados e ja expostos como skeleton:

- `codegrove remove-project`
- `codegrove remove`
- `codegrove info`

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
