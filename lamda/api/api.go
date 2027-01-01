package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lamda/database"
	"lamda/types"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

type ApiHandler struct {
	dbStore   database.DB
	jwtSecret []byte
}

func NewApiHandler(db database.DB, jwtSecret []byte) ApiHandler {
	return ApiHandler{dbStore: db, jwtSecret: jwtSecret}
}

// The handlers always return a nil error: Lambda treats a non-nil one as a
// failed invocation, and API Gateway then replaces the response with a 502.

func internalError(err error) (events.APIGatewayProxyResponse, error) {
	fmt.Printf("internal error: %v\n", err)
	return events.APIGatewayProxyResponse{
		Body:       "internal server error",
		StatusCode: http.StatusInternalServerError,
	}, nil
}

func invalidCredentials() (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		Body:       "invalid user credentials",
		StatusCode: http.StatusUnauthorized,
	}, nil
}

func (api *ApiHandler) RegisterUserHandler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var userData types.RegisterUser
	err := json.Unmarshal([]byte(request.Body), &userData)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "invalid request",
			StatusCode: http.StatusBadRequest,
		}, nil
	}

	if userData.Username == "" || userData.Password == "" {
		return events.APIGatewayProxyResponse{
			Body:       "request haves empty parameters",
			StatusCode: http.StatusBadRequest,
		}, nil
	}

	user, err := types.NewUser(userData)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "invalid user data",
			StatusCode: http.StatusBadRequest,
		}, nil
	}

	userExist, err := api.dbStore.ExistUser(ctx, user.Username)
	if err != nil {
		return internalError(err)
	}
	if userExist {
		return events.APIGatewayProxyResponse{
			Body:       "user already register",
			StatusCode: http.StatusConflict,
		}, nil
	}

	err = api.dbStore.InsertUser(ctx, user)

	if err != nil {
		return internalError(err)
	}

	return events.APIGatewayProxyResponse{
		Body:       "successfully registered user",
		StatusCode: http.StatusOK,
	}, nil
}
func (api *ApiHandler) LoginUserHandler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	type LoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var loginRequest LoginRequest

	err := json.Unmarshal([]byte(request.Body), &loginRequest)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "invalid request",
			StatusCode: http.StatusBadRequest,
		}, nil
	}

	if loginRequest.Username == "" || loginRequest.Password == "" {
		return events.APIGatewayProxyResponse{
			Body:       "request haves empty parameters",
			StatusCode: http.StatusBadRequest,
		}, nil
	}

	user, err := api.dbStore.GetUser(ctx, loginRequest.Username)
	if errors.Is(err, database.ErrUserNotFound) {
		// same response as a wrong password, so login does not reveal which usernames exist
		return invalidCredentials()
	}
	if err != nil {
		return internalError(err)
	}

	err = types.ValidatePassword(user.PasswordHash, loginRequest.Password)
	if err != nil {
		return invalidCredentials()
	}

	accessToken, err := types.CreateToken(user, api.jwtSecret)
	if err != nil {
		return internalError(err)
	}
	sucessMsg := fmt.Sprintf(`{"access_token": "%s"}`, accessToken)

	return events.APIGatewayProxyResponse{
		Body:       sucessMsg,
		StatusCode: http.StatusOK,
	}, nil
}
