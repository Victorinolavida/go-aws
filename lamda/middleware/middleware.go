package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
)

type nextFunc func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

func ValidateJWTMiddleware(secret []byte, next nextFunc) nextFunc {
	return func(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

		tokenString := extractTokenFromHeaders(request.Headers)
		if tokenString == "" {
			return events.APIGatewayProxyResponse{
				Body:       "missing Auth Token",
				StatusCode: http.StatusUnauthorized,
			}, nil
		}

		claims, err := parseToken(tokenString, secret)
		if err != nil {
			return events.APIGatewayProxyResponse{
				Body:       "user unauthorized",
				StatusCode: http.StatusUnauthorized,
			}, nil
		}
		expires := int64(claims["expires"].(float64))
		if time.Now().Unix() > expires {
			return events.APIGatewayProxyResponse{
				Body:       "token expired",
				StatusCode: http.StatusUnauthorized,
			}, nil
		}
		return next(request)
	}
}

func extractTokenFromHeaders(headers map[string]string) string {
	authHeader, ok := headers["Authorization"]
	if !ok {
		fmt.Println("no token in headers")
		return ""
	}
	splitToken := strings.Split(authHeader, "Bearer ")
	if len(splitToken) != 2 {
		// do not log the header: it may contain a token
		fmt.Println("malformed Authorization header")
		return ""
	}
	return splitToken[1]
}

func parseToken(tokenString string, secret []byte) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return secret, nil
	})
	if err != nil {
		return jwt.MapClaims{}, err
	}
	if !token.Valid {
		return jwt.MapClaims{}, fmt.Errorf("token is not valid")
	}
	claim, ok := token.Claims.(jwt.MapClaims)

	if !ok {
		return jwt.MapClaims{}, fmt.Errorf("token is not valid - can not parse")
	}

	return claim, nil
}
