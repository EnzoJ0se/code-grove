# Guia Para Agentes De Teste

Use este guia ao criar ou revisar testes do CodeGrove.

## Prioridades

- Testar path expansion e path containment.
- Testar sanitizacao de workspace names.
- Testar defaults e validacao de config.
- Testar leitura e escrita de `.workspace/config.json`.
- Testar rendering de hooks.
- Testar discovery com diretorios temporarios.
- Testar safety checks antes de qualquer remocao.

## Cuidados

- Nao usar `~/Development/workspaces` real.
- Nao usar repositorios reais do operador.
- Nao criar ou anexar sessoes tmux reais.
- Prefira fake command runners.
- Quando Git real for necessario, use repositorios temporarios.
