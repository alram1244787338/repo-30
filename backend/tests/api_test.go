package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"food-label-backend/src/api"
	"food-label-backend/src/config"
	"food-label-backend/src/db"
	"food-label-backend/src/seed"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestRouter(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)
	cfg := config.Load()

	dsn := cfg.DSN()
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skipf("Skipping test: cannot connect to database: %v", err)
	}

	db.DB = database
	db.Migrate()
	seed.Run(database)

	return api.SetupRouter()
}

func TestListLabelVersions(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/label-versions?page=1&page_size=10", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	if success, ok := response["success"].(bool); !ok || !success {
		t.Errorf("Expected success=true, got %v", response["success"])
	}
}

func TestCreateLabelVersion(t *testing.T) {
	router := setupTestRouter(t)

	body := map[string]interface{}{
		"code":           "LV-TEST-001",
		"name":           "测试标签版本",
		"owner":          "测试人员",
		"label_revision": "V1.0",
		"remark":         "测试创建",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/label-versions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestGetDashboardStats(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/statistics/dashboard", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Error("Expected data object in response")
	} else {
		if _, exists := data["replacement_timeliness"]; !exists {
			t.Error("Expected replacement_timeliness in dashboard stats")
		}
		if _, exists := data["review_return_rate"]; !exists {
			t.Error("Expected review_return_rate in dashboard stats")
		}
		if _, exists := data["return_rate_breakdown"]; !exists {
			t.Error("Expected return_rate_breakdown in dashboard stats")
		}
	}
}

func TestCalculateRisk(t *testing.T) {
	router := setupTestRouter(t)

	body := map[string]interface{}{
		"label_version_id": 1,
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/risk/calculate", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Error("Expected data object in risk response")
	} else {
		if _, exists := data["risk_score"]; !exists {
			t.Error("Expected risk_score in risk result")
		}
		if _, exists := data["risk_level"]; !exists {
			t.Error("Expected risk_level in risk result")
		}
		if _, exists := data["explanations"]; !exists {
			t.Error("Expected explanations in risk result")
		}
	}
}

func TestExceptionEventWorkflow(t *testing.T) {
	router := setupTestRouter(t)

	body := map[string]interface{}{
		"code":            "EE-TEST-001",
		"name":            "测试异常事件",
		"owner":           "测试人员",
		"material_code":   "MAT-TEST-001",
		"priority":        "medium",
		"exception_type":  "old_version_misuse",
		"description":     "测试旧版误用异常",
	}
	jsonBody, _ := json.Marshal(body)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/exception-events", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var createResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &createResp)
	data := createResp["data"].(map[string]interface{})
	id := fmt.Sprintf("%.0f", data["id"].(float64))

	assignBody := map[string]interface{}{"assignee": "李品控"}
	assignJson, _ := json.Marshal(assignBody)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/api/v1/exception-events/"+id+"/assign", bytes.NewBuffer(assignJson))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for assign, got %d", w.Code)
	}

	closeBody := map[string]interface{}{"remark": "测试关闭"}
	closeJson, _ := json.Marshal(closeBody)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/api/v1/exception-events/"+id+"/close", bytes.NewBuffer(closeJson))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for close, got %d, body: %s", w.Code, w.Body.String())
	}
}

func TestGetTimeline(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/statistics/timeline/label_version/1", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestGetReport(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/statistics/report", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestRejectionRateBreakdown(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/statistics/rejection-rate", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Error("Expected data object in rejection rate response")
	} else {
		categories := []string{"normal", "anomaly", "timeout", "manual_adjustment"}
		for _, cat := range categories {
			if _, exists := data[cat]; !exists {
				t.Errorf("Expected %s in rejection rate breakdown", cat)
			}
		}
	}
}

func TestFrontendBackendFieldConsistency(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/label-versions/1", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Skipf("Label version 1 not found, skipping field consistency test")
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected data object in response")
	}

	expectedFields := []string{"id", "code", "name", "status", "owner", "label_revision", "created_at", "updated_at", "remark"}
	for _, field := range expectedFields {
		if _, exists := data[field]; !exists {
			t.Errorf("Expected field '%s' in label version response", field)
		}
	}
}

func TestSeedEndpoint(t *testing.T) {
	router := setupTestRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/seed", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func makeRequest(method, url string, body interface{}) (*http.Response, []byte) {
	var reader io.Reader
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reader = bytes.NewBuffer(jsonBody)
	}
	req, _ := http.NewRequest(method, url, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	return resp, respBody
}
