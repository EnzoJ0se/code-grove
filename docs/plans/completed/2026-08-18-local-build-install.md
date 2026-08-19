# Plano De Build E Instalacao Local

Status: concluido
Criado em: 2026-08-18
Responsavel: operador

## Objetivo

Adicionar um processo simples de build local para o binario `codegrove`, com suporte a macOS e Linux, sem pipeline remoto, sem GoReleaser e sem instalacao global com `sudo`.

O fluxo deve permitir:

- Gerar o binario para a plataforma atual.
- Gerar binarios locais para macOS e Linux.
- Instalar o binario da plataforma atual em um diretorio de usuario no `PATH`.
- Remover a instalacao local de forma segura.

## Escopo

Implementar:

- `make test`
- `make build`
- `make build-all`
- `make install`
- `make uninstall`
- `make clean`

Atualizar:

- `.gitignore`
- `README.md`
- `docs/commands.md` ou outra doc existente mais adequada
- `AGENTS.md`

## Decisoes

- Usar `Makefile` simples na raiz do projeto.
- Usar `CGO_ENABLED=0` para builds portaveis.
- `make build` deve gerar `dist/codegrove` para a plataforma atual.
- `make build-all` deve gerar binarios para:
  - `darwin/arm64`
  - `darwin/amd64`
  - `linux/arm64`
  - `linux/amd64`
- `make install` deve instalar somente o build da plataforma atual em `~/.local/bin/codegrove`.
- `make install` nao deve usar `sudo`.
- `make install` nao deve editar automaticamente arquivos como `~/.zshrc`, `~/.bashrc`, `~/.profile` ou equivalentes.
- `make uninstall` deve remover somente `~/.local/bin/codegrove`.
- `dist/` deve ficar fora do Git via `.gitignore`.

## Nao Objetivos

- Nao criar GitHub Actions.
- Nao usar GoReleaser.
- Nao gerar checksums.
- Nao gerar arquivos `.tar.gz`.
- Nao criar formula Homebrew.
- Nao instalar em `/usr/local/bin`.
- Nao editar configuracao de shell automaticamente.
- Nao baixar dependencias externas para release.

## Riscos E Mitigacoes

- Sobrescrever binario existente em `~/.local/bin/codegrove`.
- Mitigacao: documentar claramente o destino e limitar a copia a esse arquivo.

- Executar binario antigo por precedencia incorreta no `PATH`.
- Mitigacao: documentar validacao com `which codegrove` e `codegrove --help`.

- Remocao acidental de arquivos fora do projeto ou da instalacao local.
- Mitigacao: `make clean` remove somente `dist/`; `make uninstall` remove somente `~/.local/bin/codegrove`.

- Instalar em local global do sistema.
- Mitigacao: nao usar `sudo` e nao escrever fora de `~/.local/bin`.

## Implementacao

### 1. Criar `Makefile`

Adicionar targets:

- `test`: executa `go test ./...`.
- `build`: cria `dist/` e executa `go build -o dist/codegrove ./cmd/codegrove` com `CGO_ENABLED=0`.
- `build-all`: cria os quatro binarios multiplataforma em `dist/`.
- `install`: depende de `build`, cria `~/.local/bin` e copia `dist/codegrove` para `~/.local/bin/codegrove`.
- `uninstall`: remove somente `~/.local/bin/codegrove`.
- `clean`: remove somente `dist/`.

Nomes esperados dos artefatos multiplataforma:

```text
dist/codegrove-darwin-arm64
dist/codegrove-darwin-amd64
dist/codegrove-linux-arm64
dist/codegrove-linux-amd64
```

### 2. Atualizar `.gitignore`

Adicionar:

```gitignore
dist/
```

### 3. Atualizar Documentacao

No `README.md`, documentar:

- `make test`
- `make build`
- `make build-all`
- `make install`
- `make uninstall`
- necessidade de `~/.local/bin` estar no `PATH`
- validacao com `which codegrove` e `codegrove --help`

Em `AGENTS.md`, adicionar comandos úteis:

- `make test`
- `make build`
- `make build-all`
- `make install`

Se fizer sentido, atualizar `docs/commands.md` com uma secao curta de instalacao local ou referenciar o `README.md`.

### 4. Validar

Executar:

```sh
make test
make build
make build-all
go run ./cmd/codegrove --help
```

Conferir que existem:

```text
dist/codegrove
dist/codegrove-darwin-arm64
dist/codegrove-darwin-amd64
dist/codegrove-linux-arm64
dist/codegrove-linux-amd64
```

Validacao opcional de instalacao local:

```sh
make install
which codegrove
codegrove --help
make uninstall
```

## Criterios De Conclusao

- `Makefile` existe com targets locais simples.
- `dist/` esta ignorado pelo Git.
- Builds macOS/Linux sao gerados localmente por `make build-all`.
- Instalacao local usa somente `~/.local/bin/codegrove`.
- Documentacao explica como usar e validar a instalacao local.
- `make test`, `make build` e `make build-all` passam.

## Resultado

Concluido nesta execucao:

- `Makefile` criado com `test`, `build`, `build-all`, `install`, `uninstall` e `clean`.
- `.gitignore` atualizado para ignorar `dist/`.
- `README.md`, `docs/commands.md` e `AGENTS.md` atualizados com o processo local.
- `make test`, `make build`, `make build-all` e `go run ./cmd/codegrove --help` executados com sucesso.
- Artefatos validados em `dist/` para plataforma atual, macOS e Linux.
