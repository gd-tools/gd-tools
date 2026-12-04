package account

import "testing"

func TestValidateAliases(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
		invalid           bool
	}{
		{"normalize and deduplicate", " Info, HELP, info, , Help, Sales ", "info,help,sales", false},
		{"empty", " , ", "", false},
		{"invalid local part", "help, bad alias", "", true},
		{"full address", "help@example.test", "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.input
			err := validateAliases("aliases", &value)
			if tt.invalid {
				requireAccountError(t, err, "invalid email alias")
				if value != tt.input {
					t.Fatal("validation modified the invalid input")
				}
				return
			}
			if err != nil || value != tt.want {
				t.Fatalf("aliases = %q, error = %v, want %q", value, err, tt.want)
			}
		})
	}
}
