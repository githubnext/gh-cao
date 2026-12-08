targetScope = 'subscription'

param location string
param resourceGroupName string
@description('Object ID of the reviewed Azure deployment principal.')
param principalId string

@secure()
param postgres_admin_password string
@secure()
param postgres_owner_password string
@secure()
param postgres_runtime_password string
@secure()
param github_client_secret string
@secure()
param session_secret string
@secure()
param github_webhook_secret string
@secure()
param collector_private_key string

param postgres_run_retention_days string
param postgres_sku_name string
param postgres_sku_tier string
param trusted_proxy_cidrs string
param github_client_id string
param github_admin_users string
param github_allowed_orgs string
param github_allowed_teams string
param github_allowed_users string
param github_app_id string
param native_inventory_digest string
param control_repository string

@minLength(1)
type ImageRepository = string

@minLength(64)
@maxLength(64)
type ImageDigest = string

type PinnedImage = {
  repository: ImageRepository
  sha256: ImageDigest
}

@discriminator('phase')
type WorkloadPhase = { phase: 'infrastructure' } | {
  phase: 'provisioning'
  provisioningImage: PinnedImage
} | {
  phase: 'runtime'
  dashboardImage: PinnedImage
  collectorImage: PinnedImage
}

param workloads WorkloadPhase = { phase: 'infrastructure' }

// Aspire publishes the infrastructure and each workload as separate templates.
// This entry point only binds their contracts; the AppHost owns the resources.
var deploymentSuffix = uniqueString(deployment().name)

module infrastructure 'aspire/main.bicep' = {
  name: 'cao-${deploymentSuffix}-infra'
  params: {
    location: location
    resourceGroupName: resourceGroupName
    principalId: principalId
    postgres_admin_password: postgres_admin_password
    postgres_owner_password: postgres_owner_password
    postgres_runtime_password: postgres_runtime_password
    postgres_sku_name: postgres_sku_name
    postgres_sku_tier: postgres_sku_tier
    github_client_secret: github_client_secret
    session_secret: session_secret
    github_webhook_secret: github_webhook_secret
    collector_private_key: collector_private_key
  }
}

var environmentDomain = infrastructure.outputs.apps_AZURE_CONTAINER_APPS_ENVIRONMENT_DEFAULT_DOMAIN
var environmentId = infrastructure.outputs.apps_AZURE_CONTAINER_APPS_ENVIRONMENT_ID
var registryEndpoint = infrastructure.outputs.apps_AZURE_CONTAINER_REGISTRY_ENDPOINT
var registryIdentityId = infrastructure.outputs.apps_AZURE_CONTAINER_REGISTRY_MANAGED_IDENTITY_ID

module provision 'aspire/db-provision/db-provision.bicep' = if (workloads.phase == 'provisioning') {
  name: 'cao-${deploymentSuffix}-provision'
  scope: resourceGroup(resourceGroupName)
  params: {
    location: location
    apps_outputs_azure_container_apps_environment_default_domain: environmentDomain
    apps_outputs_azure_container_apps_environment_id: environmentId
    apps_outputs_azure_container_registry_endpoint: registryEndpoint
    apps_outputs_azure_container_registry_managed_identity_id: registryIdentityId
    postgres_run_retention_days_value: postgres_run_retention_days
    db_provision_containerimage: '${registryEndpoint}/${workloads.provisioningImage.repository}@sha256:${workloads.provisioningImage.sha256}'
    db_provision_identity_outputs_id: infrastructure.outputs.db_provision_identity_id
    db_provision_identity_outputs_clientid: infrastructure.outputs.db_provision_identity_clientId
    provision_vault_outputs_name: infrastructure.outputs.provision_vault_name
    postgres_outputs_hostname: infrastructure.outputs.postgres_hostName
  }
}

module dashboard 'aspire/dashboard/dashboard.bicep' = if (workloads.phase == 'runtime') {
  name: 'cao-${deploymentSuffix}-dashboard'
  scope: resourceGroup(resourceGroupName)
  params: {
    location: location
    apps_outputs_azure_container_apps_environment_default_domain: environmentDomain
    apps_outputs_azure_container_apps_environment_id: environmentId
    apps_outputs_azure_container_registry_endpoint: registryEndpoint
    apps_outputs_azure_container_registry_managed_identity_id: registryIdentityId
    postgres_run_retention_days_value: postgres_run_retention_days
    dashboard_containerimage: '${registryEndpoint}/${workloads.dashboardImage.repository}@sha256:${workloads.dashboardImage.sha256}'
    dashboard_identity_outputs_id: infrastructure.outputs.dashboard_identity_id
    dashboard_identity_outputs_clientid: infrastructure.outputs.dashboard_identity_clientId
    web_vault_outputs_name: infrastructure.outputs.web_vault_name
    trusted_proxy_cidrs_value: trusted_proxy_cidrs
    github_client_id_value: github_client_id
    github_admin_users_value: github_admin_users
    github_allowed_orgs_value: github_allowed_orgs
    github_allowed_teams_value: github_allowed_teams
    github_allowed_users_value: github_allowed_users
    github_app_id_value: github_app_id
    native_inventory_digest_value: native_inventory_digest
  }
}

module collector 'aspire/collector/collector.bicep' = if (workloads.phase == 'runtime') {
  name: 'cao-${deploymentSuffix}-collector'
  scope: resourceGroup(resourceGroupName)
  params: {
    location: location
    apps_outputs_azure_container_apps_environment_default_domain: environmentDomain
    apps_outputs_azure_container_apps_environment_id: environmentId
    apps_outputs_azure_container_registry_endpoint: registryEndpoint
    apps_outputs_azure_container_registry_managed_identity_id: registryIdentityId
    postgres_run_retention_days_value: postgres_run_retention_days
    collector_vault_outputs_name: infrastructure.outputs.collector_vault_name
    github_app_id_value: github_app_id
    native_inventory_digest_value: native_inventory_digest
    control_repository_value: control_repository
    collector_containerimage: '${registryEndpoint}/${workloads.collectorImage.repository}@sha256:${workloads.collectorImage.sha256}'
    collector_identity_outputs_id: infrastructure.outputs.collector_identity_id
    collector_identity_outputs_clientid: infrastructure.outputs.collector_identity_clientId
  }
}

module backfill 'aspire/backfill/backfill.bicep' = if (workloads.phase == 'runtime') {
  name: 'cao-${deploymentSuffix}-backfill'
  scope: resourceGroup(resourceGroupName)
  params: {
    location: location
    apps_outputs_azure_container_apps_environment_default_domain: environmentDomain
    apps_outputs_azure_container_apps_environment_id: environmentId
    apps_outputs_azure_container_registry_endpoint: registryEndpoint
    apps_outputs_azure_container_registry_managed_identity_id: registryIdentityId
    postgres_run_retention_days_value: postgres_run_retention_days
    collector_vault_outputs_name: infrastructure.outputs.collector_vault_name
    github_app_id_value: github_app_id
    native_inventory_digest_value: native_inventory_digest
    control_repository_value: control_repository
    backfill_containerimage: '${registryEndpoint}/${workloads.collectorImage.repository}@sha256:${workloads.collectorImage.sha256}'
    backfill_identity_outputs_id: infrastructure.outputs.backfill_identity_id
    backfill_identity_outputs_clientid: infrastructure.outputs.backfill_identity_clientId
  }
}

output imageRegistry string = registryEndpoint
