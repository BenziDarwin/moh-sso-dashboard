package document_templates

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/moh-sso-dashboard/internal/model"
)

type getTemplateService struct {
	Service
	template model.DocumentTemplate
}

func (s getTemplateService) GetTemplate(_ context.Context, id uuid.UUID) (*model.DocumentTemplate, error) {
	if id != s.template.ID {
		return nil, errors.New("not found")
	}
	t := s.template
	return &t, nil
}

func (s getTemplateService) GetTemplateStructure(_ context.Context, code string) (*model.TemplateStructure, error) {
	if code != s.template.Code {
		return nil, errors.New("not found")
	}
	return &model.TemplateStructure{Template: s.template}, nil
}

func templateRouter(svc Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := NewHandler(svc, nil, nil, nil, nil)
	r := gin.New()
	// The same paths as RegisterRoutes, without the permission middleware.
	r.GET("/document-templates/code/:code/structure", h.GetTemplateStructure)
	r.GET("/document-templates/:id", h.GetTemplate)
	r.GET("/document-templates/:id/structure", h.GetTemplateStructure)
	return r
}

func getJSON(t *testing.T, r http.Handler, path string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s: %v (%s)", path, err, rec.Body.String())
	}
	return rec.Code, body
}

func TestGetTemplateByIDAndItsStructure(t *testing.T) {
	tpl := model.DocumentTemplate{ID: uuid.New(), Code: "STOCK", Name: "Stock"}
	r := templateRouter(getTemplateService{template: tpl})

	code, body := getJSON(t, r, "/document-templates/"+tpl.ID.String())
	if code != http.StatusOK {
		t.Fatalf("GET by id: %d %v", code, body)
	}
	if got := body["data"].(map[string]any)["code"]; got != "STOCK" {
		t.Fatalf("GET by id returned code %v", got)
	}

	for _, path := range []string{
		"/document-templates/" + tpl.ID.String() + "/structure",
		"/document-templates/code/STOCK/structure",
	} {
		code, body := getJSON(t, r, path)
		if code != http.StatusOK {
			t.Fatalf("%s: %d %v", path, code, body)
		}
		got := body["data"].(map[string]any)["template"].(map[string]any)["code"]
		if got != "STOCK" {
			t.Fatalf("%s returned template %v", path, got)
		}
	}

	if code, _ := getJSON(t, r, "/document-templates/"+uuid.NewString()); code != http.StatusNotFound {
		t.Fatalf("unknown id: %d, want 404", code)
	}
	if code, _ := getJSON(t, r, "/document-templates/not-a-uuid"); code != http.StatusBadRequest {
		t.Fatalf("invalid id: %d, want 400", code)
	}
}
