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

package controller

import (
	"context"
	"time"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	nsxtv1alpha1 "github.com/nsxt-operator/nsxt-security-group-operator/api/v1alpha1"
	"github.com/nsxt-operator/nsxt-security-group-operator/internal/nsxt"
)

const (
	finalizerName = "nsxt.nsxt.vmware.com/finalizer"

	// Condition types
	ConditionTypeReady       = "Ready"
	ConditionTypeProgressing = "Progressing"
)

// NSXTSecurityGroupReconciler reconciles a NSXTSecurityGroup object
type NSXTSecurityGroupReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=nsxt.nsxt.vmware.com,resources=nsxtsecuritygroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=nsxt.nsxt.vmware.com,resources=nsxtsecuritygroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=nsxt.nsxt.vmware.com,resources=nsxtsecuritygroups/finalizers,verbs=update
// +kubebuilder:rbac:groups=core,resources=secrets,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *NSXTSecurityGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the NSXTSecurityGroup instance
	securityGroup := &nsxtv1alpha1.NSXTSecurityGroup{}
	err := r.Get(ctx, req.NamespacedName, securityGroup)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Info("NSXTSecurityGroup resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get NSXTSecurityGroup")
		return ctrl.Result{}, err
	}

	// Get NSX-T credentials
	secretNamespace := securityGroup.Spec.NSXTManagerRef.Namespace
	if secretNamespace == "" {
		secretNamespace = securityGroup.Namespace
	}

	credentials, err := nsxt.GetCredentialsFromSecret(ctx, r.Client, securityGroup.Spec.NSXTManagerRef.Name, secretNamespace)
	if err != nil {
		log.Error(err, "Failed to get NSX-T credentials from secret")
		r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionFalse, "CredentialError", err.Error())
		if updateErr := r.Status().Update(ctx, securityGroup); updateErr != nil {
			log.Error(updateErr, "Failed to update status")
		}
		return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
	}

	// Create NSX-T client
	nsxtClient := nsxt.NewClient(credentials.Host, credentials.Username, credentials.Password, credentials.Insecure)

	// Handle deletion
	if !securityGroup.DeletionTimestamp.IsZero() {
		return r.handleDeletion(ctx, securityGroup, nsxtClient)
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(securityGroup, finalizerName) {
		controllerutil.AddFinalizer(securityGroup, finalizerName)
		if err := r.Update(ctx, securityGroup); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Set progressing condition
	r.setCondition(securityGroup, ConditionTypeProgressing, metav1.ConditionTrue, "Reconciling", "Reconciling security group")
	if err := r.Status().Update(ctx, securityGroup); err != nil {
		log.Error(err, "Failed to update progressing status")
	}

	// Generate ID from resource name if not set
	sgID := securityGroup.Name
	scope := securityGroup.Spec.Scope
	if scope == "" {
		scope = "/infra/domains/default"
	}

	// Check if security group exists in NSX-T
	existing, err := nsxtClient.GetSecurityGroup(scope, sgID)
	if err != nil {
		log.Error(err, "Failed to get security group from NSX-T")
		r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionFalse, "NSXTError", err.Error())
		if updateErr := r.Status().Update(ctx, securityGroup); updateErr != nil {
			log.Error(updateErr, "Failed to update status")
		}
		return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
	}

	// Convert tags
	tags := []nsxt.Tag{}
	for _, tag := range securityGroup.Spec.Tags {
		tags = append(tags, nsxt.Tag{
			Scope: tag.Scope,
			Tag:   tag.Tag,
		})
	}

	// Prepare security group object for NSX-T
	nsxtSG := &nsxt.SecurityGroup{
		ID:          sgID,
		DisplayName: securityGroup.Spec.DisplayName,
		Description: securityGroup.Spec.Description,
		Tags:        tags,
	}

	if existing == nil {
		// Create new security group
		log.Info("Creating security group in NSX-T", "id", sgID)
		created, err := nsxtClient.CreateSecurityGroup(scope, nsxtSG)
		if err != nil {
			log.Error(err, "Failed to create security group in NSX-T")
			r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionFalse, "CreateFailed", err.Error())
			if updateErr := r.Status().Update(ctx, securityGroup); updateErr != nil {
				log.Error(updateErr, "Failed to update status")
			}
			return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
		}

		// Update status with NSX-T ID and path
		securityGroup.Status.NSXTID = created.ID
		securityGroup.Status.NSXTPath = created.Path
		securityGroup.Status.ObservedGeneration = securityGroup.Generation
		r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionTrue, "Created", "Security group created in NSX-T")
		r.setCondition(securityGroup, ConditionTypeProgressing, metav1.ConditionFalse, "Reconciled", "Reconciliation complete")
	} else {
		// Update existing security group
		log.Info("Updating security group in NSX-T", "id", sgID)
		updated, err := nsxtClient.UpdateSecurityGroup(scope, nsxtSG)
		if err != nil {
			log.Error(err, "Failed to update security group in NSX-T")
			r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionFalse, "UpdateFailed", err.Error())
			if updateErr := r.Status().Update(ctx, securityGroup); updateErr != nil {
				log.Error(updateErr, "Failed to update status")
			}
			return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
		}

		// Update status
		securityGroup.Status.NSXTID = updated.ID
		securityGroup.Status.NSXTPath = updated.Path
		securityGroup.Status.ObservedGeneration = securityGroup.Generation
		r.setCondition(securityGroup, ConditionTypeReady, metav1.ConditionTrue, "Updated", "Security group updated in NSX-T")
		r.setCondition(securityGroup, ConditionTypeProgressing, metav1.ConditionFalse, "Reconciled", "Reconciliation complete")
	}

	if err := r.Status().Update(ctx, securityGroup); err != nil {
		log.Error(err, "Failed to update status")
		return ctrl.Result{}, err
	}

	log.Info("Successfully reconciled NSXTSecurityGroup")
	return ctrl.Result{}, nil
}

func (r *NSXTSecurityGroupReconciler) handleDeletion(ctx context.Context, securityGroup *nsxtv1alpha1.NSXTSecurityGroup, nsxtClient *nsxt.Client) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	if controllerutil.ContainsFinalizer(securityGroup, finalizerName) {
		// Delete security group from NSX-T
		sgID := securityGroup.Name
		scope := securityGroup.Spec.Scope
		if scope == "" {
			scope = "/infra/domains/default"
		}

		log.Info("Deleting security group from NSX-T", "id", sgID)
		err := nsxtClient.DeleteSecurityGroup(scope, sgID)
		if err != nil {
			log.Error(err, "Failed to delete security group from NSX-T")
			return ctrl.Result{RequeueAfter: 1 * time.Minute}, err
		}

		// Remove finalizer
		controllerutil.RemoveFinalizer(securityGroup, finalizerName)
		if err := r.Update(ctx, securityGroup); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *NSXTSecurityGroupReconciler) setCondition(securityGroup *nsxtv1alpha1.NSXTSecurityGroup, conditionType string, status metav1.ConditionStatus, reason, message string) {
	condition := metav1.Condition{
		Type:               conditionType,
		Status:             status,
		ObservedGeneration: securityGroup.Generation,
		LastTransitionTime: metav1.Now(),
		Reason:             reason,
		Message:            message,
	}
	meta.SetStatusCondition(&securityGroup.Status.Conditions, condition)
}

// SetupWithManager sets up the controller with the Manager.
func (r *NSXTSecurityGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&nsxtv1alpha1.NSXTSecurityGroup{}).
		Named("nsxtsecuritygroup").
		Complete(r)
}
