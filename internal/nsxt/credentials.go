/*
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
*/

package nsxt

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// NSXTCredentials holds NSX-T Manager connection credentials
type NSXTCredentials struct {
	Host     string
	Username string
	Password string
	Insecure bool
}

// GetCredentialsFromSecret reads NSX-T credentials from a Kubernetes secret
func GetCredentialsFromSecret(ctx context.Context, k8sClient client.Client, secretName, secretNamespace string) (*NSXTCredentials, error) {
	secret := &corev1.Secret{}
	err := k8sClient.Get(ctx, types.NamespacedName{
		Name:      secretName,
		Namespace: secretNamespace,
	}, secret)
	if err != nil {
		return nil, fmt.Errorf("failed to get secret %s/%s: %w", secretNamespace, secretName, err)
	}

	// Expected secret keys
	host, ok := secret.Data["host"]
	if !ok || len(host) == 0 {
		return nil, fmt.Errorf("secret %s/%s missing 'host' field", secretNamespace, secretName)
	}

	username, ok := secret.Data["username"]
	if !ok || len(username) == 0 {
		return nil, fmt.Errorf("secret %s/%s missing 'username' field", secretNamespace, secretName)
	}

	password, ok := secret.Data["password"]
	if !ok || len(password) == 0 {
		return nil, fmt.Errorf("secret %s/%s missing 'password' field", secretNamespace, secretName)
	}

	// Optional: insecure flag (defaults to true for self-signed certs)
	insecure := true
	if insecureBytes, ok := secret.Data["insecure"]; ok {
		insecure = string(insecureBytes) == "true"
	}

	return &NSXTCredentials{
		Host:     string(host),
		Username: string(username),
		Password: string(password),
		Insecure: insecure,
	}, nil
}
