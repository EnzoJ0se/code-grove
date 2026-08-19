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
