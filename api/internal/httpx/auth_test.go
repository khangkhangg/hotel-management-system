package httpx

import (
	"context"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestACancelledRequestIsNotAServerError(t *testing.T) {
	var logged strings.Builder
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	rec := httptest.NewRecorder()
	InternalError(rec, fmt.Errorf("load: %w", context.Canceled))
	if rec.Code != 499 || logged.Len() != 0 {
		t.Errorf("got %d and log %q, want 499 and no log", rec.Code, logged.String())
	}
}
