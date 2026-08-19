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
make test
make build
make build-all
go run ./cmd/codegrove --help
```

## Build Local

Para gerar o binario da plataforma atual:

```sh
make build
```

O binario fica em:

```text
dist/codegrove
```

Para gerar binarios locais para macOS e Linux:

```sh
make build-all
```

Artefatos gerados:

```text
dist/codegrove-darwin-arm64
dist/codegrove-darwin-amd64
dist/codegrove-linux-arm64
dist/codegrove-linux-amd64
```

## Instalacao Local

Para instalar no usuario atual, sem `sudo`:

```sh
make install
```

Isso copia `dist/codegrove` para:

```text
~/.local/bin/codegrove
```

Garanta que `~/.local/bin` esteja no `PATH`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Validacao:

```sh
which codegrove
codegrove --help
```

Para remover a instalacao local:

```sh
make uninstall
```

Para remover artefatos de build:

```sh
make clean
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
