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

package controller

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/Nerzal/gocloak/v13"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/stretchr/testify/mock"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	keycloakv1alpha2 "github.com/OSC/keycloak-cr-operator/api/v1alpha2"
	"github.com/OSC/keycloak-cr-operator/internal/models"
)

var (
	secretChecksum           string
	secretChecksumUpdated    string
	configmapChecksum        string
	configmapChecksumUpdated string
	ok                       bool
)

const (
	testNamespace          = "default"
	testToken              = "test-token"
	httpScheme             = "http"
	keycloakServiceHost    = "keycloak.keycloak.svc"
	adminUsername          = "admin"
	adminPassword          = "password"
	masterRealm            = "master"
	kubernetesClientPrefix = "kubernetes"
)

// MockGoCloak is a mock implementation of the GoCloak interface for testing
type MockGoCloak struct {
	mock.Mock
}

func (m *MockGoCloak) LoginAdmin(ctx context.Context, realm, username, password string) (*gocloak.JWT, error) {
	args := m.Called(ctx, realm, username, password)
	return args.Get(0).(*gocloak.JWT), args.Error(1)
}

func (m *MockGoCloak) GetClients(ctx context.Context, token, realm string, params gocloak.GetClientsParams) ([]*gocloak.Client, error) {
	args := m.Called(ctx, token, realm, params)
	return args.Get(0).([]*gocloak.Client), args.Error(1)
}

func (m *MockGoCloak) GetClientSecret(ctx context.Context, token, realm, idOfClient string) (*gocloak.CredentialRepresentation, error) {
	args := m.Called(ctx, token, realm, idOfClient)
	return args.Get(0).(*gocloak.CredentialRepresentation), args.Error(1)
}

func (m *MockGoCloak) CreateClient(ctx context.Context, token, realm string, client gocloak.Client) (string, error) {
	args := m.Called(ctx, token, realm, client)
	return args.Get(0).(string), args.Error(1)
}

func (m *MockGoCloak) UpdateClient(ctx context.Context, token, realm string, client gocloak.Client) error {
	args := m.Called(ctx, token, realm, client)
	return args.Error(0)
}

func (m *MockGoCloak) DeleteClient(ctx context.Context, token, realm, idOfClient string) error {
	args := m.Called(ctx, token, realm, idOfClient)
	return args.Error(0)
}

func (m *MockGoCloak) DeleteClientProtocolMapper(ctx context.Context, token, realm, idOfClient, idOfMapper string) error {
	args := m.Called(ctx, token, realm, idOfClient, idOfMapper)
	return args.Error(0)
}

var _ = Describe("KeycloakClient Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"
		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: testNamespace, // TODO(user):Modify as needed
		}
		keycloakclient := &keycloakv1alpha2.KeycloakClient{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind KeycloakClient")
			clientID := "test"
			err := k8sClient.Get(ctx, typeNamespacedName, keycloakclient)
			if err != nil && errors.IsNotFound(err) {
				resource := &keycloakv1alpha2.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: testNamespace,
					},
					Spec: keycloakv1alpha2.KeycloakClientSpec{
						ClientID: &clientID,
						Realm:    new("master"),
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &keycloakv1alpha2.KeycloakClient{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance KeycloakClient")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")

			// Create a mock GoCloak client
			mockServer := new(MockGoCloak)

			// Set up expectations for the mock
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil)

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})

		It("should handle secret creation when ClientSecretRef is configured", func() {
			By("Creating a KeycloakClient with ClientSecretRef")

			// Create a KeycloakClient with ClientSecretRef configuration
			clientID := "test-client-with-secret"
			keycloakClientWithSecret := &keycloakv1alpha2.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-keycloak-client-with-secret",
					Namespace: testNamespace,
				},
				Spec: keycloakv1alpha2.KeycloakClientSpec{
					ClientID:                &clientID,
					Realm:                   new("master"),
					ClientAuthenticatorType: new("client-secret"),
					PublicClient:            new(false),
					Secret: &keycloakv1alpha2.KeycloakClientSecret{
						Name:            new("test-client-secret"),
						ClientSecretKey: new("client-secret"),
						Create:          new(true),
						EnvVarKeys:      new(true),
					},
				},
			}

			bootstrapDeployment("test-keycloak-client-with-secret")
			// Create the resource in the test cluster
			Expect(k8sClient.Create(ctx, keycloakClientWithSecret)).To(Succeed())

			// Clean up after test
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, keycloakClientWithSecret)).To(Succeed())
			})

			// Create a mock GoCloak client that returns a secret
			mockServer := new(MockGoCloak)
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil).Once()

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{
				{
					ID:       new("test"),
					ClientID: new("test"),
				},
			}, nil).Once()

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			mockServer.On("GetClientSecret", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.CredentialRepresentation{
				Value: new("secret"),
			}, nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			// Reconcile the resource
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "test-keycloak-client-with-secret",
					Namespace: testNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())

			// Verify that the secret was created
			secret := &corev1.Secret{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "test-client-secret",
				Namespace: testNamespace,
			}, secret)
			Expect(err).NotTo(HaveOccurred())
			Expect(secret.Data).NotTo(HaveKey("client-id"))
			Expect(secret.Data).To(HaveKey("CLIENT_ID"))
			Expect(secret.Data).NotTo(HaveKey("client-secret"))
			Expect(secret.Data).To(HaveKey("CLIENT_SECRET"))
			Expect(secret.Data).NotTo(HaveKey("cookie-secret"))
			Expect(secret.Data).To(HaveKey("COOKIE_SECRET"))
			Expect(secret.Data).NotTo(HaveKey("issuer-url"))
			Expect(secret.Data).To(HaveKey("ISSUER_URL"))
			clientId, ok := secret.Data["CLIENT_ID"]
			Expect(ok).To(BeTrue())
			Expect(string(clientId)).To(Equal("test-client-with-secret"))
			cookieSecret, ok := secret.Data["COOKIE_SECRET"]
			Expect(ok).To(BeTrue())
			Expect(string(cookieSecret)).To(Not(BeEmpty()))
			issuerUrl, ok := secret.Data["ISSUER_URL"]
			Expect(ok).To(BeTrue())
			Expect(string(issuerUrl)).To(Equal("http://keycloak.keycloak.svc/realms/master"))

			// Verify the secret has the correct owner reference
			controllerRefs := secret.GetOwnerReferences()
			Expect(controllerRefs).To(HaveLen(1))
			Expect(controllerRefs[0].Name).To(Equal("test-keycloak-client-with-secret"))
			Expect(controllerRefs[0].Kind).To(Equal("KeycloakClient"))

			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      deploymentName,
				Namespace: testNamespace,
			}, deployment)
			Expect(err).NotTo(HaveOccurred())
			annotations := deployment.Spec.Template.Annotations
			Expect(annotations).NotTo(BeNil())
			secretChecksum, ok = annotations[secretChecksumAnnotation]
			Expect(ok).To(BeTrue())
			Expect(secretChecksum).NotTo(BeEmpty())
			existingSecretAnnotation, ok := annotations["checksum/secret"]
			Expect(ok).To(BeTrue())
			Expect(existingSecretAnnotation).To(Equal("secret-checksum"))
			existingConfigAnnotation, ok := annotations["checksum/config"]
			Expect(ok).To(BeTrue())
			Expect(existingConfigAnnotation).To(Equal("config-checksum"))

			// Verify that the operator only owns its own checksum annotation via Server Side Apply
			// Check managed fields to confirm operator manages only keycloak.osc.edu/secret-checksum
			managedFields := deployment.GetManagedFields()
			Expect(managedFields).ToNot(BeEmpty())

			// Find fields managed by the operator and verify correct ownership
			operatorManagesSecretChecksum := false
			operatorManagesOtherAnnotations := false

			for _, field := range managedFields {
				if field.Manager == operatorName {
					// FieldsV1 is a FieldsV1 struct that needs to be unmarshaled to check its structure
					var fieldsMap map[string]any
					err := json.Unmarshal(field.FieldsV1.GetRawBytes(), &fieldsMap)
					Expect(err).NotTo(HaveOccurred())

					// Navigate to the annotations section: spec.template.metadata.annotations
					if spec, ok := fieldsMap["f:spec"].(map[string]any); ok {
						if template, ok := spec["f:template"].(map[string]any); ok {
							if metadata, ok := template["f:metadata"].(map[string]any); ok {
								if annotations, ok := metadata["f:annotations"].(map[string]any); ok {
									// Check which annotations this manager owns
									if _, ok := annotations["f:keycloak.osc.edu/secret-checksum"]; ok {
										operatorManagesSecretChecksum = true
									}
									// Check if operator incorrectly manages other annotations
									if _, ok := annotations["f:checksum/secret"]; ok {
										operatorManagesOtherAnnotations = true
									}
									if _, ok := annotations["f:checksum/config"]; ok {
										operatorManagesOtherAnnotations = true
									}
								}
							}
						}
					}
				}
			}

			Expect(operatorManagesSecretChecksum).To(BeTrue(),
				"Operator should manage the secretChecksumAnnotation (keycloak.osc.edu/secret-checksum)")
			Expect(operatorManagesOtherAnnotations).To(BeFalse(),
				"Operator should NOT manage checksum/secret or checksum/config annotations")

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})

		It("should handle secret and configmap creation when keyPrefix=OIDC_", func() {
			By("Creating a KeycloakClient with Secret and ConfigMap")

			// Create a KeycloakClient with ClientSecretRef configuration
			clientID := "test-client-with-key-prefix"
			keycloakClientWithSecret := &keycloakv1alpha2.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-keycloak-client-with-key-prefix",
					Namespace: testNamespace,
				},
				Spec: keycloakv1alpha2.KeycloakClientSpec{
					ClientID:                &clientID,
					Realm:                   new("master"),
					ClientAuthenticatorType: new("client-secret"),
					PublicClient:            new(false),
					Secret: &keycloakv1alpha2.KeycloakClientSecret{
						Name:            new("test-client-key-prefix"),
						ClientSecretKey: new("client-secret"),
						Create:          new(true),
						EnvVarKeys:      new(true),
						KeyPrefix:       new("OIDC_"),
					},
					ConfigMap: &keycloakv1alpha2.KeycloakClientConfigMap{
						Name:       new("test-config-key-prefix"),
						EnvVarKeys: new(true),
						KeyPrefix:  new("OIDC_"),
					},
				},
			}

			// Create the resource in the test cluster
			Expect(k8sClient.Create(ctx, keycloakClientWithSecret)).To(Succeed())

			// Clean up after test
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, keycloakClientWithSecret)).To(Succeed())
			})

			// Create a mock GoCloak client that returns a secret
			mockServer := new(MockGoCloak)
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil).Once()

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{
				{
					ID:       new("test"),
					ClientID: new("test"),
				},
			}, nil).Once()

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			mockServer.On("GetClientSecret", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.CredentialRepresentation{
				Value: new("secret"),
			}, nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			// Reconcile the resource
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "test-keycloak-client-with-key-prefix",
					Namespace: testNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())

			// Verify that the secret was created
			secret := &corev1.Secret{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "test-client-key-prefix",
				Namespace: testNamespace,
			}, secret)
			Expect(err).NotTo(HaveOccurred())
			Expect(secret.Data).NotTo(HaveKey("client-id"))
			Expect(secret.Data).To(HaveKey("OIDC_CLIENT_ID"))
			Expect(secret.Data).NotTo(HaveKey("client-secret"))
			Expect(secret.Data).To(HaveKey("OIDC_CLIENT_SECRET"))
			Expect(secret.Data).NotTo(HaveKey("cookie-secret"))
			Expect(secret.Data).To(HaveKey("OIDC_COOKIE_SECRET"))
			Expect(secret.Data).NotTo(HaveKey("issuer-url"))
			Expect(secret.Data).To(HaveKey("OIDC_ISSUER_URL"))
			clientId, ok := secret.Data["OIDC_CLIENT_ID"]
			Expect(ok).To(BeTrue())
			Expect(string(clientId)).To(Equal("test-client-with-key-prefix"))
			cookieSecret, ok := secret.Data["OIDC_COOKIE_SECRET"]
			Expect(ok).To(BeTrue())
			Expect(string(cookieSecret)).To(Not(BeEmpty()))
			issuerUrl, ok := secret.Data["OIDC_ISSUER_URL"]
			Expect(ok).To(BeTrue())
			Expect(string(issuerUrl)).To(Equal("http://keycloak.keycloak.svc/realms/master"))

			// Verify that the config map was created
			configMap := &corev1.ConfigMap{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "test-config-key-prefix",
				Namespace: testNamespace,
			}, configMap)
			Expect(err).NotTo(HaveOccurred())

			// Verify ConfigMap data
			Expect(configMap.Data).NotTo(HaveKey("keycloak-url"))
			Expect(configMap.Data).To(HaveKey("OIDC_KEYCLOAK_URL"))
			Expect(configMap.Data).NotTo(HaveKey("keycloak-host"))
			Expect(configMap.Data).To(HaveKey("OIDC_KEYCLOAK_HOST"))
			Expect(configMap.Data).NotTo(HaveKey("issuer-url"))
			Expect(configMap.Data).To(HaveKey("OIDC_ISSUER_URL"))
			Expect(configMap.Data).NotTo(HaveKey("provider-url"))
			Expect(configMap.Data).To(HaveKey("OIDC_PROVIDER_URL"))

			// Verify the values are correct
			Expect(configMap.Data["OIDC_KEYCLOAK_URL"]).To(Equal("http://keycloak.keycloak.svc"))
			Expect(configMap.Data["OIDC_KEYCLOAK_HOST"]).To(Equal("keycloak.keycloak.svc"))
			Expect(configMap.Data["OIDC_ISSUER_URL"]).To(Equal("http://keycloak.keycloak.svc/realms/master"))
			Expect(configMap.Data["OIDC_PROVIDER_URL"]).To(Equal("http://keycloak.keycloak.svc/realms/master/.well-known/openid-configuration"))

			// Verify the secret has the correct owner reference
			controllerRefs := secret.GetOwnerReferences()
			Expect(controllerRefs).To(HaveLen(1))
			Expect(controllerRefs[0].Name).To(Equal("test-keycloak-client-with-key-prefix"))
			Expect(controllerRefs[0].Kind).To(Equal("KeycloakClient"))

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})

		It("should handle secret creation when ClientSecretRef is configured with EnvVarKeys=false", func() {
			By("Creating a KeycloakClient with ClientSecretRef")

			// Create a KeycloakClient with ClientSecretRef configuration
			clientID := "test-client-with-secret"
			keycloakClientWithSecret := &keycloakv1alpha2.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-keycloak-client-with-secret-no-envvars",
					Namespace: testNamespace,
				},
				Spec: keycloakv1alpha2.KeycloakClientSpec{
					ClientID:                &clientID,
					Realm:                   new("master"),
					ClientAuthenticatorType: new("client-secret"),
					PublicClient:            new(false),
					Secret: &keycloakv1alpha2.KeycloakClientSecret{
						Name:            new("test-client-secret-no-envvars"),
						ClientSecretKey: new("client-secret"),
						Create:          new(true),
						EnvVarKeys:      new(false),
					},
				},
			}

			bootstrapDeployment("test-keycloak-client-with-secret-no-envvars")
			// Create the resource in the test cluster
			Expect(k8sClient.Create(ctx, keycloakClientWithSecret)).To(Succeed())

			// Clean up after test
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, keycloakClientWithSecret)).To(Succeed())
			})

			// Create a mock GoCloak client that returns a secret
			mockServer := new(MockGoCloak)
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil).Once()

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{
				{
					ID:       new("test"),
					ClientID: new("test"),
				},
			}, nil).Once()

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			mockServer.On("GetClientSecret", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.CredentialRepresentation{
				Value: new("secret"),
			}, nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			// Reconcile the resource
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "test-keycloak-client-with-secret-no-envvars",
					Namespace: testNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())

			// Verify that the secret was created
			secret := &corev1.Secret{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "test-client-secret-no-envvars",
				Namespace: testNamespace,
			}, secret)
			Expect(err).NotTo(HaveOccurred())
			Expect(secret.Data).To(HaveKey("client-id"))
			Expect(secret.Data).NotTo(HaveKey("CLIENT_ID"))
			Expect(secret.Data).To(HaveKey("client-secret"))
			Expect(secret.Data).NotTo(HaveKey("CLIENT_SECRET"))
			Expect(secret.Data).To(HaveKey("cookie-secret"))
			Expect(secret.Data).NotTo(HaveKey("COOKIE_SECRET"))
			Expect(secret.Data).To(HaveKey("issuer-url"))
			Expect(secret.Data).NotTo(HaveKey("ISSUER_URL"))
			clientId, ok := secret.Data["client-id"]
			Expect(ok).To(BeTrue())
			Expect(string(clientId)).To(Equal("test-client-with-secret"))
			cookieSecret, ok := secret.Data["cookie-secret"]
			Expect(ok).To(BeTrue())
			Expect(string(cookieSecret)).To(Not(BeEmpty()))
			issuerUrl, ok := secret.Data["issuer-url"]
			Expect(ok).To(BeTrue())
			Expect(string(issuerUrl)).To(Equal("http://keycloak.keycloak.svc/realms/master"))

			// Verify the secret has the correct owner reference
			controllerRefs := secret.GetOwnerReferences()
			Expect(controllerRefs).To(HaveLen(1))
			Expect(controllerRefs[0].Name).To(Equal("test-keycloak-client-with-secret-no-envvars"))
			Expect(controllerRefs[0].Kind).To(Equal("KeycloakClient"))

			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      deploymentName,
				Namespace: testNamespace,
			}, deployment)
			Expect(err).NotTo(HaveOccurred())
			annotations := deployment.Spec.Template.Annotations
			Expect(annotations).NotTo(BeNil())
			secretChecksumUpdated, ok = annotations[secretChecksumAnnotation]
			Expect(ok).To(BeTrue())
			Expect(secretChecksumUpdated).NotTo(BeEmpty())
			Expect(secretChecksumUpdated).NotTo(Equal(secretChecksum))

			// Verify that the operator only owns its own checksum annotation via Server Side Apply
			managedFields := deployment.GetManagedFields()
			Expect(managedFields).ToNot(BeEmpty())

			operatorManagesSecretChecksum := false
			operatorManagesOtherAnnotations := false

			for _, field := range managedFields {
				if field.Manager == operatorName {
					var fieldsMap map[string]any
					err := json.Unmarshal(field.FieldsV1.GetRawBytes(), &fieldsMap)
					Expect(err).NotTo(HaveOccurred())

					if spec, ok := fieldsMap["f:spec"].(map[string]any); ok {
						if template, ok := spec["f:template"].(map[string]any); ok {
							if metadata, ok := template["f:metadata"].(map[string]any); ok {
								if annotations, ok := metadata["f:annotations"].(map[string]any); ok {
									if _, ok := annotations["f:keycloak.osc.edu/secret-checksum"]; ok {
										operatorManagesSecretChecksum = true
									}
									if _, ok := annotations["f:checksum/secret"]; ok {
										operatorManagesOtherAnnotations = true
									}
									if _, ok := annotations["f:checksum/config"]; ok {
										operatorManagesOtherAnnotations = true
									}
								}
							}
						}
					}
				}
			}

			Expect(operatorManagesSecretChecksum).To(BeTrue(),
				"Operator should manage the secretChecksumAnnotation (keycloak.osc.edu/secret-checksum)")
			Expect(operatorManagesOtherAnnotations).To(BeFalse(),
				"Operator should NOT manage checksum/secret or checksum/config annotations")

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})

		It("should handle config map creation and data population", func() {
			By("Creating a KeycloakClient with ConfigMapName specified")

			// Create a KeycloakClient with ConfigMapName
			clientID := "test-client-with-configmap"
			configMapName := "custom-configmap-name"
			keycloakClientWithConfigMap := &keycloakv1alpha2.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-keycloak-client-with-configmap",
					Namespace: testNamespace,
				},
				Spec: keycloakv1alpha2.KeycloakClientSpec{
					ClientID: &clientID,
					Realm:    new("master"),
					ConfigMap: &keycloakv1alpha2.KeycloakClientConfigMap{
						Name:       &configMapName,
						EnvVarKeys: new(true),
					},
				},
			}

			bootstrapDeployment("test-keycloak-client-with-configmap")
			// Create the resource in the test cluster
			Expect(k8sClient.Create(ctx, keycloakClientWithConfigMap)).To(Succeed())

			// Clean up after test
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, keycloakClientWithConfigMap)).To(Succeed())
			})

			// Create a mock GoCloak client
			mockServer := new(MockGoCloak)
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil).Once()

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					DefaultRealm:   "master",
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			// Reconcile the resource
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "test-keycloak-client-with-configmap",
					Namespace: testNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())

			// Verify that the config map was created
			configMap := &corev1.ConfigMap{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "custom-configmap-name",
				Namespace: testNamespace,
			}, configMap)
			Expect(err).NotTo(HaveOccurred())

			// Verify ConfigMap data
			Expect(configMap.Data).NotTo(HaveKey("keycloak-url"))
			Expect(configMap.Data).To(HaveKey("KEYCLOAK_URL"))
			Expect(configMap.Data).NotTo(HaveKey("keycloak-host"))
			Expect(configMap.Data).To(HaveKey("KEYCLOAK_HOST"))
			Expect(configMap.Data).NotTo(HaveKey("issuer-url"))
			Expect(configMap.Data).To(HaveKey("ISSUER_URL"))
			Expect(configMap.Data).NotTo(HaveKey("provider-url"))
			Expect(configMap.Data).To(HaveKey("PROVIDER_URL"))

			// Verify the values are correct
			Expect(configMap.Data["KEYCLOAK_URL"]).To(Equal("http://keycloak.keycloak.svc"))
			Expect(configMap.Data["KEYCLOAK_HOST"]).To(Equal("keycloak.keycloak.svc"))
			Expect(configMap.Data["ISSUER_URL"]).To(Equal("http://keycloak.keycloak.svc/realms/master"))
			Expect(configMap.Data["PROVIDER_URL"]).To(Equal("http://keycloak.keycloak.svc/realms/master/.well-known/openid-configuration"))

			// Verify the ConfigMap has the correct owner reference
			controllerRefs := configMap.GetOwnerReferences()
			Expect(controllerRefs).To(HaveLen(1))
			Expect(controllerRefs[0].Name).To(Equal("test-keycloak-client-with-configmap"))
			Expect(controllerRefs[0].Kind).To(Equal("KeycloakClient"))

			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      deploymentName,
				Namespace: testNamespace,
			}, deployment)
			Expect(err).NotTo(HaveOccurred())
			annotations := deployment.Spec.Template.Annotations
			Expect(annotations).NotTo(BeNil())
			configmapChecksum, ok = annotations[configmapChecksumAnnotation]
			Expect(ok).To(BeTrue())
			Expect(configmapChecksum).NotTo(BeEmpty())
			existingSecretAnnotation, ok := annotations["checksum/secret"]
			Expect(ok).To(BeTrue())
			Expect(existingSecretAnnotation).To(Equal("secret-checksum"))
			existingConfigAnnotation, ok := annotations["checksum/config"]
			Expect(ok).To(BeTrue())
			Expect(existingConfigAnnotation).To(Equal("config-checksum"))

			// Verify that the operator only owns its own checksum annotation via Server Side Apply
			managedFields := deployment.GetManagedFields()
			Expect(managedFields).ToNot(BeEmpty())

			operatorManagesSecretChecksum := false
			operatorManagesOtherAnnotations := false

			for _, field := range managedFields {
				if field.Manager == operatorName {
					var fieldsMap map[string]any
					err := json.Unmarshal(field.FieldsV1.GetRawBytes(), &fieldsMap)
					Expect(err).NotTo(HaveOccurred())

					if spec, ok := fieldsMap["f:spec"].(map[string]any); ok {
						if template, ok := spec["f:template"].(map[string]any); ok {
							if metadata, ok := template["f:metadata"].(map[string]any); ok {
								if annotations, ok := metadata["f:annotations"].(map[string]any); ok {
									if _, ok := annotations["f:keycloak.osc.edu/secret-checksum"]; ok {
										operatorManagesSecretChecksum = true
									}
									if _, ok := annotations["f:checksum/secret"]; ok {
										operatorManagesOtherAnnotations = true
									}
									if _, ok := annotations["f:checksum/config"]; ok {
										operatorManagesOtherAnnotations = true
									}
								}
							}
						}
					}
				}
			}

			Expect(operatorManagesSecretChecksum).To(BeTrue(),
				"Operator should manage the secretChecksumAnnotation (keycloak.osc.edu/secret-checksum)")
			Expect(operatorManagesOtherAnnotations).To(BeFalse(),
				"Operator should NOT manage checksum/secret or checksum/config annotations")

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})

		It("should handle config map creation with default name", func() {
			By("Creating a KeycloakClient without ConfigMapName specified and EnvVarKeys=false")

			// Create a KeycloakClient without specifying ConfigMapName
			clientID := "test-client-default-configmap"
			keycloakClientWithoutConfigMap := &keycloakv1alpha2.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-keycloak-client-default-configmap",
					Namespace: testNamespace,
				},
				Spec: keycloakv1alpha2.KeycloakClientSpec{
					ClientID: &clientID,
					Realm:    new("master"),
					ConfigMap: &keycloakv1alpha2.KeycloakClientConfigMap{
						EnvVarKeys: new(false),
					},
				},
			}

			bootstrapDeployment("test-keycloak-client-default-configmap")
			// Create the resource in the test cluster
			Expect(k8sClient.Create(ctx, keycloakClientWithoutConfigMap)).To(Succeed())

			// Clean up after test
			DeferCleanup(func() {
				Expect(k8sClient.Delete(ctx, keycloakClientWithoutConfigMap)).To(Succeed())
			})

			// Create a mock GoCloak client
			mockServer := new(MockGoCloak)
			mockServer.On("LoginAdmin", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&gocloak.JWT{
				AccessToken: testToken,
			}, nil)

			mockServer.On("GetClients", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]*gocloak.Client{}, nil).Once()

			mockServer.On("CreateClient", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", nil)

			controllerReconciler := &KeycloakClientReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
				Server: mockServer,
				Config: &models.KeycloakConfig{
					KeycloakURL: &url.URL{
						Scheme: httpScheme,
						Host:   keycloakServiceHost,
					},
					AdminUsername:  adminUsername,
					AdminPassword:  adminPassword,
					AdminRealm:     masterRealm,
					DefaultRealm:   "master",
					ClientIDPrefix: kubernetesClientPrefix,
				},
			}

			// Reconcile the resource
			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      "test-keycloak-client-default-configmap",
					Namespace: testNamespace,
				},
			})
			Expect(err).NotTo(HaveOccurred())

			// Verify that the config map was created with default name
			configMap := &corev1.ConfigMap{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      "test-keycloak-client-default-configmap-config",
				Namespace: testNamespace,
			}, configMap)
			Expect(err).NotTo(HaveOccurred())

			// Verify ConfigMap data
			Expect(configMap.Data).To(HaveKey("keycloak-url"))
			Expect(configMap.Data).To(HaveKey("issuer-url"))
			Expect(configMap.Data).NotTo(HaveKey("KEYCLOAK_URL"))
			Expect(configMap.Data).NotTo(HaveKey("KEYCLOAK_HOST"))
			Expect(configMap.Data).NotTo(HaveKey("ISSUER_URL"))
			Expect(configMap.Data).NotTo(HaveKey("PROVIDER_URL"))

			// Verify the values are correct
			Expect(configMap.Data["keycloak-url"]).To(Equal("http://keycloak.keycloak.svc"))
			Expect(configMap.Data["keycloak-host"]).To(Equal("keycloak.keycloak.svc"))
			Expect(configMap.Data["issuer-url"]).To(Equal("http://keycloak.keycloak.svc/realms/master"))

			// Verify the ConfigMap has the correct owner reference
			controllerRefs := configMap.GetOwnerReferences()
			Expect(controllerRefs).To(HaveLen(1))
			Expect(controllerRefs[0].Name).To(Equal("test-keycloak-client-default-configmap"))
			Expect(controllerRefs[0].Kind).To(Equal("KeycloakClient"))

			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, types.NamespacedName{
				Name:      deploymentName,
				Namespace: testNamespace,
			}, deployment)
			Expect(err).NotTo(HaveOccurred())
			annotations := deployment.Spec.Template.Annotations
			Expect(annotations).NotTo(BeNil())
			configmapChecksumUpdated, ok = annotations[configmapChecksumAnnotation]
			Expect(ok).To(BeTrue())
			Expect(configmapChecksumUpdated).NotTo(BeEmpty())
			Expect(configmapChecksumUpdated).NotTo(Equal(configmapChecksum))

			// Verify that the operator only owns its own checksum annotation via Server Side Apply
			managedFields := deployment.GetManagedFields()
			Expect(managedFields).ToNot(BeEmpty())

			operatorManagesConfigChecksum := false
			operatorManagesOtherAnnotations := false

			for _, field := range managedFields {
				if field.Manager == operatorName {
					var fieldsMap map[string]any
					err := json.Unmarshal(field.FieldsV1.GetRawBytes(), &fieldsMap)
					Expect(err).NotTo(HaveOccurred())

					if spec, ok := fieldsMap["f:spec"].(map[string]any); ok {
						if template, ok := spec["f:template"].(map[string]any); ok {
							if metadata, ok := template["f:metadata"].(map[string]any); ok {
								if annotations, ok := metadata["f:annotations"].(map[string]any); ok {
									if _, ok := annotations["f:keycloak.osc.edu/configmap-checksum"]; ok {
										operatorManagesConfigChecksum = true
									}
									if _, ok := annotations["f:checksum/secret"]; ok {
										operatorManagesOtherAnnotations = true
									}
									if _, ok := annotations["f:checksum/config"]; ok {
										operatorManagesOtherAnnotations = true
									}
								}
							}
						}
					}
				}
			}

			Expect(operatorManagesConfigChecksum).To(BeTrue(),
				"Operator should manage the configmapChecksumAnnotation (keycloak.osc.edu/configmap-checksum)")
			Expect(operatorManagesOtherAnnotations).To(BeFalse(),
				"Operator should NOT manage checksum/secret or checksum/config annotations")

			// Verify that all expectations were met
			mockServer.AssertExpectations(GinkgoT())
		})
	})
})
