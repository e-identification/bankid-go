package pkg

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"runtime"
	"strings"
	"testing"

	"github.com/e-identification/bankid-go/pkg/configuration"
	bankIdHttp "github.com/e-identification/bankid-go/pkg/internal/http"
	"github.com/e-identification/bankid-go/pkg/payload"

	"github.com/stretchr/testify/assert"
	"gopkg.in/go-playground/validator.v9"
)

func TestAuthenticate(t *testing.T) {
	bankID, teardown := testBankID(fileToResponseHandler(t, "resource/test_data/sign_response.json"))
	defer teardown()

	requestPayload := &payload.AuthenticationPayload{
		EndUserIP: "192.168.1.1", Requirement: &payload.Requirement{PersonalNumber: "123456789123"},
	}

	response, err := bankID.Authenticate(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}
}

func TestPhoneAuthentication(t *testing.T) {
	bankID, teardown := testBankID(fileToResponseHandler(t, "resource/test_data/phone_sign_response.json"))
	defer teardown()

	requestPayload := &payload.PhoneAuthenticationPayload{
		PersonalNumber: "123456789123", CallInitiator: "RP", UserVisibleData: "Test",
	}

	response, err := bankID.PhoneAuthenticate(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}

	if response.OrderRef != "131daac9-16c6-4618-beb0-365768f37288" {
		t.Error("Got wrong auto start token")
	}
}

func TestSign(t *testing.T) {
	bankID, teardown := testBankID(fileToResponseHandler(t, "resource/test_data/sign_response.json"))
	defer teardown()

	requestPayload := &payload.SignPayload{
		EndUserIP:       "192.168.1.1",
		UserVisibleData: "Test",
		Requirement:     &payload.Requirement{CardReader: "", PersonalNumber: "123456789123"},
	}

	response, err := bankID.Sign(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}

	if response.AutoStartToken != "7c40b5c9-fa74-49cf-b98c-bfe651f9a7c6" {
		t.Error("Got wrong auto start token")
	}

	assert.False(t, response.TimeOfResponse.IsZero())
}

func TestPhoneSign(t *testing.T) {
	bankID, teardown := testBankID(fileToResponseHandler(t, "resource/test_data/phone_sign_response.json"))
	defer teardown()

	requestPayload := &payload.PhoneSignPayload{
		PersonalNumber: "123456789123", CallInitiator: "RP", UserVisibleData: "Test",
	}

	response, err := bankID.PhoneSign(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}

	if response.OrderRef != "131daac9-16c6-4618-beb0-365768f37288" {
		t.Error("Got wrong auto start token")
	}
}

func TestSignWithInvalidPayload(t *testing.T) {
	bankID, _ := NewBankIDClient(configuration.NewConfiguration(configuration.TestEnvironment,
		&configuration.Pkcs12{Content: loadFile(getResourcePath("certificates/test.p12")), Password: "qwerty123"}))

	requestPayload := &payload.SignPayload{
		EndUserIP:       "192.168.1.1",
		UserVisibleData: "Test",
		Requirement:     &payload.Requirement{CardReader: "", PersonalNumber: "INVALID-PERSONAL-NUMBER"},
	}
	_, err := bankID.Sign(context.Background(), requestPayload)

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		t.Error("Invalid error type")
	}

	fieldError := validationErrors[0]
	assert.Equal(t, "PersonalNumber", fieldError.Field())
	assert.Equal(t, "numeric", fieldError.Tag())
}

func TestSignEncodesOptionalFields(t *testing.T) {
	var body map[string]any

	bankID, teardown := testBankID(func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		fileToResponseHandler(t, "resource/test_data/sign_response.json")(w, r)
	})
	defer teardown()

	requestPayload := &payload.SignPayload{
		EndUserIP:       "192.168.1.1",
		UserVisibleData: "Test",
		ReturnURL:       "https://example.com/return#nonce=123",
		App:             &payload.App{AppIdentifier: "com.example.app"},
		Requirement: &payload.Requirement{
			CardReader:          payload.CardReaderClass1,
			CertificatePolicies: []string{"1.2.752.78.1.2"},
			StepUp:              []string{payload.StepUpMrtd, payload.StepUpFace},
		},
	}

	if _, err := bankID.Sign(context.Background(), requestPayload); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, "https://example.com/return#nonce=123", body["returnUrl"])
	assert.Equal(t, map[string]any{"appIdentifier": "com.example.app"}, body["app"])
	assert.NotContains(t, body, "web")
	assert.Equal(t, map[string]any{
		"cardReader":          "class1",
		"certificatePolicies": []any{"1.2.752.78.1.2"},
		"stepUp":              []any{"mrtd", "face"},
	}, body["requirement"])
}

func TestPayloadValidation(t *testing.T) {
	bankID, _ := NewBankIDClient(configuration.NewConfiguration(configuration.TestEnvironment,
		&configuration.Pkcs12{Content: loadFile(getResourcePath("certificates/test.p12")), Password: "qwerty123"}))

	tests := []struct {
		name  string
		call  func() error
		field string
	}{
		{
			name: "card reader",
			call: func() error {
				_, err := bankID.Authenticate(context.Background(), &payload.AuthenticationPayload{
					EndUserIP: "192.168.1.1", Requirement: &payload.Requirement{CardReader: "class3"},
				})

				return err
			},
			field: "CardReader",
		},
		{
			name: "app device identifier",
			call: func() error {
				_, err := bankID.Authenticate(context.Background(), &payload.AuthenticationPayload{
					EndUserIP: "192.168.1.1", App: &payload.App{DeviceIdentifier: strings.Repeat("a", 65)},
				})

				return err
			},
			field: "DeviceIdentifier",
		},
		{
			name: "user visible data format",
			call: func() error {
				_, err := bankID.Sign(context.Background(), &payload.SignPayload{
					EndUserIP: "192.168.1.1", UserVisibleData: "Test", UserVisibleDataFormat: "html",
				})

				return err
			},
			field: "UserVisibleDataFormat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValidationError(t, tt.call(), tt.field)
		})
	}
}

func TestPhonePayloadValidation(t *testing.T) {
	bankID, _ := NewBankIDClient(configuration.NewConfiguration(configuration.TestEnvironment,
		&configuration.Pkcs12{Content: loadFile(getResourcePath("certificates/test.p12")), Password: "qwerty123"}))

	_, err := bankID.PhoneAuthenticate(context.Background(), &payload.PhoneAuthenticationPayload{CallInitiator: "RP"})

	assertValidationError(t, err, "PersonalNumber")
}

func assertValidationError(t *testing.T, err error, field string) {
	t.Helper()

	var validationError *ValidationError
	if !errors.As(err, &validationError) {
		t.Fatalf("expected a validation error, got %v", err)
	}

	assert.Equal(t, field, validationError.Field)
}

func TestCollect(t *testing.T) {
	bankID, teardown := testBankID(fileToResponseHandler(t, "resource/test_data/collect_response.json"))
	defer teardown()

	requestPayload := &payload.CollectPayload{OrderRef: ""}

	response, err := bankID.Collect(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}

	assert.True(t, response.IsComplete())

	completionData := response.CompletionData
	assert.Equal(t, "190000000000", completionData.User.PersonalNumber)
	assert.Equal(t, "OZvYM9VvyiAmG7NA5jU5zqGcVpo=", completionData.Device.UHI)
	assert.True(t, completionData.StepUp.Mrtd)
	assert.True(t, completionData.StepUp.Face)
	assert.Equal(t, "low", completionData.Risk)
}

func TestCancel(t *testing.T) {
	bankID, teardown := testBankID(stringToResponseHandler(t, "{}"))
	defer teardown()

	requestPayload := &payload.CancelPayload{OrderRef: ""}

	response, err := bankID.Cancel(context.Background(), requestPayload)
	if err != nil {
		t.Fatal(err)
	}

	if response == nil {
		t.Fatal("Got nil response")
	}
}

func TestQRCodeContent(t *testing.T) {
	bankID, teardown := testBankID(stringToResponseHandler(t, "{}"))
	defer teardown()

	qrCodeContent, err := bankID.QRCodeContent(
		"67df3917-fa0d-44e5-b327-edcc928297f8",
		"d28db9a7-4cde-429e-a983-359be676944c",
		0)
	if err != nil {
		t.Fatal(err)
	}
	// nolint: lll
	assert.Equal(t, "bankid.67df3917-fa0d-44e5-b327-edcc928297f8.0.dc69358e712458a66a7525beef148ae8526b1c71610eff2c16cdffb4cdac9bf8", qrCodeContent)
}

func TestWith403ForbiddenResponse(t *testing.T) {
	bankID, teardown := testBankID(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusForbidden)
		fileToResponseHandler(t, "resource/test_data/403_forbidden_response.html")(writer, request)
	})

	defer teardown()

	requestPayload := &payload.AuthenticationPayload{
		EndUserIP: "192.168.1.1", Requirement: &payload.Requirement{PersonalNumber: "123456789123"},
	}

	response, err := bankID.Authenticate(context.Background(), requestPayload)
	if response != nil {
		t.Fatal("Got non-nil response")
	}

	if err == nil {
		t.Fatal(err)
	}

	assert.Equal(t, "unable to decode error response: "+
		"<html>\n<head>\n    <title>403 Forbidden</title>\n</head>\n<body>\n    "+
		"<center><h1>403 Forbidden</h1></center>\n    <hr>\n    <center>nginx</center>\n</body>\n</html>", err.Error())
}

// Returns a bankID whose requests will always return
// a response configured by the handler.
func testBankID(handler http.HandlerFunc) (*BankIDClient, func()) {
	clientConfiguration := configuration.NewConfiguration(configuration.TestEnvironment,
		&configuration.Pkcs12{Content: loadFile(getResourcePath("certificates/test.p12")), Password: "qwerty123"})

	bankID, _ := NewBankIDClient(clientConfiguration)

	httpClient, teardown := testHTTPClient(handler)

	client, _ := bankIdHttp.NewClient(clientConfiguration, bankIdHttp.WithHTTPClient(httpClient))
	bankID.client = client

	return bankID, teardown
}

func testHTTPClient(handler http.Handler) (*http.Client, func()) {
	s := httptest.NewTLSServer(handler)

	cli := &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String()) // nolint:wrapcheck
			},
			// #nosec G402
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // nolint:gosec
			},
		},
	}

	return cli, s.Close
}

func fileToResponseHandler(t *testing.T, filename string) http.HandlerFunc {
	t.Helper()

	file, err := os.Open(filename) // #nosec G304
	if err != nil {
		panic(err)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		// nolint:errcheck
		// #nosec G104
		io.Copy(w, file)
		// nolint:errcheck
		// #nosec G104
		file.Close()
	}
}

func stringToResponseHandler(t *testing.T, body string) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		// nolint:errcheck
		// #nosec G104
		io.WriteString(w, body)
	}
}

func loadFile(path string) []byte {
	// #nosec G304
	fileContent, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	return fileContent
}

func getResourcePath(path string) (directory string) { // nolint:unparam
	dir, err := getResourceDirectoryPath()
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("%s/%s", dir, path)
}

func getResourceDirectoryPath() (directory string, err error) {
	_, filename, _, ok := runtime.Caller(0)

	if !ok {
		return "", errors.New("could not derive directory path")
	}

	return fmt.Sprintf("%s/%s", path.Dir(filename), "./resource"), nil
}
