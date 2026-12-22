package services

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"sigs.k8s.io/aws-load-balancer-controller/v3/pkg/aws/provider"
)

type CognitoIdp interface {
	DescribeUserPool(ctx context.Context, input *cognitoidentityprovider.DescribeUserPoolInput) (*cognitoidentityprovider.DescribeUserPoolOutput, error)
	// wrapper to ListUserPools API, which aggregates paged results into list.
	ListUserPoolsAsList(ctx context.Context, input *cognitoidentityprovider.ListUserPoolsInput) ([]types.UserPoolDescriptionType, error)
	ListUserPoolClients(ctx context.Context, input *cognitoidentityprovider.ListUserPoolClientsInput) (*cognitoidentityprovider.ListUserPoolClientsOutput, error)
}

func NewCognitoIdp(awsClientsProvider provider.AWSClientsProvider) CognitoIdp {
	return &cognitoIdpClient{
		awsClientsProvider: awsClientsProvider,
	}
}

type cognitoIdpClient struct {
	awsClientsProvider provider.AWSClientsProvider
}

func (c *cognitoIdpClient) getClient(ctx context.Context, operation string) (*cognitoidentityprovider.Client, error) {
	return c.awsClientsProvider.GetCognitoIdpClient(ctx, operation)
}

func (c *cognitoIdpClient) DescribeUserPool(ctx context.Context, input *cognitoidentityprovider.DescribeUserPoolInput) (*cognitoidentityprovider.DescribeUserPoolOutput, error) {
	client, err := c.getClient(ctx, "DescribeUserPool")
	if err != nil {
		return nil, err
	}
	return client.DescribeUserPool(ctx, input)
}

func (c *cognitoIdpClient) ListUserPoolsAsList(ctx context.Context, input *cognitoidentityprovider.ListUserPoolsInput) ([]types.UserPoolDescriptionType, error) {
	var result []types.UserPoolDescriptionType
	client, err := c.getClient(ctx, "ListUserPools")
	if err != nil {
		return nil, err
	}
	paginator := cognitoidentityprovider.NewListUserPoolsPaginator(client, input)
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		result = append(result, output.UserPools...)
	}
	return result, nil
}

func (c *cognitoIdpClient) ListUserPoolClients(ctx context.Context, input *cognitoidentityprovider.ListUserPoolClientsInput) (*cognitoidentityprovider.ListUserPoolClientsOutput, error) {
	client, err := c.getClient(ctx, "ListUserPoolClients")
	if err != nil {
		return nil, err
	}
	return client.ListUserPoolClients(ctx, input)
}
