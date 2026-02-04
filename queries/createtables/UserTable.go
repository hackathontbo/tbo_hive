package createtables

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

func CreateUserTable() {

	defer utils.HandlePanic()

	// 1. Define the Schema
	// - user_id is now the Partition Key (Primary Key)
	// - mobile_number becomes a regular column (adding an index recommended for login lookups)
	query := `
    CREATE TABLE IF NOT EXISTS ` + objects.UsersCollection + ` (
        user_id uuid PRIMARY KEY,
        mobile_number text,
        name text,
        user_name text,
        profile_photo text,
        otp text,
        is_active boolean,
        is_deleted boolean,
        is_permanently_deleted boolean,
        created_at timestamp,
        updated_at timestamp
    )`

	fmt.Println("Creating table 'users' if it does not exist...")

	// 2. Execute the Create Table Query
	if err := clients.ScyllaSession.Query(query).Exec(); err != nil {
		fmt.Printf("Error creating table: %v\n", err)
		return
	}

	// 3. (Recommended) Create Secondary Index for Mobile Number
	// Since user_id is now the key, you can't query by mobile_number efficiently without this.
	indexQuery := `CREATE INDEX IF NOT EXISTS ON ` + objects.UsersCollection + ` (mobile_number)`

	if err := clients.ScyllaSession.Query(indexQuery).Exec(); err != nil {
		fmt.Printf("Error creating index on mobile_number: %v\n", err)
		return
	}

	fmt.Println("Table 'users' is ready with user_id as Primary Key.")
}

// NOTE: You cannot use this function to change the PK of an existing table.
// If the table already exists with 'mobile_number' as PK, you must run:
// DROP TABLE users;
// inside your database console before running this code.
func AlterUserTable() {
	fmt.Println("Cannot alter Primary Key of an existing table in ScyllaDB/Cassandra.")
	fmt.Println("Please drop and recreate the table.")
}
