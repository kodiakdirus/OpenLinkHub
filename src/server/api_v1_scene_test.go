package server

import (
	"OpenLinkHub/src/application/lighting"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeSceneDriver struct{ calls int }

func (*fakeSceneDriver) Scene() (lighting.SceneState, error) {
	return lighting.SceneState{Revision: 1, Profile: "nebula", Brightness: 70}, nil
}

func TestSceneRouteSharesLightingGateAndRejectsIdentification(t *testing.T) {
	oldScene, oldRuntime, oldGate := apiV1Scene, apiV1Runtime, lightingMutationGate
	lightingMutationGate = make(chan struct{}, 1)
	apiV1Runtime = lighting.NewRuntimeServiceWithGate(runtimeRouteDriver{}, time.Second, lightingMutationGate)
	fake := &fakeSceneDriver{}
	apiV1Scene = lighting.SceneService{Driver: fake}
	defer func() {
		_ = apiV1Runtime.Close(context.Background())
		apiV1Scene, apiV1Runtime, lightingMutationGate = oldScene, oldRuntime, oldGate
	}()
	result := apiV1Runtime.Identify(context.Background(), lighting.RuntimeCommand{ExpectedRevision: 7, DeviceID: "hub", DurationMS: 1000})
	if result.State.Lease == nil {
		t.Fatal(result)
	}
	mux := setRoutes()
	request := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/lighting/cluster", strings.NewReader(`{"expectedRevision":1,"profile":"nebula","brightness":45}`)))
		return w
	}
	lightingMutationGate <- struct{}{}
	if w := request(); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("scene did not honor shared gate: %d", w.Code)
	}
	<-lightingMutationGate
	if w := request(); w.Code != http.StatusConflict || fake.calls != 0 {
		t.Fatalf("identification permitted scene mutation: %d calls %d", w.Code, fake.calls)
	}
}
func (f *fakeSceneDriver) ApplyScene(context.Context, lighting.SceneCommand) lighting.SceneResult {
	f.calls++
	return lighting.SceneResult{Status: "applied", Persistence: "verified"}
}
func TestSceneRouteValidatesBeforeDispatch(t *testing.T) {
	old := apiV1Scene
	defer func() { apiV1Scene = old }()
	fake := &fakeSceneDriver{}
	apiV1Scene = lighting.SceneService{Driver: fake}
	mux := setRoutes()
	for _, body := range []string{`{}`, `{"expectedRevision":1,"profile":"nebula"}`, `{"expectedRevision":1,"profile":"nebula","brightness":101}`, `{"expectedRevision":1,"profile":"nebula","brightness":50,"unexpected":true}`, `{"expectedRevision":1,"profile":"nebula","brightness":50} {}`, strings.Repeat(" ", 5000)} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/v1/lighting/cluster", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
	}
	if fake.calls != 0 {
		t.Fatal("invalid scene dispatched")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/lighting/cluster", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"kind":"cluster-scene"`) {
		t.Fatal(rec.Body.String())
	}
}
