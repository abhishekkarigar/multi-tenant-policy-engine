package validate

import (
	"fmt"
	"policy-engine/internal/model"
)

func Validate(pltdefault, tenant model.ResourcePolicy) error {
	if tenant.Pods > pltdefault.Pods {
		return fmt.Errorf("pods quota weakens default")
	}
	if tenant.CPU > pltdefault.CPU {
		return fmt.Errorf("cpu quota doesn't honor default platform policies")
	}
	if tenant.LoadBalancers > pltdefault.LoadBalancers {
		return fmt.Errorf("lb quota doesn't honor default platform policies")
	}

	if tenant.Memory > pltdefault.Memory {
		return fmt.Errorf("memory quota doesn't honor default platform policies")
	}
	if tenant.Services > pltdefault.Services {
		return fmt.Errorf("service quota doesn't honor default platform policies")
	}

	return nil
}
