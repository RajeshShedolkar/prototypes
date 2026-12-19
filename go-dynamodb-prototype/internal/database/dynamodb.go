
package database

import (
    "context"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/credentials"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func NewDynamoDBClient() (*dynamodb.Client, error) {

    // 1. Load AWS configuration
    cfg, err := config.LoadDefaultConfig(
        context.TODO(),
        config.WithRegion("us-east-1"),
        config.WithCredentialsProvider(
            credentials.NewStaticCredentialsProvider(
                "dummy",
                "dummy",
                "",
            ),
        ),
    )

    if err != nil {
        return nil, err
    }

    // 2. Create DynamoDB client with local endpoint
    client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
        o.BaseEndpoint = aws.String("http://localhost:8000")
    })

    return client, nil
}
