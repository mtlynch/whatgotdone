package handlers

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"regexp"
	"testing"

	"github.com/gorilla/mux"

	"github.com/mtlynch/whatgotdone/backend/dates"
	"github.com/mtlynch/whatgotdone/backend/types"
)

func newMediaUploadRequest(t *testing.T, contentType string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	headers := textproto.MIMEHeader{}
	headers.Set("Content-Disposition", `form-data; name="file"; filename="upload"`)
	headers.Set("Content-Type", contentType)
	part, err := writer.CreatePart(headers)
	if err != nil {
		t.Fatalf("failed to create multipart part: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("failed to write multipart content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/media", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestMediaFileFromRequest(t *testing.T) {
	tests := []struct {
		name         string
		contentType  string
		content      []byte
		expectedType string
		expectError  bool
	}{
		{
			name:         "accepts jpeg",
			contentType:  "image/jpeg",
			content:      []byte("jpeg-bytes"),
			expectedType: "image/jpeg",
		},
		{
			name:         "accepts png",
			contentType:  "image/png",
			content:      []byte("png-bytes"),
			expectedType: "image/png",
		},
		{
			name:        "rejects gif",
			contentType: "image/gif",
			content:     []byte("gif-bytes"),
			expectError: true,
		},
		{
			name:        "rejects video",
			contentType: "video/mp4",
			content:     []byte("video-bytes"),
			expectError: true,
		},
		{
			name:        "rejects text",
			contentType: "text/plain",
			content:     []byte("text"),
			expectError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := newMediaUploadRequest(t, tt.contentType, tt.content)
			reader, contentType, err := mediaFileFromRequest(httptest.NewRecorder(), req)
			if tt.expectError {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if contentType != tt.expectedType {
				t.Fatalf("unexpected content type: got %v want %v", contentType, tt.expectedType)
			}
			got, err := io.ReadAll(reader)
			if err != nil {
				t.Fatalf("failed to read media: %v", err)
			}
			if !bytes.Equal(got, tt.content) {
				t.Fatalf("unexpected content: got %q want %q", got, tt.content)
			}
		})
	}
}

func TestMediaFileFromRequestRejectsMissingFile(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("other", "value"); err != nil {
		t.Fatalf("failed to write form field: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPut, "/api/media", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	_, _, err := mediaFileFromRequest(httptest.NewRecorder(), req)
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestMediaFileFromRequestRejectsOversizedFile(t *testing.T) {
	req := newMediaUploadRequest(t, "image/png", bytes.Repeat([]byte("a"), maxMediaSize))

	_, _, err := mediaFileFromRequest(httptest.NewRecorder(), req)
	if err == nil {
		t.Fatal("expected error for oversized upload, got nil")
	}
}

func TestMediaPath(t *testing.T) {
	tests := []struct {
		contentType string
		extension   string
	}{
		{contentType: "image/jpeg", extension: "jpg"},
		{contentType: "image/png", extension: "png"},
	}
	for _, tt := range tests {
		path, err := mediaPath(tt.contentType, types.Username("dummyUser"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		pattern := fmt.Sprintf(
			`^uploads/dummyUser/%s/[a-zA-Z0-9]{4}\.%s$`,
			dates.ThisFriday().Format("20060102"),
			tt.extension)
		if !regexp.MustCompile(pattern).MatchString(path) {
			t.Fatalf("unexpected media path: %v", path)
		}
	}
}

func TestMediaPutRequiresAuthentication(t *testing.T) {
	router := mux.NewRouter()
	s := defaultServer{
		authenticator:  mockAuthenticator{},
		router:         router,
		csrfMiddleware: dummyCsrfMiddleware(),
	}
	s.routes()

	req := httptest.NewRequest(http.MethodPut, "/api/media", nil)
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)

	if status := w.Code; status != http.StatusUnauthorized {
		t.Fatalf("handler returned wrong status code: got %v want %v",
			status, http.StatusUnauthorized)
	}
}

func TestMediaPutWhenMediaUploadsDisabled(t *testing.T) {
	router := mux.NewRouter()
	s := defaultServer{
		authenticator: mockAuthenticator{
			tokensToUsers: map[string]types.Username{
				"mock_token_A": "dummyUser",
			},
		},
		router:         router,
		csrfMiddleware: dummyCsrfMiddleware(),
	}
	s.routes()

	req := httptest.NewRequest(http.MethodPut, "/api/media", nil)
	req.Header.Set("Cookie", fmt.Sprintf("%s=mock_token_A", userKitAuthCookieName))
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)

	if status := w.Code; status != http.StatusBadRequest {
		t.Fatalf("handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}
}
