// internal/tenant/middleware.go
package tenant

import (
	"context"
	"go-multidb-app/internal/db"
	"net/http"

	"gorm.io/gorm"
)

// CtxKey is a custom type for the context key to avoid collisions.
type CtxKey string

const DBKey CtxKey = "DB"

// Middleware injects the tenant-specific DB connection into the request context.
func Middleware(dbManager *db.DBManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenantID := r.Header.Get("X-Tenant-ID")
			if tenantID == "" {
				http.Error(w, "X-Tenant-ID header is required", http.StatusBadRequest)
				return
			}

			tenantDB, err := dbManager.GetDB(tenantID)
			if err != nil {
				http.Error(w, "Invalid tenant ID", http.StatusForbidden)
				return
			}

			// Add the db connection to the context
			ctx := context.WithValue(r.Context(), DBKey, tenantDB)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetDB from context retrieves the injected GORM DB instance.
func GetDB(ctx context.Context) *gorm.DB {
	db, ok := ctx.Value(DBKey).(*gorm.DB)
	if !ok {
		return nil
	}
	return db
}
