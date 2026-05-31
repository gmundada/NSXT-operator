# NSX-T Security Group Operator - Quick Start

This guide will help you quickly get started with the NSX-T Security Group Operator.

## Prerequisites

- Kubernetes cluster (v1.11.3+)
- kubectl configured
- NSX-T Manager with API access
- Go 1.24.6+ (for building)
- Docker (for building container images)

## Quick Installation

### Step 1: Install CRDs

```bash
cd /Users/sf09cs/Developer/NetworkAPI/P09995-My-Operator
make install
```

### Step 2: Create NSX-T Credentials Secret

```bash
kubectl create namespace nsxt-operator-system

cat <<EOF | kubectl apply -f -
apiVersion: v1
kind: Secret
metadata:
  name: nsxt-manager-credentials
  namespace: nsxt-operator-system
type: Opaque
stringData:
  host: "your-nsxt-manager.example.com"
  username: "admin"
  password: "your-password"
  insecure: "true"
EOF
```

### Step 3: Run Locally (Development)

For development/testing, run the operator locally:

```bash
make run
```

### Step 4: Create Your First Security Group

In a new terminal:

```bash
kubectl apply -f config/samples/nsxt_v1alpha1_nsxtsecuritygroup.yaml
```

### Step 5: Verify

```bash
# Check the custom resource
kubectl get nsxtsecuritygroup

# Get detailed status
kubectl describe nsxtsecuritygroup nsxtsecuritygroup-sample

# Check operator logs
# (If running locally, check the terminal where 'make run' is running)
```

## Production Deployment

### Build and Push Image

```bash
# Set your container registry
export IMG=<your-registry>/nsxt-operator:v1.0.0

# Build and push
make docker-build docker-push IMG=$IMG
```

### Deploy to Cluster

```bash
make deploy IMG=$IMG
```

### Verify Deployment

```bash
kubectl get pods -n nsxt-operator-system
kubectl logs -n nsxt-operator-system deployment/nsxt-operator-controller-manager
```

## Example: Create Multiple Security Groups

```yaml
---
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: web-tier
spec:
  displayName: "Web Tier"
  description: "Web application servers"
  tags:
    - scope: "tier"
      tag: "web"
  nsxtManagerRef:
    name: nsxt-manager-credentials
    namespace: nsxt-operator-system
---
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: app-tier
spec:
  displayName: "Application Tier"
  description: "Application servers"
  tags:
    - scope: "tier"
      tag: "application"
  nsxtManagerRef:
    name: nsxt-manager-credentials
    namespace: nsxt-operator-system
---
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: db-tier
spec:
  displayName: "Database Tier"
  description: "Database servers"
  tags:
    - scope: "tier"
      tag: "database"
  nsxtManagerRef:
    name: nsxt-manager-credentials
    namespace: nsxt-operator-system
```

## Troubleshooting

### Check Operator Status

```bash
kubectl get pods -n nsxt-operator-system
kubectl describe pod -n nsxt-operator-system <pod-name>
```

### View Logs

```bash
kubectl logs -n nsxt-operator-system deployment/nsxt-operator-controller-manager -f
```

### Common Issues

**Issue**: SecurityGroup not created in NSX-T

**Solutions**:
1. Verify NSX-T credentials in secret
2. Check operator logs for errors
3. Verify NSX-T Manager is reachable from cluster
4. Ensure NSX-T user has proper permissions

**Issue**: CRD validation errors

**Solutions**:
1. Ensure all required fields are provided (displayName, nsxtManagerRef)
2. Check field format (displayName must be 1-255 characters)
3. Verify secret reference is correct

## Clean Up

```bash
# Delete all security group instances
kubectl delete nsxtsecuritygroup --all

# Uninstall the operator
make undeploy

# Remove CRDs
make uninstall
```

## Next Steps

- Read the [full README](README.md) for detailed documentation
- Explore the [API reference](api/v1alpha1/nsxtsecuritygroup_types.go)
- Check the [samples](config/samples/) directory for more examples
- Customize the operator for your environment

## Support

For issues and questions:
- Check the operator logs
- Review NSX-T Manager logs
- Verify network connectivity between cluster and NSX-T Manager
- Ensure proper RBAC permissions in both Kubernetes and NSX-T
