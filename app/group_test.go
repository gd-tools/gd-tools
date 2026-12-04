package app

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestGroupJSONPreservesMembership(t *testing.T) {
	const data = `{"created_at":10,"updated_at":20,"name":"editors","members":["alice","bob"]}`
	var grp Group
	if err := json.Unmarshal([]byte(data), &grp); err != nil {
		t.Fatal(err)
	}
	if grp.Name != "editors" || grp.CreatedAt != 10 || grp.UpdatedAt != 20 ||
		!slices.Equal(grp.Members, []string{"alice", "bob"}) {
		t.Fatalf("unexpected group: %+v", grp)
	}
	got, err := json.Marshal(grp)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != data {
		t.Fatalf("group JSON = %s, want %s", got, data)
	}
}
