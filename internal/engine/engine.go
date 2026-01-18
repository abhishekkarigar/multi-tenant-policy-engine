package engine

import (
	"fmt"
	"policy-engine/internal/k8s"
	"policy-engine/internal/model"
)

func ApplyTenantPolicy(tp model.TenantPolicy, defaults model.ResourcePolicy) error {

	merged := MergedResourcePolicy(defaults, tp.ResourcePolicy)
	fmt.Printf("merged policy %v \n", merged)
	client, err := k8s.NewClient()
	if err != nil {
		return err
	}
	for _, ns := range tp.Namespaces {
		k8s.EnsureNamespace(client, ns, tp.TenantID)
		k8s.ApplyResourceQuota(client, ns, merged)
		k8s.ApplyDefaultDenyNP(client, ns, tp.TenantID)
		k8s.EnforceRBAC(client, ns, tp.TenantID)
	}

	return nil
}

func MergedResourcePolicy(defaults, tenant model.ResourcePolicy) model.ResourcePolicy {
	result := defaults

	if tenant.CPU != "" {
		result.CPU = tenant.CPU
	}
	if tenant.Memory != "" {
		result.Memory = tenant.Memory
	}
	if tenant.Pods > defaults.Pods {
		result.Pods = tenant.Pods
	}
	if tenant.Services > defaults.Services {
		result.Services = tenant.Services
	}
	if tenant.LoadBalancers > defaults.LoadBalancers {
		result.LoadBalancers = tenant.LoadBalancers
	}

	return result

}
