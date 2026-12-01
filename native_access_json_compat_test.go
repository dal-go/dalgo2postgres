package dalgo2postgres

import (
	"context"
	jsonv1 "encoding/json"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNativeCatalogPreservesLegacyJSONCompatibility(t *testing.T) {
	d, mock := newSchemaMockDatabase(t)
	mock.ExpectQuery(qNativeAccess).WithArgs("public", "things").WillReturnRows(sqlmock.NewRows([]string{"doc"}).AddRow(`{"version":1,"VERSION":170000,"TABLE":{"owner":7},"roles":null}`))
	got, err := readNativeCatalog(context.Background(), d.sqlDB, "public", "things", quotedCollection(`"public"."things"`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 170000 || got.Table == nil || got.Table.Owner != 7 || got.Roles != nil {
		t.Fatalf("legacy catalog fields changed: %#v", got)
	}
}

func TestNativeCatalogKeepsWrappedJSONSyntaxError(t *testing.T) {
	d, mock := newSchemaMockDatabase(t)
	mock.ExpectQuery(qNativeAccess).WithArgs("public", "things").WillReturnRows(sqlmock.NewRows([]string{"doc"}).AddRow(`{"version":170000} {}`))
	_, err := readNativeCatalog(context.Background(), d.sqlDB, "public", "things", quotedCollection(`"public"."things"`))
	var syntax *jsonv1.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("error = %v, want wrapped JSON syntax error", err)
	}
}
