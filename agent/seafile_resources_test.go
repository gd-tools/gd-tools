package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gd-tools/gd-tools/protocol"
)

const (
	seafileTestToken        = "synthetic-account-token"
	seafileTestPassword     = "synthetic-admin-password"
	seafileTestUserPassword = "synthetic-user-password"
)

func TestSeafileResourceProvisioning(t *testing.T) {
	const adminID = "abc@auth.local"
	const userID = "def@auth.local"
	const userEmail = "user@example.test"
	const libraryID = "a22d1e56-2ce8-403c-89e2-e057171522d2"

	for _, scenario := range []string{"initial and repeated", "retry", "missing membership", "permission differs", "ambiguous user", "ambiguous group", "ambiguous library", "ambiguous share", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			user := seafileUserEntry{ID: userID, Email: userEmail}
			admin := seafileUserEntry{ID: adminID, Email: "admin@example.test"}
			readers := seafileGroupEntry{ID: 1, Name: "Readers"}
			writers := seafileGroupEntry{ID: 2, Name: "Writers"}
			library := seafileLibraryEntry{ID: libraryID, Name: "Documents", Owner: adminID}
			var requests int
			var writes []string
			users := []seafileUserEntry{admin}
			groups := map[string][]seafileGroupEntry{}
			members := []seafileUserEntry{admin}
			libraries := []seafileLibraryEntry{{ID: "different-owner", Name: library.Name, Owner: userID}}
			shares := []seafileShareEntry{}
			failShare := scenario == "retry"
			if scenario == "missing membership" || scenario == "permission differs" || scenario == "ambiguous share" {
				users = append(users, user)
				groups[readers.Name] = []seafileGroupEntry{readers}
				groups[writers.Name] = []seafileGroupEntry{writers}
				libraries = append(libraries, library)
				shares = append(shares, seafileShareEntry{Group: 1, Permission: "r"}, seafileShareEntry{Group: 2, Permission: "rw"})
				if scenario != "missing membership" {
					members = append(members, user)
				}
			}
			switch scenario {
			case "ambiguous user":
				users = append(users, user, seafileUserEntry{ID: "other@auth.local", Email: "USER@example.test"})
			case "ambiguous group":
				groups[readers.Name] = []seafileGroupEntry{readers, {ID: 3, Name: readers.Name}}
			case "ambiguous library":
				libraries = append(libraries, library, seafileLibraryEntry{ID: "other", Name: library.Name, Owner: adminID})
			case "ambiguous share":
				shares = append(shares, shares[0])
			case "permission differs":
				shares[0].Admin = true
				shares[1].Permission = "r"
			}

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				respond := func(value any) { _ = json.NewEncoder(w).Encode(value) }
				q := r.URL.Query()
				if r.URL.Path == "/api2/auth-token/" {
					if r.Method != http.MethodPost || r.FormValue("username") != admin.Email || r.FormValue("password") != seafileTestPassword || r.Header.Get("Authorization") != "" {
						t.Error("invalid token request")
					}
					respond(map[string]string{"token": seafileTestToken})
					return
				}
				if r.Header.Get("Authorization") != "Bearer "+seafileTestToken {
					t.Error("missing or incorrect authorization")
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				if r.Method != http.MethodGet && r.Method != http.MethodPost {
					t.Errorf("unexpected method %s", r.Method)
					w.WriteHeader(http.StatusMethodNotAllowed)
					return
				}
				post := r.Method == http.MethodPost
				switch r.URL.Path {
				case "/api2/account/info/":
					respond(struct {
						seafileUserEntry
						Staff bool `json:"is_staff"`
					}{admin, true})
				case seafileAdminAPI + "users/":
					if post {
						writes = append(writes, "user")
						if r.FormValue("email") != userEmail || r.FormValue("password") != seafileTestUserPassword || r.FormValue("name") != "Example User" {
							t.Error("incorrect initial account fields")
						}
						users = append(users, user)
						respond(user)
						return
					}
					list := users
					if q.Get("source") == "ldapimport" {
						list = []seafileUserEntry{}
					}
					respond(struct {
						Data  []seafileUserEntry `json:"data"`
						Total int                `json:"total_count"`
					}{list, len(list)})
				case seafileAdminAPI + "groups/":
					if post {
						group := readers
						if r.FormValue("group_name") == writers.Name {
							group = writers
						}
						writes = append(writes, group.Name)
						groups[group.Name] = []seafileGroupEntry{group}
						w.WriteHeader(http.StatusCreated)
						respond(group)
						return
					}
					list := groups[q.Get("name")]
					if list == nil {
						list = []seafileGroupEntry{}
					}
					respond(map[string][]seafileGroupEntry{"groups": list})
				case seafileAdminAPI + "groups/1/members/":
					if post {
						if r.FormValue("email") != userID {
							t.Error("membership must use internal user ID")
						}
						writes = append(writes, "membership")
						members = append(members, user)
						respond(seafileMemberWrite{Success: []seafileUserEntry{user}, Failed: []json.RawMessage{}})
						return
					}
					respond(struct {
						Members []seafileUserEntry `json:"members"`
						Total   int                `json:"total_count"`
					}{members, len(members)})
				case seafileAdminAPI + "libraries/":
					if post {
						if r.FormValue("name") != library.Name || r.FormValue("owner") != "" {
							t.Error("incorrect library creation fields")
						}
						writes = append(writes, "library")
						libraries = append(libraries, library)
						respond(library)
						return
					}
					if q.Get("owner") != adminID {
						t.Error("library listing must use internal administrator ID")
					}
					respond(map[string][]seafileLibraryEntry{"repos": libraries})
				case seafileAdminAPI + "shares/":
					if post {
						if r.FormValue("repo_id") != libraryID || r.FormValue("share_type") != "group" || r.FormValue("path") != "/" {
							t.Error("incorrect share fields")
						}
						share := seafileShareEntry{Group: 1, Permission: "r"}
						if r.FormValue("share_to") == "2" {
							share = seafileShareEntry{Group: 2, Permission: "rw"}
						}
						if r.FormValue("permission") != share.Permission {
							t.Error("incorrect requested permission")
						}
						writes = append(writes, share.Permission)
						if failShare && share.Group == 2 {
							failShare = false
							respond(seafileShareWrite{Failed: []json.RawMessage{json.RawMessage(`{"error_msg":"` + seafileTestToken + `"}`)}})
							return
						}
						shares = append(shares, share)
						respond(seafileShareWrite{Success: []seafileShareEntry{share}, Failed: []json.RawMessage{}})
						return
					}
					if q.Get("repo_id") != libraryID || q.Get("share_type") != "group" || q.Get("path") != "/" {
						t.Error("incorrect share lookup")
					}
					respond(shares)
				default:
					t.Errorf("unexpected endpoint %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			sea := &protocol.Seafile{
				Admin: admin.Email, AdminPassword: seafileTestPassword,
				Users:     []protocol.SeafileUser{{Login: userEmail, DisplayName: "Example User", InitialPassword: seafileTestUserPassword}},
				Groups:    []protocol.SeafileGroup{{Name: readers.Name, Members: []string{admin.Email, userEmail}}, {Name: writers.Name}},
				Libraries: []string{library.Name},
				Grants: []protocol.SeafileGrant{
					{Library: library.Name, Group: readers.Name, Permission: "r"},
					{Library: library.Name, Group: writers.Name, Permission: "rw"},
				},
			}
			if scenario == "empty" {
				sea = &protocol.Seafile{}
			}
			run := func() (string, error) {
				api := seafileAPI{origin: server.URL, client: server.Client()}
				result := protocol.Builder{}
				err := api.provision(t.Context(), sea, &result)
				for _, secret := range []string{seafileTestToken, seafileTestPassword, seafileTestUserPassword} {
					if strings.Contains(result.String()+fmt.Sprint(err), secret) {
						t.Fatal("provisioning disclosed a secret")
					}
				}
				return result.String(), err
			}
			output, err := run()
			if strings.HasPrefix(scenario, "ambiguous ") {
				if err == nil || !strings.Contains(err.Error(), "ambiguous") ||
					!strings.Contains(err.Error(), strings.TrimPrefix(scenario, "ambiguous ")) {
					t.Fatalf("expected %s, got %v", scenario, err)
				}
				return
			}
			if scenario == "retry" {
				if err == nil || !strings.Contains(err.Error(), `group "Writers": API did not confirm group share`) {
					t.Fatalf("expected share failure, got %v", err)
				}
				writes = nil
				if _, err := run(); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(writes, []string{"rw"}) {
					t.Fatalf("retry writes = %v", writes)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "initial and repeated":
				want := []string{"user", "Readers", "Writers", "membership", "library", "r", "rw"}
				if !reflect.DeepEqual(writes, want) {
					t.Fatalf("initial writes = %v, want %v", writes, want)
				}
				writes = nil
				sea.Users[0].InitialPassword = ""
				if _, err := run(); err != nil || len(writes) != 0 {
					t.Fatalf("repeated deployment wrote %v, error %v", writes, err)
				}
			case "missing membership":
				if !reflect.DeepEqual(writes, []string{"membership"}) {
					t.Fatalf("writes = %v", writes)
				}
			case "permission differs":
				if len(writes) != 0 || strings.Count(output, "[warn]") != 2 {
					t.Fatalf("writes = %v, output = %q", writes, output)
				}
			case "empty":
				if requests != 0 {
					t.Fatalf("empty deployment issued %d HTTP requests", requests)
				}
			}
		})
	}
}

func TestSeafileAPIFailuresAreSafe(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"HTTP failure", seafileTestPassword, "HTTP 403", 403},
		{"invalid JSON", seafileTestPassword, "invalid Seafile API response", 200},
		{"null", "null", "invalid Seafile API response", 200},
		{"missing token", `{"error_msg":"` + seafileTestPassword + `"}`, "invalid Seafile account token", 200},
		{"timeout", "", "timed out", 200},
		{"redirect", "", "HTTP 307", 307},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api2/auth-token/" {
					t.Error("followed a redirect with credentials")
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if tc.name == "timeout" {
					_ = r.ParseForm()
					select {
					case <-r.Context().Done():
					case <-time.After(time.Second):
					}
					return
				}
				if tc.status == 307 {
					w.Header().Set("Location", "/redirect")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			timeout := 5 * time.Second
			if tc.name == "timeout" {
				timeout = 50 * time.Millisecond
			}
			client := seafileHTTPClient(false, timeout)
			defer client.CloseIdleConnections()
			api := seafileAPI{origin: server.URL, client: client}
			err := api.authenticate(t.Context(), "admin@example.test", seafileTestPassword)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), seafileTestPassword) {
				t.Fatalf("expected safe %q error, got %v", tc.want, err)
			}
		})
	}
}
