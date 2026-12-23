# Deploy

Unzip into the repo root. Then copy the two config files (kubectl can't read outside a folder):

```sh
cp kong/kong.yml k8s/kong/
cp docker/postgres/init-databases.sql k8s/postgres/
for f in k8s/*/secrets.env.example; do cp -n "$f" "${f%.example}"; done   # then fill them in

kubectl apply -k k8s          # everything
kubectl apply -f k8s/namespace.yaml && kubectl apply -k k8s/auth   # one service
```

- Build: `docker compose -f <your-stack-file> build`, then load or push the images.
- Kong Admin/GUI: `kubectl -n microservices port-forward deploy/kong 8001 8002`
- Rollback: `kubectl -n microservices rollout undo deploy/auth`
- Init SQL runs only on an empty volume; migrate old data with `pg_dumpall`.
