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
	"text/template"

	keycloakcommon "github.com/OSC/keycloak-cr-operator/api/common"
	keycloakv1alpha2 "github.com/OSC/keycloak-cr-operator/api/v1alpha2"
	"github.com/OSC/keycloak-cr-operator/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	testKeycloakClient = "test-keycloak-client"
	testNamespace      = "test-namespace"
	masterRealm        = "master"
	kubernetesPrefix   = "kubernetes"
)

func WebhookDefaulting() {
	var (
		obj       *keycloakv1alpha2.KeycloakClient
		defaulter KeycloakClientDefaulter
	)
	BeforeEach(func() {
		obj = &keycloakv1alpha2.KeycloakClient{
			ObjectMeta: metav1.ObjectMeta{
				Name:      testKeycloakClient,
				Namespace: testNamespace,
			},
		}
		defaulter = KeycloakClientDefaulter{
			keycloakConfig: &models.KeycloakConfig{
				DefaultRealm:   masterRealm,
				ClientIDPrefix: kubernetesPrefix,
			},
		}
		Expect(defaulter).NotTo(BeNil(), "Expected defaulter to be initialized")
		Expect(obj).NotTo(BeNil(), "Expected obj to be initialized")
	})
	Context("When creating KeycloakClient under Defaulting Webhook", func() {
		It("Should apply defaults for ClientID, Realm, and ID when not set", func() {
			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the default ClientID is set")
			Expect(obj.Spec.ClientID).NotTo(BeNil())
			Expect(*obj.Spec.ClientID).To(Equal("kubernetes-test-namespace-test-keycloak-client"))

			By("Checking that the default Realm is set")
			Expect(obj.Spec.Realm).NotTo(BeNil())
			Expect(*obj.Spec.Realm).To(Equal("master"))
		})

		It("Should not override existing ClientID", func() {
			By("Setting an explicit ClientID")
			clientID := "existing-client-id"
			obj.Spec.ClientID = &clientID

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the existing ClientID is preserved")
			Expect(obj.Spec.ClientID).NotTo(BeNil())
			Expect(*obj.Spec.ClientID).To(Equal("existing-client-id"))
		})

		It("Should not override existing Realm", func() {
			By("Setting an explicit Realm")
			realm := "custom-realm"
			obj.Spec.Realm = &realm

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the existing Realm is preserved")
			Expect(obj.Spec.Realm).NotTo(BeNil())
			Expect(*obj.Spec.Realm).To(Equal("custom-realm"))
		})

		It("Should apply default ConfigMap when not set", func() {
			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the default ConfigMap is set")
			Expect(obj.Spec.ConfigMap).NotTo(BeNil())
			Expect(obj.Spec.ConfigMap.Name).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.Name).To(Equal("test-keycloak-client-config"))
			Expect(obj.Spec.ConfigMap.EnvVarKeys).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.EnvVarKeys).To(BeTrue())
			Expect(obj.Spec.ConfigMap.KeycloakUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.KeycloakUrlKey).To(Equal("KEYCLOAK_URL"))
			Expect(obj.Spec.ConfigMap.KeycloakHostKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.KeycloakHostKey).To(Equal("KEYCLOAK_HOST"))
			Expect(obj.Spec.ConfigMap.IssuerUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.IssuerUrlKey).To(Equal("ISSUER_URL"))
			Expect(obj.Spec.ConfigMap.ProviderUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.ProviderUrlKey).To(Equal("PROVIDER_URL"))
		})

		It("Should not override existing ConfigMap", func() {
			By("Setting an explicit ConfigMap")
			configMapName := "existing-configmap"
			obj.Spec.ConfigMap = &keycloakv1alpha2.KeycloakClientConfigMap{
				Name:            &configMapName,
				EnvVarKeys:      new(false),
				KeycloakUrlKey:  new("custom-keycloak-url"),
				KeycloakHostKey: new("custom-keycloak-host"),
				IssuerUrlKey:    new("custom-issuer-url"),
				ProviderUrlKey:  new("custom-provider-url"),
			}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the existing ConfigMap is preserved")
			Expect(obj.Spec.ConfigMap).NotTo(BeNil())
			Expect(obj.Spec.ConfigMap.Name).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.Name).To(Equal("existing-configmap"))
			Expect(obj.Spec.ConfigMap.EnvVarKeys).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.EnvVarKeys).To(BeFalse())
			Expect(obj.Spec.ConfigMap.KeycloakUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.KeycloakUrlKey).To(Equal("custom-keycloak-url"))
			Expect(obj.Spec.ConfigMap.KeycloakHostKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.KeycloakHostKey).To(Equal("custom-keycloak-host"))
			Expect(obj.Spec.ConfigMap.IssuerUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.IssuerUrlKey).To(Equal("custom-issuer-url"))
			Expect(obj.Spec.ConfigMap.ProviderUrlKey).NotTo(BeNil())
			Expect(*obj.Spec.ConfigMap.ProviderUrlKey).To(Equal("custom-provider-url"))
		})

		It("Should handle empty ClientIDPrefix", func() {
			By("Setting empty ClientIDPrefix")
			defaulter.keycloakConfig.ClientIDPrefix = ""

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that the default ClientID is set without prefix")
			Expect(obj.Spec.ClientID).NotTo(BeNil())
			Expect(*obj.Spec.ClientID).To(Equal("test-namespace-test-keycloak-client"))
		})

		Context("When creating KeycloakClient under Defaulting Webhook - Secret Defaulting", func() {
			It("Should set default Secret", func() {
				By("Setting up client")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that ClientSecretRef is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.Name).To(PointTo(Equal("test-keycloak-client-secret")))
				Expect(obj.Spec.Secret.ClientSecretKey).To(PointTo(Equal("CLIENT_SECRET")))
				Expect(obj.Spec.Secret.ClientIdKey).To(PointTo(Equal("CLIENT_ID")))
				Expect(obj.Spec.Secret.IssuerUrlKey).To(PointTo(Equal("ISSUER_URL")))
				Expect(obj.Spec.Secret.CookieSecretKey).To(PointTo(Equal("COOKIE_SECRET")))
				Expect(obj.Spec.Secret.Create).To(PointTo(BeTrue()))
				Expect(obj.Spec.Secret.EnvVarKeys).To(PointTo(BeTrue()))
			})

			It("Should not override existing Secret", func() {
				By("Setting up client with existing Secret")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm
				create := false

				// Set an existing ClientSecretRef
				existingRef := keycloakv1alpha2.KeycloakClientSecret{
					Name:            new("existing-secret"),
					ClientSecretKey: new("existing-key"),
					Create:          &create,
				}
				obj.Spec.Secret = &existingRef

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that existing ClientSecretRef is preserved")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.Name).To(PointTo(Equal("existing-secret")))
				Expect(obj.Spec.Secret.ClientSecretKey).To(PointTo(Equal("existing-key")))
				Expect(*obj.Spec.Secret.Create).To(BeFalse())
			})

			It("Should set default name when Secret.Name is empty", func() {
				By("Setting up client with empty Secret.Name")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				// Set a ClientSecretRef with empty name
				obj.Spec.Secret = &keycloakv1alpha2.KeycloakClientSecret{
					Name:            new(""),
					ClientSecretKey: new("some-key"),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default name is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.Name).To(PointTo(Equal("test-keycloak-client-secret")))
				Expect(*obj.Spec.Secret.Create).To(BeTrue())
			})

			It("Should set default key when Secret.ClientSecretKey is empty", func() {
				By("Setting up client with empty Secret.ClientSecretKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				// Set a ClientSecretRef with empty key
				obj.Spec.Secret = &keycloakv1alpha2.KeycloakClientSecret{
					Name:            new("some-secret"),
					ClientSecretKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.ClientSecretKey).To(PointTo(Equal("CLIENT_SECRET")))
				Expect(*obj.Spec.Secret.Create).To(BeTrue())
			})

			It("Should set default key when Secret.ClientIdKey is empty", func() {
				By("Setting up client with empty Secret.ClientIdKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.Secret = &keycloakv1alpha2.KeycloakClientSecret{
					Name:        new("some-secret"),
					ClientIdKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.ClientIdKey).To(PointTo(Equal("CLIENT_ID")))
				Expect(*obj.Spec.Secret.Create).To(BeTrue())
			})

			It("Should set default key when Secret.IssuerUrlKey is empty", func() {
				By("Setting up client with empty Secret.IssuerUrlKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.Secret = &keycloakv1alpha2.KeycloakClientSecret{
					Name:         new("some-secret"),
					IssuerUrlKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.IssuerUrlKey).To(PointTo(Equal("ISSUER_URL")))
				Expect(*obj.Spec.Secret.Create).To(BeTrue())
			})

			It("Should set default key when Secret.CookieSecretKey is empty", func() {
				By("Setting up client with empty Secret.CookieSecretKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.Secret = &keycloakv1alpha2.KeycloakClientSecret{
					Name:            new("some-secret"),
					CookieSecretKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.Secret).NotTo(BeNil())
				Expect(obj.Spec.Secret.CookieSecretKey).To(PointTo(Equal("COOKIE_SECRET")))
				Expect(*obj.Spec.Secret.Create).To(BeTrue())
			})
		})

		Context("When creating KeycloakClient under Defaulting Webhook - ConfigMap Defaulting", func() {
			It("Should set default key when ConfigMap.KeycloakUrlKey is empty", func() {
				By("Setting up client with empty ConfigMap.KeycloakUrlKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.ConfigMap = &keycloakv1alpha2.KeycloakClientConfigMap{
					Name:           new("some-config"),
					KeycloakUrlKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.ConfigMap).NotTo(BeNil())
				Expect(*obj.Spec.ConfigMap.KeycloakUrlKey).To(Equal("KEYCLOAK_URL"))
			})

			It("Should set default key when ConfigMap.KeycloakHostKey is empty", func() {
				By("Setting up client with empty ConfigMap.KeycloakHostKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.ConfigMap = &keycloakv1alpha2.KeycloakClientConfigMap{
					Name:            new("some-config"),
					KeycloakHostKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.ConfigMap).NotTo(BeNil())
				Expect(*obj.Spec.ConfigMap.KeycloakHostKey).To(Equal("KEYCLOAK_HOST"))
			})

			It("Should set default key when ConfigMap.IssuerUrlKey is empty", func() {
				By("Setting up client with empty ConfigMap.IssuerUrlKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.ConfigMap = &keycloakv1alpha2.KeycloakClientConfigMap{
					Name:         new("some-config"),
					IssuerUrlKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.ConfigMap).NotTo(BeNil())
				Expect(*obj.Spec.ConfigMap.IssuerUrlKey).To(Equal("ISSUER_URL"))
			})

			It("Should set default key when ConfigMap.ProviderUrlKey is empty", func() {
				By("Setting up client with empty ConfigMap.ProviderUrlKey")
				obj.Spec.ClientID = &clientIDWithPrefix
				obj.Spec.Realm = &testRealm

				obj.Spec.ConfigMap = &keycloakv1alpha2.KeycloakClientConfigMap{
					Name:           new("some-config"),
					ProviderUrlKey: new(""),
				}

				By("Calling the Default method to apply defaults")
				err := defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that default key is set")
				Expect(obj.Spec.ConfigMap).NotTo(BeNil())
				Expect(*obj.Spec.ConfigMap.ProviderUrlKey).To(Equal("PROVIDER_URL"))
			})
		})

		Context("When ClientIDRequired is set", func() {
			It("Should apply ClientIDRequired template to generate ClientID", func() {
				By("Setting up config with ClientIDRequired template")
				tmpl, err := template.New("clientID").Parse("{{.Config.ClientIDPrefix}}-{{.Obj.Namespace}}-{{.Obj.Name}}")
				Expect(err).ToNot(HaveOccurred())
				defaulter.keycloakConfig.ClientIDRequired = tmpl

				By("Calling the Default method to apply defaults")
				err = defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that ClientID is set according to template")
				Expect(obj.Spec.ClientID).NotTo(BeNil())
				Expect(*obj.Spec.ClientID).To(Equal("kubernetes-test-namespace-test-keycloak-client"))
			})

			It("Should override existing ClientID with template result", func() {
				By("Setting up client with existing ClientID")
				clientID := "existing-client-id"
				obj.Spec.ClientID = &clientID

				By("Setting up config with ClientIDRequired template")
				tmpl, err := template.New("clientID").Parse("{{.Config.ClientIDPrefix}}-{{.Obj.Namespace}}-{{.Obj.Name}}")
				Expect(err).ToNot(HaveOccurred())
				defaulter.keycloakConfig.ClientIDRequired = tmpl

				By("Calling the Default method to apply defaults")
				err = defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that ClientID is overridden by template")
				Expect(obj.Spec.ClientID).NotTo(BeNil())
				Expect(*obj.Spec.ClientID).To(Equal("kubernetes-test-namespace-test-keycloak-client"))
			})

			It("Should work with complex templates", func() {
				By("Setting up config with complex ClientIDRequired template")
				tmpl, err := template.New("clientID").Parse("prefix-{{.Obj.Namespace}}-{{.Obj.Name}}-suffix")
				Expect(err).ToNot(HaveOccurred())
				defaulter.keycloakConfig.ClientIDRequired = tmpl

				By("Calling the Default method to apply defaults")
				err = defaulter.Default(ctx, obj)
				Expect(err).ToNot(HaveOccurred())

				By("Checking that ClientID is set according to complex template")
				Expect(obj.Spec.ClientID).NotTo(BeNil())
				Expect(*obj.Spec.ClientID).To(Equal("prefix-test-namespace-test-keycloak-client-suffix"))
			})
		})
	})

	Context("When creating KeycloakClient under Defaulting Webhook - ProtocolMappers Defaulting", func() {
		It("Should set default values for ProtocolMappers when they are not set", func() {
			By("Setting up client with ProtocolMappers that have nil values")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create a protocol mapper with nil values
			protocolMapper := keycloakcommon.KeycloakClientProtocolMapper{
				Name: &[]string{"test-mapper"}[0],
				Type: &[]string{"oidc-hardcoded-claim-mapper"}[0],
				// Leave Protocol, IDTokenClaim, AccessTokenClaim, ConsentRequired as nil
			}

			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{&protocolMapper}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that default values are applied")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(HaveLen(1))

			mapper := (obj.Spec.ProtocolMappers)[0]
			Expect(mapper.Protocol).NotTo(BeNil())
			Expect(*mapper.Protocol).To(Equal("openid-connect"))

			Expect(mapper.IDTokenClaim).NotTo(BeNil())
			Expect(*mapper.IDTokenClaim).To(BeTrue())

			Expect(mapper.AccessTokenClaim).NotTo(BeNil())
			Expect(*mapper.AccessTokenClaim).To(BeTrue())

			Expect(mapper.ConsentRequired).NotTo(BeNil())
			Expect(*mapper.ConsentRequired).To(BeFalse())
		})

		It("Should not override existing ProtocolMappers values", func() {
			By("Setting up client with ProtocolMappers that have existing values")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create a protocol mapper with existing values
			protocol := "saml"
			idTokenClaim := false
			accessTokenClaim := false
			consentRequired := true

			protocolMapper := keycloakcommon.KeycloakClientProtocolMapper{
				Name:             &[]string{"test-mapper"}[0],
				Type:             &[]string{"saml-role-list-mapper"}[0],
				Protocol:         &protocol,
				IDTokenClaim:     &idTokenClaim,
				AccessTokenClaim: &accessTokenClaim,
				ConsentRequired:  &consentRequired,
			}

			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{&protocolMapper}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that existing values are preserved")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(HaveLen(1))

			mapper := (obj.Spec.ProtocolMappers)[0]
			Expect(mapper.Protocol).NotTo(BeNil())
			Expect(*mapper.Protocol).To(Equal("saml")) // Should preserve existing value

			Expect(mapper.IDTokenClaim).NotTo(BeNil())
			Expect(*mapper.IDTokenClaim).To(BeFalse()) // Should preserve existing value

			Expect(mapper.AccessTokenClaim).NotTo(BeNil())
			Expect(*mapper.AccessTokenClaim).To(BeFalse()) // Should preserve existing value

			Expect(mapper.ConsentRequired).NotTo(BeNil())
			Expect(*mapper.ConsentRequired).To(BeTrue()) // Should preserve existing value
		})

		It("Should handle empty ProtocolMappers array", func() {
			By("Setting up client with empty ProtocolMappers")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create empty protocol mappers array
			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that empty array is preserved")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(BeEmpty())
		})

		It("Should handle nil ProtocolMappers", func() {
			By("Setting up client with nil ProtocolMappers")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Explicitly set to nil
			obj.Spec.ProtocolMappers = nil

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that nil array is preserved")
			Expect(obj.Spec.ProtocolMappers).To(BeNil())
		})

		It("Should set UserinfoTokenClaim=true for oidc-usermodel-attribute-mapper when not set", func() {
			By("Setting up client with oidc-usermodel-attribute-mapper")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create a protocol mapper with oidc-usermodel-attribute-mapper type
			protocolMapper := keycloakcommon.KeycloakClientProtocolMapper{
				Name: new("test-mapper"),
				Type: new("oidc-usermodel-attribute-mapper"),
				// Leave UserinfoTokenClaim as nil
			}

			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{&protocolMapper}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that UserinfoTokenClaim is set to true")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(HaveLen(1))

			mapper := (obj.Spec.ProtocolMappers)[0]
			Expect(mapper.UserinfoTokenClaim).NotTo(BeNil())
			Expect(*mapper.UserinfoTokenClaim).To(BeTrue())
		})

		It("Should not override existing UserinfoTokenClaim for oidc-usermodel-attribute-mapper", func() {
			By("Setting up client with oidc-usermodel-attribute-mapper with existing UserinfoTokenClaim")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create a protocol mapper with existing UserinfoTokenClaim
			protocolMapper := keycloakcommon.KeycloakClientProtocolMapper{
				Name:               new("test-mapper"),
				Type:               new("oidc-usermodel-attribute-mapper"),
				UserinfoTokenClaim: new(false),
			}

			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{&protocolMapper}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that existing UserinfoTokenClaim is preserved")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(HaveLen(1))

			mapper := (obj.Spec.ProtocolMappers)[0]
			Expect(mapper.UserinfoTokenClaim).NotTo(BeNil())
			Expect(*mapper.UserinfoTokenClaim).To(BeFalse()) // Should preserve existing value
		})

		It("Should not set UserinfoTokenClaim for non-oidc-usermodel-attribute-mapper types", func() {
			By("Setting up client with different mapper type")
			obj.Spec.ClientID = &clientIDWithPrefix
			obj.Spec.Realm = &testRealm

			// Create a protocol mapper with different type
			protocolMapper := keycloakcommon.KeycloakClientProtocolMapper{
				Name: new("test-mapper"),
				Type: new("oidc-hardcoded-claim-mapper"),
				// Leave UserinfoTokenClaim as nil
			}

			obj.Spec.ProtocolMappers = []*keycloakcommon.KeycloakClientProtocolMapper{&protocolMapper}

			By("Calling the Default method to apply defaults")
			err := defaulter.Default(ctx, obj)
			Expect(err).ToNot(HaveOccurred())

			By("Checking that UserinfoTokenClaim remains nil for non-matching type")
			Expect(obj.Spec.ProtocolMappers).NotTo(BeNil())
			Expect(obj.Spec.ProtocolMappers).To(HaveLen(1))

			mapper := (obj.Spec.ProtocolMappers)[0]
			Expect(mapper.UserinfoTokenClaim).To(BeNil())
		})
	})
}
