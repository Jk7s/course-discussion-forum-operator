# Course Discussion Forum Operator

A Kubernetes operator project built using Kubebuilder. This project demonstrates custom resource management, reconciliation, Helm packaging, multi-cluster orchestration, autoscaling, and a developer portal.

## Repository Structure

- `cluster/` – KIND cluster configuration
- `operator/` – Kubebuilder API, controller, tests, and manifests
- `charts/courseforum-operator/` – Helm chart
- `multicluster/` – Karmada configuration and policies
- `autoscaling/` – HPA configuration
- `backstage/` – Backstage portal
- `docs/` – Architecture, evidence, screenshots, and report

## Prerequisites

Go, Docker, kubectl, KIND, Kubebuilder, and Helm.

## Part 1 – KIND Cluster

The project cluster uses one control-plane node and two worker nodes.

From the repository root:

```bash
kind create cluster --name project14 --config cluster/kind.yaml
kubectl config use-context kind-project14
kubectl get nodes
```

## Part 2 – CourseForum Operator

The `CourseForum` custom resource contains a title, container image, and replica count. The controller reconciles Deployments and Services, sets owner references, and updates readiness and URL status.

Run tests from the operator directory:

```bash
cd operator
make manifests
make test
make install
```

Start the controller with `make run` in one terminal.

In another terminal, from the repository root, apply the sample:

```bash
kubectl apply -f operator/config/samples/apps_v1_courseforum.yaml
kubectl get courseforum,deploy,svc,pods
```

The operator mechanics were tested with a temporary Nginx image. This validates reconciliation and resource lifecycle behavior; it is not the final discussion forum application with PostgreSQL.

## Part 3 – Validation and Helm

The CourseForum CRD validates:
- Title length: 3–40 characters
- Replicas: minimum 1, maximum 5

The CRD also provides Ready and URL printer columns.

Validate and render the chart from the repository root:

```bash
helm lint charts/courseforum-operator
helm template courseforum-operator charts/courseforum-operator
```

Build the operator image from the operator directory:

```bash
cd operator
make docker-build IMG=courseforum-operator:v0.1.0
```

Load the image into the project KIND cluster:

```bash
kind load docker-image courseforum-operator:v0.1.0 --name project14
```

Install the chart from the operator directory:

```bash
helm install courseforum-operator ../charts/courseforum-operator \
  --namespace default \
  --set manager.image.repository=courseforum-operator \
  --set manager.image.tag=v0.1.0 \
  --set manager.image.pullPolicy=IfNotPresent \
  --take-ownership
```

Verify the release and resources:

```bash
helm status courseforum-operator -n default
kubectl get deployments,pods,services -n default
kubectl get courseforum courseforum-sample -n default
```

The chart lint, template rendering, image loading, Helm installation, and running controller were verified on the existing `project14` KIND cluster. A fresh-cluster Helm installation has not yet been independently verified.

## Remaining Project Parts

- Part 4 – Multi-cluster deployment using Karmada
- Part 5 – Horizontal Pod Autoscaling
- Part 6 – Backstage developer portal

Evidence logs and screenshots are stored in `docs/evidence/` and `docs/screenshots/`.
