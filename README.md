# CodeGrove

CodeGrove e uma CLI em Go para criar e gerenciar workspaces de desenvolvimento baseados em Git worktrees.

Ele ajuda a agrupar multiplos projetos relacionados em um workspace isolado, usando uma branch de trabalho compartilhada, bootstrap configuravel e hooks para integrar ferramentas externas como editores, tmux, agentes e scripts pessoais.

> Aviso: este projeto foi desenvolvido com auxilio de ferramentas de inteligencia artificial. O codigo, decisoes tecnicas e validacoes devem ser revisados criticamente antes de uso em ambientes sensiveis ou produtivos.

## Status

MVP funcional em evolucao.

A CLI ja permite:

- criar workspaces com multiplos projetos Git
- listar e descobrir workspaces/projetos
- adicionar projetos a um workspace existente
- editar workspaces por menu interativo
- executar bootstrap por projeto
- abrir workspaces via hooks
- remover projetos ou workspaces com validacoes de seguranca
- criar arquivos auxiliares para agentes, como `AGENTS.md`

## Requisitos

Para uso local:

- Go
- Git
- Make
- `fzf`, opcional, para uma experiencia interativa melhor

Para desenvolvimento:

- `goimports`
- `golangci-lint`
- `govulncheck`

As ferramentas de desenvolvimento podem ser instaladas com:

```sh
make tools
```

## Instalacao

Clone o repositorio e gere o binario:

```sh
git clone <url-do-repositorio>
cd code-grove
make build
```

Instale no usuario atual, sem `sudo`:

```sh
make install
```

Isso instala:

```text
~/.local/bin/codegrove
```

E cria o alias curto:

```text
~/.local/bin/cg
```

Garanta que `~/.local/bin` esteja no `PATH`:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Valide a instalacao:

```sh
codegrove --help
cg --help
```

Para remover a instalacao local:

```sh
make uninstall
```

Para remover artefatos de build:

```sh
make clean
```

## Guia Rapido

Crie ou visualize a configuracao inicial:

```sh
codegrove init
codegrove config show
```

Liste workspaces existentes:

```sh
codegrove list
```

Descubra projetos Git configurados nos search roots:

```sh
codegrove discover
```

Crie um workspace interativamente:

```sh
codegrove create task-123
```

Crie um workspace ja selecionando projetos por nome:

```sh
codegrove create task-123 --project backend --project frontend
```

Abra um workspace:

```sh
codegrove open task-123
```

Adicione projetos a um workspace existente:

```sh
codegrove add task-123 --project api
```

Veja informacoes do workspace:

```sh
codegrove info task-123
```

Execute bootstrap:

```sh
codegrove bootstrap task-123
```

Remova um projeto do workspace:

```sh
codegrove remove-project task-123 --project api
```

Remova o workspace inteiro:

```sh
codegrove remove task-123
```

Tambem e possivel abrir o menu interativo executando:

```sh
codegrove
```

Ou:

```sh
codegrove menu
```

## Conceitos Principais

| Conceito | Descricao |
| --- | --- |
| Workspace | Diretorio criado dentro de `workspacesRoot` para agrupar projetos relacionados. |
| Projeto base | Repositorio Git original descoberto em `projectSearchRoots`. |
| Worktree | Copia de trabalho Git vinculada ao projeto base, criada dentro do workspace. |
| Branch base | Branch usada como origem para criar ou reutilizar a branch de trabalho. |
| Branch de trabalho | Branch usada nos projetos dentro do workspace. Por padrao, segue o nome do workspace. |
| Metadata | Arquivo `.workspace/config.json` dentro do workspace com projetos, paths e branches. |
| Bootstrap | Copia de arquivos e execucao de comandos apos criar/adicionar projetos. |
| Hooks | Comandos externos executados em eventos do CodeGrove. |

## Configuracao

A configuracao global fica em:

```text
~/.config/codegrove/config.yaml
```

Para imprimir a configuracao padrao:

```sh
codegrove init --print
```

Exemplo resumido:

```yaml
workspacesRoot: ~/Development/workspaces

projectSearchRoots:
  - ~/Development/projects
  - ~/Work/Development

projectSearchDepth: 4

git:
  remoteName: origin
  baseBranchPriority:
    - main
    - master
  reuseExistingBranch: true
  createBranchIfMissing: true
  branchNameTemplate: "{{ workspace.name }}"

interactive:
  enabled: true
  selector: fzf

bootstrap:
  onCreate: false
  onAdd: true

workspaceHarness:
  agentsFile:
    enabled: true
    useCustom: true
    path: AGENTS.md
    overwrite: false

hooks: {}

safety:
  requireConfirmation: true
  blockRemoveWithDirtyProjects: true
  allowForceRemove: false
  onlyRemoveDirectChildren: true
  confirmLeftoverDeletion: true
```

## Parametros De Configuracao

| Campo | Descricao |
| --- | --- |
| `workspacesRoot` | Diretorio onde os workspaces serao criados. |
| `projectSearchRoots` | Diretorios onde o CodeGrove procura repositorios Git. |
| `projectSearchDepth` | Profundidade maxima de busca por projetos Git. |
| `git.remoteName` | Nome do remote usado para operacoes Git. |
| `git.baseBranchPriority` | Ordem de preferencia para detectar branch base. |
| `git.reuseExistingBranch` | Permite reutilizar branch de trabalho existente. |
| `git.createBranchIfMissing` | Permite criar branch de trabalho quando ela nao existir. |
| `git.branchNameTemplate` | Template usado para gerar o nome da branch de trabalho. |
| `interactive.enabled` | Habilita ou desabilita fluxos interativos. |
| `interactive.selector` | Define o seletor interativo: `fzf` ou `builtin`. |
| `bootstrap.onCreate` | Executa bootstrap apos criar workspace. |
| `bootstrap.onAdd` | Executa bootstrap apos adicionar projetos. |
| `workspaceHarness.agentsFile.enabled` | Cria `AGENTS.md` no root do workspace. |
| `workspaceHarness.agentsFile.useCustom` | Tenta copiar `~/.config/codegrove/AGENTS.md` antes de usar o template padrao. |
| `workspaceHarness.agentsFile.path` | Caminho relativo do arquivo de agentes dentro do workspace. |
| `workspaceHarness.agentsFile.overwrite` | Controla se arquivos existentes podem ser sobrescritos. |
| `hooks` | Mapa de eventos para comandos externos. |
| `safety.requireConfirmation` | Exige confirmacao antes de acoes destrutivas. |
| `safety.blockRemoveWithDirtyProjects` | Bloqueia remocao quando ha worktrees sujos. |
| `safety.onlyRemoveDirectChildren` | Restringe remocao a filhos diretos de `workspacesRoot`. |
| `safety.confirmLeftoverDeletion` | Exige confirmacao extra para apagar conteudo que nao e worktree. |

Veja a referencia completa em `docs/configuration.md`.

## Comandos Principais

| Comando | Uso |
| --- | --- |
| `codegrove init` | Cria ou imprime a configuracao inicial. |
| `codegrove config show` | Mostra a configuracao carregada com defaults aplicados. |
| `codegrove list` | Lista workspaces configurados. |
| `codegrove discover` | Descobre projetos Git em `projectSearchRoots`. |
| `codegrove create` | Cria um workspace e adiciona projetos como worktrees. |
| `codegrove open` | Abre um workspace via hook ou imprime seu path. |
| `codegrove add` | Adiciona projetos a um workspace existente. |
| `codegrove edit` | Abre submenu interativo de edicao do workspace. |
| `codegrove bootstrap` | Executa bootstrap dos projetos do workspace. |
| `codegrove info` | Mostra metadata e status dos projetos do workspace. |
| `codegrove remove-project` | Remove projetos selecionados do workspace. |
| `codegrove remove` | Remove um workspace inteiro com validacoes de seguranca. |
| `codegrove hook run` | Executa hooks manualmente. |

Veja todos os comandos e flags em `docs/commands.md`.

## Interatividade

O seletor padrao e `fzf`.

Quando `fzf` esta instalado, o CodeGrove usa uma interface interativa com busca e selecao no terminal. Quando `fzf` nao esta disponivel, ele usa automaticamente o fallback builtin com prompts numerados.

Para forcar o fallback builtin:

```yaml
interactive:
  enabled: true
  selector: builtin
```

Para desabilitar fluxos interativos:

```yaml
interactive:
  enabled: false
```

Quando a interatividade esta desabilitada, comandos que precisam escolher workspace ou projeto exigem argumentos e flags explicitas.

## Bootstrap

O bootstrap permite copiar arquivos e executar comandos dentro dos projetos do workspace.

Exemplos de uso:

```sh
codegrove bootstrap task-123
codegrove bootstrap task-123 --only backend
codegrove bootstrap task-123 --dry-run
```

O bootstrap usa:

- `copyRules` para copiar arquivos do projeto base para o worktree
- `bootstrapCommands` para executar comandos condicionais
- hooks `project.bootstrap` apos o bootstrap real

Por seguranca:

- paths precisam ser relativos
- paths vazios, `.`, absolutos ou com `..` sao recusados
- symlinks nao sao copiados

Veja detalhes em `docs/configuration.md`.

## Hooks

Hooks sao comandos externos executados em eventos do CodeGrove.

Eles existem para manter integracoes com tmux, editores, agentes, scripts pessoais e outras ferramentas fora do core da aplicacao.

Exemplo:

```yaml
hooks:
  workspace.opened:
    - command: ~/.scripts/tmux/tmux-setup-env
      args:
        - --workspace
        - "{{ workspace.path }}"
```

Eventos disponiveis incluem:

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

Veja a documentacao completa em `docs/hooks.md`.

## Workspace Harness

Workspaces criados podem receber um `AGENTS.md` estatico no root.

Esse arquivo serve como ponto de entrada para agentes e harness, apontando `.workspace/config.json` como fonte primaria para descobrir os projetos presentes no workspace.

Configuracao:

```yaml
workspaceHarness:
  agentsFile:
    enabled: true
    useCustom: true
    path: AGENTS.md
    overwrite: false
```

Quando `useCustom=true`, o CodeGrove tenta copiar:

```text
~/.config/codegrove/AGENTS.md
```

Se esse arquivo nao existir, usa o template padrao embutido.

## Seguranca

O CodeGrove tem validacoes para reduzir risco em operacoes destrutivas.

Principais regras:

- workspaces precisam ser filhos diretos de `workspacesRoot`
- workspaces symlink sao recusados
- remocao bloqueia worktrees sujos por padrao
- clones Git normais nao sao removidos como linked worktrees
- conteudo restante que nao e worktree exige confirmacao separada
- paths de bootstrap nao podem escapar do projeto
- symlinks sao recusados em operacoes sensiveis
- integracoes externas devem ser feitas por hooks, nao por comportamento hardcoded no core

Mesmo assim, revise sempre o plano impresso antes de confirmar acoes destrutivas.

## Desenvolvimento

Comandos uteis:

```sh
make fmt
make fmt-check
make test
make vet
make lint
make check
make build
make build-all
```

Executar a CLI localmente sem instalar:

```sh
go run ./cmd/codegrove --help
go run ./cmd/codegrove init --print
go run ./cmd/codegrove config show
```

Instalar ferramentas de desenvolvimento:

```sh
make tools
```

Os binarios instalados por `make tools` ficam no diretorio configurado pelo Go, normalmente:

```text
$(go env GOPATH)/bin
```

Esse diretorio precisa estar no `PATH` para executar `goimports`, `golangci-lint` e `govulncheck`.

## Documentacao

Documentacao adicional:

| Documento | Conteudo |
| --- | --- |
| `docs/commands.md` | Referencia dos comandos e flags. |
| `docs/configuration.md` | Configuracao completa. |
| `docs/hooks.md` | Eventos, templates e execucao de hooks. |
| `docs/architecture.md` | Visao da arquitetura interna. |
| `docs/agents.md` | Regras para agentes trabalhando no repositorio. |

## Licenca

Veja `LICENSE`.
