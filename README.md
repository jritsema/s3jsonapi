# s3jsonapi

An HTTP server that exposes an S3-compatible bucket as a simple JSON key/value API (CRUDL). Works with AWS S3 and any S3-compatible API including Minio, Backblaze, Cloudflare R2, and others. No authentication — intended for local development and testing.

## Use Cases

- **Prototyping** — need persistence fast without spinning up a database; if you already have S3 credentials, you're done
- **Serverless/edge apps** — want a simple persistence layer without managing infrastructure
- **Config/feature flag storage** — store and update JSON blobs by key, readable and writable via plain curl
- **Small tools and scripts** — need shared state between processes or machines without standing up a server
- **S3-already-in-the-stack** — if S3 is already there, this gives you a clean HTTP interface for free

## Configuration

| Variable | Description | Required |
|---|---|---|
| `BUCKET` | S3 bucket name | yes |
| `AWS_REGION` | AWS region | yes |
| `AWS_ACCESS_KEY_ID` | AWS access key | yes |
| `AWS_SECRET_ACCESS_KEY` | AWS secret key | yes |
| `ENDPOINT` | Custom S3 endpoint URL | no |
| `DISABLE_SSL` | Set `true` to disable SSL | no |
| `FORCE_PATH_STYLE` | Set `true` for path-style URLs | no |
| `PORT` | HTTP port (default: `8080`) | no |

## Running

**AWS S3**

```sh
make build

BUCKET=my-bucket \
  AWS_REGION=us-east-1 \
  AWS_ACCESS_KEY_ID=xyz \
  AWS_SECRET_ACCESS_KEY=xyz \
  ./app
```

**Minio / other S3-compatible**

```sh
make build

BUCKET=my-bucket \
  AWS_REGION=us-east-1 \
  AWS_ACCESS_KEY_ID=xyz \
  AWS_SECRET_ACCESS_KEY=xyz \
  ENDPOINT=http://minio.server.com:9000 \
  DISABLE_SSL=true \
  FORCE_PATH_STYLE=true \
  ./app
```

## API

### Write

```sh
curl -X PUT http://localhost:8080/prefix/key -d '{"foo":"bar"}'
```

Stores the JSON body at `s3://bucket/prefix/key`.

### Read

```sh
curl http://localhost:8080/prefix/key
# {"foo":"bar"}
```

### Delete

```sh
curl -X DELETE http://localhost:8080/prefix/key
```

### List

```sh
curl http://localhost:8080/prefix/
# {"keys":["key1","key2"]}
```

Add `?expand=1` to return the full contents of all keys as a JSON array:

```sh
curl http://localhost:8080/prefix/?expand=1
# [{"foo":"bar"},{"bar":"baz"}]
```

## Development

```
make build         build a binary
make test          run unit tests
make vet           vet code
make start         build and run locally (with live reload)
make dockerbuild   build docker image
make push          push to origin and trigger remote build
```
