package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"log/slog"
	"os"
)

func UploadCheck(file_key string) (bool, error) {
	bucket := os.Getenv("BUCKET_NAME")
	accountId := os.Getenv("ACCOUNT_ID")
	accessKeyId := os.Getenv("ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("SECRET_ACCESS_KEY")
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")), config.WithRegion("auto"))
	if err != nil {
		slog.Error("config_error", "error", err.Error())
		return false, err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountId))
	})
	_, clientErr := client.HeadObject(context.TODO(), &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(file_key)})
	if clientErr != nil {
		var apiError smithy.APIError
		if errors.As(clientErr, &apiError) {
			switch apiError.ErrorCode() {
			case "NotFound", "NoSuchKey":
				return false, nil
			}
		}
		slog.Error("head_object_error", "key", file_key, "error", clientErr.Error())
		return false, clientErr
	}
	return true, nil
}
