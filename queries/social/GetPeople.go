package social

import (
	"fmt"
	"tbo_backend/clients"
	"tbo_backend/objects"
	"tbo_backend/utils"
)

func GetPeople(obj *objects.FetchPeopleReq) ([]objects.UserData, error) {
	defer utils.HandlePanic()

	var people []objects.UserData

	// Base query
	// Note: Filtering with 'LIKE' in CQL requires a SASI index or ALLOW FILTERING.
	// For a simple 'name' match or prefix match:
	query := fmt.Sprintf("SELECT mobile_number, name, user_name, profile_photo FROM %s WHERE name = ? ALLOW FILTERING", objects.UsersCollection)

	// If you actually need a fuzzy search (e.g., name contains "John"),
	// Scylla/Cassandra isn't built for '%substring%' naturally.
	// For now, we'll implement a direct match or use the 'LIKE' keyword
	// if your Scylla version/index supports it.

	iter := clients.ScyllaSession.Query(query, obj.Name).Iter()

	var person objects.UserData
	for iter.Scan(
		&person.MobileNumber,
		&person.Name,
		&person.UserName,
		&person.ProfilePhoto,
	) {
		people = append(people, person)
	}

	if err := iter.Close(); err != nil {
		fmt.Println("Error fetching people:", err)
		return nil, err
	}

	return people, nil
}
