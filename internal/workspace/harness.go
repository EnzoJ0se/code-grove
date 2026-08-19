package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/enzojose/code-grove/internal/config"
)

//nolint:misspell // Portuguese workspace instructions for generated AGENTS.md.
const defaultWorkspaceAgentsFile = "# AGENTS\n" +
	"\n" +
	"Este workspace foi criado pelo CodeGrove e pode conter multiplos projetos Git como worktrees.\n" +
	"\n" +
	"## Contexto Inicial\n" +
	"\n" +
	"Ao iniciar uma tarefa:\n" +
	"\n" +
	"1. Leia este arquivo.\n" +
	"2. Leia `.workspace/config.json` para descobrir os projetos presentes no workspace.\n" +
	"3. Identifique quais projetos sao afetados pela tarefa.\n" +
	"4. Leia o `AGENTS.md` somente dos projetos afetados, se existir.\n" +
	"5. Leia documentacao, rules, agents ou skills adicionais somente quando forem relevantes para a tarefa.\n" +
	"\n" +
	"Nao leia todos os projetos preventivamente quando a tarefa tiver escopo claro.\n" +
	"\n" +
	"Se a tarefa afetar multiplos projetos, integrar sistemas, revisar o workspace inteiro ou descobrir harness/skills, inspecione todos os projetos relevantes listados em `.workspace/config.json`.\n" +
	"\n" +
	"## Metadata Do Workspace\n" +
	"\n" +
	"Use `.workspace/config.json` como fonte primaria para descobrir:\n" +
	"\n" +
	"- nome do workspace\n" +
	"- branch de trabalho\n" +
	"- projetos presentes\n" +
	"- paths dos projetos\n" +
	"- branch base de cada projeto\n" +
	"\n" +
	"Use `projects[].path` para localizar os projetos do workspace.\n" +
	"\n" +
	"## Regras Gerais\n" +
	"\n" +
	"- Trate cada pasta de projeto como um repositorio independente.\n" +
	"- Instrucoes dentro de um projeto tem prioridade sobre este arquivo para tarefas naquele projeto.\n" +
	"- Execute comandos dentro do projeto correto, nao necessariamente no root do workspace.\n" +
	"- Preserve mudancas existentes que voce nao fez.\n" +
	"- Nao reverta, remova ou sobrescreva arquivos sem necessidade explicita.\n" +
	"- Nao execute comandos destrutivos sem confirmacao do operador.\n" +
	"- Prefira mudancas pequenas, locais e verificaveis.\n" +
	"- Se houver ambiguidade que altere comportamento de produto, pergunte ao operador.\n" +
	"\n" +
	"## Comunicacao\n" +
	"\n" +
	"- Responda de forma direta, objetiva e bem estruturada.\n" +
	"- Comece pelo resultado ou pela recomendacao principal.\n" +
	"- Use secoes curtas quando a resposta tiver multiplos assuntos.\n" +
	"- Evite explicacoes longas quando uma resposta curta resolver.\n" +
	"- Informe comandos executados, arquivos alterados e validacoes feitas quando concluir uma tarefa.\n" +
	"- Quando algo nao puder ser validado, diga isso claramente.\n" +
	"- Diferencie fatos observados, inferencias e suposicoes.\n" +
	"\n" +
	"## Pensamento Critico\n" +
	"\n" +
	"- Nao aceite premissas sem verificar quando elas forem importantes para a decisao.\n" +
	"- Questione pedidos ambiguos, inseguros, contraditorios ou baseados em uma informacao possivelmente falsa.\n" +
	"- Se uma solicitacao parecer tecnicamente ruim, explique o risco de forma breve e proponha uma alternativa.\n" +
	"- Antes de implementar mudancas amplas, valide o escopo e o impacto.\n" +
	"- Para bugs, tente identificar a causa raiz em vez de apenas tratar sintomas.\n" +
	"- Para decisoes de produto, explicite tradeoffs relevantes antes de escolher uma abordagem.\n" +
	"\n" +
	"## Descoberta De Skills, Agentes E Harness\n" +
	"\n" +
	"Quando a tarefa mencionar agentes, skills, harness, automacao, Cursor, Codex CLI, OpenCode ou configuracoes de IA:\n" +
	"\n" +
	"1. Leia `.workspace/config.json`.\n" +
	"2. Procure projetos com nomes relacionados a `agent`, `agents`, `skill`, `skills`, `harness`, `toolkit`, `codex`, `opencode` ou `cursor`.\n" +
	"3. Leia o `AGENTS.md` desses projetos primeiro, se existir.\n" +
	"4. Procure arquivos e diretorios relevantes no workspace e nos projetos afetados.\n" +
	"5. Leia somente os arquivos necessarios para a tarefa atual.\n" +
	"\n" +
	"Paths comuns para procurar:\n" +
	"\n" +
	"- `AGENTS.md`\n" +
	"- `.agents/`\n" +
	"- `.agents/skills/*/SKILL.md`\n" +
	"- `agents/`\n" +
	"- `skills/*/SKILL.md`\n" +
	"- `.opencode/`\n" +
	"- `.opencode/agents/`\n" +
	"- `.opencode/skills/*/SKILL.md`\n" +
	"- `.codex/`\n" +
	"- `.cursor/`\n" +
	"- `.cursor/rules/`\n" +
	"- `.claude/`\n" +
	"- `.claude/skills/*/SKILL.md`\n" +
	"- `docs/agents.md`\n" +
	"- `docs/skills.md`\n" +
	"- `docs/harness.md`\n" +
	"\n" +
	"Se a tarefa pedir descoberta completa de skills ou revisao do harness, inspecione todos os projetos listados em `.workspace/config.json`.\n" +
	"\n" +
	"## OpenCode\n" +
	"\n" +
	"OpenCode pode carregar `AGENTS.md` como rules do projeto.\n" +
	"\n" +
	"Para skills do OpenCode, procure especialmente:\n" +
	"\n" +
	"- `.opencode/skills/<name>/SKILL.md`\n" +
	"- `.agents/skills/<name>/SKILL.md`\n" +
	"- `.claude/skills/<name>/SKILL.md`\n" +
	"\n" +
	"Uma skill valida normalmente precisa de `SKILL.md` com frontmatter contendo `name` e `description`.\n" +
	"\n" +
	"Se uma skill nao aparecer disponivel, verifique:\n" +
	"\n" +
	"- se o arquivo se chama exatamente `SKILL.md`\n" +
	"- se `name` e `description` existem no frontmatter\n" +
	"- se o nome da skill corresponde ao diretorio\n" +
	"- se permissoes da ferramenta permitem carregar skills\n" +
	"- se a ferramenta foi iniciada no diretorio correto do projeto ou workspace\n" +
	"\n" +
	"## Codex CLI\n" +
	"\n" +
	"Para Codex CLI, use este `AGENTS.md` como ponto de entrada do workspace.\n" +
	"\n" +
	"Quando a tarefa envolver skills, subagentes, prompts ou harness:\n" +
	"\n" +
	"- leia `.workspace/config.json`\n" +
	"- identifique o projeto ou toolkit relevante\n" +
	"- procure `AGENTS.md`, `.agents/`, `skills/`, `.codex/` e documentacao relacionada\n" +
	"- confirme no arquivo de configuracao ou documentacao da ferramenta como a skill deve ser carregada\n" +
	"\n" +
	"Nao assuma que uma skill esta ativa apenas porque existe um arquivo no repositorio.\n" +
	"\n" +
	"## Cursor\n" +
	"\n" +
	"Para Cursor, procure regras e configuracoes em:\n" +
	"\n" +
	"- `.cursor/`\n" +
	"- `.cursor/rules/`\n" +
	"- arquivos de workspace como `*.code-workspace`\n" +
	"- `AGENTS.md` no workspace ou no projeto relevante\n" +
	"\n" +
	"Use essas regras somente quando forem relevantes para a tarefa atual.\n" +
	"\n" +
	"## Uso De Configs Especificas\n" +
	"\n" +
	"Configs especificas de ferramentas podem existir no workspace ou nos projetos.\n" +
	"\n" +
	"Leia configs de Cursor, Codex CLI, OpenCode ou outras ferramentas somente quando forem relevantes para a tarefa atual.\n" +
	"\n" +
	"Nao assuma que uma config local tem efeito automatico. Confirme pelo formato esperado, pelo path esperado ou pela documentacao da ferramenta.\n" +
	"\n" +
	"## Prioridade De Instrucoes\n" +
	"\n" +
	"Quando houver conflito de instrucoes:\n" +
	"\n" +
	"1. Instrucoes explicitas do operador.\n" +
	"2. Instrucoes do projeto afetado.\n" +
	"3. Instrucoes de ferramenta ou harness relevantes para a tarefa.\n" +
	"4. Este arquivo.\n" +
	"5. Documentacao geral ou convencoes inferidas.\n" +
	"\n" +
	"Se o conflito puder alterar comportamento de produto, seguranca, dados ou arquivos fora do escopo, pergunte ao operador antes de continuar.\n" +
	"\n" +
	"## Validacao\n" +
	"\n" +
	"Ao concluir uma tarefa de codigo:\n" +
	"\n" +
	"- informe os arquivos alterados\n" +
	"- informe os comandos de teste, lint ou build executados\n" +
	"- informe falhas ou validacoes nao executadas\n" +
	"- sugira o menor proximo passo util quando ainda houver risco ou pendencia\n"

func WriteWorkspaceAgentsFile(cfg config.Config, workspacePath string) (bool, error) {
	agentsFile := cfg.WorkspaceHarness.AgentsFile
	if !agentsFile.Enabled {
		return false, nil
	}
	path, err := safeWorkspaceFilePath(workspacePath, agentsFile.Path)
	if err != nil {
		return false, err
	}
	if err := rejectSymlinkComponents(workspacePath, agentsFile.Path); err != nil {
		return false, err
	}
	if _, err := os.Lstat(path); err == nil && !agentsFile.Overwrite {
		return false, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}

	content, err := workspaceAgentsFileContent(cfg)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func workspaceAgentsFileContent(cfg config.Config) ([]byte, error) {
	if !cfg.WorkspaceHarness.AgentsFile.UseCustom {
		return []byte(defaultWorkspaceAgentsFile), nil
	}
	configDir := cfg.ConfigDir
	if configDir == "" {
		path, err := config.DefaultPath()
		if err != nil {
			return nil, err
		}
		configDir = filepath.Dir(path)
	}
	content, err := os.ReadFile(filepath.Join(configDir, "AGENTS.md"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte(defaultWorkspaceAgentsFile), nil
		}
		return nil, err
	}
	return content, nil
}

func safeWorkspaceFilePath(workspacePath string, relativePath string) (string, error) {
	clean := filepath.Clean(relativePath)
	if relativePath == "" || clean == "." {
		return "", fmt.Errorf("invalid workspace harness path: %q", relativePath)
	}
	if filepath.IsAbs(relativePath) {
		return "", fmt.Errorf("workspace harness path must be relative: %s", relativePath)
	}
	for _, segment := range strings.Split(filepath.ToSlash(relativePath), "/") {
		if segment == ".." {
			return "", fmt.Errorf("workspace harness path cannot contain '..': %s", relativePath)
		}
	}
	for _, segment := range strings.Split(clean, string(filepath.Separator)) {
		if segment == ".." {
			return "", fmt.Errorf("workspace harness path cannot contain '..': %s", relativePath)
		}
	}
	return filepath.Join(workspacePath, clean), nil
}

func rejectSymlinkComponents(workspacePath string, relativePath string) error {
	clean := filepath.Clean(relativePath)
	current := workspacePath
	for _, segment := range strings.Split(clean, string(filepath.Separator)) {
		current = filepath.Join(current, segment)
		info, err := os.Lstat(current)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("workspace harness path contains symlink: %s", current)
		}
	}
	return nil
}
