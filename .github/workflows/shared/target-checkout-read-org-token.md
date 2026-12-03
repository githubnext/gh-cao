---
checkout:
  repository: ${{ inputs.target_repo }}
  github-token: ${{ vars.GH_AW_GITHUB_AUTH_MODE == 'pat' && (fromJSON(vars.GH_AW_GITHUB_READ_PAT_REPOSITORIES || '{}')[inputs.target_repo] && (startsWith(inputs.target_repo, format('{0}/', github.repository_owner)) && secrets.CAO_CONTROL_READ_PAT || secrets.CAO_TARGET_READ_PAT)) || vars.GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets.GH_AW_GITHUB_READ_PAT || vars.GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets.GH_AW_GITHUB_TOKEN || secrets.GITHUB_TOKEN }}
  path: target
  current: true
---