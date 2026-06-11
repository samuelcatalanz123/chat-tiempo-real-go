package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHomeSirveLaPagina comprueba que la ruta "/" devuelve la página del chat
// (código 200 y con el título), sin necesitar un navegador de verdad.
func TestHomeSirveLaPagina(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatalf("New() falló: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("código %d, esperaba 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Chat en tiempo real") {
		t.Errorf("la página no contiene el título 'Chat en tiempo real'")
	}
}

// TestRutaDesconocidaDa404 comprueba que una ruta que no existe responde 404.
func TestRutaDesconocidaDa404(t *testing.T) {
	h, err := New()
	if err != nil {
		t.Fatalf("New() falló: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/no-existe", nil)
	rec := httptest.NewRecorder()

	h.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("código %d, esperaba 404", rec.Code)
	}
}
