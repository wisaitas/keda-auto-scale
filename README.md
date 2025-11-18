# kind create

```bash
kind create cluster --name keda-auto-scale # general kind
or
kind create cluster --name keda-auto-scale --config deployment/kind/kind-config.yaml # kind with port mapping
```

# teardown

```bash
kind delete cluster --name keda-auto-scale
docker rm -f $(docker ps -aq)
```

# build image

```bash
docker build -t app:1.0.0 -f deployment/docker/app/Dockerfile .
```

# load image to kind

```bash
kind load docker-image app:1.0.0 --name keda-auto-scale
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

kubectl apply -f deployment/k8s/app/

kubectl apply -f deployment/k8s/prometheus/

# logs

kubectl logs -l app=app --tail=10 --prefix

kubectl logs -l app=prometheus --tail=50
