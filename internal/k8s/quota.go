package k8s

import (
	"context"
	"fmt"
	policy "policy-engine/internal/model"

	"strconv"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func ApplyResourceQuota(client *kubernetes.Clientset, ns string, rp policy.ResourcePolicy) error {

	ctx := context.Background()
	name := "tenant-quota"

	existing, err := client.CoreV1().
		ResourceQuotas(ns).
		Get(ctx, name, metav1.GetOptions{})

	// ---- UPDATE PATH ----
	if err == nil {
		existing.Spec.Hard = corev1.ResourceList{
			corev1.ResourceCPU:                   resource.MustParse(rp.CPU),
			corev1.ResourceMemory:                resource.MustParse(rp.Memory),
			corev1.ResourcePods:                  resource.MustParse(strconv.Itoa(rp.Pods)),
			corev1.ResourceServices:              resource.MustParse(strconv.Itoa(rp.Services)),
			corev1.ResourceServicesLoadBalancers: resource.MustParse(fmt.Sprint(rp.LoadBalancers)),
		}

		_, err = client.CoreV1().
			ResourceQuotas(ns).
			Update(ctx, existing, metav1.UpdateOptions{})

		return err
	}
	quota := &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: ns,
		},
		Spec: corev1.ResourceQuotaSpec{
			Hard: corev1.ResourceList{
				corev1.ResourceCPU:                   resource.MustParse(rp.CPU),
				corev1.ResourceMemory:                resource.MustParse(rp.Memory),
				corev1.ResourcePods:                  resource.MustParse(strconv.Itoa(rp.Pods)),
				corev1.ResourceServices:              resource.MustParse(strconv.Itoa(rp.Services)),
				corev1.ResourceServicesLoadBalancers: resource.MustParse(fmt.Sprint(rp.LoadBalancers)),
			},
		},
	}
	_, err = client.CoreV1().ResourceQuotas(ns).Create(ctx, quota, metav1.CreateOptions{})
	return err
}
