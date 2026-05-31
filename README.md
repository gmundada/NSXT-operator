# NSX-T Security Group Operator

A Kubernetes operator for managing NSX-T security groups through Kubernetes custom resources.

## Description

This operator enables you to manage VMware NSX-T security groups declaratively using Kubernetes manifests. It watches for `NSXTSecurityGroup` custom resources and automatically creates, updates, or deletes the corresponding security groups in NSX-T Manager.

### Features

- **Declarative Management**: Define NSX-T security groups as Kubernetes resources
- **Automatic Synchronization**: Operator ensures NSX-T state matches Kubernetes desired state
- **Secret-based Credentials**: Securely store NSX-T Manager credentials in Kubernetes secrets
- **Full Lifecycle Management**: Create, update, and delete security groups
- **Status Reporting**: Track security group state with Kubernetes conditions
- **Tag Support**: Apply tags to security groups for better organization

## Getting Started

### Prerequisites
- go version v1.24.6+
- docker version 17.03+
- kubectl version v1.11.3+
- Access to a Kubernetes v1.11.3+ cluster
- NSX-T Manager 3.x or 4.x with API access

## Installation

### 1. Create NSX-T Credentials Secret

First, create a Kubernetes secret containing your NSX-T Manager credentials:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: nsxt-manager-credentials
  namespace: nsxt-operator-system
type: Opaque
stringData:
  host: "nsxt-manager.example.com"  # NSX-T Manager hostname or IP
  username: "admin"                   # NSX-T username
  password: "your-password-here"      # NSX-T password
  insecure: "true"                    # Skip TLS verification (true/false)
```

Apply the secret:

```sh
kubectl create namespace nsxt-operator-system
kubectl apply -f config/samples/nsxt-credentials-secret.yaml
```

### 2. Install the Operator

**Install the CRDs into the cluster:**

```sh
make install
```

**Build and push your image to a registry:**

```sh
make docker-build docker-push IMG=<your-registry>/nsxt-operator:v1.0.0
```

**Deploy the operator to the cluster:**

```sh
make deploy IMG=<your-registry>/nsxt-operator:v1.0.0
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin privileges.

### 3. Create a Security Group

Create a `NSXTSecurityGroup` resource:

```yaml
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: web-servers
  namespace: default
spec:
  displayName: "Web Servers Security Group"
  description: "Security group for web server VMs"
  tags:
    - scope: "environment"
      tag: "production"
    - scope: "tier"
      tag: "web"
  scope: "/infra/domains/default"
  nsxtManagerRef:
    name: nsxt-manager-credentials
    namespace: nsxt-operator-system
```

Apply the resource:

```sh
kubectl apply -f config/samples/nsxt_v1alpha1_nsxtsecuritygroup.yaml
```

### 4. Verify the Security Group

Check the status:

```sh
kubectl get nsxtsecuritygroup web-servers -o yaml
```

You should see the status with the NSX-T ID and conditions:

```yaml
status:
  conditions:
  - type: Ready
    status: "True"
    reason: Created
    message: Security group created in NSX-T
  nsxtId: web-servers
  nsxtPath: /infra/domains/default/groups/web-servers
  observedGeneration: 1
```

## Usage

### NSXTSecurityGroup Spec Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `displayName` | string | Yes | Display name in NSX-T (1-255 characters) |
| `description` | string | No | Description of the security group (max 1024 characters) |
| `tags` | []Tag | No | List of tags to apply |
| `scope` | string | No | NSX-T scope path (default: `/infra/domains/default`) |
| `nsxtManagerRef` | SecretReference | Yes | Reference to credentials secret |

### Tag Structure

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `scope` | string | No | Tag scope |
| `tag` | string | Yes | Tag value |

### SecretReference Structure

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Name of the secret |
| `namespace` | string | No | Namespace of the secret (defaults to CR namespace) |

### Secret Format

The NSX-T credentials secret must contain these keys:

| Key | Required | Description |
|-----|----------|-------------|
| `host` | Yes | NSX-T Manager hostname or IP |
| `username` | Yes | NSX-T API username |
| `password` | Yes | NSX-T API password |
| `insecure` | No | Skip TLS verification (default: true) |

## Examples

### Basic Security Group

```yaml
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: app-servers
spec:
  displayName: "Application Servers"
  description: "Security group for application tier"
  nsxtManagerRef:
    name: nsxt-manager-credentials
    namespace: nsxt-operator-system
```

### Security Group with Tags

```yaml
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: database-servers
spec:
  displayName: "Database Servers"
  description: "Security group for database tier"
  tags:
    - scope: "environment"
      tag: "production"
    - scope: "tier"
      tag: "database"
    - scope: "compliance"
      tag: "pci-dss"
  nsxtManagerRef:
    name: nsxt-manager-credentials
```

### Custom Scope

```yaml
apiVersion: nsxt.nsxt.vmware.com/v1alpha1
kind: NSXTSecurityGroup
metadata:
  name: custom-sg
spec:
  displayName: "Custom Domain Security Group"
  scope: "/infra/domains/custom-domain"
  nsxtManagerRef:
    name: nsxt-manager-credentials
```

## Monitoring

### Check Status

```sh
# List all security groups
kubectl get nsxtsecuritygroup

# Get detailed status
kubectl describe nsxtsecuritygroup <name>

# View conditions
kubectl get nsxtsecuritygroup <name> -o jsonpath='{.status.conditions}'
```

### Status Conditions

The operator reports these condition types:

- **Ready**: Security group is successfully created/updated in NSX-T
- **Progressing**: Reconciliation is in progress

### Troubleshooting

View operator logs:

```sh
kubectl logs -n nsxt-operator-system deployment/nsxt-operator-controller-manager
```

Common issues:

1. **CredentialError**: Check that the secret exists and contains all required fields
2. **NSXTError**: Verify NSX-T Manager connectivity and credentials
3. **CreateFailed/UpdateFailed**: Check NSX-T Manager logs for API errors

## Uninstall

**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**Delete the APIs(CRDs) from the cluster:**

```sh
make uninstall
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Development

### Running locally

Run the operator locally against a Kubernetes cluster:

```sh
make install
make run
```

### Running tests

```sh
make test
```

### Building

```sh
make build
```

## Project Distribution

### By providing a bundle with all YAML files

1. Build the installer:

```sh
make build-installer IMG=<your-registry>/nsxt-operator:tag
```

2. Users can install using:

```sh
kubectl apply -f https://raw.githubusercontent.com/<org>/nsxt-operator/<tag>/dist/install.yaml
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
