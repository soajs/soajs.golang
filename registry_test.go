package soajsgo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	tt := []struct {
		name             string
		serviceType      string
		serviceName      string
		envCode          string
		envRegAPI        string
		expectedRegistry *Registry
		expectedError    error
	}{
		{
			name:             "empty arguments",
			serviceType:      "service",
			serviceName:      "",
			envCode:          "",
			envRegAPI:        "",
			expectedRegistry: nil,
			expectedError:    errors.New("service name and env code are required"),
		},
		{
			name:             "empty environment",
			serviceType:      "service",
			serviceName:      "test",
			envCode:          "test",
			envRegAPI:        "",
			expectedRegistry: nil,
			expectedError:    errors.New("could not init registry api path: could not find environment variable SOAJS_REGISTRY_API"),
		},
		{
			name:             "bad api path",
			serviceType:      "service",
			serviceName:      "test",
			envCode:          "test",
			envRegAPI:        "localhost",
			expectedRegistry: nil,
			expectedError:    errors.New("could not init registry api path: invalid format for SOAJS_REGISTRY_API. Got [localhost], expected [hostname:port]"),
		},
		{
			name:             "bad api path port",
			serviceType:      "service",
			serviceName:      "test",
			envCode:          "test",
			envRegAPI:        "localhost:test",
			expectedRegistry: nil,
			expectedError:    errors.New("could not init registry api path: port must be an integer, got \"test\""),
		},
		{
			name:             "bad api call",
			serviceType:      "service",
			serviceName:      "test",
			envCode:          "test",
			envRegAPI:        "127.0.0.1:123",
			expectedRegistry: nil,
			expectedError:    errors.New("could not init registry from api gateway: Get \"http://127.0.0.1:123/getRegistry?env=test&serviceName=test&type=service\": dial tcp 127.0.0.1:123: connect: connection refused"),
		},
	}
	lastEnvRegAPI := os.Getenv(EnvRegistryAPIAddress)
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.Setenv(EnvRegistryAPIAddress, tc.envRegAPI))
			reg, err := New(context.Background(), tc.serviceName, tc.envCode, tc.serviceType, false)
			assert.Equal(t, tc.expectedError, err)
			assert.Equal(t, tc.expectedRegistry, reg)
			assert.NoError(t, os.Setenv(EnvRegistryAPIAddress, lastEnvRegAPI))
		})
	}
}

func TestNewFromConfig(t *testing.T) {
	tt := []struct {
		name        string
		config      Config
		envRegAPI   string
		envEnv      string
		expectedErr error
	}{
		{
			name:        "registry error",
			config:      Config{},
			envRegAPI:   "api",
			envEnv:      "",
			expectedErr: errors.New("could not init registry api path: invalid format for SOAJS_REGISTRY_API. Got [api], expected [hostname:port]"),
		},
		{
			name:        "empty env",
			config:      Config{},
			envRegAPI:   "api:123",
			envEnv:      "",
			expectedErr: errors.New("could not find environment variable SOAJS_ENV"),
		},
		{
			name:        "bad config",
			config:      Config{},
			envRegAPI:   "api:123",
			envEnv:      "env",
			expectedErr: errors.New("could not find [Type] in your config, type is <required>"),
		},
		{
			name: "registry error",
			config: Config{
				Type:           "type",
				ServiceName:    "name",
				ServiceVersion: "1",
				ServicePort:    4000,
				Maintenance: maintenance{
					Port: maintenancePort{
						Type: "inherit",
					},
					Readiness: "/heartbeat",
				},
				ServiceGroup: "group-a",
			},
			envRegAPI:   "api:123",
			envEnv:      "env",
			expectedErr: errors.New("could not fetch registry: could not init registry from api gateway: Get"),
		},
	}
	lastEnvRegAPI := os.Getenv(EnvRegistryAPIAddress)
	lastEnvEnv := os.Getenv(EnvSoajsEnv)
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.Setenv(EnvRegistryAPIAddress, tc.envRegAPI))
			require.NoError(t, os.Setenv(EnvSoajsEnv, tc.envEnv))

			ctx, cancel := context.WithCancel(context.Background())
			_, err := NewFromConfig(ctx, tc.config)
			cancel()
			assert.Contains(t, err.Error(), tc.expectedErr.Error())

			assert.NoError(t, os.Setenv(EnvRegistryAPIAddress, lastEnvRegAPI))
			assert.NoError(t, os.Setenv(EnvSoajsEnv, lastEnvEnv))
		})
	}
}

func TestManualDeploy(t *testing.T) {
	tt := []struct {
		name            string
		envDeployManual string
		config          Config
		expectedErr     error
	}{
		{
			name:            "bad env",
			envDeployManual: "bad",
			config:          Config{},
			expectedErr:     errors.New("could not parse SOAJS_DEPLOY_MANUAL environment variable: strconv.ParseBool: parsing \"bad\": invalid syntax"),
		},
		{
			name:            "post err",
			envDeployManual: "true",
			config:          Config{ServiceName: "test"},
			expectedErr:     errors.New("could not call http://localhost/register: Post"),
		},
	}
	envDeployManual := os.Getenv(EnvDeployManual)
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.Setenv(EnvDeployManual, tc.envDeployManual))

			addr := registryPath("localhost")
			err := manualDeploy(tc.config, addr)
			assert.Contains(t, err.Error(), tc.expectedErr.Error())

			require.NoError(t, os.Setenv(EnvDeployManual, envDeployManual))
		})
	}
}

func TestRegistry_Reload(t *testing.T) {
	reg := Registry{}
	assert.Error(t, reg.Reload())
}

func TestRegistry_autoReloadDuration(t *testing.T) {
	tt := []struct {
		name             string
		reg              *Registry
		expectedDuration time.Duration
	}{
		{
			name: "configured",
			reg: &Registry{
				ServiceConfig: ServiceConfig{
					Awareness: ServiceConfigIntervals{
						AutoReloadRegistry: 3000}}},
			expectedDuration: time.Second * 3,
		},
		{
			name:             "empty",
			reg:              &Registry{},
			expectedDuration: time.Hour,
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expectedDuration, tc.reg.autoReloadDuration())
		})
	}
}

func TestRegistry_Database(t *testing.T) {
	tt := []struct {
		name             string
		dbName           string
		reg              *Registry
		expectedDatabase *Database
		expectedErr      error
	}{
		{
			name:             "empty db name",
			dbName:           "",
			reg:              &Registry{},
			expectedDatabase: nil,
			expectedErr:      errors.New("database name is required"),
		},
		{
			name:   "core dbs",
			dbName: "core",
			reg: &Registry{
				CoreDBs: map[string]Database{"core": {
					Name: "core database",
				}},
			},
			expectedDatabase: &Database{
				Name: "core database",
			},
			expectedErr: nil,
		},
		{
			name:   "meta dbs",
			dbName: "meta",
			reg: &Registry{
				TenantMetaDBs: map[string]Database{"meta": {
					Name: "meta database",
				}},
			},
			expectedDatabase: &Database{
				Name: "meta database",
			},
			expectedErr: nil,
		},
		{
			name:             "no dbs",
			dbName:           "empty",
			reg:              &Registry{},
			expectedDatabase: nil,
			expectedErr:      errors.New("could not found database"),
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			db, err := tc.reg.Database(tc.dbName)
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedDatabase, db)
		})
	}
}

func TestRegistry_Databases(t *testing.T) {
	tt := []struct {
		name              string
		reg               *Registry
		expectedDatabases map[string]Database
		expectedErr       error
	}{
		{
			name:              "not found",
			reg:               &Registry{},
			expectedDatabases: nil,
			expectedErr:       errors.New("could not found databases"),
		},
		{
			name: "found",
			reg: &Registry{
				CoreDBs:       map[string]Database{"core": {Name: "core"}},
				TenantMetaDBs: map[string]Database{"meta": {Name: "meta"}},
			},
			expectedDatabases: map[string]Database{"core": {Name: "core"}, "meta": {Name: "meta"}},
			expectedErr:       nil,
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			dbs, err := tc.reg.Databases()
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedDatabases, dbs)
		})
	}
}

func TestRegistry_Resource(t *testing.T) {
	tt := []struct {
		name             string
		resourceName     string
		reg              *Registry
		expectedResource *Resource
		expectedErr      error
	}{
		{
			name:             "empty name",
			reg:              &Registry{},
			expectedResource: nil,
			expectedErr:      errors.New("resource name is required"),
		},
		{
			name:         "found",
			resourceName: "good",
			reg: &Registry{
				Resources: Resources{"0": map[string]Resource{
					"bad":  {Name: "bad"},
					"good": {Name: "good"},
				}},
			},
			expectedResource: &Resource{Name: "good"},
			expectedErr:      nil,
		},
		{
			name:         "not found",
			resourceName: "good",
			reg: &Registry{
				Resources: Resources{"0": map[string]Resource{
					"bad": {Name: "bad"},
				}},
			},
			expectedResource: nil,
			expectedErr:      errors.New("resource not found"),
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			res, err := tc.reg.Resource(tc.resourceName)
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedResource, res)
		})
	}
}

func TestRegistry_Service(t *testing.T) {
	tt := []struct {
		name            string
		serviceName     string
		reg             *Registry
		expectedService *Service
		expectedErr     error
	}{
		{
			name:            "empty name",
			serviceName:     "",
			reg:             &Registry{},
			expectedService: nil,
			expectedErr:     errors.New("service name is required"),
		},
		{
			name:        "found",
			serviceName: "good",
			reg: &Registry{
				Services: map[string]Service{
					"bad":  {Port: 1},
					"good": {Port: 2},
				},
			},
			expectedService: &Service{Port: 2},
			expectedErr:     nil,
		},
		{
			name:        "not found",
			serviceName: "good",
			reg: &Registry{
				Services: map[string]Service{
					"bad": {Port: 1},
				},
			},
			expectedService: nil,
			expectedErr:     errors.New("service not found"),
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			s, err := tc.reg.Service(tc.serviceName)
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedService, s)
		})
	}
}

func TestRegistry_GetCustom(t *testing.T) {
	tt := []struct {
		name           string
		customName     string
		reg            *Registry
		expectedCustom interface{}
		expectedErr    error
	}{
		{
			name:       "get specific custom - found",
			customName: "myCustom",
			reg: &Registry{
				Custom: CustomRegistries{
					"myCustom": {
						Name:   "myCustom",
						Value:  map[string]interface{}{"key": "value"},
						Locked: true,
					},
					"other": {
						Name:  "other",
						Value: "test",
					},
				},
			},
			expectedCustom: &CustomRegistry{
				Name:   "myCustom",
				Value:  map[string]interface{}{"key": "value"},
				Locked: true,
			},
			expectedErr: nil,
		},
		{
			name:       "get specific custom - not found",
			customName: "missing",
			reg: &Registry{
				Custom: CustomRegistries{
					"other": {
						Name:  "other",
						Value: "test",
					},
				},
			},
			expectedCustom: nil,
			expectedErr:    errors.New("custom registry not found"),
		},
		{
			name:       "get all custom registries",
			customName: "",
			reg: &Registry{
				Custom: CustomRegistries{
					"custom1": {
						Name:  "custom1",
						Value: "value1",
					},
					"custom2": {
						Name:  "custom2",
						Value: "value2",
					},
				},
			},
			expectedCustom: CustomRegistries{
				"custom1": {
					Name:  "custom1",
					Value: "value1",
				},
				"custom2": {
					Name:  "custom2",
					Value: "value2",
				},
			},
			expectedErr: nil,
		},
		{
			name:           "no custom registries found",
			customName:     "",
			reg:            &Registry{Custom: CustomRegistries{}},
			expectedCustom: nil,
			expectedErr:    errors.New("no custom registries found"),
		},
	}
	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			custom, err := tc.reg.GetCustom(tc.customName)
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedCustom, custom)
		})
	}
}

func TestDatabaseProtocol(t *testing.T) {
	var reg Registry
	b := []byte(`{"coreDB":{"provision":{"name":"core_provision","cluster":"c1","protocol":"mongodb+srv://","servers":[{"host":"cluster0.example.test"}]},
		"session":{"name":"core_session","servers":[{"host":"127.0.0.1","port":27017}]}}}`)
	if err := json.Unmarshal(b, &reg); err != nil {
		t.Fatal(err)
	}
	p := reg.CoreDBs["provision"]
	if p.Protocol != "mongodb+srv://" || len(p.Server) != 1 || p.Server[0].Host != "cluster0.example.test" || p.Server[0].Port != 0 {
		t.Fatalf("%+v", p)
	}
	if s := reg.CoreDBs["session"]; s.Protocol != "" {
		t.Fatalf("%+v", s)
	}
	out, err := json.Marshal(reg.CoreDBs["session"])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "protocol") {
		t.Fatalf("an empty protocol is written: %s", out)
	}
}

func TestServiceConfigOAuth(t *testing.T) {
	var reg Registry
	b := []byte(`{"serviceConfig":{"oauth":{"grants":["password","refresh_token"],"debug":false,"accessTokenLifetime":7200,"refreshTokenLifetime":1209600.5}}}`)
	if err := json.Unmarshal(b, &reg); err != nil {
		t.Fatal(err)
	}
	o := reg.ServiceConfig.OAuth
	if o == nil || len(o.Grants) != 2 || o.Grants[1] != "refresh_token" || o.AccessTokenLifetime != 7200 || o.RefreshTokenLifetime != 1209600.5 {
		t.Fatalf("%+v", o)
	}
	var none Registry
	if err := json.Unmarshal([]byte(`{"serviceConfig":{}}`), &none); err != nil {
		t.Fatal(err)
	}
	if none.ServiceConfig.OAuth != nil {
		t.Fatalf("%+v", none.ServiceConfig.OAuth)
	}
}

func TestServiceConfigOAuthWrongTypes(t *testing.T) {
	for _, tc := range []struct {
		name, oauth string
		want        ServiceConfigOAuth
	}{
		{"string lifetime", `{"accessTokenLifetime":"7200","refreshTokenLifetime":60}`, ServiceConfigOAuth{RefreshTokenLifetime: 60}},
		{"string grants", `{"grants":"password","accessTokenLifetime":7200}`, ServiceConfigOAuth{AccessTokenLifetime: 7200}},
		{"mixed grants", `{"grants":["password",1]}`, ServiceConfigOAuth{}},
		{"string debug", `{"debug":"yes","grants":["password"]}`, ServiceConfigOAuth{Grants: []string{"password"}}},
		{"object lifetimes", `{"accessTokenLifetime":{"s":1},"refreshTokenLifetime":[1]}`, ServiceConfigOAuth{}},
		{"null", `null`, ServiceConfigOAuth{}},
		{"null fields", `{"grants":null,"accessTokenLifetime":null}`, ServiceConfigOAuth{}},
		{"array", `[1,2]`, ServiceConfigOAuth{}},
		{"string", `"oauth"`, ServiceConfigOAuth{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reg Registry
			b := []byte(`{"name":"dev","serviceConfig":{"oauth":` + tc.oauth + `},"coreDB":{"provision":{"name":"core_provision"}}}`)
			if err := json.Unmarshal(b, &reg); err != nil {
				t.Fatalf("the registry did not load: %v", err)
			}
			if reg.Name != "dev" || reg.CoreDBs["provision"].Name != "core_provision" {
				t.Fatalf("the rest of the registry was not read: %q %+v", reg.Name, reg.CoreDBs)
			}
			got := ServiceConfigOAuth{}
			if reg.ServiceConfig.OAuth != nil {
				got = *reg.ServiceConfig.OAuth
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestOAuthConfig(t *testing.T) {
	var reg Registry
	if reg.OAuthConfig() != nil {
		t.Fatal("no oauth settings must answer nil")
	}
	if err := json.Unmarshal([]byte(`{"serviceConfig":{"oauth":{"grants":["password"],"accessTokenLifetime":60}}}`), &reg); err != nil {
		t.Fatal(err)
	}
	o := reg.OAuthConfig()
	if o == nil || o.AccessTokenLifetime != 60 || len(o.Grants) != 1 {
		t.Fatalf("%+v", o)
	}
	o.Grants[0] = "changed"
	if reg.ServiceConfig.OAuth.Grants[0] != "password" {
		t.Fatal("the copy shares the registry's grants")
	}
}
