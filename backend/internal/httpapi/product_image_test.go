package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/config"
)

func TestReadProductImage(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)
	jpg := append([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00"), make([]byte, 32)...)
	tests := []struct {
		name      string
		body      []byte
		wantExt   string
		wantError error
	}{
		{name: "PNG", body: png, wantExt: ".png"},
		{name: "JPEG", body: jpg, wantExt: ".jpg"},
		{name: "空文件", wantError: errEmptyProductImage},
		{name: "伪造图片", body: []byte("not-an-image"), wantError: errInvalidProductImage},
		{name: "超大图片", body: make([]byte, maxProductImageBytes+1), wantError: errLargeProductImage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, extension, err := readProductImage(bytes.NewReader(tt.body))
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("readProductImage() error = %v, want %v", err, tt.wantError)
			}
			if extension != tt.wantExt {
				t.Fatalf("readProductImage() extension = %q, want %q", extension, tt.wantExt)
			}
			if tt.wantError == nil && !bytes.Equal(body, tt.body) {
				t.Fatal("readProductImage() 返回内容与上传内容不一致")
			}
		})
	}
}

func TestProductImagePathValidation(t *testing.T) {
	valid := "0123456789abcdef0123456789abcdef.jpg"
	if !validProductImageName(valid) || !validProductImageURL(productImageURLPrefix+valid) {
		t.Fatal("有效商品图片路径未通过校验")
	}
	for _, value := range []string{"../secret.jpg", "UPPER.jpg", "short.png", valid + "/more"} {
		if validProductImageName(value) {
			t.Fatalf("非法商品图片名称通过校验: %q", value)
		}
	}
}

func TestUploadAndReadProductImage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	server := &Server{cfg: config.Config{ProductImageDir: dir}}
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("image", "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)
	if _, err := part.Write(png); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	uploadRequest := httptest.NewRequest(http.MethodPost, "/api/v1/admin/product-images", body)
	uploadRequest.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResponse := httptest.NewRecorder()
	uploadContext, _ := gin.CreateTestContext(uploadResponse)
	uploadContext.Request = uploadRequest
	server.uploadProductImage(uploadContext)
	if uploadResponse.Code != http.StatusCreated {
		t.Fatalf("上传状态码 = %d，响应 = %s", uploadResponse.Code, uploadResponse.Body.String())
	}
	var result struct {
		ImageURL string `json:"image_url"`
	}
	if err := json.Unmarshal(uploadResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(result.ImageURL, productImageURLPrefix)
	if !validProductImageName(name) {
		t.Fatalf("上传返回了非法图片地址: %q", result.ImageURL)
	}
	stored, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, png) {
		t.Fatal("落盘图片与上传内容不一致")
	}

	readRequest := httptest.NewRequest(http.MethodGet, result.ImageURL, nil)
	readResponse := httptest.NewRecorder()
	readContext, _ := gin.CreateTestContext(readResponse)
	readContext.Request = readRequest
	readContext.Params = gin.Params{{Key: "filename", Value: name}}
	server.getProductImage(readContext)
	if readResponse.Code != http.StatusOK || !bytes.Equal(readResponse.Body.Bytes(), png) {
		t.Fatalf("读取上传图片失败，状态码 = %d", readResponse.Code)
	}
}
