package k8s

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func EnforceRBAC(client *kubernetes.Clientset, ns string, tenantID string) error {
	saName := tenantID + "-sa"
	roleName := tenantID + "-admin-role"
	ctx := context.Background()

	// 1. Create the ServiceAccount (The Identity)
	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      saName,
			Namespace: ns,
		},
	}
	_, _ = client.CoreV1().ServiceAccounts(ns).Create(ctx, sa, metav1.CreateOptions{})

	// 2. Define the Role (The Permissions)
	role := &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Name: roleName, Namespace: ns},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{"", "apps", "networking.k8s.io"},
				Resources: []string{"pods", "deployments", "services", "ingresses"},
				Verbs:     []string{"*"}, // "Admin" power within this namespace
			},
		},
	}
	_, _ = client.RbacV1().Roles(ns).Update(ctx, role, metav1.UpdateOptions{})

	// 3. Create the RoleBinding (The Bridge)
	binding := &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name:      tenantID + "-binding",
			Namespace: ns,
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      saName,
				Namespace: ns, // MUST specify namespace for SAs
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "Role",
			Name:     roleName,
			APIGroup: "rbac.authorization.k8s.io",
		},
	}
	_, err := client.RbacV1().RoleBindings(ns).Update(ctx, binding, metav1.UpdateOptions{})

	return err
}

/*func AllowSystemAccess(client *kubernetes.Clientset, tenant string, ns string) error {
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
*/
