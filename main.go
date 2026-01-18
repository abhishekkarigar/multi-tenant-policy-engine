package main

import (
	"fmt"
	"log"
	"os"
	"policy-engine/internal/engine"
	"policy-engine/internal/model"

	"go.yaml.in/yaml/v2"
)

func main() {

	defaultData, err := os.ReadFile("config/default-policy.yaml")
	if err != nil {
		fmt.Println("failed to open default data file")
		log.Fatalf("failed to read defaultfile %v", err)
	}
	tenantData, err := os.ReadFile("tenant-policies/tenants.yaml")
	if err != nil {
		fmt.Println("failed to open tenant data file ")
		log.Fatalf("failed to read tenantfile %v", err)
	}

	var defaults model.ResourcePolicy
	var spec model.PolicySpec

	err = yaml.Unmarshal(defaultData, &defaults)
	if err != nil {
		log.Fatalf("unmarshalling failed %v", err)
	}
	err = yaml.Unmarshal(tenantData, &spec)
	if err != nil {
		log.Fatalf("unmarshalling failed %v", err)
	}

	// strict checking for boundary case.
	for _, tenant := range spec.Tenants {
		if len(tenant.Namespaces) > 2 {
			log.Fatalf("tenant %s exceeds max namespaces", tenant.TenantID)

		}
		if err := engine.ApplyTenantPolicy(tenant, defaults); err != nil {
			log.Fatal(err)
		}
	}
}
