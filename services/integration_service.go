package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go-microservice/models"
	"go-microservice/utils"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type IntegrationService struct {
	minioClient *minio.Client
	bucketName  string
}

func NewIntegrationService(endpoint, accessKey, secretKey, bucketName string, useSSL bool) (*IntegrationService, error) {
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	service := &IntegrationService{
		minioClient: minioClient,
		bucketName:  bucketName,
	}

	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return service, nil
}

func (s *IntegrationService) SaveUserToStorage(user *models.User) error {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		userData, err := json.Marshal(user)
		if err != nil {
			utils.HandleError(err, fmt.Sprintf("Failed to marshal user %d", user.ID))
			return
		}

		objectName := fmt.Sprintf("users/%d.json", user.ID)

		_, err = s.minioClient.PutObject(ctx, s.bucketName, objectName, 
			bytes.NewReader(userData), int64(len(userData)), minio.PutObjectOptions{
				ContentType: "application/json",
			})

		if err != nil {
			utils.HandleError(err, fmt.Sprintf("Failed to save user %d to storage", user.ID))
		} else {
			utils.SendNotification(user.ID, fmt.Sprintf("User data saved to storage: %s", objectName))
		}
	}()

	return nil
}

func (s *IntegrationService) GetUserFromStorage(userID int) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectName := fmt.Sprintf("users/%d.json", userID)
	obj, err := s.minioClient.GetObject(ctx, s.bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return data, nil
}

