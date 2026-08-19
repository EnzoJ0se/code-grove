# Plano De AGENTS.md Para Workspaces

Status: concluido
Criado em: 2026-08-19
Concluido em: 2026-08-19
Responsavel: operador

## Objetivo

Melhorar a compatibilidade dos workspaces criados pelo CodeGrove com agentes como Cursor, Codex CLI, OpenCode e ferramentas similares, adicionando um `AGENTS.md` estatico no root de cada workspace.

O arquivo deve funcionar como ponto de entrada generico para agentes e apontar `.workspace/config.json` como fonte primaria para descobrir os projetos presentes no workspace.

## Resultado

- Adicionada a configuracao `workspaceHarness.agentsFile` com defaults.
- Workspaces novos passam a receber `AGENTS.md` estatico quando o recurso esta habilitado.
- O CodeGrove tenta copiar `AGENTS.md` do diretorio da config global quando `useCustom=true`.
- Quando o arquivo customizado nao existe, o template padrao embutido e usado.
- `overwrite=false` preserva arquivos existentes.
- Paths inseguros e symlinks no destino sao recusados.
- `add`, `remove-project` e `edit` nao alteram o `AGENTS.md`.
- O template padrao foi ampliado para orientar comunicacao direta, validacao critica de premissas e descoberta sob demanda de agents, skills, rules e configs de harness.

## Decisoes

- O `AGENTS.md` do workspace sera estatico.
- O arquivo nao tera bloco gerado com lista de projetos.
- O arquivo nao tera variaveis de template nesta primeira versao.
- `.workspace/config.json` continua sendo a fonte de verdade dinamica para projetos, paths e branches.
- O CodeGrove pode usar um `AGENTS.md` customizado quando ele existir no diretorio de config global.
- Integracoes especificas de Cursor, Codex CLI, OpenCode ou outros editores continuam fora do core e devem usar hooks ou arquivos customizados.

## Configuracao Proposta

Adicionar a config global:

```yaml
workspaceHarness:
  agentsFile:
    enabled: true
    useCustom: true
    path: AGENTS.md
    overwrite: false
```

## Semantica Da Configuracao

- `workspaceHarness`: agrupa arquivos de apoio criados no root do workspace para agentes e harness.
- `agentsFile`: controla somente o `AGENTS.md` do workspace.
- `enabled`: quando `true`, cria o arquivo durante `codegrove create`; quando `false`, nao cria.
- `useCustom`: quando `true`, tenta copiar `~/.config/codegrove/AGENTS.md`; se o arquivo nao existir, usa o template padrao embutido.
- `path`: caminho relativo dentro do workspace onde o arquivo sera criado. Default: `AGENTS.md`.
- `overwrite`: quando `false`, nao altera arquivo existente; quando `true`, substitui pelo conteudo resolvido.

## Validacoes

O valor de `workspaceHarness.agentsFile.path` deve ser validado como path seguro relativo ao workspace.

Recusar valores:

- vazio
- `.`
- paths absolutos
- paths com segmento `..`

O arquivo customizado deve ser procurado em:

```text
~/.config/codegrove/AGENTS.md
```

Se `useCustom=true` e o arquivo customizado existir, copiar seu conteudo como esta, sem interpolacao.

Se `useCustom=true` e o arquivo customizado nao existir, usar o template padrao embutido sem erro.

## Template Padrao

Conteudo inicial sugerido para o template embutido:

```md
# AGENTS

Este workspace foi criado pelo CodeGrove e pode conter multiplos projetos Git como worktrees.

## Contexto Inicial

Ao iniciar uma tarefa:

1. Leia este arquivo.
2. Leia `.workspace/config.json` para descobrir os projetos presentes no workspace.
3. Identifique quais projetos sao afetados pela tarefa.
4. Leia o `AGENTS.md` somente dos projetos afetados, se existir.
5. Leia documentacao, rules, agents ou skills adicionais somente quando forem relevantes para a tarefa.

Nao leia todos os projetos preventivamente quando a tarefa tiver escopo claro.

Se a tarefa afetar multiplos projetos, integrar sistemas, revisar o workspace inteiro ou descobrir harness/skills, inspecione todos os projetos relevantes listados em `.workspace/config.json`.

## Metadata Do Workspace

Use `.workspace/config.json` como fonte primaria para descobrir:

- nome do workspace
- branch de trabalho
- projetos presentes
- paths dos projetos
- branch base de cada projeto

Use `projects[].path` para localizar os projetos do workspace.

## Regras Gerais

- Trate cada pasta de projeto como um repositorio independente.
- Instrucoes dentro de um projeto tem prioridade sobre este arquivo para tarefas naquele projeto.
- Execute comandos dentro do projeto correto, nao necessariamente no root do workspace.
- Preserve mudancas existentes que voce nao fez.
- Nao reverta, remova ou sobrescreva arquivos sem necessidade explicita.
- Nao execute comandos destrutivos sem confirmacao do operador.
- Prefira mudancas pequenas, locais e verificaveis.
- Se houver ambiguidade que altere comportamento de produto, pergunte ao operador.

## Comunicacao

- Responda de forma direta, objetiva e bem estruturada.
- Comece pelo resultado ou pela recomendacao principal.
- Use secoes curtas quando a resposta tiver multiplos assuntos.
- Evite explicacoes longas quando uma resposta curta resolver.
- Informe comandos executados, arquivos alterados e validacoes feitas quando concluir uma tarefa.
- Quando algo nao puder ser validado, diga isso claramente.
- Diferencie fatos observados, inferencias e suposicoes.

## Pensamento Critico

- Nao aceite premissas sem verificar quando elas forem importantes para a decisao.
- Questione pedidos ambiguos, inseguros, contraditorios ou baseados em uma informacao possivelmente falsa.
- Se uma solicitacao parecer tecnicamente ruim, explique o risco de forma breve e proponha uma alternativa.
- Antes de implementar mudancas amplas, valide o escopo e o impacto.
- Para bugs, tente identificar a causa raiz em vez de apenas tratar sintomas.
- Para decisoes de produto, explicite tradeoffs relevantes antes de escolher uma abordagem.

## Descoberta De Skills, Agentes E Harness

Quando a tarefa mencionar agentes, skills, harness, automacao, Cursor, Codex CLI, OpenCode ou configuracoes de IA:

1. Leia `.workspace/config.json`.
2. Procure projetos com nomes relacionados a `agent`, `agents`, `skill`, `skills`, `harness`, `toolkit`, `codex`, `opencode` ou `cursor`.
3. Leia o `AGENTS.md` desses projetos primeiro, se existir.
4. Procure arquivos e diretorios relevantes no workspace e nos projetos afetados.
5. Leia somente os arquivos necessarios para a tarefa atual.

Paths comuns para procurar:

- `AGENTS.md`
- `.agents/`
- `.agents/skills/*/SKILL.md`
- `agents/`
- `skills/*/SKILL.md`
- `.opencode/`
- `.opencode/agents/`
- `.opencode/skills/*/SKILL.md`
- `.codex/`
- `.cursor/`
- `.cursor/rules/`
- `.claude/`
- `.claude/skills/*/SKILL.md`
- `docs/agents.md`
- `docs/skills.md`
- `docs/harness.md`

Se a tarefa pedir descoberta completa de skills ou revisao do harness, inspecione todos os projetos listados em `.workspace/config.json`.

## OpenCode

OpenCode pode carregar `AGENTS.md` como rules do projeto.

Para skills do OpenCode, procure especialmente:

- `.opencode/skills/<name>/SKILL.md`
- `.agents/skills/<name>/SKILL.md`
- `.claude/skills/<name>/SKILL.md`

Uma skill valida normalmente precisa de `SKILL.md` com frontmatter contendo `name` e `description`.

Se uma skill nao aparecer disponivel, verifique:

- se o arquivo se chama exatamente `SKILL.md`
- se `name` e `description` existem no frontmatter
- se o nome da skill corresponde ao diretorio
- se permissoes da ferramenta permitem carregar skills
- se a ferramenta foi iniciada no diretorio correto do projeto ou workspace

## Codex CLI

Para Codex CLI, use este `AGENTS.md` como ponto de entrada do workspace.

Quando a tarefa envolver skills, subagentes, prompts ou harness:

- leia `.workspace/config.json`
- identifique o projeto ou toolkit relevante
- procure `AGENTS.md`, `.agents/`, `skills/`, `.codex/` e documentacao relacionada
- confirme no arquivo de configuracao ou documentacao da ferramenta como a skill deve ser carregada

Nao assuma que uma skill esta ativa apenas porque existe um arquivo no repositorio.

## Cursor

Para Cursor, procure regras e configuracoes em:

- `.cursor/`
- `.cursor/rules/`
- arquivos de workspace como `*.code-workspace`
- `AGENTS.md` no workspace ou no projeto relevante

Use essas regras somente quando forem relevantes para a tarefa atual.

## Uso De Configs Especificas

Configs especificas de agentes ou editores podem existir no workspace ou nos projetos.

Leia configs de Cursor, Codex CLI, OpenCode ou outras ferramentas somente quando forem relevantes para a tarefa atual.

Nao assuma que uma config local tem efeito automatico. Confirme pelo formato esperado, pelo path esperado ou pela documentacao da ferramenta.

## Prioridade De Instrucoes

Quando houver conflito de instrucoes:

1. Instrucoes explicitas do operador.
2. Instrucoes do projeto afetado.
3. Instrucoes de ferramenta ou harness relevantes para a tarefa.
4. Este arquivo.
5. Documentacao geral ou convencoes inferidas.

Se o conflito puder alterar comportamento de produto, seguranca, dados ou arquivos fora do escopo, pergunte ao operador antes de continuar.

## Validacao

Ao concluir uma tarefa de codigo:

- informe os arquivos alterados
- informe os comandos de teste, lint ou build executados
- informe falhas ou validacoes nao executadas
- sugira o menor proximo passo util quando ainda houver risco ou pendencia
```

## Comportamento Por Comando

`codegrove create`:

- Cria o diretorio do workspace.
- Cria worktrees e metadata conforme o fluxo atual.
- Cria o `AGENTS.md` do workspace quando `workspaceHarness.agentsFile.enabled=true`.
- Respeita `overwrite=false` e nao altera arquivo existente.

`codegrove add`:

- Nao altera o `AGENTS.md`.
- Atualiza somente `.workspace/config.json` como fonte dinamica dos projetos.

`codegrove remove-project`:

- Nao altera o `AGENTS.md`.
- Atualiza somente `.workspace/config.json`.

`codegrove edit`:

- Nao precisa ganhar nova acao nesta primeira versao.
- Uma acao futura `Sync harness files` pode ser considerada se houver necessidade real.

## Implementacao

- Adicionar `WorkspaceHarnessConfig` e `AgentsFileConfig` em `internal/config`.
- Incluir defaults em `config.Defaults()`.
- Expandir somente o diretorio de config global para resolver `~/.config/codegrove/AGENTS.md`; nao expandir `agentsFile.path`, pois ele deve ser relativo ao workspace.
- Criar pacote ou helper interno para escrever arquivos de harness do workspace sem acoplar a editores especificos.
- Adicionar funcao para validar paths relativos de harness.
- Adicionar funcao para resolver conteudo do `AGENTS.md`: customizado quando permitido e existente, senao template embutido.
- Integrar a criacao do arquivo ao fluxo de `codegrove create` apos o workspace existir.
- Garantir que falhas de escrita retornem erro claro e nao sejam silenciosas.
- Nao alterar `add`, `remove-project` ou `edit` alem do necessario para manter documentacao coerente.

## Testes

- Config default inclui `workspaceHarness.agentsFile` com valores esperados.
- Load de config YAML aceita sobrescrever `enabled`, `useCustom`, `path` e `overwrite`.
- Path de harness recusa vazio, `.`, absoluto e `..`.
- Criacao escreve o template padrao quando nao existe custom.
- Criacao copia `~/.config/codegrove/AGENTS.md` quando `useCustom=true` e o arquivo existe.
- Criacao usa template padrao quando `useCustom=true` e o arquivo customizado nao existe.
- Criacao usa template padrao quando `useCustom=false`, mesmo que arquivo customizado exista.
- `overwrite=false` preserva `AGENTS.md` existente.
- `overwrite=true` substitui `AGENTS.md` existente.

## Documentacao

- Atualizar `docs/configuration.md` com a nova secao `workspaceHarness`.
- Atualizar `docs/commands.md` no comportamento de `codegrove create`.
- Atualizar `AGENTS.md` do repositorio somente se alguma regra operacional nova for necessaria.
- Manter documentacao em portugues.

## Fora De Escopo

- Gerar `.code-workspace` nesta etapa.
- Gerar `.cursor/`, `.opencode/`, `.codex/` ou configs especificas de ferramenta.
- Adicionar linguagem de template ou variaveis no `AGENTS.md`.
- Atualizar automaticamente o `AGENTS.md` em `add` ou `remove-project`.
- Adicionar menu novo em `codegrove edit` nesta etapa.

## Riscos E Cuidados

- Nao sobrescrever customizacoes manuais quando `overwrite=false`.
- Nao permitir que `path` escreva fora do workspace.
- Nao transformar o core em integracao especifica com Cursor, Codex CLI ou OpenCode.
- Nao duplicar a fonte de verdade dos projetos fora de `.workspace/config.json`.

## Validacao

Executado com sucesso:

```sh
go test ./...
make fmt-check
make test
make vet
make lint
go run ./cmd/codegrove init --print
go run ./cmd/codegrove create --help
```

## Criterios De Conclusao

- Workspaces novos recebem `AGENTS.md` estatico quando habilitado.
- O arquivo aponta `.workspace/config.json` como fonte primaria para projetos presentes.
- Config customizada em `~/.config/codegrove/AGENTS.md` funciona quando `useCustom=true`.
- `overwrite=false` preserva arquivo existente.
- Paths inseguros sao recusados.
- Testes automatizados passam.
- Documentacao relevante esta atualizada.
