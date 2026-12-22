package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/go-logr/logr"
	"github.com/pkg/errors"
	"sigs.k8s.io/aws-load-balancer-controller/v3/pkg/aws/services"
)

type CognitoIdpManager interface {
	GetUserPoolInfoFromName(ctx context.Context, userPoolName string) (*UserPoolInfo, error)
}

func NewDefaultCognitoIdpManager(cognitoIdpClient services.CognitoIdp, logger logr.Logger) *DefaultCognitoIdpManager {
	return &DefaultCognitoIdpManager{
		cognitoIdpClient: cognitoIdpClient,
		logger:           logger,
	}
}

type DefaultCognitoIdpManager struct {
	cognitoIdpClient services.CognitoIdp
	logger           logr.Logger
}

type UserPoolInfo struct {
	UserPoolArn      *string
	UserPoolClientId *string
	UserPoolDomain   *string
}

// GetUserPoolInfoFromName returns the user pool ARN, user pool client ID, and a user pool domain given the user pool name
func (m *DefaultCognitoIdpManager) GetUserPoolInfoFromName(ctx context.Context, userPoolName string) (*UserPoolInfo, error) {
	userPools, err := m.listUserPools(ctx)
	if err != nil {
		return nil, err
	}
	for _, userPool := range userPools {
		if *userPool.Name == userPoolName {
			userPool, err := m.describeUserPool(ctx, userPool.Id)
			if err != nil {
				return nil, err
			}
			userPoolClientId, err := m.getUserPoolClientId(ctx, userPool.Id)
			if err != nil {
				return nil, err
			}
			return &UserPoolInfo{
				UserPoolArn:      userPool.Arn,
				UserPoolClientId: userPoolClientId,
				UserPoolDomain:   userPool.Domain,
			}, nil
		}
	}
	return nil, errors.Errorf("user pool with name %s not found", userPoolName)
}

// listUserPools lists the user pools
func (m *DefaultCognitoIdpManager) listUserPools(ctx context.Context) ([]types.UserPoolDescriptionType, error) {
	return m.cognitoIdpClient.ListUserPoolsAsList(ctx, &cognitoidentityprovider.ListUserPoolsInput{
		MaxResults: aws.Int32(20),
	})
}

// describeUserPool returns the user pool with the given user pool id
func (m *DefaultCognitoIdpManager) describeUserPool(ctx context.Context, userPoolId *string) (*types.UserPoolType, error) {
	result, err := m.cognitoIdpClient.DescribeUserPool(ctx, &cognitoidentityprovider.DescribeUserPoolInput{
		UserPoolId: userPoolId,
	})
	if err != nil {
		return nil, err
	}
	return result.UserPool, nil
}

// getUserPoolClientId returns any user pool client id associated with the user pool
func (m *DefaultCognitoIdpManager) getUserPoolClientId(ctx context.Context, userPoolId *string) (*string, error) {
	result, err := m.cognitoIdpClient.ListUserPoolClients(ctx, &cognitoidentityprovider.ListUserPoolClientsInput{
		UserPoolId: userPoolId,
	})
	if err != nil {
		return nil, err
	}
	if len(result.UserPoolClients) == 0 {
		return nil, errors.Errorf("no user pool clients found for user pool with id %s", *userPoolId)
	}
	return result.UserPoolClients[0].ClientId, nil
}
