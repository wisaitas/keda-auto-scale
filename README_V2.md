# kind create

```bash
kind create cluster --name keda-auto-scale # general kind
or
kind create cluster --name keda-auto-scale --config deployment/kind/kind-config.yaml # kind with port mapping
or
helm install keda kedacore/keda \
  --namespace keda \
  --create-namespace \
  --version 2.14.0 \
  --wait
```

# teardown

```bash
lsof -ti:8080 | xargs kill -9
kind delete cluster --name keda-auto-scale
docker rm -f $(docker ps -aq)
helm repo remove kedacore
kind delete cluster --name keda-auto-scale
```

# build image

```bash
docker build -t appv2:1.0.0 -f deployment/docker/appv2/Dockerfile .
```

# load image to kind

```bash
kind load docker-image appv2:1.0.0 --name keda-auto-scale
```

# kind check images

```bash
kind get nodes --name keda-auto-scale

docker exec -it keda-auto-scale-control-plane ctr -n k8s.io images list
or
docker exec -it keda-auto-scale-control-plane \
  ctr -n k8s.io images list -q
```

# apply

```bash
kubectl apply -f deployment/k8s/appv2/
```

# install keda using helm

```bash
helm repo add kedacore https://kedacore.github.io/charts

helm repo list

helm repo update

helm install <release_name> <repo-name>/<chart_name> --namespace <namespace> --create-namespace
helm install keda kedacore/keda --namespace keda --create-namespace
helm install http-add-on kedacore/keda-add-ons-http --namespace keda
or
helm install http-add-on kedacore/keda-add-ons-http \
  --namespace keda \
  --wait \
  --timeout 5m

kubectl get pods -n keda
```

# apply scaledobject

```bash
kubectl apply -f deployment/k8s/keda/httpscaledobject.yaml
kubectl get httpscaledobject
kubectl describe httpscaledobject appv2-http-scaledobject

kubectl get pods -w
kubectl get hpa
```

# load test

```bash
kubectl port-forward -n keda svc/keda-add-ons-http-interceptor-proxy 8080:8080
k6 run loadtest/soak-50rps.js
```

# logs

```bash
kubectl logs -l app=appv2 --tail=10 --prefix
```

# flow

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ HTTP Request
       ▼
┌──────────────────────────────┐
│  Interceptor Proxy (KEDA)    │  ◄─ ตัวนี้รับ request ก่อน
│  - Queue requests            │
│  - Monitor traffic           │
│  - Trigger scaling           │
└──────┬───────────────────────┘
       │
       │ Scale Signal ────────► KEDA Operator ──► Scale Deployment
       │
       ▼
┌──────────────────────────────┐
│     appv2 Service            │
│  (Pods: 0-10)                │
└──────────────────────────────┘
```
