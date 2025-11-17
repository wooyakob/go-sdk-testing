package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/couchbase/gocb/v2"
	"github.com/joho/godotenv"
)

type Customer struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Company string `json:"company"`
}

func getEnvOrFail(key string) string {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		log.Fatalf("missing required env var: %s", key)
	}
	return val
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using existing environment")
	}

	connectionString := "couchbases://cb.u2obv5xcjf24nuc.cloud.couchbase.com"
	bucketName := "golang-testing"
	username := "jacob-remote-access"
	password := getEnvOrFail("CB_PASSWORD")

	// Capella requires mandatory use of Transport Layer Security. Go SDK v. 2.5+ the standard cert
	// required to connect to a Capella cluster is auto included
	options := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: username,
			Password: password,
		},
	}

	// Set preconfigured profile called wan dev to help avoid latency issues when accessing Capella
	// from a different Wide Area Network or Availability Zone (your laptop)
	if err := options.ApplyProfile(gocb.ClusterConfigProfileWanDevelopment); err != nil {
		log.Fatal(err)
	}

	// Initialize connection
	cluster, err := gocb.Connect(connectionString, options)
	if err != nil {
		log.Fatal(err)
	}

	// Access Bucket post successful authentication
	bucket := cluster.Bucket(bucketName)

	err = bucket.WaitUntilReady(5*time.Second, nil)
	if err != nil {
		log.Fatal(err)
	}

	// Add and Retrieve Documents
	// Collections are supported, introduced in 7.0
	// Documents can be grouped by theme, according to a specified Scope
	col := bucket.Scope("november").Collection("seventeen")

	// Data Operations
	// Create and Store a Document
	_, err = col.Upsert("c:Jake",
		Customer{
			ID:      1,
			Name:    "Jake",
			Email:   "jake@email.com",
			Company: "Couchbase",
		}, nil)
	if err != nil {
		log.Fatal(err)
	}

	// Retrieve Created Document
	getResult, err := col.Get("c:Jake", nil)
	if err != nil {
		log.Fatal(err)
	}

	var inCustomer Customer
	err = getResult.Content(&inCustomer)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Customer: %v\n", inCustomer)

	// Perform SQL++ Query
	// Performed by invoking Cluster.Query() or Scope.Query
	// Cluster level queries require the fully qualified keyspace
	// Scope level only require a Collection name
	inventoryScope := bucket.Scope("november")
	queryResult, err := inventoryScope.Query(
		"SELECT * FROM seventeen WHERE ID = 1",
		&gocb.QueryOptions{},
	)
	if err != nil {
		log.Fatal(err)
	}

	// Print each found Row
	for queryResult.Next() {
		var result map[string]interface{}
		if err := queryResult.Row(&result); err != nil {
			log.Fatal(err)
		}
		fmt.Println(result)
	}

	if err := queryResult.Err(); err != nil {
		log.Fatal(err)
	}
}
