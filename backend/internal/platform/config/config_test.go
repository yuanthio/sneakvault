package config

import (
	"reflect"
	"testing"
)

func TestLoadTrustedProxies(t *testing.T) {
	cases := []struct {
		appEnv, value string
		want          []string
	}{
		{"local", "", []string{}},
		{"production", "", []string{"nginx"}},
		{"production", "none", []string{"none"}},
		{"local", " 10.0.0.1, 192.168.0.0/24 ,", []string{"10.0.0.1", "192.168.0.0/24"}},
	}
	for _, tc := range cases {
		t.Setenv("TRUSTED_PROXIES", tc.value)
		if got := loadTrustedProxies(tc.appEnv); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("env=%s value=%q got=%v want %v", tc.appEnv, tc.value, got, tc.want)
		}
	}
}
