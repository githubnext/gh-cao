---
checkout:
  repository: ${{ inputs.target_repo }}
  github-token: ${{ vars.GH_AW_GITHUB_AUTH_MODE == 'pat' && secrets.GH_AW_GITHUB_READ_PAT || vars.GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets.GH_AW_GITHUB_READ_PAT || vars.GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets.GH_AW_GITHUB_TOKEN || vars.GH_AW_GITHUB_AUTH_MODE != 'pat' && secrets.GITHUB_TOKEN }}
  path: target
  current: true
---