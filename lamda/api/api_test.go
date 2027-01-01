package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"lamda/database"
	"lamda/types"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

type fakeDB struct {
	users map[string]types.User
	err   error
}

func (f fakeDB) ExistUser(_ context.Context, username string) (bool, error) {
	_, ok := f.users[username]
	return ok, f.err
}

func (f fakeDB) InsertUser(_ context.Context, user types.User) error {
	return f.err
}

func (f fakeDB) GetUser(_ context.Context, username string) (types.User, error) {
	if f.err != nil {
		return types.User{}, f.err
	}
	user, ok := f.users[username]
	if !ok {
		return types.User{}, database.ErrUserNotFound
	}
	return user, nil
}

func newTestDB(t *testing.T) fakeDB {
	t.Helper()
	user, err := types.NewUser(types.RegisterUser{Username: "gopher", Password: "right"})
	if err != nil {
		t.Fatal(err)
	}
	return fakeDB{users: map[string]types.User{"gopher": user}}
}

// captureStdout returns what fn prints, which is what Lambda would log.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()
	fn()
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestHandlerStatusCodes(t *testing.T) {
	db := newTestDB(t)
	brokenDB := fakeDB{err: errors.New("dynamo is down")}

	tests := []struct {
		name     string
		db       database.DB
		register bool
		body     string
		want     int
	}{
		{"login ok", db, false, `{"username":"gopher","password":"right"}`, http.StatusOK},
		{"login wrong password", db, false, `{"username":"gopher","password":"wrong"}`, http.StatusUnauthorized},
		{"login unknown user", db, false, `{"username":"nobody","password":"right"}`, http.StatusUnauthorized},
		{"login empty password", db, false, `{"username":"gopher"}`, http.StatusBadRequest},
		{"login bad json", db, false, `{`, http.StatusBadRequest},
		{"login db error", brokenDB, false, `{"username":"gopher","password":"right"}`, http.StatusInternalServerError},
		{"register ok", db, true, `{"username":"new","password":"pw"}`, http.StatusOK},
		{"register taken", db, true, `{"username":"gopher","password":"pw"}`, http.StatusConflict},
		{"register empty password", db, true, `{"username":"new"}`, http.StatusBadRequest},
		{"register bad json", db, true, `{`, http.StatusBadRequest},
		{"register db error", brokenDB, true, `{"username":"new","password":"pw"}`, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewApiHandler(tt.db, []byte("test-secret"))
			handle := handler.LoginUserHandler
			if tt.register {
				handle = handler.RegisterUserHandler
			}
			res, err := handle(context.Background(), events.APIGatewayProxyRequest{Body: tt.body})
			if err != nil {
				t.Errorf("returned error %v; API Gateway would respond with 502", err)
			}
			if res.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.want)
			}
		})
	}
}

func TestLoginDoesNotLogToken(t *testing.T) {
	handler := NewApiHandler(newTestDB(t), []byte("test-secret"))

	var res events.APIGatewayProxyResponse
	logs := captureStdout(t, func() {
		res, _ = handler.LoginUserHandler(context.Background(), events.APIGatewayProxyRequest{
			Body: `{"username":"gopher","password":"right"}`,
		})
	})

	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body.AccessToken == "" {
		t.Fatal("no access token in the response")
	}
	if strings.Contains(logs, body.AccessToken) {
		t.Error("the access token was logged")
	}
}
