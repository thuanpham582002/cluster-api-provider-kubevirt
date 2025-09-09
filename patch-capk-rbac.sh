#!/bin/bash

echo "🔄 Patching CAPK RBAC permissions to support PVC operations..."

# Create a patch file for the ClusterRole
cat > /tmp/capk-rbac-patch.yaml << 'EOF'
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: capk-manager-role
rules:
- apiGroups:
  - ""
  resources:
  - configmaps
  - serviceaccounts
  verbs:
  - delete
  - list
- apiGroups:
  - ""
  resources:
  - persistentvolumeclaims
  verbs:
  - create
  - delete
  - get
  - list
  - patch
  - update
  - watch
- apiGroups:
  - ""
  resources:
  - secrets
  - services
  verbs:
  - create
  - delete
  - get
  - list
  - patch
  - update
  - watch
- apiGroups:
  - apps
  resources:
  - deployments
  verbs:
  - delete
  - list
- apiGroups:
  - cdi.kubevirt.io
  resources:
  - datavolumes
  verbs:
  - get
  - list
  - watch
- apiGroups:
  - cluster.x-k8s.io
  resources:
  - clusters
  - machines
  verbs:
  - get
  - list
  - watch
- apiGroups:
  - infrastructure.cluster.x-k8s.io
  resources:
  - kubevirtclusters
  - kubevirtmachines
  verbs:
  - create
  - delete
  - get
  - list
  - patch
  - update
  - watch
- apiGroups:
  - infrastructure.cluster.x-k8s.io
  resources:
  - kubevirtclusters/status
  - kubevirtmachines/status
  verbs:
  - get
  - patch
  - update
- apiGroups:
  - kubevirt.io
  resources:
  - virtualmachineinstances
  verbs:
  - delete
  - get
- apiGroups:
  - kubevirt.io
  resources:
  - virtualmachines
  verbs:
  - create
  - delete
  - get
  - patch
  - update
- apiGroups:
  - rbac.authorization.k8s.io
  resources:
  - rolebindings
  - roles
  verbs:
  - delete
  - list
EOF

echo "📝 Applying RBAC patch..."
kubectl apply -f /tmp/capk-rbac-patch.yaml

echo "🔄 Restarting CAPK controller to pick up new permissions..."
kubectl rollout restart deployment/capk-controller-manager -n capk-system

echo "⏳ Waiting for controller to be ready..."
kubectl rollout status deployment/capk-controller-manager -n capk-system --timeout=120s

echo "✅ CAPK RBAC permissions updated successfully!"
echo "🔍 Checking controller logs in 10 seconds..."
sleep 10

echo "📋 Recent controller logs:"
kubectl logs -n capk-system -l control-plane=controller-manager --tail=20

echo "🎉 RBAC patch complete! The controller should now be able to manage PVCs."