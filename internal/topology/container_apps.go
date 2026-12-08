package topology

import (
	"context"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strings"
)

var containerAppsSecretNames = []string{
	"githubClientSecret", "sessionSecret", "githubWebhookSecret",
	"postgresAdministratorPassword", "postgresOwnerPassword", "postgresRuntimePassword",
}

func solveContainerApps(ctx context.Context, input Requirements) (Solution, error) {
	result := Solution{Requirements: input}
	for _, name := range removedContainerAppsParameters {
		if _, exists := input.Azure.Parameters[name]; exists {
			return result, fmt.Errorf("%s %s", name, aspireOwnedParameter)
		}
	}
	definitions := containerAppsDefinitions()
	parameters, defaults, err := deploymentParameters(input, definitions, slices.Sorted(maps.Keys(containerAppsSecretParameters)))
	if err != nil {
		return result, err
	}
	value := func(name string) any {
		if parameter, exists := parameters[name]; exists {
			return parameter.Value
		}
		return defaults[name]
	}
	deploymentName, _ := value("deploymentName").(string)
	if !match(`^[a-z][a-z0-9-]{0,17}[a-z0-9]$`, deploymentName) || strings.Contains(deploymentName, "--") {
		return result, fmt.Errorf("invalid Azure resource name: deploymentName")
	}
	if !nonempty(value("location")) {
		return result, fmt.Errorf("container apps Azure dependency missing: location")
	}
	if !nonempty(value("postgresSkuName")) {
		return result, fmt.Errorf("postgresSkuName must be nonempty")
	}
	_, postgresSkuNameSet := input.Azure.Parameters["postgresSkuName"]
	_, postgresSkuTierSet := input.Azure.Parameters["postgresSkuTier"]
	if postgresSkuNameSet != postgresSkuTierSet {
		return result, fmt.Errorf("postgresSkuName and postgresSkuTier must be overridden together")
	}
	if err := validateCollection(value); err != nil {
		return result, err
	}
	cidrs, ok := list(value("trustedProxyCidrs"))
	if !ok || len(cidrs) == 0 {
		return result, fmt.Errorf("container apps requires reviewed trustedProxyCidrs")
	}
	for _, text := range cidrs {
		prefix, err := netip.ParsePrefix(text)
		private := false
		for _, allowed := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8",
			"100.100.0.0/17", "100.100.128.0/19", "100.100.160.0/19", "100.100.192.0/19"} {
			network := netip.MustParsePrefix(allowed)
			if err == nil && prefix.Bits() >= network.Bits() && network.Contains(prefix.Masked().Addr()) {
				private = true
			}
		}
		if !private {
			return result, fmt.Errorf("trustedProxyCidrs must contain only private IPv4 or loopback CIDRs or Azure Container Apps reserved CIDRs supported by the hosted runtime")
		}
	}
	if err := validateHostedParameters(input, value); err != nil {
		return result, err
	}
	for _, name := range slices.Sorted(maps.Keys(definitions)) {
		if definitions[name].DefaultValue == nil {
			if _, exists := parameters[name]; !exists {
				return result, fmt.Errorf("container apps Azure dependency missing: %s", name)
			}
		}
	}
	runtimeSecrets := additionalRuntimeSecrets(input.Features)
	if err := validateVaultReferences(input, append(slices.Clone(containerAppsSecretNames), runtimeSecrets...)); err != nil {
		return result, err
	}
	for name := range input.Azure.Secrets {
		if _, exists := containerAppsSecretParameters[name]; !exists && !slices.Contains(runtimeSecrets, name) {
			return result, fmt.Errorf("unknown Container Apps secret reference: %s", name)
		}
	}
	armParameters, err := containerAppsArmParameters(input, value)
	if err != nil {
		return result, err
	}
	result.Parameters = parameterDocument(armParameters)
	result.Optional, err = solveHosts(input, value("location"), deploymentName)
	if err != nil {
		return result, err
	}
	result.TOSCA, err = providerServiceTemplate(input.Features, parameters, definitions)
	if err != nil {
		return result, err
	}
	result.Topology, err = resolveTopology(ctx, result.TOSCA, input.Features)
	return result, err
}
