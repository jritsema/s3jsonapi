package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/jritsema/gotoolbox/web"
	"github.com/jritsema/s3lib"
)

const JSON = "application/json"

var s3Client *s3lib.Client

func getClient() *s3lib.Client {
	config := aws.Config{}

	bucket := os.Getenv("BUCKET")

	region := os.Getenv("AWS_REGION")
	if region != "" {
		config.Region = aws.String(region)
	}

	endpoint := os.Getenv("ENDPOINT")
	if endpoint != "" {
		config.Endpoint = aws.String(endpoint)
	}

	disableSSL := os.Getenv("DISABLE_SSL")
	if disableSSL != "" {
		config.DisableSSL = aws.Bool((disableSSL == "true"))
	}

	forcePathStyle := os.Getenv("FORCE_PATH_STYLE")
	if forcePathStyle != "" {
		config.S3ForcePathStyle = aws.Bool((forcePathStyle == "true"))
	}

	client, err := s3lib.NewClientWithConfig(bucket, config)
	if err != nil {
		panic(err)
	}

	return client
}

func handler(r *http.Request) *web.Response {

	if r.URL.Path == "/" {
		return web.ErrorJSON(http.StatusBadRequest, errors.New("invalid path"), nil)
	}

	switch r.Method {

	case http.MethodPut:
		return put(r, s3Client)

	case http.MethodGet:
		return get(r, s3Client)

	case http.MethodDelete:
		return delete(r, s3Client)
	}

	return web.Empty(http.StatusMethodNotAllowed)
}

// puts json content to s3
func put(r *http.Request, s3 *s3lib.Client) *web.Response {
	log.Printf("PUT s3://%v \n", path.Join(s3.Bucket, r.URL.Path))

	b, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println(err)
		return web.ErrorJSON(500, err, nil)
	}
	reader := bytes.NewReader(b)
	err = s3.PutContent(r.URL.Path, reader, JSON)
	if err != nil {
		log.Println(err)
		return web.ErrorJSON(500, err, nil)
	}
	return web.Empty(http.StatusOK)
}

type KeyList struct {
	Keys []string `json:"keys"`
}

// gets json content from s3
func get(r *http.Request, s3 *s3lib.Client) *web.Response {
	log.Printf("GET s3://%v \n", path.Join(s3.Bucket, r.URL.Path))

	o, err := s3.List(r.URL.Path)
	if err != nil {
		log.Println("ERROR =", err.Error())
		log.Println(err)
		return web.Error(http.StatusInternalServerError, err, nil)
	}

	//404
	if *o.KeyCount == 0 {
		return web.DataJSON(http.StatusNotFound, "key not found", nil)
	}

	//is this a key or a container?
	if *o.KeyCount == 1 {
		s, err := s3.GetString(r.URL.Path)
		if err == nil {
			return &web.Response{
				Status:      http.StatusOK,
				ContentType: "application/json",
				Content:     strings.NewReader(s),
			}
		}
	}

	//do we need to expand?
	if r.URL.Query().Get("expand") == "1" {

		//return a json array with the contents of all keys
		expanded := []string{}
		for _, v := range o.Contents {
			log.Println("expanding", *v.Key)
			s, err := s3.GetString(*v.Key)
			if err != nil {
				return web.ErrorJSON(http.StatusInternalServerError, err, nil)
			}
			expanded = append(expanded, s)
		}
		data := strings.Join(expanded, ",")
		return &web.Response{
			Status:      http.StatusOK,
			ContentType: "application/json",
			Content:     strings.NewReader(fmt.Sprintf("[%v]", data)),
		}
	} else {

		//list keys
		path := r.URL.Path
		if !strings.HasSuffix(r.URL.Path, "/") {
			path = path + "/"
		}

		result := KeyList{Keys: []string{}}
		for _, v := range o.Contents {
			//remove requested path from prefix
			key := strings.Replace("/"+*v.Key, path, "", -1)
			result.Keys = append(result.Keys, key)
		}
		return web.DataJSON(http.StatusOK, result, nil)
	}

	return web.Error(http.StatusBadRequest, errors.New("invalid request"), nil)
}

func delete(r *http.Request, s3 *s3lib.Client) *web.Response {
	log.Printf("DELETE s3://%v \n", path.Join(s3.Bucket, r.URL.Path))

	err := s3.DeleteObject(r.URL.Path)
	if err != nil {
		log.Println(err)
		return web.Error(http.StatusInternalServerError, err, nil)
	}
	return web.Empty(http.StatusOK)
}
