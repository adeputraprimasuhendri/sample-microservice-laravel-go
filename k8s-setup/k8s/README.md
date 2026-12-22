# Deploy

Unzip into the repo root (next to `kong/`, `docker/`, `services/`).

```sh
cp k8s/secrets.env.example k8s/secrets.env    # then fill it in
docker compose -f docker-stack.yml build      # use your stack file's name
kubectl apply -k .
kubectl -n microservices get pods -w
```

- Images: a local cluster needs them loaded (`kind load docker-image`, `minikube image load`).
  A remote one needs them pushed, and `images:` in `kustomization.yaml` updated.
  Use a new tag for every release.
- Kong Admin/GUI: `kubectl -n microservices port-forward deploy/kong 8001 8002`
- Rollback is manual: `kubectl -n microservices rollout undo deploy/auth`
- The init SQL only runs on an empty volume. Existing Swarm data is not moved:
  use `pg_dumpall` and restore.
