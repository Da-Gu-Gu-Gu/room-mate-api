package apiresponse

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name   string
		write  func(*gin.Context)
		status int
		body   string
	}{
		{"created", func(c *gin.Context) { Success(c, 201, []int{1}) }, 201, `{"code":0,"data":[1],"message":"Created"}`},
		{"message only", func(c *gin.Context) { Message(c, "Saved") }, 200, `{"code":0,"data":null,"message":"Saved"}`},
		{"conflict", func(c *gin.Context) { Error(c, 409, "Already reviewed") }, 409, `{"code":409,"data":null,"message":"Already reviewed"}`},
		{"internal error", func(c *gin.Context) { Error(c, 500, "private details") }, 500, `{"code":500,"data":null,"message":"Internal Server Error"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			tc.write(c)
			if w.Code != tc.status || !json.Valid(w.Body.Bytes()) || w.Body.String() != tc.body {
				t.Fatalf("got HTTP %d %s", w.Code, w.Body.String())
			}
		})
	}
}
