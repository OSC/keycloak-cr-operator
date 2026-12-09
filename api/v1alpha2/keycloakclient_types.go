/*
Copyright 2026 Ohio Supercomputer Center.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha2

import (
	"fmt"
	"maps"
	"strconv"

	"github.com/Nerzal/gocloak/v13"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	keycloakcommon "github.com/OSC/keycloak-cr-operator/api/common"
	"github.com/OSC/keycloak-cr-operator/internal/models"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// KeycloakClientSpec defines the desired state of KeycloakClient
type KeycloakClientSpec struct {
	// Access TODO: Add Access property later
	// +optional
	// Access interface{} `json:"access,omitempty"`

	// AdminURL is the URL for the admin console
	// +optional
	AdminURL *string `json:"adminUrl,omitempty"`

	// Attributes are arbitrary key-value pairs passed directly to Keycloak's client attributes.
	// +optional
	// +kubebuilder:validation:XValidation:rule="!('access.token.lifespan' in self)",message="use spec.accessTokenLifespan instead of attributes['access.token.lifespan']"
	// +kubebuilder:validation:XValidation:rule="!('login_theme' in self)",message="use spec.loginTheme instead of attributes['login_theme']"
	Attributes *map[string]string `json:"attributes,omitempty"`

	// AuthenticationFlowBindingOverrides is the map of authentication flow binding overrides
	// TODO: Implement if needed
	// +optional
	// AuthenticationFlowBindingOverrides *map[string]string `json:"authenticationFlowBindingOverrides,omitempty"`

	// AuthorizationServicesEnabled indicates if authorization services are enabled
	// +kubebuilder:default=false
	// +optional
	AuthorizationServicesEnabled *bool `json:"authorizationServicesEnabled,omitempty"`

	// AuthorizationSettings TODO: Add AuthorizationSettings property later
	// +optional
	// AuthorizationSettings interface{} `json:"authorizationSettings,omitempty"`

	// BaseURL is the base URL for the client
	// +optional
	BaseURL *string `json:"baseUrl,omitempty"`

	// BearerOnly indicates if the client is bearer-only
	// +kubebuilder:default=false
	// +optional
	BearerOnly *bool `json:"bearerOnly,omitempty"`

	// ClientAuthenticatorType is the client authenticator type
	// +kubebuilder:default="client-secret"
	// +optional
	ClientAuthenticatorType *string `json:"clientAuthenticatorType,omitempty"`

	// ClientID is the unique identifier for the client
	// +optional
	ClientID *string `json:"clientID"`

	// ConsentRequired indicates if consent is required
	// +optional
	ConsentRequired *bool `json:"consentRequired,omitempty"`

	// DefaultClientScopes is the default client scopes
	// +kubebuilder:default={}
	// +optional
	DefaultClientScopes *[]string `json:"defaultClientScopes,omitempty"`

	// DefaultRoles is the default roles
	// +kubebuilder:default={}
	// +optional
	DefaultRoles *[]string `json:"defaultRoles,omitempty"`

	// Description is the description of the client
	// +optional
	Description *string `json:"description,omitempty"`

	// DirectAccessGrantsEnabled indicates if direct access grants are enabled
	// +kubebuilder:default=true
	// +optional
	DirectAccessGrantsEnabled *bool `json:"directAccessGrantsEnabled,omitempty"`

	// Enabled indicates if the client is enabled
	// +kubebuilder:default=true
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// FrontChannelLogout is the front channel logout setting
	// +optional
	FrontChannelLogout *bool `json:"frontChannelLogout,omitempty"`

	// FullScopeAllowed indicates if full scope is allowed
	// +kubebuilder:default=true
	// +optional
	FullScopeAllowed *bool `json:"fullScopeAllowed,omitempty"`

	// ImplicitFlowEnabled indicates if implicit flow is enabled
	// +kubebuilder:default=false
	// +optional
	ImplicitFlowEnabled *bool `json:"implicitFlowEnabled,omitempty"`

	// Name is the display name for the client
	// +optional
	Name *string `json:"name,omitempty"`

	// NodeReRegistrationTimeout is the node re-registration timeout
	// +optional
	NodeReRegistrationTimeout *int32 `json:"nodeReRegistrationTimeout,omitempty"`

	// NotBefore is the not before setting
	// +optional
	NotBefore *int32 `json:"notBefore,omitempty"`

	// OptionalClientScopes is the optional client scopes
	// +kubebuilder:default={}
	// +optional
	OptionalClientScopes *[]string `json:"optionalClientScopes,omitempty"`

	// Origin is the origin of the client
	// +optional
	Origin *string `json:"origin,omitempty"`

	// Protocol is the protocol type
	// +kubebuilder:validation:Enum=openid-connect
	// +kubebuilder:default="openid-connect"
	// +optional
	Protocol *string `json:"protocol,omitempty"`

	// ProtocolMappers for the client
	// +optional
	ProtocolMappers []*keycloakcommon.KeycloakClientProtocolMapper `json:"protocolMappers,omitempty"`

	// PublicClient indicates if the client is public
	// +kubebuilder:default=false
	// +optional
	PublicClient *bool `json:"publicClient,omitempty"`

	// RedirectURIs is the list of valid redirect URIs
	// +kubebuilder:default={}
	// +optional
	RedirectURIs *[]string `json:"redirectUris"`

	// RegisteredNodes is the registered nodes, TODO: Add RegisteredNodes later
	// +optional
	// RegisteredNodes *map[string]int `json:"registeredNodes,omitempty"`

	// RegistrationAccessToken is the registration access token
	// +optional
	RegistrationAccessToken *string `json:"registrationAccessToken,omitempty"`

	// RootURL is the root URL for the client
	// +optional
	RootURL *string `json:"rootUrl,omitempty"`

	// ServiceAccountsEnabled indicates if service accounts are enabled
	// +kubebuilder:default=false
	// +optional
	ServiceAccountsEnabled *bool `json:"serviceAccountsEnabled,omitempty"`

	// StandardFlowEnabled indicates if standard flow is enabled
	// +optional
	StandardFlowEnabled *bool `json:"standardFlowEnabled,omitempty"`

	// SurrogateAuthRequired indicates if surrogate authentication is required
	// +optional
	SurrogateAuthRequired *bool `json:"surrogateAuthRequired,omitempty"`

	// WebOrigins is the list of valid web origins
	// +kubebuilder:default={}
	// +optional
	WebOrigins *[]string `json:"webOrigins,omitempty"`

	// BEGIN ATTRIBUTES

	// The client's login theme
	// +optional
	LoginTheme *string `json:"loginTheme,omitempty"`

	// Access token lifespan
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:Format=duration
	// +kubebuilder:validation:XValidation:rule="self >= duration('5m')",message="must be at least 5m"
	AccessTokenLifespan *metav1.Duration `json:"accessTokenLifespan,omitempty"`

	// END ATTRIBUTES

	// The Realm for the Keycloak Client
	// +optional
	Realm *string `json:"realm,omitempty"`

	// The Secret configuration
	// +optional
	Secret *KeycloakClientSecret `json:"secret,omitempty"`

	// The ConfigMap configuration
	// +optional
	ConfigMap *KeycloakClientConfigMap `json:"configMap,omitempty"`
}

// Defines the structure for the Keycloak Client Secret
type KeycloakClientSecret struct {
	// The Secret name, defaults to "<name>-secret"
	// +optional
	Name *string `json:"name,omitempty"`
	// +kubebuilder:default=true
	// +optional
	Create *bool `json:"create,omitempty"`
	// The Client Secret key
	// defaults to "client-secret" or "CLIENT_SECRET" based on envVarKeys
	// +optional
	ClientSecretKey *string `json:"clientSecretKey,omitempty"`
	// The Client ID key
	// Defaults to "client-id" or "CLIENT_ID" based on envVarKeys
	// +optional
	ClientIdKey *string `json:"clientIdKey,omitempty"`
	// The Issuer URL key
	// Defaults to "issuer-url" or "ISSUER_URL" based on envVarKeys
	// +optional
	IssuerUrlKey *string `json:"issuerUrlKey,omitempty"`
	// The cookie secret key
	// Defaults to "cookie-secret" or "COOKIE_SECRET" based on envVarKeys
	// +optional
	CookieSecretKey *string `json:"cookieSecretKey,omitempty"`
	// Whether to use envVar keys
	// +kubebuilder:default=true
	// +optional
	EnvVarKeys *bool `json:"envVarKeys,omitempty"`
	// The prefix for secret keys
	// +kubebuilder:default=""
	// +optional
	KeyPrefix *string `json:"keyPrefix,omitempty"`
}

// Defines the structure for ConfigMap configuration
type KeycloakClientConfigMap struct {
	// The ConfigMap name, will default to "<name>-config"
	// +optional
	Name *string `json:"name,omitempty"`

	// Whether to use envVar keys
	// +kubebuilder:default=true
	// +optional
	EnvVarKeys *bool `json:"envVarKeys,omitempty"`

	// The key for the Keycloak URL
	// defaults to "keycloak-url" or "KEYCLOAK_URL" based on envVarKeys
	// +optional
	KeycloakUrlKey *string `json:"keycloakUrlKey,omitempty"`

	// The key for the Keycloak host
	// defaults to "keycloak-host" or "KEYCLOAK_HOST" based on envVarKeys
	// +optional
	KeycloakHostKey *string `json:"keycloakHostKey,omitempty"`

	// The key for the Issuer URL
	// defaults to "issuer-url" or "ISSUER_URL" based on envVarKeys
	// +optional
	IssuerUrlKey *string `json:"issuerUrlKey,omitempty"`

	// The key for the Provider URL
	// defaults to "provider-url" or "PROVIDER_URL" based on envVarKeys
	// +optional
	ProviderUrlKey *string `json:"providerUrlKey,omitempty"`
	// The prefix for configmap keys
	// +kubebuilder:default=""
	// +optional
	KeyPrefix *string `json:"keyPrefix,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="ClientID",type=string,JSONPath=`.spec.clientID`,description="The Keycloak Client ClientID",priority=10
// +kubebuilder:printcolumn:name="Realm",type=string,JSONPath=`.spec.realm`,description="The Keycloak Client Realm",priority=10
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`,description="The readiness status of the resource",priority=0

// KeycloakClient is the Schema for the keycloakclients API
type KeycloakClient struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of KeycloakClient
	// +required
	Spec KeycloakClientSpec `json:"spec"`

	// status defines the observed state of KeycloakClient
	// +optional
	Status keycloakcommon.KeycloakClientStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// KeycloakClientList contains a list of KeycloakClient
type KeycloakClientList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []KeycloakClient `json:"items"`
}

// +kubebuilder:object:generate=false
type KeycloakClientData struct {
	Obj    KeycloakClient
	Config models.KeycloakConfig
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &KeycloakClient{}, &KeycloakClientList{})
		return nil
	})
}

func (k *KeycloakClient) GetClient(config *models.KeycloakConfig, existingClient *gocloak.Client) (*gocloak.Client, error) {
	client := gocloak.Client{}

	if config.ClientIDRequired != nil && (k.Spec.ClientID == nil || *k.Spec.ClientID == "") {
		requiredClientID, err := RequiredClientID(config, k)
		if err != nil {
			return nil, err
		}
		client.ClientID = &requiredClientID
	} else if k.Spec.ClientID == nil || *k.Spec.ClientID == "" {
		var clientID string
		if config.ClientIDPrefix != "" {
			clientID = fmt.Sprintf("%s-%s-%s", config.ClientIDPrefix, k.Namespace, k.Name)
		} else {
			clientID = fmt.Sprintf("%s-%s", k.Namespace, k.Name)
		}
		client.ClientID = &clientID
	} else {
		client.ClientID = k.Spec.ClientID
	}

	attributes := make(map[string]string)
	if existingClient != nil && existingClient.Attributes != nil {
		attributes = *existingClient.Attributes
	}
	if k.Spec.Attributes != nil {
		maps.Copy(attributes, *k.Spec.Attributes)
	}
	if k.Spec.LoginTheme != nil && *k.Spec.LoginTheme != "" {
		attributes["login_theme"] = *k.Spec.LoginTheme
	}
	if k.Spec.AccessTokenLifespan != nil && k.Spec.AccessTokenLifespan.Duration > 0 {
		seconds := int64(k.Spec.AccessTokenLifespan.Seconds())
		attributes["access.token.lifespan"] = strconv.FormatInt(seconds, 10)
	}
	if len(attributes) > 0 {
		client.Attributes = &attributes
	}

	client.AdminURL = k.Spec.AdminURL
	client.AuthorizationServicesEnabled = k.Spec.AuthorizationServicesEnabled
	client.BaseURL = k.Spec.BaseURL
	client.BearerOnly = k.Spec.BearerOnly
	client.ClientAuthenticatorType = k.Spec.ClientAuthenticatorType
	client.ConsentRequired = k.Spec.ConsentRequired
	client.DefaultClientScopes = k.Spec.DefaultClientScopes
	client.DefaultRoles = k.Spec.DefaultRoles
	client.Description = k.Spec.Description
	client.DirectAccessGrantsEnabled = k.Spec.DirectAccessGrantsEnabled
	client.Enabled = k.Spec.Enabled
	client.FrontChannelLogout = k.Spec.FrontChannelLogout
	client.FullScopeAllowed = k.Spec.FullScopeAllowed
	client.ImplicitFlowEnabled = k.Spec.ImplicitFlowEnabled
	client.Name = k.Spec.Name
	client.NodeReRegistrationTimeout = k.Spec.NodeReRegistrationTimeout
	client.NotBefore = k.Spec.NotBefore
	client.OptionalClientScopes = k.Spec.OptionalClientScopes
	client.Origin = k.Spec.Origin
	client.Protocol = k.Spec.Protocol
	client.PublicClient = k.Spec.PublicClient
	client.RedirectURIs = k.Spec.RedirectURIs
	client.RegistrationAccessToken = k.Spec.RegistrationAccessToken
	client.RootURL = k.Spec.RootURL
	client.ServiceAccountsEnabled = k.Spec.ServiceAccountsEnabled
	client.StandardFlowEnabled = k.Spec.StandardFlowEnabled
	client.SurrogateAuthRequired = k.Spec.SurrogateAuthRequired
	client.WebOrigins = k.Spec.WebOrigins

	protocolMappers, err := k.GetClientProtocolMappers()
	if err != nil {
		return nil, err
	}
	client.ProtocolMappers = &protocolMappers

	return &client, nil
}

func (k *KeycloakClient) GetClientProtocolMappers() ([]gocloak.ProtocolMapperRepresentation, error) {
	mappers := []gocloak.ProtocolMapperRepresentation{}

	if k.Spec.ProtocolMappers == nil {
		return mappers, nil
	}

	for _, m := range k.Spec.ProtocolMappers {
		mapper := gocloak.ProtocolMapperRepresentation{
			Name:            m.Name,
			Protocol:        m.Protocol,
			ProtocolMapper:  m.Type,
			ConsentRequired: m.ConsentRequired,
		}
		config := make(map[string]string)
		if m.IDTokenClaim != nil {
			config["id.token.claim"] = strconv.FormatBool(*m.IDTokenClaim)
		}
		if m.AccessTokenClaim != nil {
			config["access.token.claim"] = strconv.FormatBool(*m.AccessTokenClaim)
		}
		if m.UserinfoTokenClaim != nil {
			config["user.attribute"] = strconv.FormatBool(*m.UserinfoTokenClaim)
		}
		if m.IncludedClientAudience != nil {
			config["included.client.audience"] = *m.IncludedClientAudience
		}
		if m.UserAttribute != nil {
			config["user.attribute"] = *m.UserAttribute
		}
		if m.ClaimName != nil {
			config["claim.name"] = *m.ClaimName
		}
		if m.JsonTypeLabel != nil {
			config["jsonType.label"] = *m.JsonTypeLabel
		}
		if m.Config != nil {
			maps.Copy(config, *m.Config)
		}
		mapper.Config = &config
		mappers = append(mappers, mapper)
	}
	return mappers, nil
}
