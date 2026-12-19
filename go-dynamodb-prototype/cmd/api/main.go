
package main

import (
    "context"
    "fmt"
    "log"

    "go-dynamodb-prototype/internal/database"
)

func main() {

    client, err := database.NewDynamoDBClient()
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("DynamoDB client initialized!")

    // Actual database API call
    result, err := client.ListTables(context.TODO(), nil)

    if err != nil {
        log.Fatal("DynamoDB connection failed:", err)
    }

    fmt.Println("Connection successful!")
    fmt.Println("Tables:", result.TableNames)
}
