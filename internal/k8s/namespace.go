package k8s

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func EnsureNamespace(client *kubernetes.Clientset, ns string, tenantID string) error {

	ctx := context.Background()

	existing, err := client.CoreV1().Namespaces().Get(ctx, ns, metav1.GetOptions{})
	if err == nil {
		// Namespace exists  enforce labels
		if existing.Labels == nil {
			existing.Labels = map[string]string{}
		}
		existing.Labels["tenant"] = tenantID

		_, err = client.CoreV1().Namespaces().Update(ctx, existing, metav1.UpdateOptions{})
		return err
	}

	namespace := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: ns,
			Labels: map[string]string{
				"tenant": tenantID,
			},
		},
	}
	_, err = client.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
	return err
}
