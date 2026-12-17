package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

func generateUrl(file_key string) (string, error) {
	if err := godotenv.Load(); err != nil {
		slog.Error("failed_to_load_env", "error", err.Error())
		return "", err
	}
	bucketName := os.Getenv("BUCKET_NAME")
	accountId := os.Getenv("ACCOUNT_ID")
	accessKeyId := os.Getenv("ACCESS_KEY")
	accessKeySecret := os.Getenv("SECRET_ACCESS_KEY")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")), config.WithRegion("auto"))
	if err != nil {
		slog.Error("bucket_error", "error", err.Error())
		return "", err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountId))
	})
	presignClient := s3.NewPresignClient(client)
	presignResult, err := presignClient.PresignPutObject(context.TODO(), &s3.PutObjectInput{Bucket: aws.String(bucketName), Key: aws.String(file_key)})
	if err != nil {
		slog.Error("ps_url_error", "error", err.Error())
		return "", err
	}
	return presignResult.URL, nil
}
