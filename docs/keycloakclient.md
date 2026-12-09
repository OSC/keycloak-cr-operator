# KeycloakClient

### Table of Contents
- [CRD Overview](#crd-overview)
- [Migrating from v1alpha1 to v1alpha2](#migrating-from-v1alpha1-to-v1alpha2)
- [Default Values Applied by Webhook](#default-values-applied-by-webhook)
- [Using an Existing Secret](#using-an-existing-secret)
- [Creating a Secret Automatically](#creating-a-secret-automatically)
- [Secret Creation](#secret-creation)
- [ConfigMap Creation](#configmap-creation)
- [Protocol Mappers](#protocol-mappers)
- [ClientID Template Enforcement](#clientid-template-enforcement)
- [OAuth2 Proxy Integration](#oauth2-proxy-integration)
- [Checksum Updates for Deployments and StatefulSets](#checksum-updates-for-deployments-and-statefulsets)

## CRD Overview
The operator manages Keycloak clients through the `KeycloakClient` Custom Resource Definition (CRD). This CRD supports various Keycloak client properties and configurations.

For detailed information about all available fields and their usage, please refer to the [KeycloakClient CRD documentation](docs/crds.md).

## Migrating from v1alpha1 to v1alpha2

### API Version Update
Update the API version in your existing KeycloakClient resources from `keycloak.osc.edu/v1alpha1` to `keycloak.osc.edu/v1alpha2`.

### Secret Configuration Changes
The `clientSecretRef` field has been renamed to `secret` and restructured:

**v1alpha1 (old):**
```yaml
spec:
  clientSecretRef:
    name: "my-secret"
    key: "client-secret"
    create: true
    envVarKeys: true
```

**v1alpha2 (new):**
```yaml
spec:
  secret:
    name: "my-secret"
    clientSecretKey: "client-secret"
    clientIdKey: "client-id"
    issuerUrlKey: "issuer-url"
    create: true
    envVarKeys: true
```

### Configuration Mapping

| v1alpha1 Field | v1alpha2 Field | Notes |
|----------------|----------------|-------|
| `clientSecretRef.name` | `secret.name` | Same functionality |
| `clientSecretRef.key` | `secret.clientSecretKey` | Renamed for clarity |
| N/A | `secret.clientIdKey` | New field for Client ID key |
| N/A | `secret.issuerUrlKey` | New field for Issuer URL key |
| `clientSecretRef.create` | `secret.create` | Same functionality |
| `clientSecretRef.envVarKeys` | `secret.envVarKeys` | Same functionality |

The operator automatically defaults the new secret configuration when migrating, but it's recommended to update your manifests to explicitly specify the new structure.

## Default Values Applied by Webhook
When creating or updating a KeycloakClient, the webhook automatically applies the following defaults:

- **ClientID**: If not specified, it will be auto-generated using the pattern:
  - If `--keycloak-client-id-required` template is used, that template is the value used for `clientID`. See [ClientID Template Enforcement](#clientid-template-enforcement) for details.
  - If `--keycloak-client-id-prefix` is set in the operator configuration: `prefix-namespace-name`
  - If no prefix: `namespace-name`

- **Realm**: If not specified, it will default to the operator's configured `--keycloak-default-realm`

- **Secret**: When `clientAuthenticatorType` is "client-secret" and `publicClient` is false:
  - If `secret` is not set, it will be auto-created with:
    - `name`: `name-secret` (where `name` is the KeycloakClient resource name)
    - `clientSecretKey`: `client-secret` or `CLIENT_SECRET` based on `envVarKeys`
    - `clientIdKey`: `client-id` or `CLIENT_ID` based on `envVarKeys`
    - `issuerUrlKey`: `issuer-url` or `ISSUER_URL` based on `envVarKeys`
    - `create`: `true` (indicating the secret should be auto-created)
    - `envVarKeys`: `true` (use EnvVar keys for Secret data)

- **ConfigMap**:
  - `name`: If not specified, it will default to `name-config` (where `name` is the KeycloakClient resource name)
  - `envVarKeys`: `true` (use EnvVar keys for ConfigMap data)

## Using an Existing Secret
To reference an existing Kubernetes Secret for the client secret:

```yaml
apiVersion: keycloak.osc.edu/v1alpha2
kind: KeycloakClient
metadata:
  name: example-client
  namespace: default
spec:
  # Define the Keycloak realm
  realm: "my-realm"

  # Define the client ID (optional - will default to namespace-name)
  clientID: "my-client-id"

  # Reference an existing secret
  secret:
    name: "existing-secret"
    clientSecretKey: "client-secret"
    clientIdKey: "client-id"
    issuerUrlKey: "issuer-url"
    # Set to false if you want to use an existing secret without creating it
    create: false
    # Do not force EnvVar keys in Secret
    envVarKeys: false
  configMap:
    name: my-client-config
    # Use EnvVar keys in ConfigMap
    envVarKeys: true

  # Other client properties
  name: "Example Client"
  description: "An example Keycloak client"
  enabled: true
  publicClient: false
  redirectUris:
    - "https://example.com/callback"
  webOrigins:
    - "https://example.com"
  defaultClientScopes:
    - web-origins
    - profile
    - email
```

When referencing an existing secret, the operator uses the label `keycloak.osc.edu/keycloakclient` to identify which KeycloakClient owns the secret. This allows the operator to properly manage the relationship between Keycloak clients and their secrets.

Example of a secret with the required label:
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: existing-secret
  namespace: default
  labels:
    keycloak.osc.edu/keycloakclient: "example-client"
type: Opaque
data:
  client-secret: <base64-encoded-secret>
```

## Creating a Secret Automatically
To have the operator automatically create a secret with a generated client secret:

```yaml
apiVersion: keycloak.osc.edu/v1alpha2
kind: KeycloakClient
metadata:
  name: example-client-auto-secret
  namespace: default
spec:
  # Define the Keycloak realm
  realm: "my-realm"

  # Define the client ID (optional - will default to namespace-name)
  clientID: "my-client-id"

  # Configure secret creation
  secret:
    # Name will default to name-secret if not specified
    name: "my-client-secret"
    clientSecretKey: "client-secret"
    clientIdKey: "client-id"
    issuerUrlKey: "issuer-url"
    # Set to true (default) to create the secret automatically
    create: true
    # Use EnvVar keys in Secret
    envVarKeys: true
    # Prefix for secret keys
    keyPrefix: ""
  configMap:
    name: my-client-config
    # Use EnvVar keys in ConfigMap
    envVarKeys: true

  # Other client properties
  name: "Example Client with Auto Secret"
  description: "An example Keycloak client with auto-created secret"
  enabled: true
  publicClient: false
  redirectUris:
    - "https://example.com/callback"
  webOrigins:
    - "https://example.com"
  defaultClientScopes:
    - web-origins
    - profile
    - email
```

## Secret Creation
The operator creates Kubernetes Secrets containing client credentials with the following structure:
- `CLIENT_ID`: The client ID
- `CLIENT_SECRET`: The client secret value
- `COOKIE_SECRET`: A randomly generated secret used for OAuth2 Proxy cookie encryption
- `ISSUER_URL`: The issuer URL for OpenID Connect

The `COOKIE_SECRET` is specifically intended to be used with OAuth2 Proxy for securing cookies. It is automatically generated upon Secret creation and not modified on updates. If the cookie secret keys are removed from the Secret, a new random cookie secret will be added back to the Secret.

When `envVarKeys` is set to `false` in the Secret configuration, the operator will use `client-id`, `client-secret`, `cookie-secret` and `issuer-url` keys.

Set `keyPrefix` to give all Secret keys a prefix.

Example Secret structure:
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: example-client-secret
  namespace: default
type: Opaque
data:
  CLIENT_ID: "example-client"
  CLIENT_SECRET: <base64-encoded-secret>
  COOKIE_SECRET: <base64-encoded-cookie-secret>
  ISSUER_URL: "https://keycloak.example.com/realms/my-realm"
```

### Secret Configuration Options

The `secret` field has the following configurable properties:

| Property | Description | Default |
|----------|-------------|---------|
| `name` | The Secret name | `<name>-secret` |
| `create` | Whether to create the secret automatically | `true` |
| `clientSecretKey` | The key for the client secret in the Secret | `client-secret` or `CLIENT_SECRET` (based on `envVarKeys`) |
| `clientIdKey` | The key for the client ID in the Secret | `client-id` or `CLIENT_ID` (based on `envVarKeys`) |
| `issuerUrlKey` | The key for the issuer URL in the Secret | `issuer-url` or `ISSUER_URL` (based on `envVarKeys`) |
| `envVarKeys` | Whether to use environment variable-style keys (uppercase with underscores) | `true` |
| `keyPrefix` | A prefix to add to all secret keys | `` (empty) |

## ConfigMap Creation
The operator creates Kubernetes ConfigMaps with Keycloak client configuration:
- `KEYCLOAK_URL`: The Keycloak server URL
- `KEYCLOAK_HOST`: The Keycloak host
- `ISSUER_URL`: The issuer URL for OpenID Connect
- `PROVIDER_URL`: The URL to OpenID Connect configuration, eg: `<realm-url>/.well-known/openid-configuration`

When `envVarKeys` is set to `false` in the ConfigMap configuration, the operator will use keys `keycloak-url`, `keycloak-host`, `issuer-url`, and `provider-url`.

Example ConfigMap structure:
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: example-client-config
  namespace: default
data:
  KEYCLOAK_URL: "https://keycloak.example.com"
  KEYCLOAK_HOST: "keycloak.example.com"
  ISSUER_URL: "https://keycloak.example.com/realms/my-realm"
  PROVIDER_URL: "https://keycloak.example.com/realms/my-realm/.well-known/openid-configuration"
```

### ConfigMap Configuration Options

The `configMap` field has the following configurable properties:

| Property | Description | Default |
|----------|-------------|---------|
| `name` | The ConfigMap name | `<name>-config` |
| `envVarKeys` | Whether to use environment variable-style keys (uppercase with underscores) | `true` |
| `keycloakUrlKey` | The key for the Keycloak URL in the ConfigMap | `keycloak-url` or `KEYCLOAK_URL` (based on `envVarKeys`) |
| `keycloakHostKey` | The key for the Keycloak host in the ConfigMap | `keycloak-host` or `KEYCLOAK_HOST` (based on `envVarKeys`) |
| `issuerUrlKey` | The key for the issuer URL in the ConfigMap | `issuer-url` or `ISSUER_URL` (based on `envVarKeys`) |
| `providerUrlKey` | The key for the provider URL in the ConfigMap | `provider-url` or `PROVIDER_URL` (based on `envVarKeys`) |
| `keyPrefix` | A prefix to add to all ConfigMap keys | `` (empty) |

## ClientID Template Enforcement
The operator supports enforcing client ID format using Go templates via the `--keycloak-client-id-required` flag. When this flag is set, all KeycloakClient resources must have a client ID that matches the provided template.

### How It Works:
1. When `--keycloak-client-id-required` is specified with a Go template, the operator will validate that all client IDs conform to the template.
2. During defaulting, if a client ID is not provided, the operator will evaluate the template to generate the required client ID.
3. During validation, if a client ID is explicitly provided, it must match the expected template output.

### Template Variables:
The template has access to the following data:
- `Obj` - The full KeycloakClient resource object
- `Config` - The operator configuration including:
  - `ClientIDPrefix` - The prefix used for client ID generation
  - `DefaultRealm` - The default realm used for clients

### Example Usage:
```bash
# Using a template that enforces a specific prefix
./keycloak-cr-operator --keycloak-client-id-prefix=kubernetes --keycloak-client-id-required='{{.Config.ClientIDPrefix}}-{{.Obj.Namespace}}-{{.Obj.Name}}'
```

This would enforce that all client IDs must follow the pattern: `prefix-namespace-name`.

### Example Template:
```yaml
apiVersion: keycloak.osc.edu/v1alpha2
kind: KeycloakClient
metadata:
  name: example-client
  namespace: default
spec:
  # This will be validated against the template
  clientID: "kubernetes-default-example-client"
  realm: "my-realm"
  # Other properties...
```

## Protocol Mappers
The KeycloakClient operator now supports configuring protocol mappers for Keycloak clients. Protocol mappers allow you to map information from the authentication process to tokens or other parts of the Keycloak system.

### Configuration
Protocol mappers can be configured in the `protocolMappers` field of the KeycloakClient spec. Each protocol mapper is defined with the following properties:

- `name` (string, required): Name of the protocol mapper
- `protocol` (string, optional): The protocol mapper protocol (defaults to "openid-connect")
- `type` (string, required): The protocol mapper type
- `idTokenClaim` (boolean, optional): Is this ID claim token (defaults to true)
- `accessTokenClaim` (boolean, optional): Is this access claim token (defaults to true)
- `userinfoTokenClaim` (boolean, optional): Is this userinfo claim token (defaults to true when type is `oidc-usermodel-attribute-mapper`)
- `includedClientAudience` (string, optional): Included client audience (required for type=`oidc-audience-mapper`)
- `userAttribute` (string, optional): User attribute to map (required for type=`oidc-usermodel-attribute-mapper`)
- `claimName` (string, optional): Name of the claim in the token (required for type=`oidc-usermodel-attribute-mapper`)
- `jsonTypeLabel` (string, optional): JSON type label (defaults to "String")
- `consentRequired` (boolean, optional): Consent required (defaults to false)
- `config` (map[string]string, optional): Additional configuration properties

### Example Usage
```yaml
apiVersion: keycloak.osc.edu/v1alpha2
kind: KeycloakClient
metadata:
  name: example-client
  namespace: default
spec:
  # Other client properties...
  
  # Protocol Mappers configuration
  protocolMappers:
    - name: "email mapper"
      type: "oidc-usermodel-property-mapper"
      config:
        user.attribute: "email"
        claim.name: "email"
        json.type.label: "String"
        always.include.in.token: "true"

    - name: "username mapper"
      type: "oidc-usermodel-attribute-mapper"
      # Required for oidc-usermodel-attribute-mapper
      userAttribute: "username"
      claimName: "username"
      # userinfoTokenClaim defaults to true for this type
      userinfoTokenClaim: true

    - name: "audience mapper"
      type: "oidc-audience-mapper"
      # Required for oidc-audience-mapper
      includedClientAudience: "my-other-client"
```

## OAuth2 Proxy Integration
The KeycloakClient operator integrates well with OAuth2 Proxy for secure authentication. When using OAuth2 Proxy, the operator generates the necessary `COOKIE_SECRET` in the client secret that OAuth2 Proxy can use for cookie encryption.

### Sample Configuration
For an example of how to configure a KeycloakClient for use with OAuth2 Proxy, see the sample configuration file:
- [`config/samples/keycloak_v1alpha2_keycloakclient_oauth2-proxy.yaml`](../config/samples/keycloak_v1alpha2_keycloakclient_oauth2-proxy.yaml)

### OAuth2 Proxy Configuration Values
The OAuth2 Proxy Helm configuration can be found in:
- [`config/samples/oauth2-proxy-values.yaml`](../config/samples/oauth2-proxy-values.yaml)

The minimal Helm configuration demonstrates how to reference the resources created by this operator.

These samples demonstrate how to:
1. Configure the KeycloakClient to work with OAuth2 Proxy
2. Set up the necessary secret references
3. Configure OAuth2 Proxy with proper environment variables and settings

The operator automatically creates the required secrets with `CLIENT_ID`, `CLIENT_SECRET`, and `COOKIE_SECRET` values that OAuth2 Proxy can consume.

The operator also automatically creates the ConfigMap used for things like `ISSUER_URL`, for exmaple.

## Checksum Updates for Deployments and StatefulSets

The operator can automatically updates checksum annotations on Kubernetes Deployments and StatefulSets that reference the KeycloakClient's ConfigMap or Secret. This ensures that when the ConfigMap or Secret changes, the pods will be restarted to pick up the new configuration.

### Resource Matching

The operator finds matching Deployments and StatefulSets by:
1. Looking for resources in the same namespace as the KeycloakClient
2. Filtering resources that have the label `keycloak.osc.edu/keycloakclient` with a value matching the KeycloakClient name

### How It Works

When a KeycloakClient resource is reconciled, the operator:
1. Computes a SHA256 checksum of the ConfigMap and Secret data
2. Updates the pod template `keycloak.osc.edu/configmap-checksum` annotation on matching Deployments and StatefulSets
3. Updates the pod template `keycloak.osc.edu/secret-checksum` annotation on matching Deployments and StatefulSets

### Annotation Keys

- For ConfigMap: `keycloak.osc.edu/configmap-checksum`
- For Secret: `keycloak.osc.edu/secret-checksum`

This mechanism ensures that when a KeycloakClient's configuration changes, any pods that depend on its ConfigMap or Secret will be restarted with the updated values.
