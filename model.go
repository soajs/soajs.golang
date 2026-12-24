package soajsgo

import (
	"sync"
	"time"
)

type (
	// registerConf represents the config object to send to soajs gateway as post data.
	registerConf struct {
		Maintenance           maintenance  `json:"maintenance"`
		InterConnect          interconnect `json:"interConnect"`
		Name                  string       `json:"name"`
		Group                 string       `json:"group"`
		IP                    string       `json:"ip"`
		Type                  string       `json:"type"`
		Version               string       `json:"version"`
		SubType               string       `json:"subType"`
		Description           string       `json:"description"`
		RequestTimeout        int          `json:"requestTimeout"`
		RequestTimeoutRenewal int          `json:"requestTimeoutRenewal"`
		Port                  int          `json:"port"`
		Oauth                 bool         `json:"oauth"`
		Urac                  bool         `json:"urac"`
		UracProfile           bool         `json:"urac_Profile"`
		UracACL               bool         `json:"urac_ACL"`
		UracConfig            bool         `json:"urac_Config"`
		UracGroupConfig       bool         `json:"urac_GroupConfig"`
		TenantProfile         bool         `json:"tenant_Profile"`
		ProvisionACL          bool         `json:"provision_ACL"`
		ExtKeyRequired        bool         `json:"extKeyRequired"`
		Middleware            bool         `json:"mw"`
	}
	maintenance struct {
		Port      maintenancePort `json:"port"`
		Readiness string          `json:"readiness"`
		Commands  []struct {
			Label string `json:"label"`
			Path  string `json:"path"`
			Icon  string `json:"icon"`
		} `json:"commands"`
	}
	maintenancePort struct {
		Type  string `json:"type"`
		Value int    `json:"value"`
	}
	interconnect []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}

	// Connect represents the inter connect response
	Connect struct {
		Host    string `json:"host"`
		Headers struct {
			Key            string      `json:"key"`
			AccessToken    string      `json:"access_token"`
			SoajsInjectobj interface{} `json:"soajsinjectobj"`
		}
	}

	// registryAPIResponse represents registry API response from soajs.
	registryAPIResponse struct {
		Result  bool  `json:"result"`
		Ts      int64 `json:"ts"`
		Service struct {
			ServiceName string `json:"service"`
			Version     string `json:"version"`
			Type        string `json:"type"`
			Route       string `json:"route"`
		} `json:"service"`
		Registry Registry `json:"data"`
		Errors   struct {
			Codes   []int64 `json:"codes"`
			Details []struct {
				Code    int64  `json:"code"`
				Message string `json:"message"`
			} `json:"details"`
		} `json:"errors"`
	}
	// Registry represents registry structure.
	Registry struct {
		mu            sync.RWMutex
		TimeLoaded    int64  `json:"timeLoaded"`
		Name          string `json:"name"`
		Environment   string `json:"environment"`
		ServiceType   string
		CoreDBs       map[string]Database `json:"coreDB"`
		TenantMetaDBs map[string]Database `json:"tenantMetaDB"`
		ServiceConfig ServiceConfig       `json:"serviceConfig"`
		Custom        CustomRegistries    `json:"custom"`
		Resources     Resources           `json:"resources"`
		Services      map[string]Service  `json:"services"`
		// MCP answers GET /mcp/tools in Middleware; set by NewFromConfig, nil means the app handles the route.
		MCP *MCPTools `json:"-"`
	}
	// Database represents a Database structure with configuration fields.
	Database struct {
		Name    string `json:"name"`
		Prefix  string `json:"prefix"`
		Cluster string `json:"cluster"`
		// Protocol is the connection string scheme with its "://", as a cluster's config gives
		// it (for example "mongodb+srv://"); empty means "mongodb://". With mongodb+srv:// the
		// servers carry a host and no port.
		Protocol         string           `json:"protocol,omitempty"`
		Server           []DBHost         `json:"servers"`
		Credentials      Credentials      `json:"credentials"`
		Streaming        interface{}      `json:"streaming"`
		RegistryLocation RegistryLocation `json:"registryLocation"`
		URLParam         interface{}      `json:"URLParam"`
		ExtraParam       interface{}      `json:"extraParam"`

		// NOTE: session specific entries
		Store       interface{} `json:"store,omitempty"`
		Collection  string      `json:"collection,omitempty"`
		Stringify   bool        `json:"stringify,omitempty"`
		ExpireAfter int         `json:"expireAfter,omitempty"`
	}
	// DBHost represents host information.
	DBHost struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	}
	// Credentials contains username and password.
	Credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	// RegistryLocation represents database location.
	RegistryLocation struct {
		L1  string `json:"l1"`
		L2  string `json:"l2"`
		Env string `json:"env"`
	}
	// ServiceConfig represents service config.
	ServiceConfig struct {
		Awareness ServiceConfigIntervals `json:"awareness"`
		Agent     Agent                  `json:"agent"`
		Key       ServiceKey             `json:"key"`
		Logger    Logger                 `json:"logger"`
		Port      ServicePort            `json:"ports"`
		Cookie    Cookie                 `json:"cookie"`
		Session   Session                `json:"session"`
		// OAuth is the oauth service's token settings; nil when the registry has none.
		OAuth *ServiceConfigOAuth `json:"oauth,omitempty"`
	}
	// ServiceConfigOAuth represents the oauth service's token settings: the grants it accepts and
	// the token lifetimes in seconds. A zero value means the registry does not set it, or sets it
	// with another type: reading this block never fails (see UnmarshalJSON).
	ServiceConfigOAuth struct {
		Grants               []string `json:"grants,omitempty"`
		Debug                bool     `json:"debug,omitempty"`
		AccessTokenLifetime  float64  `json:"accessTokenLifetime,omitempty"`
		RefreshTokenLifetime float64  `json:"refreshTokenLifetime,omitempty"`
	}
	// ServiceConfigIntervals represents amount of time in milliseconds.
	ServiceConfigIntervals struct {
		CacheTTL            int           `json:"cacheTTL"`
		HealthCheckInterval int           `json:"healthCheckInterval"`
		AutoReloadRegistry  time.Duration `json:"autoReloadRegistry"`
		MaxLogCount         int           `json:"maxLogCount"`
		AutoRegisterService bool          `json:"autoRegisterService"`
	}
	// Agent contains topology direction.
	Agent struct {
		TopologyDir string `json:"topologyDir"`
	}
	// ServiceKey represents which algorithm should bcrypt use and secret phrase to encrypt tenant key security accordingly.
	ServiceKey struct {
		Algorithm string `json:"algorithm"`
		Password  string `json:"password"`
	}
	// Logger represents custom logger object.
	Logger struct {
		Src       bool      `json:"src"`
		Level     string    `json:"level"`
		Formatter Formatter `json:"formatter"`
	}
	// Formatter contains specific configuration for logging formatting.
	Formatter struct {
		LevelInString bool   `json:"levelInString"`
		OutputMode    string `json:"outputMode"`
	}
	// ServicePort provides default ports.
	ServicePort struct {
		Controller     int `json:"controller"`
		MaintenanceInc int `json:"maintenanceInc"`
		RandomInc      int `json:"randomInc"`
	}
	// Cookie contents the cookie secret phrase, used to encrypt cookie values, minimum 5 characters.
	Cookie struct {
		Secret string `json:"secret"`
	}
	// Session is session data from the multi-tenant session.
	Session struct {
		Name              string        `json:"name"`
		Secret            string        `json:"secret"`
		Cookie            SessionCookie `json:"cookie"`
		Resave            bool          `json:"resave"`
		SaveUninitialized bool          `json:"saveUninitialized"`
		Rolling           bool          `json:"rolling"`
		Unset             string        `json:"unset"`
	}
	// SessionCookie represents path where cookies should be created and other options related to cookies.
	SessionCookie struct {
		Path     string      `json:"path"`
		HTTPOnly bool        `json:"httpOnly"`
		Secure   bool        `json:"secure"`
		MaxAge   interface{} `json:"maxAge"`
	}
	// CustomRegistries is CustomRegistry map.
	CustomRegistries map[string]CustomRegistry

	// CustomRegistry represents custom registry information.
	CustomRegistry struct {
		ID      string      `json:"_id"`
		Name    string      `json:"name"`
		Locked  bool        `json:"locked"`
		Plugged bool        `json:"plugged"`
		Shared  bool        `json:"shared"`
		Value   interface{} `json:"value"`
		Created string      `json:"created"`
		Author  string      `json:"author"`
	}
	// Resources represents resource map.
	Resources map[string]map[string]Resource
	// Resource represents resource structure.
	Resource struct {
		ID       string      `json:"_id"`
		Name     string      `json:"name"`
		Type     string      `json:"type"`
		Category string      `json:"category"`
		Created  string      `json:"created"`
		Author   string      `json:"author"`
		Locked   bool        `json:"locked"`
		Plugged  bool        `json:"plugged"`
		Shared   bool        `json:"shared"`
		Config   interface{} `json:"config"`
	}
	// Service represents service structure.
	Service struct {
		Group string `json:"group"`
		Port  int    `json:"port"`
	}

	// ContextData represents http context data information.
	ContextData struct {
		Tenant         Tenant                 `json:"tenant"`
		Urac           Urac                   `json:"urac"`
		ServicesConfig map[string]interface{} `json:"servicesConfig"`
		Device         string                 `json:"device"`
		Geo            map[string]string      `json:"geo"`
		Awareness      Host                   `json:"awareness"`
		Reg            *Registry              `json:"reg"`
	}
	// headerInfo represents header info structure.
	headerInfo struct {
		Tenant      Tenant            `json:"tenant"`
		Key         Key               `json:"key"`
		Application Application       `json:"application"`
		Package     Package           `json:"package"`
		Device      string            `json:"device"`
		Geo         map[string]string `json:"geo"`
		Urac        Urac              `json:"urac"`
		Awareness   Host              `json:"awareness"`
		Param       Param             `json:"param"`
	}
	// Tenant contains the tenant information.
	Tenant struct {
		ID          string      `json:"id"`
		Code        string      `json:"code"`
		Locked      bool        `json:"locked"`
		Key         Key         `json:"key"`
		Roaming     interface{} `json:"roaming,omitempty"` // TODO: implement struct
		Application Application `json:"application,omitempty"`
		Profile     interface{} `json:"profile"`
		Main        TenantMain  `json:"main"`
	}
	// Host represents intern connect host information.
	Host struct {
		Host         string             `json:"host"`
		Port         int                `json:"port"`
		InterConnect headerInterconnect `json:"interConnect"`
	}
	headerInterconnect []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Host    string `json:"host"`
		Port    int    `json:"port"`
		Latest  string `json:"latest"`
	}
	// TenantMain represents Tenant main.
	TenantMain struct {
		ID   string `json:"id"`
		Code string `json:"code"`
	}
	// Key represents the key that is making the call to the API.
	Key struct {
		Config map[string]interface{} `json:"config"`
		IKey   string                 `json:"iKey"`
		EKey   string                 `json:"eKey"`
	}
	// Application represents the product that is making the call to the API.
	Application struct {
		Product          string                 `json:"product"`
		Package          string                 `json:"package"`
		AppID            string                 `json:"appId"`
		ACL              interface{}            `json:"acl"`
		ACLAllEnv        interface{}            `json:"acl_all_env"`
		PackageACL       map[string]interface{} `json:"package_acl"`
		PackageACLAllEnv map[string]interface{} `json:"package_acl_all_env"`
	}
	// Package represents the Productization that the tenant making the call to the API is using.
	Package struct {
		ACL       map[string]interface{} `json:"acl"`
		ACLAllEnv map[string]interface{} `json:"acl_all_env"`
	}
	// Urac is the logged in user record in case urac is set to true.
	Urac struct {
		ID          string      `json:"_id"`
		Username    string      `json:"username"`
		FirstName   string      `json:"firstName"`
		LastName    string      `json:"lastName"`
		Email       string      `json:"email"`
		Groups      []string    `json:"groups"`
		SocialLogin interface{} `json:"socialLogin"`
		Tenant      Tenant      `json:"tenant"`
		Profile     interface{} `json:"profile"`
		ACL         interface{} `json:"acl"`
		ACLAllEnv   interface{} `json:"acl_AllEnv"`
	}
	// Param represents Urac params.
	Param struct {
		UracProfile bool `json:"urac_profile"`
		UracACL     bool `json:"urac_ACL"`
	}
)
