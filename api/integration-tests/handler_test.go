package integrationtests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"oo-api/integration-tests/mocks"
	"oo-api/internal/domain"
	"oo-api/internal/service"
	transport "oo-api/internal/transport/http"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"go.uber.org/mock/gomock"
)

func newServer(t *testing.T, st *mocks.MockStorage) *httptest.Server {
	t.Helper()

	log := logrus.New()
	log.SetLevel(logrus.PanicLevel)

	svc := service.New(context.Background(), log, st)
	h := transport.New(context.Background(), log, svc)

	r := mux.NewRouter()
	transport.RegisterRoutes(r, h)

	return httptest.NewServer(r)
}

func TestGetProducts_List_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	st := mocks.NewMockStorage(ctrl)

	st.EXPECT().
		GetSeafoodItems(gomock.Any(), gomock.Any()).
		Return([]domain.SeafoodItem{
			{
				ID:               "P001",
				Name:             "Frozen Prawns 16/20",
				Species:          "Prawn",
				OriginCountry:    "India",
				ProductionMethod: "aquaculture",
				PricePerTonne:    1850,
				SupplierName:     "BlueWave Foods",
				Certification:    "ASC",
			},
		}, nil)

	ts := newServer(t, st)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/products")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var got []map[string]any
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 item, got %d", len(got))
	}
	if got[0]["id"] != "P001" {
		t.Fatalf("expected id P001, got %v", got[0]["id"])
	}
}

func TestCreateProduct_Created(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	st := mocks.NewMockStorage(ctrl)

	st.EXPECT().
		CreateSeafoodItem(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, item domain.SeafoodItem) error {
			if item.ID != "P010" || item.Name != "Test" {
				t.Fatalf("unexpected item: %#v", item)
			}
			return nil
		})

	ts := newServer(t, st)
	defer ts.Close()

	body, _ := json.Marshal(map[string]any{
		"id":                "P010",
		"name":              "Test",
		"species":           "Cod",
		"origin_country":    "Iceland",
		"production_method": "wild",
		"price_per_tonne":   100,
		"supplier_name":     "X",
		"certification":     "MSC",
	})

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/products", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
}

func TestUpdateProduct_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	st := mocks.NewMockStorage(ctrl)

	// сервис проверяет exists перед update
	st.EXPECT().
		SeafoodItemExists(gomock.Any(), "P001").
		Return(true, nil)

	st.EXPECT().
		UpdateSeafoodItem(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, upd domain.UpdateSeafoodItem) error {
			if string(upd.ID) != "P001" {
				t.Fatalf("expected id P001, got %s", upd.ID)
			}
			if upd.Name == nil || *upd.Name != "New Name" {
				t.Fatalf("expected name New Name, got %#v", upd.Name)
			}
			return nil
		})

	ts := newServer(t, st)
	defer ts.Close()

	body, _ := json.Marshal(map[string]any{"name": "New Name"})
	req, _ := http.NewRequest(http.MethodPatch, ts.URL+"/products/P001", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}

func TestDeleteProduct_OK(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	st := mocks.NewMockStorage(ctrl)

	// сервис проверяет exists перед delete
	st.EXPECT().
		SeafoodItemExists(gomock.Any(), "P001").
		Return(true, nil)

	st.EXPECT().
		DeleteSeafoodItem(gomock.Any(), "P001").
		Return(nil)

	ts := newServer(t, st)
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/products/P001", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
}
