package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret"

	tests := []struct {
		name        string
		makeSecret  string
		validateKey string
		expiresIn   time.Duration
		wantErr     bool
	}{
		{"token valido", secret, secret, time.Hour, false},
		{"token expirado", secret, secret, -time.Hour, true},
		{"secret incorrecto", secret, "otro-secret", time.Hour, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token, err := MakeJWT(userID, tc.makeSecret, tc.expiresIn)
			if err != nil {
				t.Fatalf("MakeJWT devolvio error: %v", err)
			}

			got, err := ValidateJWT(token, tc.validateKey)
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v, err=%v", tc.wantErr, err)
			}
			if !tc.wantErr && got != userID {
				t.Errorf("got %v, want %v", got, userID)
			}
		})
	}
}

func TestValidateJWT_Malformado(t *testing.T) {
	if _, err := ValidateJWT("esto.no.es.un.jwt", "secret"); err == nil {
		t.Error("se esperaba error con token malformado")
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		header  http.Header
		wantErr bool
	}{
		{"token valido", http.Header{"Authorization": []string{"Bearer abc123"}}, false},
		{"token valido", http.Header{"Authorization": []string{"Bearer pringado456"}}, false},
		{"token valido", http.Header{"Authorization": []string{"jwtTokenMike: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJjaGlycHktYWNjZXNzIiwic3ViIjoiMDNiY2M2ZTgtODZhYS00ZDIzLWFhOTAtNmZlNjljZmViM2FkIiwiZXhwIjoxNzk3Njk2NDc0LCJpYXQiOjE3OTc2OTY0NzR9.YtPt3dm3W_7HHyGe3RanxImcUndYMY5F_ZP2Av"}}, false},
		{"token valido", http.Header{"Authorization": []string{"  "}}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v, err := GetBearerToken(tc.header)
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v, err=%v, val=%v", tc.wantErr, err, v)
			}
		})
	}
}
