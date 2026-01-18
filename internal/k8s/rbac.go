package k8s

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func AllowSystemAccess(client *kubernetes.Clientset, tenant string, ns string) error {
	role := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: tenant + "-system-access",
		},
		Subjects: []rbacv1.Subject{
			{
				Kind: "Group",
				Name: tenant,
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "ClusterRole",
			Name:     "view",
			APIGroup: "rbac.authorization.k8s.io",
		},
	}

	_, err := client.RbacV1().RoleBindings(ns).Create(context.TODO(), role, metav1.CreateOptions{})
	return err
}
