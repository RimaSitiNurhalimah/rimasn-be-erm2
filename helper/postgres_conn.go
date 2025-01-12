package helper

import (
	"context"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
)

func PostgresConn() *gorm.DB {
	config, err := LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	dsn := config.DB +
		" connect_timeout=30" +
		" statement_timeout=30000" +
		" search_path=" + config.SCHEMA

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
			TablePrefix:   config.SCHEMA + ".",
		},
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatal("Gagal koneksi ke database")
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Error getting underlying sql.DB:", err)
	}

	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatal("Gagal test koneksi database")
	}

	return db
}

func CloseDB(db *gorm.DB) {
	sqlDB, err := db.DB()
	sqlDB.Close()
	if err != nil {
		panic("Failed to close database")
	}
}

func OpenDBResolverWithReplica(sourceConn string, replicaConn []string, schm string) *gorm.DB {
	sourceDSN := sourceConn
	db, _ := gorm.Open(postgres.Open(sourceDSN), &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   schm + ".",
			SingularTable: true,
		},
	})
	
	switch len(replicaConn) {
	case 0:
	case 1:
		if replicaConn[0] == "" {
			break
		}

		replica1DSN := replicaConn[0]
		db.Use(
			dbresolver.Register(dbresolver.Config{
				Sources: []gorm.Dialector{
					postgres.Open(replica1DSN),
				},
				Replicas: []gorm.Dialector{
					postgres.Open(replica1DSN),
				},
				Policy: dbresolver.RandomPolicy{},
			}).SetConnMaxIdleTime(time.Hour).SetConnMaxLifetime(24 * time.Hour).SetMaxIdleConns(25000).SetMaxOpenConns(100000),
		)
	case 2:
		replica1DSN := replicaConn[0]
		replica2DSN := replicaConn[1]
		db.Use(
			dbresolver.Register(dbresolver.Config{
				Sources: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
				},
				Replicas: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
				},
				Policy: dbresolver.RandomPolicy{},
			}).SetConnMaxIdleTime(time.Hour).SetConnMaxLifetime(24 * time.Hour).SetMaxIdleConns(25000).SetMaxOpenConns(100000),
		)
	case 3:
		replica1DSN := replicaConn[0]
		replica2DSN := replicaConn[1]
		replica3DSN := replicaConn[2]
		db.Use(
			dbresolver.Register(dbresolver.Config{
				Sources: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
					postgres.Open(replica3DSN),
				},
				Replicas: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
					postgres.Open(replica3DSN),
				},
				Policy: dbresolver.RandomPolicy{},
			}).SetConnMaxIdleTime(time.Hour).SetConnMaxLifetime(24 * time.Hour).SetMaxIdleConns(25000).SetMaxOpenConns(100000),
		)
	case 4:
		replica1DSN := replicaConn[0]
		replica2DSN := replicaConn[1]
		replica3DSN := replicaConn[2]
		replica4DSN := replicaConn[3]
		db.Use(
			dbresolver.Register(dbresolver.Config{
				Sources: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
					postgres.Open(replica3DSN),
					postgres.Open(replica4DSN),
				},
				Replicas: []gorm.Dialector{
					postgres.Open(replica1DSN),
					postgres.Open(replica2DSN),
					postgres.Open(replica3DSN),
					postgres.Open(replica4DSN),
				},
				Policy: dbresolver.RandomPolicy{},
			}).SetConnMaxIdleTime(time.Hour).SetConnMaxLifetime(24 * time.Hour).SetMaxIdleConns(25000).SetMaxOpenConns(100000),
		)
	}
	return db
}
