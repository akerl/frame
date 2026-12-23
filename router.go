package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"math/rand"
	"net/http"
	"time"

	"github.com/akerl/go-lambda/apigw/events"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

//go:embed assets/index.html
var indexFile string

//go:embed assets/favicon.ico
var faviconFile []byte

var indexHeaders = map[string]string{"Content-Type": "text/html; charset=utf-8"}
var faviconHeaders = map[string]string{"Content-Type": "image/x-icon"}

func indexHandler(_ events.Request) (events.Response, error) {
	return events.Response{
		StatusCode: http.StatusOK,
		Body:       indexFile,
		Headers:    indexHeaders,
	}, nil
}

func faviconHandler(_ events.Request) (events.Response, error) {
	return events.Response{
		StatusCode:      http.StatusOK,
		Body:            base64.StdEncoding.EncodeToString(faviconFile),
		Headers:         faviconHeaders,
		IsBase64Encoded: true,
	}, nil
}

func randomHandler(_ events.Request) (events.Response, error) {
	client, err := getClient()
	if err != nil {
		return events.Fail("failed to load s3 client")
	}

	i, err := getImages(client)
	if err != nil {
		return events.Fail("failed to list images")
	}

	rand.Seed(time.Now().Unix())

	pc := s3.NewPresignClient(client)
	objReq, err := pc.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: &c.ImageBucket,
		Key:    &i[rand.Intn(len(i))],
	})
	if err != nil {
		return events.Fail("Failed to load signed url")
	}
	return events.Redirect(objReq.URL, http.StatusSeeOther)
}

func getClient() (*s3.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, err
	}

	return s3.NewFromConfig(cfg), nil
}

func getImages(client *s3.Client) ([]string, error) {
	paginator := s3.NewListObjectsV2Paginator(
		client,
		&s3.ListObjectsV2Input{Bucket: &c.ImageBucket},
	)
	images := []string{}

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(context.TODO())
		if err != nil {
			return []string{}, err
		}
		for _, obj := range page.Contents {
			images = append(images, *obj.Key)
		}
	}
	return images, nil
}
