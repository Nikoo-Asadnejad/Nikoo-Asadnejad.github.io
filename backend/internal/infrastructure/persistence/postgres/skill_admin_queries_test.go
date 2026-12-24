package postgres

import (
	driver "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"strings"
	"testing"
)

func TestSkillAutocompletePrefixOrderIsPreserved(t *testing.T) {
	db, e := gorm.Open(driver.Open("host=localhost user=test dbname=test sslmode=disable"), &gorm.Config{DisableAutomaticPing: true, DryRun: true})
	if e != nil {
		t.Fatal(e)
	}
	sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB { return skillAdminOrder(tx, "py").Limit(8).Find(&[]SkillRow{}) })
	if !strings.Contains(sql, "CASE WHEN normalized_name ILIKE 'py%' ESCAPE '!' THEN 0 ELSE 1 END,normalized_name,id") {
		t.Fatal("prefix rank missing:", sql)
	}
	sql = db.ToSQL(func(tx *gorm.DB) *gorm.DB { return skillAdminOrder(tx, "p_%").Find(&[]SkillRow{}) })
	if !strings.Contains(sql, "p!_!%%") {
		t.Fatal("query wildcards not escaped:", sql)
	}
}
