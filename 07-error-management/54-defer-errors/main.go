package main

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"log"
)

const query = "SELECT balance FROM clients WHERE id = ?"

// ------------------------------------------------------- //
// Version 1 (recommended): Close() error joined with      //
// primary error using errors.Join (Go 1.20+)              //
// ------------------------------------------------------- //

func getBalance1(db *sql.DB, clientID string) (balance float32, err error) {
	rows, err := db.Query(query, clientID)
	if err != nil {
		return 0, err
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			err = errors.Join(err, closeErr) // combine primary + close error
		}
	}()

	// Use rows
	return 0, nil
}

// -------------------------------- //
// Version 2: Close() error ignored //
// -------------------------------- //

func getBalance2(db *sql.DB, clientID string) (float32, error) {
	rows, err := db.Query(query, clientID)
	if err != nil {
		return 0, err
	}
	defer rows.Close() // Error return value of rows.Close is not checked

	// Use rows
	return 0, nil
}

// ------------------------------------------- //
// Version 3: Close() error explicitly ignored //
// ------------------------------------------- //

func getBalance3(db *sql.DB, clientID string) (float32, error) {
	rows, err := db.Query(query, clientID)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()

	// Use rows
	return 0, nil // balance is hardcoded to 0
}

// ----------------------------------- //
// Version 4: Close() error propagated //
// ----------------------------------- //

func getBalance4(db *sql.DB, clientID string) (balance float32, err error) {
	rows, err := db.Query(query, clientID)
	if err != nil {
		return 0, err
	}
	defer func() {
		closeErr := rows.Close()
		if err != nil {
			if closeErr != nil {
				log.Printf("failed to close rows: %v", closeErr) // log close error; keep primary error
			}
			return // primary error takes precedence
		}
		err = closeErr // no primary error, so surface close error
	}()

	// Use rows
	return 0, nil
}

// --------------------------------------------------------------------------- //
// ---- Dummy Database Driver so the Example Runs without a Real Database ---- //
// --------------------------------------------------------------------------- //

type dummyDriver struct{}

func (dummyDriver) Open(name string) (driver.Conn, error) {
	return dummyConn{}, nil
}

type dummyConn struct{}

func (dummyConn) Prepare(query string) (driver.Stmt, error) {
	return dummyStmt{}, nil
}
func (dummyConn) Close() error              { return nil }
func (dummyConn) Begin() (driver.Tx, error) { return nil, errors.New("not supported") }

type dummyStmt struct{}

func (dummyStmt) Close() error  { return nil }
func (dummyStmt) NumInput() int { return 1 }
func (dummyStmt) Query(args []driver.Value) (driver.Rows, error) {
	return dummyRows{}, nil
}

func (dummyStmt) Exec(args []driver.Value) (driver.Result, error) {
	return nil, errors.New("not supported")
}

type dummyRows struct{}

func (dummyRows) Columns() []string { return []string{"balance"} }        // returning the balance (for any query)
func (dummyRows) Close() error      { return errors.New("close failed") } // dummyDBDriver throws an error on Close()
func (dummyRows) Next(dest []driver.Value) error {
	return io.EOF
}

func init() {
	sql.Register("dummyDBDriver", dummyDriver{})
}

// ---- //
// Main //
// ---- //

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	db, err := sql.Open("dummyDBDriver", "")
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = db.Close() }()

	clientID := "client-42"

	for _, tc := range []struct {
		name string
		f    func(*sql.DB, string) (float32, error)
	}{
		{"getBalance1", getBalance1}, // recommended: errors.Join
		{"getBalance2", getBalance2}, // error from Close() silently discarded
		{"getBalance3", getBalance3}, // error from Close() explicitly ignored
		{"getBalance4", getBalance4}, // close error captured; logged if primary failed
	} {
		balance, err := tc.f(db, clientID)
		log.Printf("%s: balance=%v, err=%v", tc.name, balance, err)
	}
}
