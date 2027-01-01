package middleware

import (
	"lamda/types"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestValidateJWTMiddleware(t *testing.T) {
	secret := []byte("test-secret")
	token := func(secret []byte) string {
		s, err := types.CreateToken(types.User{Username: "gopher"}, secret)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	tests := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"valid token", map[string]string{"Authorization": "Bearer " + token(secret)}, http.StatusOK},
		{"signed with another secret", map[string]string{"Authorization": "Bearer " + token([]byte("other"))}, http.StatusUnauthorized},
		{"garbage token", map[string]string{"Authorization": "Bearer nope"}, http.StatusUnauthorized},
		{"no Bearer prefix", map[string]string{"Authorization": token(secret)}, http.StatusUnauthorized},
		{"no header", nil, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := ValidateJWTMiddleware(secret, func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
				return events.APIGatewayProxyResponse{StatusCode: http.StatusOK}, nil
			})
			res, err := handler(events.APIGatewayProxyRequest{Headers: tt.headers})
			if err != nil {
				t.Errorf("returned error %v; API Gateway would respond with 502", err)
			}
			if res.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.want)
			}
		})
	}
}
