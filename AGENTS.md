# AGENTS

## Projeto

CodeGrove e uma CLI em Go para gerenciar Git worktrees e workspaces de desenvolvimento.

O produto principal e o binario `codegrove`. O codigo interno nao deve ser tratado como SDK publico neste momento.

## Comandos

- `go test ./...`: executa a suite de testes.
- `make tools`: instala goimports, golangci-lint e govulncheck via `go install`.
- `make fmt`: aplica `gofmt` e `goimports`.
- `make fmt-check`: valida formatacao/imports sem modificar arquivos.
- `make test`: executa a suite de testes via Makefile.
- `make vet`: executa `go vet ./...`.
- `make lint`: executa `golangci-lint run ./...`.
- `make lint-fix`: executa `golangci-lint run --fix ./...`.
- `make vuln`: executa `govulncheck ./...`.
- `make check`: executa `fmt-check`, `test`, `vet` e `lint`.
- `make build`: gera `dist/codegrove` para a plataforma atual.
- `make build-all`: gera binarios locais para macOS e Linux.
- `make install`: instala `codegrove` em `~/.local/bin/codegrove` sem `sudo`.
- `go run ./cmd/codegrove --help`: valida o entrypoint da CLI.
- `go run ./cmd/codegrove init --print`: imprime a config padrao.
- `go run ./cmd/codegrove config show`: valida carregamento de config.
- `go run ./cmd/codegrove list`: lista workspaces configurados.
- `go run ./cmd/codegrove discover`: lista projetos Git descobertos.
- `go run ./cmd/codegrove create --help`: valida comando de criacao.
- `go run ./cmd/codegrove add --help`: valida comando de add.
- `go run ./cmd/codegrove edit --help`: valida comando de edit.
- `go run ./cmd/codegrove bootstrap --help`: valida comando de bootstrap.

## Arquitetura

- `cmd/codegrove`: entrypoint do binario.
- `internal/app`: composicao da aplicacao e comandos Cobra.
- `internal/config`: config global, defaults e path expansion.
- `internal/discovery`: descoberta de repositorios Git.
- `internal/hooks`: hooks configuraveis e template rendering.
- `internal/interactive`: selecao/input/confirmacao interativos.
- `internal/metadata`: leitura e escrita de `.workspace/config.json`.
- `internal/run`: execucao de comandos externos.
- `internal/safety`: validacoes para acoes destrutivas.
- `internal/workspace`: operacoes de workspace.

## Areas Criticas De Seguranca

- Nunca enfraquecer dirty worktree checks.
- Nunca apagar paths fora de `workspacesRoot`.
- Nunca confiar em symlinks sem validacao explicita.
- Nunca adicionar remocao forcada como comportamento padrao.
- Preservar confirmacao antes de acoes destrutivas.
- Preservar segunda confirmacao para conteudo restante que nao seja worktree.

## Configuracao

A config global fica em `~/.config/codegrove/config.yaml`.

A metadata por workspace fica em `<workspace>/.workspace/config.json` para manter compatibilidade com scripts existentes.

## Hooks

Integracoes como tmux, opencode, editor e scripts pessoais devem ser feitas por hooks. O core nao deve conter comportamento hardcoded para essas ferramentas.

## Testes

- Use diretorios temporarios para testes com workspace e Git.
- Nao toque em `~/Development/workspaces` real durante testes.
- Prefira fake runners para comandos externos.
- Cubra path expansion, metadata, hook rendering e safety helpers.

## Documentacao

Documentacoes do projeto e harness de agentes devem estar em portugues.

Codigo, nomes de comandos, pacotes, structs, campos de config e eventos devem permanecer em ingles.

## Estilo De Codigo

- Prefira mudancas pequenas e testaveis.
- Mantenha regra de negocio fora dos arquivos de comando Cobra quando possivel.
- Use `internal/` para implementacao privada.
- Passe argumentos de comandos externos como lista, evitando interpolacao de shell.
- Pergunte ao operador, individualmente, qualquer ambiguidade que altere comportamento de produto.
