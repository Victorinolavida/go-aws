package app

import (
	"context"
	"errors"
	"fmt"
	"lamda/api"
	"lamda/database"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type App struct {
	ApiHandler api.ApiHandler
	JWTSecret  []byte
}

func NewApp() App {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-east-1")) //TODO: check region
	if err != nil {
		panic(fmt.Errorf("unable to load SDK config: %w", err))
	}
	jwtSecret, err := loadJWTSecret(ctx, cfg)
	if err != nil {
		panic(fmt.Errorf("unable to load JWT secret: %w", err))
	}
	db := database.NewDynamoDBClient(cfg)
	return App{
		ApiHandler: api.NewApiHandler(db, jwtSecret),
		JWTSecret:  jwtSecret,
	}
}

// loadJWTSecret reads the signing key from Secrets Manager. The CDK stack sets
// JWT_SECRET_ARN.
func loadJWTSecret(ctx context.Context, cfg aws.Config) ([]byte, error) {
	arn := os.Getenv("JWT_SECRET_ARN")
	if arn == "" {
		return nil, errors.New("JWT_SECRET_ARN is not set")
	}
	out, err := secretsmanager.NewFromConfig(cfg).GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(arn),
	})
	if err != nil {
		return nil, err
	}
	secret := aws.ToString(out.SecretString)
	if secret == "" {
		return nil, errors.New("secret is empty")
	}
	return []byte(secret), nil
}
