// Package migratetest holds the fixtures migrate's two test packages share:
// the clock-hook tests beside migrate's export_test.go and the black-box
// tests in migrate/test. It scripts a migrator over the sqltest driver with
// a blocking-lock dialect.
//
// The package exports:
//
//   - [ErrDriver], the error a scripted response fails with
//   - [Migrations], the two-migration set, one transactional and one not
//   - [Locked], [Created], and [Unlocked], the responses to the lock, the
//     history table's creation, and the unlock
//   - [History], a scripted read of the history table
//   - [LockingDialect], a sqltest dialect with a blocking lock and no try-lock
//   - [NewMigrator] and [NewMigratorTable], which build a migrator over
//     [Migrations] on a scripted pool
//   - [AssertOps], which checks the recorded operations and that the script
//     was consumed
package migratetest
