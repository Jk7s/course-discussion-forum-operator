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
limiions under the License.
*/

package controller

import (
	"context"
	"fmt"

	appsv1 "klu.edu/course-discussion-forum-operator/operator/api/v1"

	appsv1k8s "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// CourseForumReconciler reconciles a CourseForum object.
type CourseForumReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.klu.edu,resources=courseforums,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.klu.edu,resources=courseforums/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.klu.edu,resources=courseforums/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch

func (r *CourseForumReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Read the CourseForum resource.
	forum := &appsv1.CourseForum{}
	if err := r.Get(ctx, req.NamespacedName, forum); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	labels := map[string]string{
		"app": forum.Name,
	}

	// Create the Deployment if it does not exist.
	deployment := &appsv1k8s.Deployment{}
	err := r.Get(ctx, req.NamespacedName, deployment)

	if apierrors.IsNotFound(err) {
		replicas := forum.Spec.Replicas

		deployment = &appsv1k8s.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      forum.Name,
				Namespace: forum.Namespace,
			},
			Spec: appsv1k8s.DeploymentSpec{
				Replicas: &replicas,
				Selector: &metav1.LabelSelector{
					MatchLabels: labels,
				},
				Template: corev1.PodTemplateSpec{
					ObjectMeta: metav1.ObjectMeta{
						Labels: labels,
					},
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name:  "forum",
								Image: forum.Spec.Image,
								Ports: []corev1.ContainerPort{
									{ContainerPort: 8080},
								},
							},
						},
					},
				},
			},
		}

		if err := controllerutil.SetControllerReference(forum, deployment, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Create(ctx, deployment); err != nil {
			return ctrl.Result{}, err
		}
		logger.Info("Created Deployment", "name", deployment.Name)

	} else if err != nil {
		return ctrl.Result{}, err
	} else {
		// Update the image without changing replicas.
		// This allows the HPA to manage replicas later.
		if len(deployment.Spec.Template.Spec.Containers) == 0 {
			deployment.Spec.Template.Spec.Containers = []corev1.Container{
				{Name: "forum"},
			}
		}

		deployment.Spec.Template.Spec.Containers[0].Image = forum.Spec.Image

		if err := controllerutil.SetControllerReference(forum, deployment, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Update(ctx, deployment); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Create or update the Service.
	service := &corev1.Service{}
	err = r.Get(ctx, req.NamespacedName, service)

	if apierrors.IsNotFound(err) {
		service = &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      forum.Name,
				Namespace: forum.Namespace,
			},
			Spec: corev1.ServiceSpec{
				Selector: labels,
				Ports: []corev1.ServicePort{
					{
						Port:       80,
						TargetPort: intstr.FromInt32(8080),
					},
				},
			},
		}

		if err := controllerutil.SetControllerReference(forum, service, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Create(ctx, service); err != nil {
			return ctrl.Result{}, err
		}
		logger.Info("Created Service", "name", service.Name)

	} else if err != nil {
		return ctrl.Result{}, err
	} else {
		service.Spec.Selector = labels
		service.Spec.Ports = []corev1.ServicePort{
			{
				Port:       80,
				TargetPort: intstr.FromInt32(80),
			},
		}

		if err := controllerutil.SetControllerReference(forum, service, r.Scheme); err != nil {
			return ctrl.Result{}, err
		}

		if err := r.Update(ctx, service); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Read the latest Deployment state for the status.
	if err := r.Get(ctx, req.NamespacedName, deployment); err != nil {
		return ctrl.Result{}, err
	}

	ready := deployment.Status.ReadyReplicas > 0
	url := fmt.Sprintf("http://%s.%s.svc.cluster.local", forum.Name, forum.Namespace)

	// Update status only when values have changed.
	if forum.Status.Ready != ready || forum.Status.URL != url {
		forum.Status.Ready = ready
		forum.Status.URL = url

		if err := r.Status().Update(ctx, forum); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *CourseForumReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1.CourseForum{}).
		Owns(&appsv1k8s.Deployment{}).
		Owns(&corev1.Service{}).
		Named("courseforum").
		Complete(r)
}
