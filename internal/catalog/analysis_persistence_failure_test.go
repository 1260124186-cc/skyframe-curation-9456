package catalog

import (
  "context"
  "errors"
  "testing"
  "example.com/skyframe-curation/internal/domain"
  "example.com/skyframe-curation/internal/observability"
  "example.com/skyframe-curation/internal/processing"
  "example.com/skyframe-curation/internal/store"
)

type analysisPersistenceFailureRepo struct { store.Repository }
func (r analysisPersistenceFailureRepo) SaveAnalysis(context.Context, domain.Analysis) error { return errors.New("analysis store unavailable") }
func analysisFailureService() (*Service, *store.MemoryRepository) { b:=store.NewMemoryRepository(); return New(analysisPersistenceFailureRepo{Repository:b}, processing.New(2), observability.NewMetrics(), observability.NewRecorder(32)),b }
func collectingSessionWithCaptures(t *testing.T,b *store.MemoryRepository) domain.Session { t.Helper(); c:=context.Background(); s:=domain.Session{ID:"session-analysis-gap",Target:"Lyra Field",Window:"2026-08-24T22:00Z",Instrument:"Array Two",State:domain.StateCollecting,Version:1}; if err:=b.CreateSession(c,s);err!=nil{t.Fatal(err)}; for _,x:=range []domain.Capture{{ID:"capture-r",SessionID:s.ID,Name:"lyra-r",Filter:"R",ExposureSeconds:220,SkyStability:.91,StarCount:1400},{ID:"capture-g",SessionID:s.ID,Name:"lyra-g",Filter:"G",ExposureSeconds:230,SkyStability:.87,StarCount:1300}}{if err:=b.AddCapture(c,x);err!=nil{t.Fatal(err)}};s.CaptureCount=2;if err:=b.UpdateSession(c,s);err!=nil{t.Fatal(err)};return s }
func TestAnalysisPersistenceFailureDoesNotAdvanceReviewingState(t *testing.T){ svc,b:=analysisFailureService();s:=collectingSessionWithCaptures(t,b); if _,err:=svc.AnalyzeSession(context.Background(),s.ID);err==nil{t.Fatal("analysis storage failure must be returned")} }
func TestMissingAnalysisRemainsVisibleInDiagnosticsAndSummary(t *testing.T){ svc,b:=analysisFailureService();s:=collectingSessionWithCaptures(t,b); s.State=domain.StateReviewing;s.Version=4;if err:=b.UpdateSession(context.Background(),s);err!=nil{t.Fatal(err)}; d,err:=svc.Diagnostics(context.Background(),s.ID);if err!=nil{t.Fatal(err)};if d.Integrity.Valid{t.Fatal("reviewing session without analysis must remain invalid")}; sum,err:=svc.Summary(context.Background(),s.ID);if err!=nil{t.Fatal(err)};if sum.Analysis!=nil{t.Fatal("summary must not fabricate a provisional analysis")} }
