# Configuracao

A config global fica em:

```text
~/.config/codegrove/config.yaml
```

## Exemplo Inicial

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

## Metadata Por Workspace

Cada workspace usa:

```text
<workspace>/.workspace/config.json
```

Esse path preserva compatibilidade com os scripts atuais.

Quando possivel, a metadata registra a branch base comum do workspace em `baseBranch` e a branch base efetiva de cada projeto em `projects[].baseBranch`.

No fluxo interativo de `codegrove add`, `baseBranch` do workspace pode ser reutilizada como preferencia para novos projetos, ignorada em favor de auto-deteccao por projeto ou substituida por uma branch informada pelo operador.

## Interatividade

`interactive.selector` aceita:

- `fzf`: tenta usar `fzf` e cai para o selector built-in quando `fzf` nao estiver disponivel.
- `builtin`: usa sempre prompts numericos simples no terminal.

`interactive.enabled=false` desativa fluxos que precisam selecionar ou perguntar valores interativamente.

## Workspace Harness

`workspaceHarness` controla arquivos de apoio criados no root do workspace para agentes e harness.

### `agentsFile`

`workspaceHarness.agentsFile` controla a criacao de um `AGENTS.md` estatico no workspace.

Exemplo:

```yaml
workspaceHarness:
  agentsFile:
    enabled: true
    useCustom: true
    path: AGENTS.md
    overwrite: false
```

Campos:

- `enabled`: quando `true`, cria o arquivo durante `codegrove create`; quando `false`, nao cria.
- `useCustom`: quando `true`, tenta copiar `~/.config/codegrove/AGENTS.md`; se o arquivo nao existir, usa o template padrao embutido.
- `path`: caminho relativo dentro do workspace onde o arquivo sera criado. O default e `AGENTS.md`.
- `overwrite`: quando `false`, preserva arquivo existente; quando `true`, substitui pelo conteudo resolvido.

O template padrao aponta `.workspace/config.json` como fonte primaria para descobrir projetos, paths e branches do workspace.

Ele tambem define regras genericas para agentes:

- respostas diretas, objetivas e bem estruturadas
- validacao critica de premissas do operador quando elas forem importantes
- questionamento de pedidos ambiguos, inseguros ou contraditorios
- descoberta sob demanda de `AGENTS.md`, agents, skills, rules e configs de harness
- paths comuns de skills como `.opencode/skills/<name>/SKILL.md`, `.agents/skills/<name>/SKILL.md` e `.claude/skills/<name>/SKILL.md`

`path` precisa ser relativo ao workspace. Por seguranca, valores vazios, `.`, paths absolutos ou com segmentos `..` sao recusados.

O arquivo customizado e copiado como esta, sem variaveis ou interpolacao.

## Bootstrap E Copy Rules

`copyRules.from` sempre e resolvido a partir do projeto-base.

`copyRules.to` sempre e resolvido a partir do projeto no workspace.

Por seguranca, ambos devem ser paths relativos e nao podem ser vazios, `.`, absolutos ou conter segmentos `..`.

Exemplo valido:

```yaml
copyRules:
  - from: .env
    to: .env
    ifMissing: true
```
