# Plano De Lint E Formatacao Go

Status: concluido
Criado em: 2026-08-19
Concluido em: 2026-08-19
Responsavel: operador

## Objetivo

Adicionar um fluxo local de formatacao, lint, vet e checagem de vulnerabilidades para o CodeGrove, sem depender de Homebrew.

Ferramentas adicionadas:

- `gofmt`, ja incluido no toolchain Go.
- `goimports`, instalado via `go install`.
- `golangci-lint`, instalado via `go install`.
- `govulncheck`, instalado via `go install`.

## Resultado

- Criado `.golangci.yml` com conjunto conservador de linters.
- Adicionado `make tools` para instalar ferramentas sem Homebrew.
- Adicionados targets `fmt`, `fmt-check`, `vet`, `lint`, `lint-fix`, `vuln` e `check`.
- `make check` executa validacoes sem modificar arquivos: `fmt-check`, `test`, `vet` e `lint`.
- `make fmt` aplica `gofmt` e `goimports` em `cmd` e `internal`.
- Documentacao em portugues atualizada em `AGENTS.md` e `docs/commands.md`.

## Implementacao

- O `Makefile` passou a resolver o diretorio de binarios do Go por `GOBIN` ou `GOPATH/bin`.
- `goimports`, `golangci-lint` e `govulncheck` sao chamados pelos paths instalados via `go install`.
- A configuracao do `golangci-lint` usa formato compativel com a versao v1 instalada por `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`.
- O lint inicial apontou erros `errcheck` em writes de prompts interativos e fechamento de arquivos.
- Foram corrigidos retornos ignorados de `fmt.Fprint*`, `stdin.Close` e `out.Close`.
- `copyFile` passou a retornar erro de fechamento do arquivo de destino apos `io.Copy`.

## Validacao

Executado com sucesso:

```sh
make tools
make fmt
make test
make vet
make lint
make check
make vuln
```

Resultado de vulnerabilidades:

```text
No vulnerabilities found.
```

## Criterios De Conclusao

- Ferramentas podem ser instaladas sem Homebrew via `make tools`.
- `make fmt` aplica `gofmt` e `goimports`.
- `make lint` executa `golangci-lint` com configuracao conservadora.
- `make vet` executa `go vet ./...`.
- `make vuln` executa `govulncheck ./...`.
- `make check` executa validacoes sem modificar arquivos.
- Documentacao em portugues atualizada.
- Validacao passa.
