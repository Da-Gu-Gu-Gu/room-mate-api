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
		{"conflict", func(c *gin.Context) { Error(c, CodePaymentAlreadyReviewed) }, 409, `{"code":1088,"data":null,"message":"This payment has already been reviewed."}`},
		{"already in room", func(c *gin.Context) { Error(c, CodeAlreadyInRoom) }, 409, `{"code":1041,"data":null,"message":"You already belong to an active room"}`},
		{"expired session", func(c *gin.Context) { Error(c, CodeSessionExpired) }, 401, `{"code":1001,"data":null,"message":"Session expired"}`},
		{"internal error", func(c *gin.Context) { Error(c, ErrorCode(-1)) }, 500, `{"code":1014,"data":null,"message":"Internal Server Error"}`},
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
