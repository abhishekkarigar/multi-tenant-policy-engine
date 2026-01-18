how to logically group 2 namespaces into one tenanat


# single tenant with 2 namespaces
kubectl label namespace team-a-dev tenant=team-a
kubectl label namespace team-a-prod tenant=team-a

To write a NetworkPolicy for a particular pod, you need to use label selectors to match the target pod and then define specific ingress (inbound) and egress (outbound) rules. Network policies are additive, and once a pod is selected by a policy, all traffic not explicitly allowed will be denied. 

The target pod must have labels assigned to it
Yes, a Kubernetes NetworkPolicy must reside in the same namespace as the pods it targets

apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-from-frontend-only
  namespace: default
spec:
  # 1. Select the target pods (app: backend)
  podSelector:
    matchLabels:
      app: backend
  # 2. Specify policy types (Ingress, Egress, or both)
  policyTypes:
    - Ingress
  # 3. Define ingress rules
  ingress:
    - from:
        # Allow traffic from pods with the label app: frontend in the same namespace
        - podSelector:
            matchLabels:
              app: frontend
        - namespaceSelector:
            matchLabels:
              myspace: tenant-a
      ports:
        # Allow traffic on TCP port 80
        - protocol: TCP
          port: 80


// default-deny

kubectl exec -it nginx-deployment-7bc5c5b746-v6hhz -ntenant-a-ns1 -- timeout 2 bash -c "</dev/tcp/10.42.0.13/53" && echo "Connection Successful" || echo "Connection Failed"
Connection Successful



# multi-tenant-policy-engine
