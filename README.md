# go-aws

A serverless authentication API written in Go and deployed with the AWS CDK, also in Go. API Gateway routes requests to a single Lambda function that registers users in DynamoDB, issues JWTs on login, and protects a route with JWT middleware.

I built this while following the go-aws course on Frontend Masters. It is a learning project, not production-ready; see [Limitations](#limitations).

## Architecture

```text
Client ──> API Gateway (REST) ──> Lambda (Go, provided.al2023) ──> DynamoDB (userTable)
                                                   └──> Secrets Manager (JWT signing key)
```

| Resource | Details |
| --- | --- |
| API Gateway | REST API with `/register`, `/login`, and `/protected`, deployed to the `prod` stage |
| Lambda | One Go binary that routes on the request path |
| DynamoDB | `userTable`, with `username` as the partition key |
| Secrets Manager | The JWT signing key, randomly generated on the first deployment |

The stack also grants the function read and write access to the table and read access to the secret. The function loads the secret once, when it starts.

## Project structure

```text
app.go              CDK stack: table, function, API, and routes
cdk.json            CDK configuration
lamda/              Lambda function (a separate Go module)
├── main.go         Entry point and routing
├── api/            Register and login handlers
├── app/            Dependency wiring
├── database/       DB interface and DynamoDB implementation
├── middleware/     JWT validation
├── types/          User model, password hashing, and token creation
└── Makefile        Builds and zips the Linux binary
```

## Requirements

- Go 1.26.5 or newer
- Node.js and the [AWS CDK CLI](https://docs.aws.amazon.com/cdk/v2/guide/getting-started.html) (`npm install -g aws-cdk`)
- An AWS account with credentials configured locally
- `make` and `zip`

## Deploying

Deploy to `us-east-1`: the function's DynamoDB client is hard-coded to that region. Deploying creates AWS resources that may incur charges.

1. Build the function. The stack reads `lamda/function.zip`, so this must run before any `cdk` command and again after each change to the function:

   ```sh
   make -C lamda build
   ```

2. Bootstrap the account and region, only needed once:

   ```sh
   cdk bootstrap aws://<account-id>/us-east-1
   ```

3. Deploy the stack:

   ```sh
   cdk deploy
   ```

The API URL is printed as a stack output when the deployment finishes.

## API

| Method | Path | Description |
| --- | --- | --- |
| POST | `/register` | Create a user; returns `409` if the username is taken |
| POST | `/login` | Check the password and return an access token, valid for one hour; returns `401` if the username or password is wrong |
| GET | `/protected` | Example route that requires a valid token; returns `401` without one |

Set `API_URL` to the stack output, without the trailing slash:

```sh
API_URL=https://<api-id>.execute-api.us-east-1.amazonaws.com/prod

curl -X POST "$API_URL/register" \
  -H 'Content-Type: application/json' \
  -d '{"username":"gopher","password":"my-password"}'

curl -X POST "$API_URL/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"gopher","password":"my-password"}'
# {"access_token": "<token>"}

curl "$API_URL/protected" -H 'Authorization: Bearer <token>'
# this is a secret path
```

## Tests

```sh
cd lamda && go test ./...
```

## Useful commands

```sh
cdk synth     # generate the CloudFormation template
cdk diff      # compare the deployed stack with the local code
cdk deploy    # deploy the stack
cdk destroy   # delete the stack
```

`cdk destroy` keeps `userTable`, the function's log group, and the API Gateway CloudWatch role. Delete them manually if you no longer need them. The table name is fixed, so a leftover `userTable` makes the next deployment fail.

## Limitations

- The JWT signing key is not rotated automatically. After changing it, running function instances keep the old key until they restart.
- CORS allows any origin.
- Automated tests cover login, registration errors, and the JWT middleware, but not DynamoDB access or the CDK stack.
