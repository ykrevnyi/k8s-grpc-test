# gRPC Load Balancing Test with Istio

```bash
make build
make push
make build-push
make deploy
```

## Test

```bash
kubectl port-forward svc/http-client -n yk-grpc-test 8080:8080

curl http://localhost:8080/call-multiple?count=1000
```
