package model

type PolicySpec struct {
	Tenants []TenantPolicy `yaml:"tenants"`
}

type TenantPolicy struct {
	TenantID       string         `yaml:"tenantID"`
	Namespaces     []string       `yaml:"namespaces"`
	ResourcePolicy ResourcePolicy `yaml:"resourcePolicy"`
}

type ResourcePolicy struct {
	CPU           string `yaml:"cpu"`
	Memory        string `yaml:"memory"`
	Pods          int    `yaml:"pods"`
	Services      int    `yaml:"services"`
	LoadBalancers int    `yaml:"loadBalancers"`
}
