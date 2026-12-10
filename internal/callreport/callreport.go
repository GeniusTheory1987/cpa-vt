// Package callreport writes vendor-facing Vertex call detail rows to the
// vertex_reporting.calls table.
package callreport

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"log"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	internallogging "github.com/router-for-me/CLIProxyAPI/v8/internal/logging"
	coreusage "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/usage"
)

const insertSQL = `
INSERT INTO calls (
	id, started_at, finished_at, key_id, version_id, supplier_id,
	group_id, alias, model, operation, status, generation_id,
	billing, cost, input_tokens, output_tokens,
	mr_request_id, mr_session_id
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
ON CONFLICT (id) DO NOTHING`

var (
	dbMu sync.RWMutex
	db   *sql.DB
)

func init() {
	coreusage.RegisterPlugin(usagePlugin{})
}

type usagePlugin struct{}

func (usagePlugin) HandleUsage(ctx context.Context, record coreusage.Record) {
	report(ctx, record)
}

// Init configures the reporting connection. An empty DSN disables reporting.
func Init(dsn string) error {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return err
	}
	conn.SetMaxOpenConns(4)
	conn.SetMaxIdleConns(2)

	dbMu.Lock()
	old := db
	db = conn
	dbMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	return nil
}

type callRow struct {
	ID           string
	StartedAt    int64
	FinishedAt   int64
	KeyID        string
	VersionID    string
	SupplierID   string
	GroupID      string
	Alias        string
	Model        string
	Operation    string
	Status       string
	GenerationID string
	Billing      string
	Cost         int64
	InputTokens  int64
	OutputTokens int64
	MRRequestID  string
	MRSessionID  string
}

func (r callRow) args() []any {
	return []any{
		r.ID, r.StartedAt, r.FinishedAt, r.KeyID, r.VersionID, r.SupplierID,
		r.GroupID, r.Alias, r.Model, r.Operation, r.Status, nullable(r.GenerationID),
		r.Billing, r.Cost, r.InputTokens, r.OutputTokens,
		nullable(r.MRRequestID), nullable(r.MRSessionID),
	}
}

func report(ctx context.Context, record coreusage.Record) {
	dbMu.RLock()
	conn := db
	dbMu.RUnlock()
	if conn == nil {
		return
	}

	row := buildRow(ctx, record)
	go func() {
		insertCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.ExecContext(insertCtx, insertSQL, row.args()...); err != nil {
			log.Printf("call report insert failed: %v", err)
		}
	}()
}

func buildRow(ctx context.Context, record coreusage.Record) callRow {
	started := record.RequestedAt
	if started.IsZero() {
		started = time.Now()
	}
	finished := started.Add(record.Latency)
	if record.Latency <= 0 {
		finished = time.Now()
	}

	model := strings.TrimSpace(record.Model)
	if model == "" {
		model = strings.TrimSpace(record.ResponseModel)
	}
	alias := strings.TrimSpace(record.Alias)
	if alias == "" {
		alias = model
	}

	meta := internallogging.GetClientRequestMetadata(ctx)

	status := "success"
	if record.Failed {
		status = "failed"
	}

	id := strings.TrimSpace(record.RequestID)
	if id == "" {
		id = uuid.NewString()
	}

	var cost int64
	if record.Detail.CostDetails != nil && record.Detail.CostDetails.Cost != nil {
		cost = int64(math.Round(*record.Detail.CostDetails.Cost * 1e9))
	}

	groupID := strings.TrimSpace(record.AccessProvider)
	if groupID == "" {
		groupID = strings.TrimSpace(record.AuthID)
	}

	keyID := ""
	if strings.TrimSpace(record.APIKey) != "" {
		keyID = hash("key:" + strings.TrimSpace(record.APIKey))
	}

	return callRow{
		ID:           id,
		StartedAt:    started.UnixMilli(),
		FinishedAt:   finished.UnixMilli(),
		KeyID:        keyID,
		VersionID:    md5Hex("model:" + model),
		SupplierID:   md5Hex("supplier:" + strings.TrimSpace(record.Provider)),
		GroupID:      groupID,
		Alias:        alias,
		Model:        model,
		Operation:    "generateContent",
		Status:       status,
		GenerationID: strings.TrimSpace(record.RequestID),
		Billing:      "verified",
		Cost:         cost,
		InputTokens:  record.Detail.InputTokens,
		OutputTokens: record.Detail.OutputTokens,
		MRRequestID:  strings.TrimSpace(meta.MRRequestID),
		MRSessionID:  strings.TrimSpace(meta.MRSessionID),
	}
}

func hash(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
