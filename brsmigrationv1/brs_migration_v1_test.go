/**
 * (C) Copyright IBM Corp. 2026.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package brsmigrationv1_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	"github.com/go-openapi/strfmt"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

var _ = Describe(`BrsMigrationV1`, func() {
	var testServer *httptest.Server
	Describe(`Service constructor tests`, func() {
		It(`Instantiate service client`, func() {
			brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
				Authenticator: &core.NoAuthAuthenticator{},
			})
			Expect(brsMigrationService).ToNot(BeNil())
			Expect(serviceErr).To(BeNil())
		})
		It(`Instantiate service client with error: Invalid URL`, func() {
			brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
				URL: "{BAD_URL_STRING",
			})
			Expect(brsMigrationService).To(BeNil())
			Expect(serviceErr).ToNot(BeNil())
		})
		It(`Instantiate service client with error: Invalid Auth`, func() {
			brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
				URL: "https://brsmigrationv1/api",
				Authenticator: &core.BasicAuthenticator{
					Username: "",
					Password: "",
				},
			})
			Expect(brsMigrationService).To(BeNil())
			Expect(serviceErr).ToNot(BeNil())
		})
	})
	Describe(`Service constructor tests using external config`, func() {
		Context(`Using external config, construct service client instances`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"BRS_MIGRATION_URL": "https://brsmigrationv1/api",
				"BRS_MIGRATION_AUTH_TYPE": "noauth",
			}

			It(`Create service client using external config successfully`, func() {
				SetTestEnvironment(testEnvironment)
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&brsmigrationv1.BrsMigrationV1Options{
				})
				Expect(brsMigrationService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				ClearTestEnvironment(testEnvironment)

				clone := brsMigrationService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != brsMigrationService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(brsMigrationService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(brsMigrationService.Service.Options.Authenticator))
			})
			It(`Create service client using external config and set url from constructor successfully`, func() {
				SetTestEnvironment(testEnvironment)
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&brsmigrationv1.BrsMigrationV1Options{
					URL: "https://testService/api",
				})
				Expect(brsMigrationService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService.Service.GetServiceURL()).To(Equal("https://testService/api"))
				ClearTestEnvironment(testEnvironment)

				clone := brsMigrationService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != brsMigrationService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(brsMigrationService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(brsMigrationService.Service.Options.Authenticator))
			})
			It(`Create service client using external config and set url programatically successfully`, func() {
				SetTestEnvironment(testEnvironment)
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&brsmigrationv1.BrsMigrationV1Options{
				})
				err := brsMigrationService.SetServiceURL("https://testService/api")
				Expect(err).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService.Service.GetServiceURL()).To(Equal("https://testService/api"))
				ClearTestEnvironment(testEnvironment)

				clone := brsMigrationService.Clone()
				Expect(clone).ToNot(BeNil())
				Expect(clone.Service != brsMigrationService.Service).To(BeTrue())
				Expect(clone.GetServiceURL()).To(Equal(brsMigrationService.GetServiceURL()))
				Expect(clone.Service.Options.Authenticator).To(Equal(brsMigrationService.Service.Options.Authenticator))
			})
		})
		Context(`Using external config, construct service client instances with error: Invalid Auth`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"BRS_MIGRATION_URL": "https://brsmigrationv1/api",
				"BRS_MIGRATION_AUTH_TYPE": "someOtherAuth",
			}

			SetTestEnvironment(testEnvironment)
			brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&brsmigrationv1.BrsMigrationV1Options{
			})

			It(`Instantiate service client with error`, func() {
				Expect(brsMigrationService).To(BeNil())
				Expect(serviceErr).ToNot(BeNil())
				ClearTestEnvironment(testEnvironment)
			})
		})
		Context(`Using external config, construct service client instances with error: Invalid URL`, func() {
			// Map containing environment variables used in testing.
			var testEnvironment = map[string]string{
				"BRS_MIGRATION_AUTH_TYPE":   "NOAuth",
			}

			SetTestEnvironment(testEnvironment)
			brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(&brsmigrationv1.BrsMigrationV1Options{
				URL: "{BAD_URL_STRING",
			})

			It(`Instantiate service client with error`, func() {
				Expect(brsMigrationService).To(BeNil())
				Expect(serviceErr).ToNot(BeNil())
				ClearTestEnvironment(testEnvironment)
			})
		})
	})
	Describe(`Regional endpoint tests`, func() {
		It(`GetServiceURLForRegion(region string)`, func() {
			var url string
			var err error
			url, err = brsmigrationv1.GetServiceURLForRegion("INVALID_REGION")
			Expect(url).To(BeEmpty())
			Expect(err).ToNot(BeNil())
			fmt.Fprintf(GinkgoWriter, "Expected error: %s\n", err.Error())
		})
	})
	Describe(`CreateMigration(createMigrationOptions *CreateMigrationOptions) - Operation response error`, func() {
		createMigrationPath := "/migrations"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createMigrationPath))
					Expect(req.Method).To(Equal("POST"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke CreateMigration with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsModel := new(brsmigrationv1.CreateMigrationOptions)
				createMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc")
				createMigrationOptionsModel.BrsCrn = core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.Description = core.StringPtr("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateMigration(createMigrationOptions *CreateMigrationOptions)`, func() {
		createMigrationPath := "/migrations"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createMigrationPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke CreateMigration successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsModel := new(brsmigrationv1.CreateMigrationOptions)
				createMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc")
				createMigrationOptionsModel.BrsCrn = core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.Description = core.StringPtr("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.CreateMigrationWithContext(ctx, createMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.CreateMigrationWithContext(ctx, createMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createMigrationPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke CreateMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.CreateMigration(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsModel := new(brsmigrationv1.CreateMigrationOptions)
				createMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc")
				createMigrationOptionsModel.BrsCrn = core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.Description = core.StringPtr("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke CreateMigration with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsModel := new(brsmigrationv1.CreateMigrationOptions)
				createMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc")
				createMigrationOptionsModel.BrsCrn = core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.Description = core.StringPtr("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the CreateMigrationOptions model with no property values
				createMigrationOptionsModelNew := new(brsmigrationv1.CreateMigrationOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.CreateMigration(createMigrationOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(201)
				}))
			})
			It(`Invoke CreateMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsModel := new(brsmigrationv1.CreateMigrationOptions)
				createMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc")
				createMigrationOptionsModel.BrsCrn = core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.Description = core.StringPtr("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.CreateMigration(createMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListMigrations(listMigrationsOptions *ListMigrationsOptions) - Operation response error`, func() {
		listMigrationsPath := "/migrations"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listMigrationsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListMigrations with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := new(brsmigrationv1.ListMigrationsOptions)
				listMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listMigrationsOptionsModel.Start = core.StringPtr("testString")
				listMigrationsOptionsModel.State = core.StringPtr("active")
				listMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListMigrations(listMigrationsOptions *ListMigrationsOptions)`, func() {
		listMigrationsPath := "/migrations"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListMigrations successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := new(brsmigrationv1.ListMigrationsOptions)
				listMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listMigrationsOptionsModel.Start = core.StringPtr("testString")
				listMigrationsOptionsModel.State = core.StringPtr("active")
				listMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListMigrationsWithContext(ctx, listMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListMigrationsWithContext(ctx, listMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListMigrations successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListMigrations(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := new(brsmigrationv1.ListMigrationsOptions)
				listMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listMigrationsOptionsModel.Start = core.StringPtr("testString")
				listMigrationsOptionsModel.State = core.StringPtr("active")
				listMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListMigrations with error: Operation request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := new(brsmigrationv1.ListMigrationsOptions)
				listMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listMigrationsOptionsModel.Start = core.StringPtr("testString")
				listMigrationsOptionsModel.State = core.StringPtr("active")
				listMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListMigrations successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := new(brsmigrationv1.ListMigrationsOptions)
				listMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listMigrationsOptionsModel.Start = core.StringPtr("testString")
				listMigrationsOptionsModel.State = core.StringPtr("active")
				listMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListMigrations(listMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"migrations":[{"id":"a1b2c3d4-e5f6-7890-abcd-ef12345678ab","name":"prod-classic-to-vpc","brs_crn":"crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::","crn":"crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::","state":"active","description":"Migrate production Classic workloads to VPC","created_at":"2024-06-01T08:00:00.000Z","updated_at":"2024-06-10T12:00:00.000Z"}],"total_count":2,"limit":1}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"migrations":[{"id":"a1b2c3d4-e5f6-7890-abcd-ef12345678ab","name":"prod-classic-to-vpc","brs_crn":"crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::","crn":"crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::","state":"active","description":"Migrate production Classic workloads to VPC","created_at":"2024-06-01T08:00:00.000Z","updated_at":"2024-06-10T12:00:00.000Z"}],"total_count":2,"limit":1}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use MigrationsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listMigrationsOptionsModel := &brsmigrationv1.ListMigrationsOptions{
					Limit: core.Int64Ptr(int64(10)),
					State: core.StringPtr("active"),
				}

				pager, err := brsMigrationService.NewMigrationsPager(listMigrationsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.Migration
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use MigrationsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listMigrationsOptionsModel := &brsmigrationv1.ListMigrationsOptions{
					Limit: core.Int64Ptr(int64(10)),
					State: core.StringPtr("active"),
				}

				pager, err := brsMigrationService.NewMigrationsPager(listMigrationsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`ListInstanceMigrations(listInstanceMigrationsOptions *ListInstanceMigrationsOptions) - Operation response error`, func() {
		listInstanceMigrationsPath := "/00000000-0000-4000-8000-000000000001/migrations"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listInstanceMigrationsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListInstanceMigrations with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListInstanceMigrationsOptions model
				listInstanceMigrationsOptionsModel := new(brsmigrationv1.ListInstanceMigrationsOptions)
				listInstanceMigrationsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listInstanceMigrationsOptionsModel.Start = core.StringPtr("testString")
				listInstanceMigrationsOptionsModel.State = core.StringPtr("active")
				listInstanceMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListInstanceMigrations(listInstanceMigrationsOptions *ListInstanceMigrationsOptions)`, func() {
		listInstanceMigrationsPath := "/00000000-0000-4000-8000-000000000001/migrations"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listInstanceMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListInstanceMigrations successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListInstanceMigrationsOptions model
				listInstanceMigrationsOptionsModel := new(brsmigrationv1.ListInstanceMigrationsOptions)
				listInstanceMigrationsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listInstanceMigrationsOptionsModel.Start = core.StringPtr("testString")
				listInstanceMigrationsOptionsModel.State = core.StringPtr("active")
				listInstanceMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListInstanceMigrationsWithContext(ctx, listInstanceMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListInstanceMigrationsWithContext(ctx, listInstanceMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listInstanceMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"active"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"migrations": [{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListInstanceMigrations successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListInstanceMigrations(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListInstanceMigrationsOptions model
				listInstanceMigrationsOptionsModel := new(brsmigrationv1.ListInstanceMigrationsOptions)
				listInstanceMigrationsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listInstanceMigrationsOptionsModel.Start = core.StringPtr("testString")
				listInstanceMigrationsOptionsModel.State = core.StringPtr("active")
				listInstanceMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListInstanceMigrations with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListInstanceMigrationsOptions model
				listInstanceMigrationsOptionsModel := new(brsmigrationv1.ListInstanceMigrationsOptions)
				listInstanceMigrationsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listInstanceMigrationsOptionsModel.Start = core.StringPtr("testString")
				listInstanceMigrationsOptionsModel.State = core.StringPtr("active")
				listInstanceMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListInstanceMigrationsOptions model with no property values
				listInstanceMigrationsOptionsModelNew := new(brsmigrationv1.ListInstanceMigrationsOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListInstanceMigrations successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListInstanceMigrationsOptions model
				listInstanceMigrationsOptionsModel := new(brsmigrationv1.ListInstanceMigrationsOptions)
				listInstanceMigrationsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listInstanceMigrationsOptionsModel.Start = core.StringPtr("testString")
				listInstanceMigrationsOptionsModel.State = core.StringPtr("active")
				listInstanceMigrationsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListInstanceMigrations(listInstanceMigrationsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.MigrationCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listInstanceMigrationsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"migrations":[{"id":"a1b2c3d4-e5f6-7890-abcd-ef12345678ab","name":"prod-classic-to-vpc","brs_crn":"crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::","crn":"crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::","state":"active","description":"Migrate production Classic workloads to VPC","created_at":"2024-06-01T08:00:00.000Z","updated_at":"2024-06-10T12:00:00.000Z"}],"total_count":2,"limit":1}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"migrations":[{"id":"a1b2c3d4-e5f6-7890-abcd-ef12345678ab","name":"prod-classic-to-vpc","brs_crn":"crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::","crn":"crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::","state":"active","description":"Migrate production Classic workloads to VPC","created_at":"2024-06-01T08:00:00.000Z","updated_at":"2024-06-10T12:00:00.000Z"}],"total_count":2,"limit":1}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use InstanceMigrationsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listInstanceMigrationsOptionsModel := &brsmigrationv1.ListInstanceMigrationsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					Limit: core.Int64Ptr(int64(10)),
					State: core.StringPtr("active"),
				}

				pager, err := brsMigrationService.NewInstanceMigrationsPager(listInstanceMigrationsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.Migration
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use InstanceMigrationsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listInstanceMigrationsOptionsModel := &brsmigrationv1.ListInstanceMigrationsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					Limit: core.Int64Ptr(int64(10)),
					State: core.StringPtr("active"),
				}

				pager, err := brsMigrationService.NewInstanceMigrationsPager(listInstanceMigrationsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetMigration(getMigrationOptions *GetMigrationOptions) - Operation response error`, func() {
		getMigrationPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getMigrationPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetMigration with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetMigrationOptions model
				getMigrationOptionsModel := new(brsmigrationv1.GetMigrationOptions)
				getMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetMigration(getMigrationOptions *GetMigrationOptions)`, func() {
		getMigrationPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getMigrationPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetMigration successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetMigrationOptions model
				getMigrationOptionsModel := new(brsmigrationv1.GetMigrationOptions)
				getMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetMigrationWithContext(ctx, getMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetMigrationWithContext(ctx, getMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getMigrationPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetMigration(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetMigrationOptions model
				getMigrationOptionsModel := new(brsmigrationv1.GetMigrationOptions)
				getMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetMigration with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetMigrationOptions model
				getMigrationOptionsModel := new(brsmigrationv1.GetMigrationOptions)
				getMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetMigrationOptions model with no property values
				getMigrationOptionsModelNew := new(brsmigrationv1.GetMigrationOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetMigration(getMigrationOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetMigrationOptions model
				getMigrationOptionsModel := new(brsmigrationv1.GetMigrationOptions)
				getMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetMigration(getMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateMigration(updateMigrationOptions *UpdateMigrationOptions) - Operation response error`, func() {
		updateMigrationPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateMigrationPath))
					Expect(req.Method).To(Equal("PATCH"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke UpdateMigration with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the UpdateMigrationOptions model
				updateMigrationOptionsModel := new(brsmigrationv1.UpdateMigrationOptions)
				updateMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.Description = core.StringPtr("Updated migration description")
				updateMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateMigration(updateMigrationOptions *UpdateMigrationOptions)`, func() {
		updateMigrationPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateMigrationPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke UpdateMigration successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the UpdateMigrationOptions model
				updateMigrationOptionsModel := new(brsmigrationv1.UpdateMigrationOptions)
				updateMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.Description = core.StringPtr("Updated migration description")
				updateMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.UpdateMigrationWithContext(ctx, updateMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.UpdateMigrationWithContext(ctx, updateMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateMigrationPath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "a1b2c3d4-e5f6-7890-abcd-ef12345678ab", "name": "prod-classic-to-vpc", "brs_crn": "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::", "crn": "crn:v1:bluemix:public:brs-migration:us-south:a/123456:a1b2c3d4-e5f6-7890-abcd-ef1234567890::", "state": "active", "description": "Migrate production Classic workloads to VPC", "created_at": "2024-06-01T08:00:00.000Z", "updated_at": "2024-06-10T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke UpdateMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.UpdateMigration(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the UpdateMigrationOptions model
				updateMigrationOptionsModel := new(brsmigrationv1.UpdateMigrationOptions)
				updateMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.Description = core.StringPtr("Updated migration description")
				updateMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke UpdateMigration with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the UpdateMigrationOptions model
				updateMigrationOptionsModel := new(brsmigrationv1.UpdateMigrationOptions)
				updateMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.Description = core.StringPtr("Updated migration description")
				updateMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the UpdateMigrationOptions model with no property values
				updateMigrationOptionsModelNew := new(brsmigrationv1.UpdateMigrationOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.UpdateMigration(updateMigrationOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke UpdateMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the UpdateMigrationOptions model
				updateMigrationOptionsModel := new(brsmigrationv1.UpdateMigrationOptions)
				updateMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.Name = core.StringPtr("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.Description = core.StringPtr("Updated migration description")
				updateMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.UpdateMigration(updateMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`DeleteMigration(deleteMigrationOptions *DeleteMigrationOptions)`, func() {
		deleteMigrationPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(deleteMigrationPath))
					Expect(req.Method).To(Equal("DELETE"))

					res.WriteHeader(204)
				}))
			})
			It(`Invoke DeleteMigration successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.DeleteMigration(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the DeleteMigrationOptions model
				deleteMigrationOptionsModel := new(brsmigrationv1.DeleteMigrationOptions)
				deleteMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.DeleteMigration(deleteMigrationOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke DeleteMigration with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DeleteMigrationOptions model
				deleteMigrationOptionsModel := new(brsmigrationv1.DeleteMigrationOptions)
				deleteMigrationOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteMigrationOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteMigrationOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.DeleteMigration(deleteMigrationOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the DeleteMigrationOptions model with no property values
				deleteMigrationOptionsModelNew := new(brsmigrationv1.DeleteMigrationOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.DeleteMigration(deleteMigrationOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListHosts(listHostsOptions *ListHostsOptions) - Operation response error`, func() {
		listHostsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listHostsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["type"]).To(Equal([]string{"virtual_server"}))
					// TODO: Add check for migrated query parameter
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListHosts with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListHostsOptions model
				listHostsOptionsModel := new(brsmigrationv1.ListHostsOptions)
				listHostsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listHostsOptionsModel.Start = core.StringPtr("testString")
				listHostsOptionsModel.Env = core.StringPtr("classic")
				listHostsOptionsModel.Type = core.StringPtr("virtual_server")
				listHostsOptionsModel.Migrated = core.BoolPtr(true)
				listHostsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListHosts(listHostsOptions *ListHostsOptions)`, func() {
		listHostsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listHostsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["type"]).To(Equal([]string{"virtual_server"}))
					// TODO: Add check for migrated query parameter
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"hosts": [{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListHosts successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListHostsOptions model
				listHostsOptionsModel := new(brsmigrationv1.ListHostsOptions)
				listHostsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listHostsOptionsModel.Start = core.StringPtr("testString")
				listHostsOptionsModel.Env = core.StringPtr("classic")
				listHostsOptionsModel.Type = core.StringPtr("virtual_server")
				listHostsOptionsModel.Migrated = core.BoolPtr(true)
				listHostsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListHostsWithContext(ctx, listHostsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListHostsWithContext(ctx, listHostsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listHostsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["type"]).To(Equal([]string{"virtual_server"}))
					// TODO: Add check for migrated query parameter
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"hosts": [{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListHosts successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListHosts(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListHostsOptions model
				listHostsOptionsModel := new(brsmigrationv1.ListHostsOptions)
				listHostsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listHostsOptionsModel.Start = core.StringPtr("testString")
				listHostsOptionsModel.Env = core.StringPtr("classic")
				listHostsOptionsModel.Type = core.StringPtr("virtual_server")
				listHostsOptionsModel.Migrated = core.BoolPtr(true)
				listHostsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListHosts with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListHostsOptions model
				listHostsOptionsModel := new(brsmigrationv1.ListHostsOptions)
				listHostsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listHostsOptionsModel.Start = core.StringPtr("testString")
				listHostsOptionsModel.Env = core.StringPtr("classic")
				listHostsOptionsModel.Type = core.StringPtr("virtual_server")
				listHostsOptionsModel.Migrated = core.BoolPtr(true)
				listHostsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListHostsOptions model with no property values
				listHostsOptionsModelNew := new(brsmigrationv1.ListHostsOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListHosts(listHostsOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListHosts successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListHostsOptions model
				listHostsOptionsModel := new(brsmigrationv1.ListHostsOptions)
				listHostsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listHostsOptionsModel.Start = core.StringPtr("testString")
				listHostsOptionsModel.Env = core.StringPtr("classic")
				listHostsOptionsModel.Type = core.StringPtr("virtual_server")
				listHostsOptionsModel.Migrated = core.BoolPtr(true)
				listHostsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListHosts(listHostsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.HostCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.HostCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.HostCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listHostsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"total_count":2,"hosts":[{"id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","type":"virtual_server","env":"vpc","compute":{"status":"pending","os_family":"linux","global_identifier":"a1b2c3d4-e5f6-7890-abcd-ef1234567890","throughput_mbps":0,"public_ips":["PublicIps"],"name":"prod-migration-server-01","os_type":"UBUNTU_22_64","ip_address":"10.240.0.5","profile":"bx2-4x16","vcpu_count":0,"memory_gib":0,"image_id":"r134-f47ac10b-58cc-4372-a567-0e02b2c3d479","datacenter":"dal10"},"volume_attachments":[{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}],"migrated":false,"workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","registered_at":"2024-06-01T09:00:00.000Z","agent":{"status":"disconnected","message":"Message"}}],"limit":1}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"total_count":2,"hosts":[{"id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","type":"virtual_server","env":"vpc","compute":{"status":"pending","os_family":"linux","global_identifier":"a1b2c3d4-e5f6-7890-abcd-ef1234567890","throughput_mbps":0,"public_ips":["PublicIps"],"name":"prod-migration-server-01","os_type":"UBUNTU_22_64","ip_address":"10.240.0.5","profile":"bx2-4x16","vcpu_count":0,"memory_gib":0,"image_id":"r134-f47ac10b-58cc-4372-a567-0e02b2c3d479","datacenter":"dal10"},"volume_attachments":[{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}],"migrated":false,"workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","registered_at":"2024-06-01T09:00:00.000Z","agent":{"status":"disconnected","message":"Message"}}],"limit":1}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use HostsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listHostsOptionsModel := &brsmigrationv1.ListHostsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					Type: core.StringPtr("virtual_server"),
					Migrated: core.BoolPtr(true),
				}

				pager, err := brsMigrationService.NewHostsPager(listHostsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.Host
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use HostsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listHostsOptionsModel := &brsmigrationv1.ListHostsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					Type: core.StringPtr("virtual_server"),
					Migrated: core.BoolPtr(true),
				}

				pager, err := brsMigrationService.NewHostsPager(listHostsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetHost(getHostOptions *GetHostOptions) - Operation response error`, func() {
		getHostPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetHost with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostOptions model
				getHostOptionsModel := new(brsmigrationv1.GetHostOptions)
				getHostOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetHost(getHostOptions *GetHostOptions)`, func() {
		getHostPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}`)
				}))
			})
			It(`Invoke GetHost successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetHostOptions model
				getHostOptionsModel := new(brsmigrationv1.GetHostOptions)
				getHostOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetHostWithContext(ctx, getHostOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetHostWithContext(ctx, getHostOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}`)
				}))
			})
			It(`Invoke GetHost successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetHost(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetHostOptions model
				getHostOptionsModel := new(brsmigrationv1.GetHostOptions)
				getHostOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetHost with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostOptions model
				getHostOptionsModel := new(brsmigrationv1.GetHostOptions)
				getHostOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetHostOptions model with no property values
				getHostOptionsModelNew := new(brsmigrationv1.GetHostOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetHost(getHostOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetHost successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostOptions model
				getHostOptionsModel := new(brsmigrationv1.GetHostOptions)
				getHostOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetHost(getHostOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetHostStatus(getHostStatusOptions *GetHostStatusOptions) - Operation response error`, func() {
		getHostStatusPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890/status"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostStatusPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetHostStatus with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostStatusOptions model
				getHostStatusOptionsModel := new(brsmigrationv1.GetHostStatusOptions)
				getHostStatusOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetHostStatus(getHostStatusOptions *GetHostStatusOptions)`, func() {
		getHostStatusPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/hosts/host-a1b2c3d4-e5f6-7890-abcd-ef1234567890/status"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostStatusPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}`)
				}))
			})
			It(`Invoke GetHostStatus successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetHostStatusOptions model
				getHostStatusOptionsModel := new(brsmigrationv1.GetHostStatusOptions)
				getHostStatusOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetHostStatusWithContext(ctx, getHostStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetHostStatusWithContext(ctx, getHostStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getHostStatusPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "type": "virtual_server", "env": "vpc", "compute": {"status": "pending", "os_family": "linux", "global_identifier": "a1b2c3d4-e5f6-7890-abcd-ef1234567890", "throughput_mbps": 0, "public_ips": ["PublicIps"], "name": "prod-migration-server-01", "os_type": "UBUNTU_22_64", "ip_address": "10.240.0.5", "profile": "bx2-4x16", "vcpu_count": 0, "memory_gib": 0, "image_id": "r134-f47ac10b-58cc-4372-a567-0e02b2c3d479", "datacenter": "dal10"}, "volume_attachments": [{"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2024-06-01T09:00:00.000Z", "agent": {"status": "disconnected", "message": "Message"}}`)
				}))
			})
			It(`Invoke GetHostStatus successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetHostStatus(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetHostStatusOptions model
				getHostStatusOptionsModel := new(brsmigrationv1.GetHostStatusOptions)
				getHostStatusOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetHostStatus with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostStatusOptions model
				getHostStatusOptionsModel := new(brsmigrationv1.GetHostStatusOptions)
				getHostStatusOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetHostStatusOptions model with no property values
				getHostStatusOptionsModelNew := new(brsmigrationv1.GetHostStatusOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetHostStatus(getHostStatusOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetHostStatus successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetHostStatusOptions model
				getHostStatusOptionsModel := new(brsmigrationv1.GetHostStatusOptions)
				getHostStatusOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetHostStatus(getHostStatusOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListVolumes(listVolumesOptions *ListVolumesOptions) - Operation response error`, func() {
		listVolumesPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listVolumesPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["storage_type"]).To(Equal([]string{"block"}))
					// TODO: Add check for migrated query parameter
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListVolumes with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListVolumesOptions model
				listVolumesOptionsModel := new(brsmigrationv1.ListVolumesOptions)
				listVolumesOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.Limit = core.Int64Ptr(int64(10))
				listVolumesOptionsModel.Start = core.StringPtr("testString")
				listVolumesOptionsModel.Env = core.StringPtr("classic")
				listVolumesOptionsModel.StorageType = core.StringPtr("block")
				listVolumesOptionsModel.Migrated = core.BoolPtr(true)
				listVolumesOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListVolumes(listVolumesOptions *ListVolumesOptions)`, func() {
		listVolumesPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listVolumesPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["storage_type"]).To(Equal([]string{"block"}))
					// TODO: Add check for migrated query parameter
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"volumes": [{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListVolumes successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListVolumesOptions model
				listVolumesOptionsModel := new(brsmigrationv1.ListVolumesOptions)
				listVolumesOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.Limit = core.Int64Ptr(int64(10))
				listVolumesOptionsModel.Start = core.StringPtr("testString")
				listVolumesOptionsModel.Env = core.StringPtr("classic")
				listVolumesOptionsModel.StorageType = core.StringPtr("block")
				listVolumesOptionsModel.Migrated = core.BoolPtr(true)
				listVolumesOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListVolumesWithContext(ctx, listVolumesOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListVolumesWithContext(ctx, listVolumesOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listVolumesPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["storage_type"]).To(Equal([]string{"block"}))
					// TODO: Add check for migrated query parameter
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"volumes": [{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListVolumes successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListVolumes(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListVolumesOptions model
				listVolumesOptionsModel := new(brsmigrationv1.ListVolumesOptions)
				listVolumesOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.Limit = core.Int64Ptr(int64(10))
				listVolumesOptionsModel.Start = core.StringPtr("testString")
				listVolumesOptionsModel.Env = core.StringPtr("classic")
				listVolumesOptionsModel.StorageType = core.StringPtr("block")
				listVolumesOptionsModel.Migrated = core.BoolPtr(true)
				listVolumesOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListVolumes with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListVolumesOptions model
				listVolumesOptionsModel := new(brsmigrationv1.ListVolumesOptions)
				listVolumesOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.Limit = core.Int64Ptr(int64(10))
				listVolumesOptionsModel.Start = core.StringPtr("testString")
				listVolumesOptionsModel.Env = core.StringPtr("classic")
				listVolumesOptionsModel.StorageType = core.StringPtr("block")
				listVolumesOptionsModel.Migrated = core.BoolPtr(true)
				listVolumesOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListVolumesOptions model with no property values
				listVolumesOptionsModelNew := new(brsmigrationv1.ListVolumesOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListVolumes(listVolumesOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListVolumes successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListVolumesOptions model
				listVolumesOptionsModel := new(brsmigrationv1.ListVolumesOptions)
				listVolumesOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.Limit = core.Int64Ptr(int64(10))
				listVolumesOptionsModel.Start = core.StringPtr("testString")
				listVolumesOptionsModel.Env = core.StringPtr("classic")
				listVolumesOptionsModel.StorageType = core.StringPtr("block")
				listVolumesOptionsModel.Migrated = core.BoolPtr(true)
				listVolumesOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListVolumes(listVolumesOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.VolumeCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.VolumeCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.VolumeCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listVolumesPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"total_count":2,"limit":1,"volumes":[{"id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","env":"vpc","storage_type":"block","attachment_state":"attached","storage":{"global_identifier":"r134-abcdef01-2345-6789-abcd-ef0123456789","name":"prod-data-vol-01","capacity_gib":0,"iops":0,"profile":"general-purpose","lifecycle_state":"stable","encryption":"provider_managed","throughput_mbps":0,"source_paths":[{"path":"10.240.1.23:/nxg_s_vol_r006-aaa","vpc_id":"r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee","mount_target_id":"r006-11223344-5566-7788-99aa-bbccddeeff00"}],"datacenter":"dal10","iscsi_target_ips":["IscsiTargetIps"]},"host_attachments":[{"host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","mount_path":"/mnt/data","type":"ext4","block_device":"/dev/vdb","device_id":"0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}],"migrated":false,"workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","registered_at":"2019-01-01T12:00:00.000Z"}]}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"total_count":2,"limit":1,"volumes":[{"id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","env":"vpc","storage_type":"block","attachment_state":"attached","storage":{"global_identifier":"r134-abcdef01-2345-6789-abcd-ef0123456789","name":"prod-data-vol-01","capacity_gib":0,"iops":0,"profile":"general-purpose","lifecycle_state":"stable","encryption":"provider_managed","throughput_mbps":0,"source_paths":[{"path":"10.240.1.23:/nxg_s_vol_r006-aaa","vpc_id":"r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee","mount_target_id":"r006-11223344-5566-7788-99aa-bbccddeeff00"}],"datacenter":"dal10","iscsi_target_ips":["IscsiTargetIps"]},"host_attachments":[{"host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","mount_path":"/mnt/data","type":"ext4","block_device":"/dev/vdb","device_id":"0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}],"migrated":false,"workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","registered_at":"2019-01-01T12:00:00.000Z"}]}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use VolumesPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listVolumesOptionsModel := &brsmigrationv1.ListVolumesOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					StorageType: core.StringPtr("block"),
					Migrated: core.BoolPtr(true),
				}

				pager, err := brsMigrationService.NewVolumesPager(listVolumesOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.Volume
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use VolumesPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listVolumesOptionsModel := &brsmigrationv1.ListVolumesOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					StorageType: core.StringPtr("block"),
					Migrated: core.BoolPtr(true),
				}

				pager, err := brsMigrationService.NewVolumesPager(listVolumesOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetVolume(getVolumeOptions *GetVolumeOptions) - Operation response error`, func() {
		getVolumePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getVolumePath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetVolume with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetVolumeOptions model
				getVolumeOptionsModel := new(brsmigrationv1.GetVolumeOptions)
				getVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetVolume(getVolumeOptions *GetVolumeOptions)`, func() {
		getVolumePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getVolumePath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetVolume successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetVolumeOptions model
				getVolumeOptionsModel := new(brsmigrationv1.GetVolumeOptions)
				getVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetVolumeWithContext(ctx, getVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetVolumeWithContext(ctx, getVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getVolumePath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetVolume successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetVolume(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetVolumeOptions model
				getVolumeOptionsModel := new(brsmigrationv1.GetVolumeOptions)
				getVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetVolume with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetVolumeOptions model
				getVolumeOptionsModel := new(brsmigrationv1.GetVolumeOptions)
				getVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetVolumeOptions model with no property values
				getVolumeOptionsModelNew := new(brsmigrationv1.GetVolumeOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetVolume(getVolumeOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetVolume successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetVolumeOptions model
				getVolumeOptionsModel := new(brsmigrationv1.GetVolumeOptions)
				getVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetVolume(getVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateVolume(updateVolumeOptions *UpdateVolumeOptions) - Operation response error`, func() {
		updateVolumePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateVolumePath))
					Expect(req.Method).To(Equal("PATCH"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke UpdateVolume with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

				// Construct an instance of the UpdateVolumeOptions model
				updateVolumeOptionsModel := new(brsmigrationv1.UpdateVolumeOptions)
				updateVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.HostAttachments = []brsmigrationv1.HostAttachment{*hostAttachmentModel}
				updateVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`UpdateVolume(updateVolumeOptions *UpdateVolumeOptions)`, func() {
		updateVolumePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/volumes/vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateVolumePath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke UpdateVolume successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

				// Construct an instance of the UpdateVolumeOptions model
				updateVolumeOptionsModel := new(brsmigrationv1.UpdateVolumeOptions)
				updateVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.HostAttachments = []brsmigrationv1.HostAttachment{*hostAttachmentModel}
				updateVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.UpdateVolumeWithContext(ctx, updateVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.UpdateVolumeWithContext(ctx, updateVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(updateVolumePath))
					Expect(req.Method).To(Equal("PATCH"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "env": "vpc", "storage_type": "block", "attachment_state": "attached", "storage": {"global_identifier": "r134-abcdef01-2345-6789-abcd-ef0123456789", "name": "prod-data-vol-01", "capacity_gib": 0, "iops": 0, "profile": "general-purpose", "lifecycle_state": "stable", "encryption": "provider_managed", "throughput_mbps": 0, "source_paths": [{"path": "10.240.1.23:/nxg_s_vol_r006-aaa", "vpc_id": "r006-aaa11111-bbbb-cccc-dddd-eeeeeeeeeeee", "mount_target_id": "r006-11223344-5566-7788-99aa-bbccddeeff00"}], "datacenter": "dal10", "iscsi_target_ips": ["IscsiTargetIps"]}, "host_attachments": [{"host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "mount_path": "/mnt/data", "type": "ext4", "block_device": "/dev/vdb", "device_id": "0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"}], "migrated": false, "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "registered_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke UpdateVolume successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.UpdateVolume(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

				// Construct an instance of the UpdateVolumeOptions model
				updateVolumeOptionsModel := new(brsmigrationv1.UpdateVolumeOptions)
				updateVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.HostAttachments = []brsmigrationv1.HostAttachment{*hostAttachmentModel}
				updateVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke UpdateVolume with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

				// Construct an instance of the UpdateVolumeOptions model
				updateVolumeOptionsModel := new(brsmigrationv1.UpdateVolumeOptions)
				updateVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.HostAttachments = []brsmigrationv1.HostAttachment{*hostAttachmentModel}
				updateVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the UpdateVolumeOptions model with no property values
				updateVolumeOptionsModelNew := new(brsmigrationv1.UpdateVolumeOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.UpdateVolume(updateVolumeOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke UpdateVolume successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")

				// Construct an instance of the UpdateVolumeOptions model
				updateVolumeOptionsModel := new(brsmigrationv1.UpdateVolumeOptions)
				updateVolumeOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.HostAttachments = []brsmigrationv1.HostAttachment{*hostAttachmentModel}
				updateVolumeOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.UpdateVolume(updateVolumeOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkload(createWorkloadOptions *CreateWorkloadOptions) - Operation response error`, func() {
		createWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPath))
					Expect(req.Method).To(Equal("POST"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke CreateWorkload with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

				// Construct an instance of the CreateWorkloadOptions model
				createWorkloadOptionsModel := new(brsmigrationv1.CreateWorkloadOptions)
				createWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.Payloads = []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}
				createWorkloadOptionsModel.Name = core.StringPtr("prod-to-vpc-migration")
				createWorkloadOptionsModel.WorkloadType = core.StringPtr("classic_to_vpc")
				createWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkload(createWorkloadOptions *CreateWorkloadOptions)`, func() {
		createWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke CreateWorkload successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

				// Construct an instance of the CreateWorkloadOptions model
				createWorkloadOptionsModel := new(brsmigrationv1.CreateWorkloadOptions)
				createWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.Payloads = []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}
				createWorkloadOptionsModel.Name = core.StringPtr("prod-to-vpc-migration")
				createWorkloadOptionsModel.WorkloadType = core.StringPtr("classic_to_vpc")
				createWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.CreateWorkloadWithContext(ctx, createWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.CreateWorkloadWithContext(ctx, createWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke CreateWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.CreateWorkload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

				// Construct an instance of the CreateWorkloadOptions model
				createWorkloadOptionsModel := new(brsmigrationv1.CreateWorkloadOptions)
				createWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.Payloads = []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}
				createWorkloadOptionsModel.Name = core.StringPtr("prod-to-vpc-migration")
				createWorkloadOptionsModel.WorkloadType = core.StringPtr("classic_to_vpc")
				createWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke CreateWorkload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

				// Construct an instance of the CreateWorkloadOptions model
				createWorkloadOptionsModel := new(brsmigrationv1.CreateWorkloadOptions)
				createWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.Payloads = []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}
				createWorkloadOptionsModel.Name = core.StringPtr("prod-to-vpc-migration")
				createWorkloadOptionsModel.WorkloadType = core.StringPtr("classic_to_vpc")
				createWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the CreateWorkloadOptions model with no property values
				createWorkloadOptionsModelNew := new(brsmigrationv1.CreateWorkloadOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.CreateWorkload(createWorkloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(201)
				}))
			})
			It(`Invoke CreateWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}

				// Construct an instance of the CreateWorkloadOptions model
				createWorkloadOptionsModel := new(brsmigrationv1.CreateWorkloadOptions)
				createWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.Payloads = []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}
				createWorkloadOptionsModel.Name = core.StringPtr("prod-to-vpc-migration")
				createWorkloadOptionsModel.WorkloadType = core.StringPtr("classic_to_vpc")
				createWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.CreateWorkload(createWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloads(listWorkloadsOptions *ListWorkloadsOptions) - Operation response error`, func() {
		listWorkloadsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListWorkloads with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadsOptions model
				listWorkloadsOptionsModel := new(brsmigrationv1.ListWorkloadsOptions)
				listWorkloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloads(listWorkloadsOptions *ListWorkloadsOptions)`, func() {
		listWorkloadsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"workloads": [{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloads successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListWorkloadsOptions model
				listWorkloadsOptionsModel := new(brsmigrationv1.ListWorkloadsOptions)
				listWorkloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListWorkloadsWithContext(ctx, listWorkloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListWorkloadsWithContext(ctx, listWorkloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"workloads": [{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloads successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListWorkloads(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListWorkloadsOptions model
				listWorkloadsOptionsModel := new(brsmigrationv1.ListWorkloadsOptions)
				listWorkloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListWorkloads with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadsOptions model
				listWorkloadsOptionsModel := new(brsmigrationv1.ListWorkloadsOptions)
				listWorkloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListWorkloadsOptions model with no property values
				listWorkloadsOptionsModelNew := new(brsmigrationv1.ListWorkloadsOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListWorkloads(listWorkloadsOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListWorkloads successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadsOptions model
				listWorkloadsOptionsModel := new(brsmigrationv1.ListWorkloadsOptions)
				listWorkloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListWorkloads(listWorkloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.WorkloadCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.WorkloadCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.WorkloadCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"total_count":2,"limit":1,"workloads":[{"id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","name":"prod-to-vpc-migration","volume_ownership_map":{"mapKey":"Inner"},"state":"created","payloads":[{"id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}]}],"schedule":{"name":"daily-incremental-weekly-full","description":"Daily incremental with weekly full backup and 30-day retention","backup_policy":{"regular":{"incremental":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1},"day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday"]},"month_schedule":{"day_of_week":["sunday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"full":{"schedule":{"unit":"days","day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday"]},"month_schedule":{"day_of_week":["sunday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"retention":{"unit":"days","duration":1}},"log":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1}}}},"blackout_window":[{"day":"sunday","start_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"end_time":{"hour":0,"minute":0,"timezone":"America/New_York"}}],"extended_retention":[{"schedule":{"unit":"runs","frequency":1},"retention":{"unit":"days","duration":1},"run_type":"regular"}],"retry_options":{"retries":0,"retry_interval_mins":1}},"scheduling_error":"BRS protection group creation failed: policy not found","created_at":"2019-01-01T12:00:00.000Z","updated_at":"2019-01-01T12:00:00.000Z","completed_at":"2019-01-01T12:00:00.000Z"}]}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"total_count":2,"limit":1,"workloads":[{"id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","name":"prod-to-vpc-migration","volume_ownership_map":{"mapKey":"Inner"},"state":"created","payloads":[{"id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}]}],"schedule":{"name":"daily-incremental-weekly-full","description":"Daily incremental with weekly full backup and 30-day retention","backup_policy":{"regular":{"incremental":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1},"day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday"]},"month_schedule":{"day_of_week":["sunday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"full":{"schedule":{"unit":"days","day_schedule":{"frequency":1},"week_schedule":{"day_of_week":["sunday"]},"month_schedule":{"day_of_week":["sunday"],"week_of_month":"first","day_of_month":1},"year_schedule":{"day_of_year":"first"}}},"retention":{"unit":"days","duration":1}},"log":{"schedule":{"unit":"minutes","minute_schedule":{"frequency":1},"hour_schedule":{"frequency":1}}}},"blackout_window":[{"day":"sunday","start_time":{"hour":0,"minute":0,"timezone":"America/New_York"},"end_time":{"hour":0,"minute":0,"timezone":"America/New_York"}}],"extended_retention":[{"schedule":{"unit":"runs","frequency":1},"retention":{"unit":"days","duration":1},"run_type":"regular"}],"retry_options":{"retries":0,"retry_interval_mins":1}},"scheduling_error":"BRS protection group creation failed: policy not found","created_at":"2019-01-01T12:00:00.000Z","updated_at":"2019-01-01T12:00:00.000Z","completed_at":"2019-01-01T12:00:00.000Z"}]}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use WorkloadsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadsOptionsModel := &brsmigrationv1.ListWorkloadsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadsPager(listWorkloadsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.Workload
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use WorkloadsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadsOptionsModel := &brsmigrationv1.ListWorkloadsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadsPager(listWorkloadsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetWorkload(getWorkloadOptions *GetWorkloadOptions) - Operation response error`, func() {
		getWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetWorkload with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadOptions model
				getWorkloadOptionsModel := new(brsmigrationv1.GetWorkloadOptions)
				getWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetWorkload(getWorkloadOptions *GetWorkloadOptions)`, func() {
		getWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetWorkload successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetWorkloadOptions model
				getWorkloadOptionsModel := new(brsmigrationv1.GetWorkloadOptions)
				getWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetWorkloadWithContext(ctx, getWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetWorkloadWithContext(ctx, getWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "name": "prod-to-vpc-migration", "volume_ownership_map": {"mapKey": "Inner"}, "state": "created", "payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "schedule": {"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}, "scheduling_error": "BRS protection group creation failed: policy not found", "created_at": "2019-01-01T12:00:00.000Z", "updated_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z"}`)
				}))
			})
			It(`Invoke GetWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetWorkload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetWorkloadOptions model
				getWorkloadOptionsModel := new(brsmigrationv1.GetWorkloadOptions)
				getWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetWorkload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadOptions model
				getWorkloadOptionsModel := new(brsmigrationv1.GetWorkloadOptions)
				getWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetWorkloadOptions model with no property values
				getWorkloadOptionsModelNew := new(brsmigrationv1.GetWorkloadOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetWorkload(getWorkloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadOptions model
				getWorkloadOptionsModel := new(brsmigrationv1.GetWorkloadOptions)
				getWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetWorkload(getWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`DeleteWorkload(deleteWorkloadOptions *DeleteWorkloadOptions)`, func() {
		deleteWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(deleteWorkloadPath))
					Expect(req.Method).To(Equal("DELETE"))

					res.WriteHeader(202)
				}))
			})
			It(`Invoke DeleteWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.DeleteWorkload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the DeleteWorkloadOptions model
				deleteWorkloadOptionsModel := new(brsmigrationv1.DeleteWorkloadOptions)
				deleteWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.DeleteWorkload(deleteWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke DeleteWorkload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DeleteWorkloadOptions model
				deleteWorkloadOptionsModel := new(brsmigrationv1.DeleteWorkloadOptions)
				deleteWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.DeleteWorkload(deleteWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the DeleteWorkloadOptions model with no property values
				deleteWorkloadOptionsModelNew := new(brsmigrationv1.DeleteWorkloadOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.DeleteWorkload(deleteWorkloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CompleteWorkload(completeWorkloadOptions *CompleteWorkloadOptions)`, func() {
		completeWorkloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/complete"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(completeWorkloadPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					res.WriteHeader(202)
				}))
			})
			It(`Invoke CompleteWorkload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.CompleteWorkload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the CompleteWorkloadOptions model
				completeWorkloadOptionsModel := new(brsmigrationv1.CompleteWorkloadOptions)
				completeWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				completeWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				completeWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				completeWorkloadOptionsModel.DeleteSourceResources = core.BoolPtr(false)
				completeWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.CompleteWorkload(completeWorkloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke CompleteWorkload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CompleteWorkloadOptions model
				completeWorkloadOptionsModel := new(brsmigrationv1.CompleteWorkloadOptions)
				completeWorkloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				completeWorkloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				completeWorkloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				completeWorkloadOptionsModel.DeleteSourceResources = core.BoolPtr(false)
				completeWorkloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.CompleteWorkload(completeWorkloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the CompleteWorkloadOptions model with no property values
				completeWorkloadOptionsModelNew := new(brsmigrationv1.CompleteWorkloadOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.CompleteWorkload(completeWorkloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkloadPayload(createWorkloadPayloadOptions *CreateWorkloadPayloadOptions) - Operation response error`, func() {
		createWorkloadPayloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPayloadPath))
					Expect(req.Method).To(Equal("POST"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke CreateWorkloadPayload with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the CreateWorkloadPayloadOptions model
				createWorkloadPayloadOptionsModel := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				createWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				createWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkloadPayload(createWorkloadPayloadOptions *CreateWorkloadPayloadOptions)`, func() {
		createWorkloadPayloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPayloadPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}`)
				}))
			})
			It(`Invoke CreateWorkloadPayload successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the CreateWorkloadPayloadOptions model
				createWorkloadPayloadOptionsModel := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				createWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				createWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.CreateWorkloadPayloadWithContext(ctx, createWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.CreateWorkloadPayloadWithContext(ctx, createWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadPayloadPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(201)
					fmt.Fprintf(res, "%s", `{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}`)
				}))
			})
			It(`Invoke CreateWorkloadPayload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.CreateWorkloadPayload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the CreateWorkloadPayloadOptions model
				createWorkloadPayloadOptionsModel := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				createWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				createWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke CreateWorkloadPayload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the CreateWorkloadPayloadOptions model
				createWorkloadPayloadOptionsModel := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				createWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				createWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the CreateWorkloadPayloadOptions model with no property values
				createWorkloadPayloadOptionsModelNew := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(201)
				}))
			})
			It(`Invoke CreateWorkloadPayload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel

				// Construct an instance of the CreateWorkloadPayloadOptions model
				createWorkloadPayloadOptionsModel := new(brsmigrationv1.CreateWorkloadPayloadOptions)
				createWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				createWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadPayloads(listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions) - Operation response error`, func() {
		listWorkloadPayloadsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadPayloadsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListWorkloadPayloads with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadPayloadsOptions model
				listWorkloadPayloadsOptionsModel := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				listWorkloadPayloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadPayloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadPayloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadPayloads(listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions)`, func() {
		listWorkloadPayloadsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadPayloadsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadPayloads successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListWorkloadPayloadsOptions model
				listWorkloadPayloadsOptionsModel := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				listWorkloadPayloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadPayloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadPayloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListWorkloadPayloadsWithContext(ctx, listWorkloadPayloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListWorkloadPayloadsWithContext(ctx, listWorkloadPayloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadPayloadsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"payloads": [{"id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "source_host_id": "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "destination_host_id": "host-b2c3d4e5-f6a7-8901-bcde-f01234567890", "data_specs": [{"data_format": "file_system", "source": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}, "destination": {"volume_id": "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890", "type": "ext4", "path": "/mnt/data"}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadPayloads successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListWorkloadPayloads(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListWorkloadPayloadsOptions model
				listWorkloadPayloadsOptionsModel := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				listWorkloadPayloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadPayloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadPayloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListWorkloadPayloads with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadPayloadsOptions model
				listWorkloadPayloadsOptionsModel := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				listWorkloadPayloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadPayloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadPayloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListWorkloadPayloadsOptions model with no property values
				listWorkloadPayloadsOptionsModelNew := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListWorkloadPayloads successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadPayloadsOptions model
				listWorkloadPayloadsOptionsModel := new(brsmigrationv1.ListWorkloadPayloadsOptions)
				listWorkloadPayloadsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadPayloadsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadPayloadsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.WorkloadPayloadListResponse)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.WorkloadPayloadListResponse)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.WorkloadPayloadListResponse)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadPayloadsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"payloads":[{"id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}]}],"total_count":2,"limit":1}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"payloads":[{"id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","source_host_id":"host-a1b2c3d4-e5f6-7890-abcd-ef1234567890","destination_host_id":"host-b2c3d4e5-f6a7-8901-bcde-f01234567890","data_specs":[{"data_format":"file_system","source":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"},"destination":{"volume_id":"vol-b1c2d3e4-f5a6-7890-bcde-f01234567890","type":"ext4","path":"/mnt/data"}}]}],"total_count":2,"limit":1}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use WorkloadPayloadsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadPayloadsOptionsModel := &brsmigrationv1.ListWorkloadPayloadsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadPayloadsPager(listWorkloadPayloadsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.WorkloadPayloadMapping
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use WorkloadPayloadsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadPayloadsOptionsModel := &brsmigrationv1.ListWorkloadPayloadsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadPayloadsPager(listWorkloadPayloadsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`DeleteWorkloadPayload(deleteWorkloadPayloadOptions *DeleteWorkloadPayloadOptions)`, func() {
		deleteWorkloadPayloadPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/payloads/pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(deleteWorkloadPayloadPath))
					Expect(req.Method).To(Equal("DELETE"))

					res.WriteHeader(204)
				}))
			})
			It(`Invoke DeleteWorkloadPayload successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.DeleteWorkloadPayload(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the DeleteWorkloadPayloadOptions model
				deleteWorkloadPayloadOptionsModel := new(brsmigrationv1.DeleteWorkloadPayloadOptions)
				deleteWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadPayloadOptionsModel.PayloadID = core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")
				deleteWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.DeleteWorkloadPayload(deleteWorkloadPayloadOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke DeleteWorkloadPayload with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DeleteWorkloadPayloadOptions model
				deleteWorkloadPayloadOptionsModel := new(brsmigrationv1.DeleteWorkloadPayloadOptions)
				deleteWorkloadPayloadOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadPayloadOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadPayloadOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadPayloadOptionsModel.PayloadID = core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")
				deleteWorkloadPayloadOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.DeleteWorkloadPayload(deleteWorkloadPayloadOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the DeleteWorkloadPayloadOptions model with no property values
				deleteWorkloadPayloadOptionsModelNew := new(brsmigrationv1.DeleteWorkloadPayloadOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.DeleteWorkloadPayload(deleteWorkloadPayloadOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetWorkloadSchedule(getWorkloadScheduleOptions *GetWorkloadScheduleOptions) - Operation response error`, func() {
		getWorkloadSchedulePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadSchedulePath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetWorkloadSchedule with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadScheduleOptions model
				getWorkloadScheduleOptionsModel := new(brsmigrationv1.GetWorkloadScheduleOptions)
				getWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetWorkloadSchedule(getWorkloadScheduleOptions *GetWorkloadScheduleOptions)`, func() {
		getWorkloadSchedulePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadSchedulePath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}`)
				}))
			})
			It(`Invoke GetWorkloadSchedule successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetWorkloadScheduleOptions model
				getWorkloadScheduleOptionsModel := new(brsmigrationv1.GetWorkloadScheduleOptions)
				getWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetWorkloadScheduleWithContext(ctx, getWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetWorkloadScheduleWithContext(ctx, getWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadSchedulePath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"name": "daily-incremental-weekly-full", "description": "Daily incremental with weekly full backup and 30-day retention", "backup_policy": {"regular": {"incremental": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}, "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "full": {"schedule": {"unit": "days", "day_schedule": {"frequency": 1}, "week_schedule": {"day_of_week": ["sunday"]}, "month_schedule": {"day_of_week": ["sunday"], "week_of_month": "first", "day_of_month": 1}, "year_schedule": {"day_of_year": "first"}}}, "retention": {"unit": "days", "duration": 1}}, "log": {"schedule": {"unit": "minutes", "minute_schedule": {"frequency": 1}, "hour_schedule": {"frequency": 1}}}}, "blackout_window": [{"day": "sunday", "start_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}, "end_time": {"hour": 0, "minute": 0, "timezone": "America/New_York"}}], "extended_retention": [{"schedule": {"unit": "runs", "frequency": 1}, "retention": {"unit": "days", "duration": 1}, "run_type": "regular"}], "retry_options": {"retries": 0, "retry_interval_mins": 1}}`)
				}))
			})
			It(`Invoke GetWorkloadSchedule successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetWorkloadSchedule(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetWorkloadScheduleOptions model
				getWorkloadScheduleOptionsModel := new(brsmigrationv1.GetWorkloadScheduleOptions)
				getWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetWorkloadSchedule with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadScheduleOptions model
				getWorkloadScheduleOptionsModel := new(brsmigrationv1.GetWorkloadScheduleOptions)
				getWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetWorkloadScheduleOptions model with no property values
				getWorkloadScheduleOptionsModelNew := new(brsmigrationv1.GetWorkloadScheduleOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetWorkloadSchedule successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadScheduleOptions model
				getWorkloadScheduleOptionsModel := new(brsmigrationv1.GetWorkloadScheduleOptions)
				getWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`SetWorkloadSchedule(setWorkloadScheduleOptions *SetWorkloadScheduleOptions)`, func() {
		setWorkloadSchedulePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(setWorkloadSchedulePath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					res.WriteHeader(202)
				}))
			})
			It(`Invoke SetWorkloadSchedule successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.SetWorkloadSchedule(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the FrequencySchedule model
				frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
				frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

				// Construct an instance of the WeekSchedule model
				weekScheduleModel := new(brsmigrationv1.WeekSchedule)
				weekScheduleModel.DayOfWeek = []string{"sunday"}

				// Construct an instance of the MonthSchedule model
				monthScheduleModel := new(brsmigrationv1.MonthSchedule)
				monthScheduleModel.DayOfWeek = []string{"sunday"}
				monthScheduleModel.WeekOfMonth = core.StringPtr("first")
				monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

				// Construct an instance of the YearSchedule model
				yearScheduleModel := new(brsmigrationv1.YearSchedule)
				yearScheduleModel.DayOfYear = core.StringPtr("first")

				// Construct an instance of the IncrementalSchedule model
				incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
				incrementalScheduleModel.Unit = core.StringPtr("days")
				incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
				incrementalScheduleModel.HourSchedule = frequencyScheduleModel
				incrementalScheduleModel.DaySchedule = frequencyScheduleModel
				incrementalScheduleModel.WeekSchedule = weekScheduleModel
				incrementalScheduleModel.MonthSchedule = monthScheduleModel
				incrementalScheduleModel.YearSchedule = yearScheduleModel

				// Construct an instance of the IncrementalBackupPolicy model
				incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
				incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

				// Construct an instance of the FullSchedule model
				fullScheduleModel := new(brsmigrationv1.FullSchedule)
				fullScheduleModel.Unit = core.StringPtr("weeks")
				fullScheduleModel.DaySchedule = frequencyScheduleModel
				fullScheduleModel.WeekSchedule = weekScheduleModel
				fullScheduleModel.MonthSchedule = monthScheduleModel
				fullScheduleModel.YearSchedule = yearScheduleModel

				// Construct an instance of the FullBackupPolicy model
				fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
				fullBackupPolicyModel.Schedule = fullScheduleModel

				// Construct an instance of the Retention model
				retentionModel := new(brsmigrationv1.Retention)
				retentionModel.Unit = core.StringPtr("days")
				retentionModel.Duration = core.Int64Ptr(int64(30))

				// Construct an instance of the RegularBackupPolicy model
				regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
				regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
				regularBackupPolicyModel.Full = fullBackupPolicyModel
				regularBackupPolicyModel.Retention = retentionModel

				// Construct an instance of the LogSchedule model
				logScheduleModel := new(brsmigrationv1.LogSchedule)
				logScheduleModel.Unit = core.StringPtr("minutes")
				logScheduleModel.MinuteSchedule = frequencyScheduleModel
				logScheduleModel.HourSchedule = frequencyScheduleModel

				// Construct an instance of the LogBackupPolicy model
				logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
				logBackupPolicyModel.Schedule = logScheduleModel

				// Construct an instance of the BackupPolicy model
				backupPolicyModel := new(brsmigrationv1.BackupPolicy)
				backupPolicyModel.Regular = regularBackupPolicyModel
				backupPolicyModel.Log = logBackupPolicyModel

				// Construct an instance of the TimeOfDay model
				timeOfDayModel := new(brsmigrationv1.TimeOfDay)
				timeOfDayModel.Hour = core.Int64Ptr(int64(0))
				timeOfDayModel.Minute = core.Int64Ptr(int64(0))
				timeOfDayModel.Timezone = core.StringPtr("America/New_York")

				// Construct an instance of the BlackoutWindow model
				blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
				blackoutWindowModel.Day = core.StringPtr("sunday")
				blackoutWindowModel.StartTime = timeOfDayModel
				blackoutWindowModel.EndTime = timeOfDayModel

				// Construct an instance of the ExtendedRetentionSchedule model
				extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
				extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
				extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

				// Construct an instance of the ExtendedRetentionPolicy model
				extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
				extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
				extendedRetentionPolicyModel.Retention = retentionModel
				extendedRetentionPolicyModel.RunType = core.StringPtr("regular")

				// Construct an instance of the RetryOptions model
				retryOptionsModel := new(brsmigrationv1.RetryOptions)
				retryOptionsModel.Retries = core.Int64Ptr(int64(0))
				retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))

				// Construct an instance of the SetWorkloadScheduleOptions model
				setWorkloadScheduleOptionsModel := new(brsmigrationv1.SetWorkloadScheduleOptions)
				setWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				setWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				setWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				setWorkloadScheduleOptionsModel.BackupPolicy = backupPolicyModel
				setWorkloadScheduleOptionsModel.BlackoutWindow = []brsmigrationv1.BlackoutWindow{*blackoutWindowModel}
				setWorkloadScheduleOptionsModel.ExtendedRetention = []brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel}
				setWorkloadScheduleOptionsModel.Name = core.StringPtr("daily-incremental-weekly-full")
				setWorkloadScheduleOptionsModel.Description = core.StringPtr("Daily incremental with weekly full backup and 30-day retention")
				setWorkloadScheduleOptionsModel.RetryOptions = retryOptionsModel
				setWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.SetWorkloadSchedule(setWorkloadScheduleOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke SetWorkloadSchedule with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the FrequencySchedule model
				frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
				frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))

				// Construct an instance of the WeekSchedule model
				weekScheduleModel := new(brsmigrationv1.WeekSchedule)
				weekScheduleModel.DayOfWeek = []string{"sunday"}

				// Construct an instance of the MonthSchedule model
				monthScheduleModel := new(brsmigrationv1.MonthSchedule)
				monthScheduleModel.DayOfWeek = []string{"sunday"}
				monthScheduleModel.WeekOfMonth = core.StringPtr("first")
				monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))

				// Construct an instance of the YearSchedule model
				yearScheduleModel := new(brsmigrationv1.YearSchedule)
				yearScheduleModel.DayOfYear = core.StringPtr("first")

				// Construct an instance of the IncrementalSchedule model
				incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
				incrementalScheduleModel.Unit = core.StringPtr("days")
				incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
				incrementalScheduleModel.HourSchedule = frequencyScheduleModel
				incrementalScheduleModel.DaySchedule = frequencyScheduleModel
				incrementalScheduleModel.WeekSchedule = weekScheduleModel
				incrementalScheduleModel.MonthSchedule = monthScheduleModel
				incrementalScheduleModel.YearSchedule = yearScheduleModel

				// Construct an instance of the IncrementalBackupPolicy model
				incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
				incrementalBackupPolicyModel.Schedule = incrementalScheduleModel

				// Construct an instance of the FullSchedule model
				fullScheduleModel := new(brsmigrationv1.FullSchedule)
				fullScheduleModel.Unit = core.StringPtr("weeks")
				fullScheduleModel.DaySchedule = frequencyScheduleModel
				fullScheduleModel.WeekSchedule = weekScheduleModel
				fullScheduleModel.MonthSchedule = monthScheduleModel
				fullScheduleModel.YearSchedule = yearScheduleModel

				// Construct an instance of the FullBackupPolicy model
				fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
				fullBackupPolicyModel.Schedule = fullScheduleModel

				// Construct an instance of the Retention model
				retentionModel := new(brsmigrationv1.Retention)
				retentionModel.Unit = core.StringPtr("days")
				retentionModel.Duration = core.Int64Ptr(int64(30))

				// Construct an instance of the RegularBackupPolicy model
				regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
				regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
				regularBackupPolicyModel.Full = fullBackupPolicyModel
				regularBackupPolicyModel.Retention = retentionModel

				// Construct an instance of the LogSchedule model
				logScheduleModel := new(brsmigrationv1.LogSchedule)
				logScheduleModel.Unit = core.StringPtr("minutes")
				logScheduleModel.MinuteSchedule = frequencyScheduleModel
				logScheduleModel.HourSchedule = frequencyScheduleModel

				// Construct an instance of the LogBackupPolicy model
				logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
				logBackupPolicyModel.Schedule = logScheduleModel

				// Construct an instance of the BackupPolicy model
				backupPolicyModel := new(brsmigrationv1.BackupPolicy)
				backupPolicyModel.Regular = regularBackupPolicyModel
				backupPolicyModel.Log = logBackupPolicyModel

				// Construct an instance of the TimeOfDay model
				timeOfDayModel := new(brsmigrationv1.TimeOfDay)
				timeOfDayModel.Hour = core.Int64Ptr(int64(0))
				timeOfDayModel.Minute = core.Int64Ptr(int64(0))
				timeOfDayModel.Timezone = core.StringPtr("America/New_York")

				// Construct an instance of the BlackoutWindow model
				blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
				blackoutWindowModel.Day = core.StringPtr("sunday")
				blackoutWindowModel.StartTime = timeOfDayModel
				blackoutWindowModel.EndTime = timeOfDayModel

				// Construct an instance of the ExtendedRetentionSchedule model
				extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
				extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
				extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))

				// Construct an instance of the ExtendedRetentionPolicy model
				extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
				extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
				extendedRetentionPolicyModel.Retention = retentionModel
				extendedRetentionPolicyModel.RunType = core.StringPtr("regular")

				// Construct an instance of the RetryOptions model
				retryOptionsModel := new(brsmigrationv1.RetryOptions)
				retryOptionsModel.Retries = core.Int64Ptr(int64(0))
				retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))

				// Construct an instance of the SetWorkloadScheduleOptions model
				setWorkloadScheduleOptionsModel := new(brsmigrationv1.SetWorkloadScheduleOptions)
				setWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				setWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				setWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				setWorkloadScheduleOptionsModel.BackupPolicy = backupPolicyModel
				setWorkloadScheduleOptionsModel.BlackoutWindow = []brsmigrationv1.BlackoutWindow{*blackoutWindowModel}
				setWorkloadScheduleOptionsModel.ExtendedRetention = []brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel}
				setWorkloadScheduleOptionsModel.Name = core.StringPtr("daily-incremental-weekly-full")
				setWorkloadScheduleOptionsModel.Description = core.StringPtr("Daily incremental with weekly full backup and 30-day retention")
				setWorkloadScheduleOptionsModel.RetryOptions = retryOptionsModel
				setWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.SetWorkloadSchedule(setWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the SetWorkloadScheduleOptions model with no property values
				setWorkloadScheduleOptionsModelNew := new(brsmigrationv1.SetWorkloadScheduleOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.SetWorkloadSchedule(setWorkloadScheduleOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`DeleteWorkloadSchedule(deleteWorkloadScheduleOptions *DeleteWorkloadScheduleOptions)`, func() {
		deleteWorkloadSchedulePath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/schedule"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(deleteWorkloadSchedulePath))
					Expect(req.Method).To(Equal("DELETE"))

					res.WriteHeader(204)
				}))
			})
			It(`Invoke DeleteWorkloadSchedule successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.DeleteWorkloadSchedule(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the DeleteWorkloadScheduleOptions model
				deleteWorkloadScheduleOptionsModel := new(brsmigrationv1.DeleteWorkloadScheduleOptions)
				deleteWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.DeleteWorkloadSchedule(deleteWorkloadScheduleOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke DeleteWorkloadSchedule with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DeleteWorkloadScheduleOptions model
				deleteWorkloadScheduleOptionsModel := new(brsmigrationv1.DeleteWorkloadScheduleOptions)
				deleteWorkloadScheduleOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				deleteWorkloadScheduleOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadScheduleOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadScheduleOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.DeleteWorkloadSchedule(deleteWorkloadScheduleOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the DeleteWorkloadScheduleOptions model with no property values
				deleteWorkloadScheduleOptionsModelNew := new(brsmigrationv1.DeleteWorkloadScheduleOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.DeleteWorkloadSchedule(deleteWorkloadScheduleOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkloadRun(createWorkloadRunOptions *CreateWorkloadRunOptions) - Operation response error`, func() {
		createWorkloadRunPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadRunPath))
					Expect(req.Method).To(Equal("POST"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke CreateWorkloadRun with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateWorkloadRunOptions model
				createWorkloadRunOptionsModel := new(brsmigrationv1.CreateWorkloadRunOptions)
				createWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.BackupType = core.StringPtr("full")
				createWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateWorkloadRun(createWorkloadRunOptions *CreateWorkloadRunOptions)`, func() {
		createWorkloadRunPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadRunPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"}`)
				}))
			})
			It(`Invoke CreateWorkloadRun successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the CreateWorkloadRunOptions model
				createWorkloadRunOptionsModel := new(brsmigrationv1.CreateWorkloadRunOptions)
				createWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.BackupType = core.StringPtr("full")
				createWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.CreateWorkloadRunWithContext(ctx, createWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.CreateWorkloadRunWithContext(ctx, createWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createWorkloadRunPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"}`)
				}))
			})
			It(`Invoke CreateWorkloadRun successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.CreateWorkloadRun(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the CreateWorkloadRunOptions model
				createWorkloadRunOptionsModel := new(brsmigrationv1.CreateWorkloadRunOptions)
				createWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.BackupType = core.StringPtr("full")
				createWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke CreateWorkloadRun with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateWorkloadRunOptions model
				createWorkloadRunOptionsModel := new(brsmigrationv1.CreateWorkloadRunOptions)
				createWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.BackupType = core.StringPtr("full")
				createWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the CreateWorkloadRunOptions model with no property values
				createWorkloadRunOptionsModelNew := new(brsmigrationv1.CreateWorkloadRunOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(202)
				}))
			})
			It(`Invoke CreateWorkloadRun successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CreateWorkloadRunOptions model
				createWorkloadRunOptionsModel := new(brsmigrationv1.CreateWorkloadRunOptions)
				createWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.BackupType = core.StringPtr("full")
				createWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.CreateWorkloadRun(createWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadRuns(listWorkloadRunsOptions *ListWorkloadRunsOptions) - Operation response error`, func() {
		listWorkloadRunsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadRunsPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["run_type"]).To(Equal([]string{"scheduled"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListWorkloadRuns with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadRunsOptions model
				listWorkloadRunsOptionsModel := new(brsmigrationv1.ListWorkloadRunsOptions)
				listWorkloadRunsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadRunsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadRunsOptionsModel.Status = []string{"accepted"}
				listWorkloadRunsOptionsModel.RunType = core.StringPtr("scheduled")
				listWorkloadRunsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadRuns(listWorkloadRunsOptions *ListWorkloadRunsOptions)`, func() {
		listWorkloadRunsPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadRunsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["run_type"]).To(Equal([]string{"scheduled"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"runs": [{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadRuns successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListWorkloadRunsOptions model
				listWorkloadRunsOptionsModel := new(brsmigrationv1.ListWorkloadRunsOptions)
				listWorkloadRunsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadRunsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadRunsOptionsModel.Status = []string{"accepted"}
				listWorkloadRunsOptionsModel.RunType = core.StringPtr("scheduled")
				listWorkloadRunsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListWorkloadRunsWithContext(ctx, listWorkloadRunsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListWorkloadRunsWithContext(ctx, listWorkloadRunsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadRunsPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["run_type"]).To(Equal([]string{"scheduled"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"runs": [{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadRuns successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListWorkloadRuns(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListWorkloadRunsOptions model
				listWorkloadRunsOptionsModel := new(brsmigrationv1.ListWorkloadRunsOptions)
				listWorkloadRunsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadRunsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadRunsOptionsModel.Status = []string{"accepted"}
				listWorkloadRunsOptionsModel.RunType = core.StringPtr("scheduled")
				listWorkloadRunsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListWorkloadRuns with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadRunsOptions model
				listWorkloadRunsOptionsModel := new(brsmigrationv1.ListWorkloadRunsOptions)
				listWorkloadRunsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadRunsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadRunsOptionsModel.Status = []string{"accepted"}
				listWorkloadRunsOptionsModel.RunType = core.StringPtr("scheduled")
				listWorkloadRunsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListWorkloadRunsOptions model with no property values
				listWorkloadRunsOptionsModelNew := new(brsmigrationv1.ListWorkloadRunsOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListWorkloadRuns successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadRunsOptions model
				listWorkloadRunsOptionsModel := new(brsmigrationv1.ListWorkloadRunsOptions)
				listWorkloadRunsOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadRunsOptionsModel.Start = core.StringPtr("testString")
				listWorkloadRunsOptionsModel.Status = []string{"accepted"}
				listWorkloadRunsOptionsModel.RunType = core.StringPtr("scheduled")
				listWorkloadRunsOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.WorkloadRunCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.WorkloadRunCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.WorkloadRunCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadRunsPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"total_count":2,"limit":1,"runs":[{"id":"run-e5f6a7b8-c9d0-1234-ef01-234567890123","workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","run_type":"scheduled","backup_type":"full","status":"accepted","started_at":"2019-01-01T12:00:00.000Z","completed_at":"2019-01-01T12:00:00.000Z","duration_seconds":0,"message":"Run completed successfully with 2 payloads transferred.","stats":{"logical_size_bytes":0,"bytes_transferred":0,"bytes_read":0,"total_file_count":0,"transferred_file_count":0},"payload_results":[{"payload_id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","status":"accepted","message":"Source volume unreachable during transfer.","stats":{"logical_size_bytes":0,"bytes_transferred":0,"bytes_read":0,"total_file_count":0,"transferred_file_count":0}}]}]}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"total_count":2,"limit":1,"runs":[{"id":"run-e5f6a7b8-c9d0-1234-ef01-234567890123","workload_id":"wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890","run_type":"scheduled","backup_type":"full","status":"accepted","started_at":"2019-01-01T12:00:00.000Z","completed_at":"2019-01-01T12:00:00.000Z","duration_seconds":0,"message":"Run completed successfully with 2 payloads transferred.","stats":{"logical_size_bytes":0,"bytes_transferred":0,"bytes_read":0,"total_file_count":0,"transferred_file_count":0},"payload_results":[{"payload_id":"pl-c3d4e5f6-a7b8-9012-cdef-012345678901","status":"accepted","message":"Source volume unreachable during transfer.","stats":{"logical_size_bytes":0,"bytes_transferred":0,"bytes_read":0,"total_file_count":0,"transferred_file_count":0}}]}]}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use WorkloadRunsPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadRunsOptionsModel := &brsmigrationv1.ListWorkloadRunsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
					Status: []string{"accepted"},
					RunType: core.StringPtr("scheduled"),
				}

				pager, err := brsMigrationService.NewWorkloadRunsPager(listWorkloadRunsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.WorkloadRun
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use WorkloadRunsPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadRunsOptionsModel := &brsmigrationv1.ListWorkloadRunsOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
					Status: []string{"accepted"},
					RunType: core.StringPtr("scheduled"),
				}

				pager, err := brsMigrationService.NewWorkloadRunsPager(listWorkloadRunsOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetWorkloadRun(getWorkloadRunOptions *GetWorkloadRunOptions) - Operation response error`, func() {
		getWorkloadRunPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs/run-e5f6a7b8-c9d0-1234-ef01-234567890123"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadRunPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetWorkloadRun with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadRunOptions model
				getWorkloadRunOptionsModel := new(brsmigrationv1.GetWorkloadRunOptions)
				getWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetWorkloadRun(getWorkloadRunOptions *GetWorkloadRunOptions)`, func() {
		getWorkloadRunPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs/run-e5f6a7b8-c9d0-1234-ef01-234567890123"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadRunPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}`)
				}))
			})
			It(`Invoke GetWorkloadRun successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetWorkloadRunOptions model
				getWorkloadRunOptionsModel := new(brsmigrationv1.GetWorkloadRunOptions)
				getWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetWorkloadRunWithContext(ctx, getWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetWorkloadRunWithContext(ctx, getWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getWorkloadRunPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "run-e5f6a7b8-c9d0-1234-ef01-234567890123", "workload_id": "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890", "run_type": "scheduled", "backup_type": "full", "status": "accepted", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2019-01-01T12:00:00.000Z", "duration_seconds": 0, "message": "Run completed successfully with 2 payloads transferred.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}, "payload_results": [{"payload_id": "pl-c3d4e5f6-a7b8-9012-cdef-012345678901", "status": "accepted", "message": "Source volume unreachable during transfer.", "stats": {"logical_size_bytes": 0, "bytes_transferred": 0, "bytes_read": 0, "total_file_count": 0, "transferred_file_count": 0}}]}`)
				}))
			})
			It(`Invoke GetWorkloadRun successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetWorkloadRun(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetWorkloadRunOptions model
				getWorkloadRunOptionsModel := new(brsmigrationv1.GetWorkloadRunOptions)
				getWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetWorkloadRun with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadRunOptions model
				getWorkloadRunOptionsModel := new(brsmigrationv1.GetWorkloadRunOptions)
				getWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetWorkloadRunOptions model with no property values
				getWorkloadRunOptionsModelNew := new(brsmigrationv1.GetWorkloadRunOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetWorkloadRun successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetWorkloadRunOptions model
				getWorkloadRunOptionsModel := new(brsmigrationv1.GetWorkloadRunOptions)
				getWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetWorkloadRun(getWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CancelWorkloadRun(cancelWorkloadRunOptions *CancelWorkloadRunOptions)`, func() {
		cancelWorkloadRunPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/runs/run-e5f6a7b8-c9d0-1234-ef01-234567890123/cancel"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(cancelWorkloadRunPath))
					Expect(req.Method).To(Equal("POST"))

					res.WriteHeader(202)
				}))
			})
			It(`Invoke CancelWorkloadRun successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.CancelWorkloadRun(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the CancelWorkloadRunOptions model
				cancelWorkloadRunOptionsModel := new(brsmigrationv1.CancelWorkloadRunOptions)
				cancelWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				cancelWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				cancelWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				cancelWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.CancelWorkloadRun(cancelWorkloadRunOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke CancelWorkloadRun with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CancelWorkloadRunOptions model
				cancelWorkloadRunOptionsModel := new(brsmigrationv1.CancelWorkloadRunOptions)
				cancelWorkloadRunOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				cancelWorkloadRunOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelWorkloadRunOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				cancelWorkloadRunOptionsModel.RunID = core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				cancelWorkloadRunOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.CancelWorkloadRun(cancelWorkloadRunOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the CancelWorkloadRunOptions model with no property values
				cancelWorkloadRunOptionsModelNew := new(brsmigrationv1.CancelWorkloadRunOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.CancelWorkloadRun(cancelWorkloadRunOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadHistory(listWorkloadHistoryOptions *ListWorkloadHistoryOptions) - Operation response error`, func() {
		listWorkloadHistoryPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/history"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadHistoryPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListWorkloadHistory with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadHistoryOptions model
				listWorkloadHistoryOptionsModel := new(brsmigrationv1.ListWorkloadHistoryOptions)
				listWorkloadHistoryOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadHistoryOptionsModel.Start = core.StringPtr("testString")
				listWorkloadHistoryOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListWorkloadHistory(listWorkloadHistoryOptions *ListWorkloadHistoryOptions)`, func() {
		listWorkloadHistoryPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/workloads/wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890/history"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadHistoryPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"history": [{"id": "hist-f6a7b8c9-d0e1-2345-f012-345678901234", "state": "canceled", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2024-06-15T14:32:00.000Z", "message": "Workload completed successfully."}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadHistory successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListWorkloadHistoryOptions model
				listWorkloadHistoryOptionsModel := new(brsmigrationv1.ListWorkloadHistoryOptions)
				listWorkloadHistoryOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadHistoryOptionsModel.Start = core.StringPtr("testString")
				listWorkloadHistoryOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListWorkloadHistoryWithContext(ctx, listWorkloadHistoryOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListWorkloadHistoryWithContext(ctx, listWorkloadHistoryOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadHistoryPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"history": [{"id": "hist-f6a7b8c9-d0e1-2345-f012-345678901234", "state": "canceled", "started_at": "2019-01-01T12:00:00.000Z", "completed_at": "2024-06-15T14:32:00.000Z", "message": "Workload completed successfully."}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListWorkloadHistory successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListWorkloadHistory(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListWorkloadHistoryOptions model
				listWorkloadHistoryOptionsModel := new(brsmigrationv1.ListWorkloadHistoryOptions)
				listWorkloadHistoryOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadHistoryOptionsModel.Start = core.StringPtr("testString")
				listWorkloadHistoryOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListWorkloadHistory with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadHistoryOptions model
				listWorkloadHistoryOptionsModel := new(brsmigrationv1.ListWorkloadHistoryOptions)
				listWorkloadHistoryOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadHistoryOptionsModel.Start = core.StringPtr("testString")
				listWorkloadHistoryOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListWorkloadHistoryOptions model with no property values
				listWorkloadHistoryOptionsModelNew := new(brsmigrationv1.ListWorkloadHistoryOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListWorkloadHistory successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListWorkloadHistoryOptions model
				listWorkloadHistoryOptionsModel := new(brsmigrationv1.ListWorkloadHistoryOptions)
				listWorkloadHistoryOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.WorkloadID = core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.Limit = core.Int64Ptr(int64(10))
				listWorkloadHistoryOptionsModel.Start = core.StringPtr("testString")
				listWorkloadHistoryOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.WorkloadHistoryListResponse)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.WorkloadHistoryListResponse)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.WorkloadHistoryListResponse)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listWorkloadHistoryPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"total_count":2,"limit":1,"history":[{"id":"hist-f6a7b8c9-d0e1-2345-f012-345678901234","state":"canceled","started_at":"2019-01-01T12:00:00.000Z","completed_at":"2024-06-15T14:32:00.000Z","message":"Workload completed successfully."}]}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"total_count":2,"limit":1,"history":[{"id":"hist-f6a7b8c9-d0e1-2345-f012-345678901234","state":"canceled","started_at":"2019-01-01T12:00:00.000Z","completed_at":"2024-06-15T14:32:00.000Z","message":"Workload completed successfully."}]}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use WorkloadHistoryPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadHistoryOptionsModel := &brsmigrationv1.ListWorkloadHistoryOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadHistoryPager(listWorkloadHistoryOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.WorkloadHistoryEntry
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use WorkloadHistoryPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listWorkloadHistoryOptionsModel := &brsmigrationv1.ListWorkloadHistoryOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
					Limit: core.Int64Ptr(int64(10)),
				}

				pager, err := brsMigrationService.NewWorkloadHistoryPager(listWorkloadHistoryOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`CreateDiscover(createDiscoverOptions *CreateDiscoverOptions) - Operation response error`, func() {
		createDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createDiscoverPath))
					Expect(req.Method).To(Equal("POST"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke CreateDiscover with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				discoverJobPrototypeStorageModel.Types = []string{"block"}

				// Construct an instance of the CreateDiscoverOptions model
				createDiscoverOptionsModel := new(brsmigrationv1.CreateDiscoverOptions)
				createDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.Env = core.StringPtr("classic")
				createDiscoverOptionsModel.Location = core.StringPtr("us-south-1")
				createDiscoverOptionsModel.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.CredentialsCrn = core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.Compute = discoverJobPrototypeComputeModel
				createDiscoverOptionsModel.Storage = discoverJobPrototypeStorageModel
				createDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CreateDiscover(createDiscoverOptions *CreateDiscoverOptions)`, func() {
		createDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createDiscoverPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789"}`)
				}))
			})
			It(`Invoke CreateDiscover successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				discoverJobPrototypeStorageModel.Types = []string{"block"}

				// Construct an instance of the CreateDiscoverOptions model
				createDiscoverOptionsModel := new(brsmigrationv1.CreateDiscoverOptions)
				createDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.Env = core.StringPtr("classic")
				createDiscoverOptionsModel.Location = core.StringPtr("us-south-1")
				createDiscoverOptionsModel.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.CredentialsCrn = core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.Compute = discoverJobPrototypeComputeModel
				createDiscoverOptionsModel.Storage = discoverJobPrototypeStorageModel
				createDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.CreateDiscoverWithContext(ctx, createDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.CreateDiscoverWithContext(ctx, createDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(createDiscoverPath))
					Expect(req.Method).To(Equal("POST"))

					// For gzip-disabled operation, verify Content-Encoding is not set.
					Expect(req.Header.Get("Content-Encoding")).To(BeEmpty())

					// If there is a body, then make sure we can read it
					bodyBuf := new(bytes.Buffer)
					if req.Header.Get("Content-Encoding") == "gzip" {
						body, err := core.NewGzipDecompressionReader(req.Body)
						Expect(err).To(BeNil())
						_, err = bodyBuf.ReadFrom(body)
						Expect(err).To(BeNil())
					} else {
						_, err := bodyBuf.ReadFrom(req.Body)
						Expect(err).To(BeNil())
					}
					fmt.Fprintf(GinkgoWriter, "  Request body: %s", bodyBuf.String())

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(202)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789"}`)
				}))
			})
			It(`Invoke CreateDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.CreateDiscover(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				discoverJobPrototypeStorageModel.Types = []string{"block"}

				// Construct an instance of the CreateDiscoverOptions model
				createDiscoverOptionsModel := new(brsmigrationv1.CreateDiscoverOptions)
				createDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.Env = core.StringPtr("classic")
				createDiscoverOptionsModel.Location = core.StringPtr("us-south-1")
				createDiscoverOptionsModel.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.CredentialsCrn = core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.Compute = discoverJobPrototypeComputeModel
				createDiscoverOptionsModel.Storage = discoverJobPrototypeStorageModel
				createDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke CreateDiscover with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				discoverJobPrototypeStorageModel.Types = []string{"block"}

				// Construct an instance of the CreateDiscoverOptions model
				createDiscoverOptionsModel := new(brsmigrationv1.CreateDiscoverOptions)
				createDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.Env = core.StringPtr("classic")
				createDiscoverOptionsModel.Location = core.StringPtr("us-south-1")
				createDiscoverOptionsModel.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.CredentialsCrn = core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.Compute = discoverJobPrototypeComputeModel
				createDiscoverOptionsModel.Storage = discoverJobPrototypeStorageModel
				createDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the CreateDiscoverOptions model with no property values
				createDiscoverOptionsModelNew := new(brsmigrationv1.CreateDiscoverOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.CreateDiscover(createDiscoverOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(202)
				}))
			})
			It(`Invoke CreateDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				discoverJobPrototypeStorageModel.Types = []string{"block"}

				// Construct an instance of the CreateDiscoverOptions model
				createDiscoverOptionsModel := new(brsmigrationv1.CreateDiscoverOptions)
				createDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.Env = core.StringPtr("classic")
				createDiscoverOptionsModel.Location = core.StringPtr("us-south-1")
				createDiscoverOptionsModel.VpcID = core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.CredentialsCrn = core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.Compute = discoverJobPrototypeComputeModel
				createDiscoverOptionsModel.Storage = discoverJobPrototypeStorageModel
				createDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.CreateDiscover(createDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListDiscover(listDiscoverOptions *ListDiscoverOptions) - Operation response error`, func() {
		listDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listDiscoverPath))
					Expect(req.Method).To(Equal("GET"))
					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"pending"}))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke ListDiscover with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListDiscoverOptions model
				listDiscoverOptionsModel := new(brsmigrationv1.ListDiscoverOptions)
				listDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.Limit = core.Int64Ptr(int64(10))
				listDiscoverOptionsModel.Start = core.StringPtr("testString")
				listDiscoverOptionsModel.Env = core.StringPtr("classic")
				listDiscoverOptionsModel.State = core.StringPtr("pending")
				listDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`ListDiscover(listDiscoverOptions *ListDiscoverOptions)`, func() {
		listDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listDiscoverPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"pending"}))
					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"discover": [{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListDiscover successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the ListDiscoverOptions model
				listDiscoverOptionsModel := new(brsmigrationv1.ListDiscoverOptions)
				listDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.Limit = core.Int64Ptr(int64(10))
				listDiscoverOptionsModel.Start = core.StringPtr("testString")
				listDiscoverOptionsModel.Env = core.StringPtr("classic")
				listDiscoverOptionsModel.State = core.StringPtr("pending")
				listDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.ListDiscoverWithContext(ctx, listDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.ListDiscoverWithContext(ctx, listDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listDiscoverPath))
					Expect(req.Method).To(Equal("GET"))

					Expect(req.URL.Query()["limit"]).To(Equal([]string{fmt.Sprint(int64(10))}))
					Expect(req.URL.Query()["start"]).To(Equal([]string{"testString"}))
					Expect(req.URL.Query()["env"]).To(Equal([]string{"classic"}))
					Expect(req.URL.Query()["state"]).To(Equal([]string{"pending"}))
					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"discover": [{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}], "limit": 1, "first": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}, "next": {"href": "https://api.example.ibm.com/v1/migrations/a1b2c3d4-e5f6-7890-abcd-ef1234567890/hosts?limit=50&start=eyJlIjoiaG9zdC1hMWIyYzNkNCJ9"}}`)
				}))
			})
			It(`Invoke ListDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.ListDiscover(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the ListDiscoverOptions model
				listDiscoverOptionsModel := new(brsmigrationv1.ListDiscoverOptions)
				listDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.Limit = core.Int64Ptr(int64(10))
				listDiscoverOptionsModel.Start = core.StringPtr("testString")
				listDiscoverOptionsModel.Env = core.StringPtr("classic")
				listDiscoverOptionsModel.State = core.StringPtr("pending")
				listDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke ListDiscover with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListDiscoverOptions model
				listDiscoverOptionsModel := new(brsmigrationv1.ListDiscoverOptions)
				listDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.Limit = core.Int64Ptr(int64(10))
				listDiscoverOptionsModel.Start = core.StringPtr("testString")
				listDiscoverOptionsModel.Env = core.StringPtr("classic")
				listDiscoverOptionsModel.State = core.StringPtr("pending")
				listDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the ListDiscoverOptions model with no property values
				listDiscoverOptionsModelNew := new(brsmigrationv1.ListDiscoverOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.ListDiscover(listDiscoverOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke ListDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the ListDiscoverOptions model
				listDiscoverOptionsModel := new(brsmigrationv1.ListDiscoverOptions)
				listDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.Limit = core.Int64Ptr(int64(10))
				listDiscoverOptionsModel.Start = core.StringPtr("testString")
				listDiscoverOptionsModel.Env = core.StringPtr("classic")
				listDiscoverOptionsModel.State = core.StringPtr("pending")
				listDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.ListDiscover(listDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Test pagination helper method on response`, func() {
			It(`Invoke GetNextStart successfully`, func() {
				responseObject := new(brsmigrationv1.DiscoverJobCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com?start=abc-123")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(Equal(core.StringPtr("abc-123")))
			})
			It(`Invoke GetNextStart without a "Next" property in the response`, func() {
				responseObject := new(brsmigrationv1.DiscoverJobCollection)

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
			It(`Invoke GetNextStart without any query params in the "Next" URL`, func() {
				responseObject := new(brsmigrationv1.DiscoverJobCollection)
				nextObject := new(brsmigrationv1.PageLink)
				nextObject.Href = core.StringPtr("ibm.com")
				responseObject.Next = nextObject

				value, err := responseObject.GetNextStart()
				Expect(err).To(BeNil())
				Expect(value).To(BeNil())
			})
		})
		Context(`Using mock server endpoint - paginated response`, func() {
			BeforeEach(func() {
				requestNumber := 0
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(listDiscoverPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					requestNumber++
					switch requestNumber {
					case 1:
						fmt.Fprintf(res, "%s", `{"next":{"href":"https://myhost.com/somePath?start=1"},"discover":[{"id":"job-12345678-abcd-ef01-2345-678901234567","env":"classic","state":"pending","location":"us-south-1","vpc_id":"r134-abcdef01-2345-6789-abcd-ef0123456789","start_time":"2019-01-01T12:00:00.000Z","end_time":"2019-01-01T12:00:00.000Z","message":"Discovery completed: 12 hosts and 34 volumes found.","summary":{"total":0,"compute":{"virtual_server":0,"bare_metal":0},"storage":{"block":0,"file":0,"san":0,"local":0}}}],"total_count":2,"limit":1}`)
					case 2:
						fmt.Fprintf(res, "%s", `{"discover":[{"id":"job-12345678-abcd-ef01-2345-678901234567","env":"classic","state":"pending","location":"us-south-1","vpc_id":"r134-abcdef01-2345-6789-abcd-ef0123456789","start_time":"2019-01-01T12:00:00.000Z","end_time":"2019-01-01T12:00:00.000Z","message":"Discovery completed: 12 hosts and 34 volumes found.","summary":{"total":0,"compute":{"virtual_server":0,"bare_metal":0},"storage":{"block":0,"file":0,"san":0,"local":0}}}],"total_count":2,"limit":1}`)
					default:
						res.WriteHeader(400)
					}
				}))
			})
			It(`Use DiscoverPager.GetNext successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listDiscoverOptionsModel := &brsmigrationv1.ListDiscoverOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					State: core.StringPtr("pending"),
				}

				pager, err := brsMigrationService.NewDiscoverPager(listDiscoverOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				var allResults []brsmigrationv1.DiscoverJob
				for pager.HasNext() {
					nextPage, err := pager.GetNext()
					Expect(err).To(BeNil())
					Expect(nextPage).ToNot(BeNil())
					allResults = append(allResults, nextPage...)
				}
				Expect(len(allResults)).To(Equal(2))
			})
			It(`Use DiscoverPager.GetAll successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				listDiscoverOptionsModel := &brsmigrationv1.ListDiscoverOptions{
					BrsInstance: core.StringPtr("00000000-0000-4000-8000-000000000001"),
					MigrationID: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
					Limit: core.Int64Ptr(int64(10)),
					Env: core.StringPtr("classic"),
					State: core.StringPtr("pending"),
				}

				pager, err := brsMigrationService.NewDiscoverPager(listDiscoverOptionsModel)
				Expect(err).To(BeNil())
				Expect(pager).ToNot(BeNil())

				allResults, err := pager.GetAll()
				Expect(err).To(BeNil())
				Expect(allResults).ToNot(BeNil())
				Expect(len(allResults)).To(Equal(2))
			})
		})
	})
	Describe(`GetDiscover(getDiscoverOptions *GetDiscoverOptions) - Operation response error`, func() {
		getDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover/job-12345678-abcd-ef01-2345-678901234567"
		Context(`Using mock server endpoint with invalid JSON response`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getDiscoverPath))
					Expect(req.Method).To(Equal("GET"))
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprint(res, `} this is not valid json {`)
				}))
			})
			It(`Invoke GetDiscover with error: Operation response processing error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetDiscoverOptions model
				getDiscoverOptionsModel := new(brsmigrationv1.GetDiscoverOptions)
				getDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Expect response parsing to fail since we are receiving a text/plain response
				result, response, operationErr := brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())

				// Enable retries and test again
				brsMigrationService.EnableRetries(0, 0)
				result, response, operationErr = brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`GetDiscover(getDiscoverOptions *GetDiscoverOptions)`, func() {
		getDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover/job-12345678-abcd-ef01-2345-678901234567"
		Context(`Using mock server endpoint with timeout`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getDiscoverPath))
					Expect(req.Method).To(Equal("GET"))

					// Sleep a short time to support a timeout test
					time.Sleep(100 * time.Millisecond)

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}`)
				}))
			})
			It(`Invoke GetDiscover successfully with retries`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())
				brsMigrationService.EnableRetries(0, 0)

				// Construct an instance of the GetDiscoverOptions model
				getDiscoverOptionsModel := new(brsmigrationv1.GetDiscoverOptions)
				getDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with a Context to test a timeout error
				ctx, cancelFunc := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc()
				_, _, operationErr := brsMigrationService.GetDiscoverWithContext(ctx, getDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))

				// Disable retries and test again
				brsMigrationService.DisableRetries()
				result, response, operationErr := brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

				// Re-test the timeout error with retries disabled
				ctx, cancelFunc2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
				defer cancelFunc2()
				_, _, operationErr = brsMigrationService.GetDiscoverWithContext(ctx, getDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring("deadline exceeded"))
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(getDiscoverPath))
					Expect(req.Method).To(Equal("GET"))

					// Set mock response
					res.Header().Set("Content-type", "application/json")
					res.WriteHeader(200)
					fmt.Fprintf(res, "%s", `{"id": "job-12345678-abcd-ef01-2345-678901234567", "env": "classic", "state": "pending", "location": "us-south-1", "vpc_id": "r134-abcdef01-2345-6789-abcd-ef0123456789", "start_time": "2019-01-01T12:00:00.000Z", "end_time": "2019-01-01T12:00:00.000Z", "message": "Discovery completed: 12 hosts and 34 volumes found.", "summary": {"total": 0, "compute": {"virtual_server": 0, "bare_metal": 0}, "storage": {"block": 0, "file": 0, "san": 0, "local": 0}}}`)
				}))
			})
			It(`Invoke GetDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				result, response, operationErr := brsMigrationService.GetDiscover(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())

				// Construct an instance of the GetDiscoverOptions model
				getDiscoverOptionsModel := new(brsmigrationv1.GetDiscoverOptions)
				getDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				result, response, operationErr = brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
				Expect(result).ToNot(BeNil())

			})
			It(`Invoke GetDiscover with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetDiscoverOptions model
				getDiscoverOptionsModel := new(brsmigrationv1.GetDiscoverOptions)
				getDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				result, response, operationErr := brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
				// Construct a second instance of the GetDiscoverOptions model with no property values
				getDiscoverOptionsModelNew := new(brsmigrationv1.GetDiscoverOptions)
				// Invoke operation with invalid model (negative test)
				result, response, operationErr = brsMigrationService.GetDiscover(getDiscoverOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
		Context(`Using mock server endpoint with missing response body`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Set success status code with no respoonse body
					res.WriteHeader(200)
				}))
			})
			It(`Invoke GetDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the GetDiscoverOptions model
				getDiscoverOptionsModel := new(brsmigrationv1.GetDiscoverOptions)
				getDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation
				result, response, operationErr := brsMigrationService.GetDiscover(getDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())

				// Verify a nil result
				Expect(result).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`CancelDiscover(cancelDiscoverOptions *CancelDiscoverOptions)`, func() {
		cancelDiscoverPath := "/00000000-0000-4000-8000-000000000001/migrations/a1b2c3d4-e5f6-7890-abcd-ef12345678ab/discover/job-12345678-abcd-ef01-2345-678901234567/cancel"
		Context(`Using mock server endpoint`, func() {
			BeforeEach(func() {
				testServer = httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
					defer GinkgoRecover()

					// Verify the contents of the request
					Expect(req.URL.EscapedPath()).To(Equal(cancelDiscoverPath))
					Expect(req.Method).To(Equal("POST"))

					res.WriteHeader(202)
				}))
			})
			It(`Invoke CancelDiscover successfully`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Invoke operation with nil options model (negative test)
				response, operationErr := brsMigrationService.CancelDiscover(nil)
				Expect(operationErr).NotTo(BeNil())
				Expect(response).To(BeNil())

				// Construct an instance of the CancelDiscoverOptions model
				cancelDiscoverOptionsModel := new(brsmigrationv1.CancelDiscoverOptions)
				cancelDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				cancelDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				cancelDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}

				// Invoke operation with valid options model (positive test)
				response, operationErr = brsMigrationService.CancelDiscover(cancelDiscoverOptionsModel)
				Expect(operationErr).To(BeNil())
				Expect(response).ToNot(BeNil())
			})
			It(`Invoke CancelDiscover with error: Operation validation and request error`, func() {
				brsMigrationService, serviceErr := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
					URL:           testServer.URL,
					Authenticator: &core.NoAuthAuthenticator{},
				})
				Expect(serviceErr).To(BeNil())
				Expect(brsMigrationService).ToNot(BeNil())

				// Construct an instance of the CancelDiscoverOptions model
				cancelDiscoverOptionsModel := new(brsmigrationv1.CancelDiscoverOptions)
				cancelDiscoverOptionsModel.BrsInstance = core.StringPtr("00000000-0000-4000-8000-000000000001")
				cancelDiscoverOptionsModel.MigrationID = core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelDiscoverOptionsModel.JobID = core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")
				cancelDiscoverOptionsModel.Headers = map[string]string{"x-custom-header": "x-custom-value"}
				// Invoke operation with empty URL (negative test)
				err := brsMigrationService.SetServiceURL("")
				Expect(err).To(BeNil())
				response, operationErr := brsMigrationService.CancelDiscover(cancelDiscoverOptionsModel)
				Expect(operationErr).ToNot(BeNil())
				Expect(operationErr.Error()).To(ContainSubstring(core.ERRORMSG_SERVICE_URL_MISSING))
				Expect(response).To(BeNil())
				// Construct a second instance of the CancelDiscoverOptions model with no property values
				cancelDiscoverOptionsModelNew := new(brsmigrationv1.CancelDiscoverOptions)
				// Invoke operation with invalid model (negative test)
				response, operationErr = brsMigrationService.CancelDiscover(cancelDiscoverOptionsModelNew)
				Expect(operationErr).ToNot(BeNil())
				Expect(response).To(BeNil())
			})
			AfterEach(func() {
				testServer.Close()
			})
		})
	})
	Describe(`Model constructor tests`, func() {
		Context(`Using a service client instance`, func() {
			brsMigrationService, _ := brsmigrationv1.NewBrsMigrationV1(&brsmigrationv1.BrsMigrationV1Options{
				URL:           "http://brsmigrationv1modelgenerator.com",
				Authenticator: &core.NoAuthAuthenticator{},
			})
			It(`Invoke NewBackupPolicy successfully`, func() {
				var regular *brsmigrationv1.RegularBackupPolicy = nil
				_, err := brsMigrationService.NewBackupPolicy(regular)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewBlackoutWindow successfully`, func() {
				day := "sunday"
				var startTime *brsmigrationv1.TimeOfDay = nil
				var endTime *brsmigrationv1.TimeOfDay = nil
				_, err := brsMigrationService.NewBlackoutWindow(day, startTime, endTime)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewCancelDiscoverOptions successfully`, func() {
				// Construct an instance of the CancelDiscoverOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				jobID := "job-12345678-abcd-ef01-2345-678901234567"
				cancelDiscoverOptionsModel := brsMigrationService.NewCancelDiscoverOptions(brsInstance, migrationID, jobID)
				cancelDiscoverOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				cancelDiscoverOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelDiscoverOptionsModel.SetJobID("job-12345678-abcd-ef01-2345-678901234567")
				cancelDiscoverOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(cancelDiscoverOptionsModel).ToNot(BeNil())
				Expect(cancelDiscoverOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(cancelDiscoverOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(cancelDiscoverOptionsModel.JobID).To(Equal(core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")))
				Expect(cancelDiscoverOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCancelWorkloadRunOptions successfully`, func() {
				// Construct an instance of the CancelWorkloadRunOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				runID := "run-e5f6a7b8-c9d0-1234-ef01-234567890123"
				cancelWorkloadRunOptionsModel := brsMigrationService.NewCancelWorkloadRunOptions(brsInstance, migrationID, workloadID, runID)
				cancelWorkloadRunOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				cancelWorkloadRunOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				cancelWorkloadRunOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				cancelWorkloadRunOptionsModel.SetRunID("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				cancelWorkloadRunOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(cancelWorkloadRunOptionsModel).ToNot(BeNil())
				Expect(cancelWorkloadRunOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(cancelWorkloadRunOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(cancelWorkloadRunOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(cancelWorkloadRunOptionsModel.RunID).To(Equal(core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")))
				Expect(cancelWorkloadRunOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCompleteWorkloadOptions successfully`, func() {
				// Construct an instance of the CompleteWorkloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				completeWorkloadOptionsModel := brsMigrationService.NewCompleteWorkloadOptions(brsInstance, migrationID, workloadID)
				completeWorkloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				completeWorkloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				completeWorkloadOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				completeWorkloadOptionsModel.SetDeleteSourceResources(false)
				completeWorkloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(completeWorkloadOptionsModel).ToNot(BeNil())
				Expect(completeWorkloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(completeWorkloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(completeWorkloadOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(completeWorkloadOptionsModel.DeleteSourceResources).To(Equal(core.BoolPtr(false)))
				Expect(completeWorkloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCreateDiscoverOptions successfully`, func() {
				// Construct an instance of the DiscoverJobPrototypeCompute model
				discoverJobPrototypeComputeModel := new(brsmigrationv1.DiscoverJobPrototypeCompute)
				Expect(discoverJobPrototypeComputeModel).ToNot(BeNil())
				discoverJobPrototypeComputeModel.Types = []string{"virtual_server"}
				Expect(discoverJobPrototypeComputeModel.Types).To(Equal([]string{"virtual_server"}))

				// Construct an instance of the DiscoverJobPrototypeStorage model
				discoverJobPrototypeStorageModel := new(brsmigrationv1.DiscoverJobPrototypeStorage)
				Expect(discoverJobPrototypeStorageModel).ToNot(BeNil())
				discoverJobPrototypeStorageModel.Types = []string{"block"}
				Expect(discoverJobPrototypeStorageModel.Types).To(Equal([]string{"block"}))

				// Construct an instance of the CreateDiscoverOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				createDiscoverOptionsEnv := "classic"
				createDiscoverOptionsLocation := "us-south-1"
				createDiscoverOptionsModel := brsMigrationService.NewCreateDiscoverOptions(brsInstance, migrationID, createDiscoverOptionsEnv, createDiscoverOptionsLocation)
				createDiscoverOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				createDiscoverOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createDiscoverOptionsModel.SetEnv("classic")
				createDiscoverOptionsModel.SetLocation("us-south-1")
				createDiscoverOptionsModel.SetVpcID("r134-abcdef01-2345-6789-abcd-ef0123456789")
				createDiscoverOptionsModel.SetCredentialsCrn("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")
				createDiscoverOptionsModel.SetCompute(discoverJobPrototypeComputeModel)
				createDiscoverOptionsModel.SetStorage(discoverJobPrototypeStorageModel)
				createDiscoverOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(createDiscoverOptionsModel).ToNot(BeNil())
				Expect(createDiscoverOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(createDiscoverOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(createDiscoverOptionsModel.Env).To(Equal(core.StringPtr("classic")))
				Expect(createDiscoverOptionsModel.Location).To(Equal(core.StringPtr("us-south-1")))
				Expect(createDiscoverOptionsModel.VpcID).To(Equal(core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789")))
				Expect(createDiscoverOptionsModel.CredentialsCrn).To(Equal(core.StringPtr("crn:v1:bluemix:public:iam-identity::a/0123456789abcdef0123456789abcdef::profile:Profile-12345678-abcd-ef01-2345-678901234567")))
				Expect(createDiscoverOptionsModel.Compute).To(Equal(discoverJobPrototypeComputeModel))
				Expect(createDiscoverOptionsModel.Storage).To(Equal(discoverJobPrototypeStorageModel))
				Expect(createDiscoverOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCreateMigrationOptions successfully`, func() {
				// Construct an instance of the CreateMigrationOptions model
				createMigrationOptionsName := "prod-classic-to-vpc"
				createMigrationOptionsBrsCrn := "crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::"
				createMigrationOptionsModel := brsMigrationService.NewCreateMigrationOptions(createMigrationOptionsName, createMigrationOptionsBrsCrn)
				createMigrationOptionsModel.SetName("prod-classic-to-vpc")
				createMigrationOptionsModel.SetBrsCrn("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")
				createMigrationOptionsModel.SetDescription("Migrate production Classic workloads to VPC")
				createMigrationOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(createMigrationOptionsModel).ToNot(BeNil())
				Expect(createMigrationOptionsModel.Name).To(Equal(core.StringPtr("prod-classic-to-vpc")))
				Expect(createMigrationOptionsModel.BrsCrn).To(Equal(core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::")))
				Expect(createMigrationOptionsModel.Description).To(Equal(core.StringPtr("Migrate production Classic workloads to VPC")))
				Expect(createMigrationOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCreateWorkloadOptions successfully`, func() {
				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				Expect(dataPayloadModel).ToNot(BeNil())
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")
				Expect(dataPayloadModel.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
				Expect(dataPayloadModel.Type).To(Equal(core.StringPtr("ext4")))
				Expect(dataPayloadModel.Path).To(Equal(core.StringPtr("/mnt/data")))

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				Expect(dataSpecModel).ToNot(BeNil())
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel
				Expect(dataSpecModel.DataFormat).To(Equal(core.StringPtr("file_system")))
				Expect(dataSpecModel.Source).To(Equal(dataPayloadModel))
				Expect(dataSpecModel.Destination).To(Equal(dataPayloadModel))

				// Construct an instance of the WorkloadPayloadMappingInput model
				workloadPayloadMappingInputModel := new(brsmigrationv1.WorkloadPayloadMappingInput)
				Expect(workloadPayloadMappingInputModel).ToNot(BeNil())
				workloadPayloadMappingInputModel.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				workloadPayloadMappingInputModel.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				workloadPayloadMappingInputModel.DataSpecs = []brsmigrationv1.DataSpec{*dataSpecModel}
				Expect(workloadPayloadMappingInputModel.SourceHostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(workloadPayloadMappingInputModel.DestinationHostID).To(Equal(core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")))
				Expect(workloadPayloadMappingInputModel.DataSpecs).To(Equal([]brsmigrationv1.DataSpec{*dataSpecModel}))

				// Construct an instance of the CreateWorkloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				createWorkloadOptionsPayloads := []brsmigrationv1.WorkloadPayloadMappingInput{}
				createWorkloadOptionsModel := brsMigrationService.NewCreateWorkloadOptions(brsInstance, migrationID, createWorkloadOptionsPayloads)
				createWorkloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				createWorkloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadOptionsModel.SetPayloads([]brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel})
				createWorkloadOptionsModel.SetName("prod-to-vpc-migration")
				createWorkloadOptionsModel.SetWorkloadType("classic_to_vpc")
				createWorkloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(createWorkloadOptionsModel).ToNot(BeNil())
				Expect(createWorkloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(createWorkloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(createWorkloadOptionsModel.Payloads).To(Equal([]brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel}))
				Expect(createWorkloadOptionsModel.Name).To(Equal(core.StringPtr("prod-to-vpc-migration")))
				Expect(createWorkloadOptionsModel.WorkloadType).To(Equal(core.StringPtr("classic_to_vpc")))
				Expect(createWorkloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCreateWorkloadPayloadOptions successfully`, func() {
				// Construct an instance of the DataPayload model
				dataPayloadModel := new(brsmigrationv1.DataPayload)
				Expect(dataPayloadModel).ToNot(BeNil())
				dataPayloadModel.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				dataPayloadModel.Type = core.StringPtr("ext4")
				dataPayloadModel.Path = core.StringPtr("/mnt/data")
				Expect(dataPayloadModel.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
				Expect(dataPayloadModel.Type).To(Equal(core.StringPtr("ext4")))
				Expect(dataPayloadModel.Path).To(Equal(core.StringPtr("/mnt/data")))

				// Construct an instance of the DataSpec model
				dataSpecModel := new(brsmigrationv1.DataSpec)
				Expect(dataSpecModel).ToNot(BeNil())
				dataSpecModel.DataFormat = core.StringPtr("file_system")
				dataSpecModel.Source = dataPayloadModel
				dataSpecModel.Destination = dataPayloadModel
				Expect(dataSpecModel.DataFormat).To(Equal(core.StringPtr("file_system")))
				Expect(dataSpecModel.Source).To(Equal(dataPayloadModel))
				Expect(dataSpecModel.Destination).To(Equal(dataPayloadModel))

				// Construct an instance of the CreateWorkloadPayloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				createWorkloadPayloadOptionsSourceHostID := "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				createWorkloadPayloadOptionsDestinationHostID := "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
				createWorkloadPayloadOptionsDataSpecs := []brsmigrationv1.DataSpec{}
				createWorkloadPayloadOptionsModel := brsMigrationService.NewCreateWorkloadPayloadOptions(brsInstance, migrationID, workloadID, createWorkloadPayloadOptionsSourceHostID, createWorkloadPayloadOptionsDestinationHostID, createWorkloadPayloadOptionsDataSpecs)
				createWorkloadPayloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				createWorkloadPayloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadPayloadOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SetSourceHostID("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadPayloadOptionsModel.SetDestinationHostID("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
				createWorkloadPayloadOptionsModel.SetDataSpecs([]brsmigrationv1.DataSpec{*dataSpecModel})
				createWorkloadPayloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(createWorkloadPayloadOptionsModel).ToNot(BeNil())
				Expect(createWorkloadPayloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(createWorkloadPayloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(createWorkloadPayloadOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(createWorkloadPayloadOptionsModel.SourceHostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(createWorkloadPayloadOptionsModel.DestinationHostID).To(Equal(core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")))
				Expect(createWorkloadPayloadOptionsModel.DataSpecs).To(Equal([]brsmigrationv1.DataSpec{*dataSpecModel}))
				Expect(createWorkloadPayloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewCreateWorkloadRunOptions successfully`, func() {
				// Construct an instance of the CreateWorkloadRunOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				createWorkloadRunOptionsBackupType := "full"
				createWorkloadRunOptionsModel := brsMigrationService.NewCreateWorkloadRunOptions(brsInstance, migrationID, workloadID, createWorkloadRunOptionsBackupType)
				createWorkloadRunOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				createWorkloadRunOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				createWorkloadRunOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				createWorkloadRunOptionsModel.SetBackupType("full")
				createWorkloadRunOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(createWorkloadRunOptionsModel).ToNot(BeNil())
				Expect(createWorkloadRunOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(createWorkloadRunOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(createWorkloadRunOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(createWorkloadRunOptionsModel.BackupType).To(Equal(core.StringPtr("full")))
				Expect(createWorkloadRunOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewDataSpec successfully`, func() {
				dataFormat := "file_system"
				var source *brsmigrationv1.DataPayload = nil
				var destination *brsmigrationv1.DataPayload = nil
				_, err := brsMigrationService.NewDataSpec(dataFormat, source, destination)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewDeleteMigrationOptions successfully`, func() {
				// Construct an instance of the DeleteMigrationOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				deleteMigrationOptionsModel := brsMigrationService.NewDeleteMigrationOptions(brsInstance, migrationID)
				deleteMigrationOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				deleteMigrationOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteMigrationOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(deleteMigrationOptionsModel).ToNot(BeNil())
				Expect(deleteMigrationOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(deleteMigrationOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(deleteMigrationOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewDeleteWorkloadOptions successfully`, func() {
				// Construct an instance of the DeleteWorkloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				deleteWorkloadOptionsModel := brsMigrationService.NewDeleteWorkloadOptions(brsInstance, migrationID, workloadID)
				deleteWorkloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				deleteWorkloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(deleteWorkloadOptionsModel).ToNot(BeNil())
				Expect(deleteWorkloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(deleteWorkloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(deleteWorkloadOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(deleteWorkloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewDeleteWorkloadPayloadOptions successfully`, func() {
				// Construct an instance of the DeleteWorkloadPayloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				payloadID := "pl-c3d4e5f6-a7b8-9012-cdef-012345678901"
				deleteWorkloadPayloadOptionsModel := brsMigrationService.NewDeleteWorkloadPayloadOptions(brsInstance, migrationID, workloadID, payloadID)
				deleteWorkloadPayloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				deleteWorkloadPayloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadPayloadOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadPayloadOptionsModel.SetPayloadID("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")
				deleteWorkloadPayloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(deleteWorkloadPayloadOptionsModel).ToNot(BeNil())
				Expect(deleteWorkloadPayloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(deleteWorkloadPayloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(deleteWorkloadPayloadOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(deleteWorkloadPayloadOptionsModel.PayloadID).To(Equal(core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901")))
				Expect(deleteWorkloadPayloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewDeleteWorkloadScheduleOptions successfully`, func() {
				// Construct an instance of the DeleteWorkloadScheduleOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				deleteWorkloadScheduleOptionsModel := brsMigrationService.NewDeleteWorkloadScheduleOptions(brsInstance, migrationID, workloadID)
				deleteWorkloadScheduleOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				deleteWorkloadScheduleOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				deleteWorkloadScheduleOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				deleteWorkloadScheduleOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(deleteWorkloadScheduleOptionsModel).ToNot(BeNil())
				Expect(deleteWorkloadScheduleOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(deleteWorkloadScheduleOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(deleteWorkloadScheduleOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(deleteWorkloadScheduleOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewExtendedRetentionPolicy successfully`, func() {
				var schedule *brsmigrationv1.ExtendedRetentionSchedule = nil
				var retention *brsmigrationv1.Retention = nil
				runType := "regular"
				_, err := brsMigrationService.NewExtendedRetentionPolicy(schedule, retention, runType)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewExtendedRetentionSchedule successfully`, func() {
				unit := "runs"
				_model, err := brsMigrationService.NewExtendedRetentionSchedule(unit)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewFrequencySchedule successfully`, func() {
				frequency := int64(1)
				_model, err := brsMigrationService.NewFrequencySchedule(frequency)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewFullSchedule successfully`, func() {
				unit := "days"
				_model, err := brsMigrationService.NewFullSchedule(unit)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewGetDiscoverOptions successfully`, func() {
				// Construct an instance of the GetDiscoverOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				jobID := "job-12345678-abcd-ef01-2345-678901234567"
				getDiscoverOptionsModel := brsMigrationService.NewGetDiscoverOptions(brsInstance, migrationID, jobID)
				getDiscoverOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getDiscoverOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getDiscoverOptionsModel.SetJobID("job-12345678-abcd-ef01-2345-678901234567")
				getDiscoverOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getDiscoverOptionsModel).ToNot(BeNil())
				Expect(getDiscoverOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getDiscoverOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getDiscoverOptionsModel.JobID).To(Equal(core.StringPtr("job-12345678-abcd-ef01-2345-678901234567")))
				Expect(getDiscoverOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetHostOptions successfully`, func() {
				// Construct an instance of the GetHostOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				hostID := "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				getHostOptionsModel := brsMigrationService.NewGetHostOptions(brsInstance, migrationID, hostID)
				getHostOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getHostOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostOptionsModel.SetHostID("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getHostOptionsModel).ToNot(BeNil())
				Expect(getHostOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getHostOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getHostOptionsModel.HostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(getHostOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetHostStatusOptions successfully`, func() {
				// Construct an instance of the GetHostStatusOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				hostID := "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				getHostStatusOptionsModel := brsMigrationService.NewGetHostStatusOptions(brsInstance, migrationID, hostID)
				getHostStatusOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getHostStatusOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getHostStatusOptionsModel.SetHostID("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getHostStatusOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getHostStatusOptionsModel).ToNot(BeNil())
				Expect(getHostStatusOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getHostStatusOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getHostStatusOptionsModel.HostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(getHostStatusOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetMigrationOptions successfully`, func() {
				// Construct an instance of the GetMigrationOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				getMigrationOptionsModel := brsMigrationService.NewGetMigrationOptions(brsInstance, migrationID)
				getMigrationOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getMigrationOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getMigrationOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getMigrationOptionsModel).ToNot(BeNil())
				Expect(getMigrationOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getMigrationOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getMigrationOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetVolumeOptions successfully`, func() {
				// Construct an instance of the GetVolumeOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				volumeID := "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
				getVolumeOptionsModel := brsMigrationService.NewGetVolumeOptions(brsInstance, migrationID, volumeID)
				getVolumeOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getVolumeOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getVolumeOptionsModel.SetVolumeID("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				getVolumeOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getVolumeOptionsModel).ToNot(BeNil())
				Expect(getVolumeOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getVolumeOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getVolumeOptionsModel.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
				Expect(getVolumeOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetWorkloadOptions successfully`, func() {
				// Construct an instance of the GetWorkloadOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				getWorkloadOptionsModel := brsMigrationService.NewGetWorkloadOptions(brsInstance, migrationID, workloadID)
				getWorkloadOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getWorkloadOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getWorkloadOptionsModel).ToNot(BeNil())
				Expect(getWorkloadOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getWorkloadOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getWorkloadOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(getWorkloadOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetWorkloadRunOptions successfully`, func() {
				// Construct an instance of the GetWorkloadRunOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				runID := "run-e5f6a7b8-c9d0-1234-ef01-234567890123"
				getWorkloadRunOptionsModel := brsMigrationService.NewGetWorkloadRunOptions(brsInstance, migrationID, workloadID, runID)
				getWorkloadRunOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getWorkloadRunOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadRunOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadRunOptionsModel.SetRunID("run-e5f6a7b8-c9d0-1234-ef01-234567890123")
				getWorkloadRunOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getWorkloadRunOptionsModel).ToNot(BeNil())
				Expect(getWorkloadRunOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getWorkloadRunOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getWorkloadRunOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(getWorkloadRunOptionsModel.RunID).To(Equal(core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123")))
				Expect(getWorkloadRunOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewGetWorkloadScheduleOptions successfully`, func() {
				// Construct an instance of the GetWorkloadScheduleOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				getWorkloadScheduleOptionsModel := brsMigrationService.NewGetWorkloadScheduleOptions(brsInstance, migrationID, workloadID)
				getWorkloadScheduleOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				getWorkloadScheduleOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				getWorkloadScheduleOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				getWorkloadScheduleOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(getWorkloadScheduleOptionsModel).ToNot(BeNil())
				Expect(getWorkloadScheduleOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(getWorkloadScheduleOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(getWorkloadScheduleOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(getWorkloadScheduleOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewHostAttachment successfully`, func() {
				hostID := "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				_model, err := brsMigrationService.NewHostAttachment(hostID)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewIncrementalBackupPolicy successfully`, func() {
				var schedule *brsmigrationv1.IncrementalSchedule = nil
				_, err := brsMigrationService.NewIncrementalBackupPolicy(schedule)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewIncrementalSchedule successfully`, func() {
				unit := "minutes"
				_model, err := brsMigrationService.NewIncrementalSchedule(unit)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewListDiscoverOptions successfully`, func() {
				// Construct an instance of the ListDiscoverOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				listDiscoverOptionsModel := brsMigrationService.NewListDiscoverOptions(brsInstance, migrationID)
				listDiscoverOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listDiscoverOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listDiscoverOptionsModel.SetLimit(int64(10))
				listDiscoverOptionsModel.SetStart("testString")
				listDiscoverOptionsModel.SetEnv("classic")
				listDiscoverOptionsModel.SetState("pending")
				listDiscoverOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listDiscoverOptionsModel).ToNot(BeNil())
				Expect(listDiscoverOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listDiscoverOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listDiscoverOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listDiscoverOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listDiscoverOptionsModel.Env).To(Equal(core.StringPtr("classic")))
				Expect(listDiscoverOptionsModel.State).To(Equal(core.StringPtr("pending")))
				Expect(listDiscoverOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListHostsOptions successfully`, func() {
				// Construct an instance of the ListHostsOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				listHostsOptionsModel := brsMigrationService.NewListHostsOptions(brsInstance, migrationID)
				listHostsOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listHostsOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listHostsOptionsModel.SetLimit(int64(10))
				listHostsOptionsModel.SetStart("testString")
				listHostsOptionsModel.SetEnv("classic")
				listHostsOptionsModel.SetType("virtual_server")
				listHostsOptionsModel.SetMigrated(true)
				listHostsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listHostsOptionsModel).ToNot(BeNil())
				Expect(listHostsOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listHostsOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listHostsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listHostsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listHostsOptionsModel.Env).To(Equal(core.StringPtr("classic")))
				Expect(listHostsOptionsModel.Type).To(Equal(core.StringPtr("virtual_server")))
				Expect(listHostsOptionsModel.Migrated).To(Equal(core.BoolPtr(true)))
				Expect(listHostsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListInstanceMigrationsOptions successfully`, func() {
				// Construct an instance of the ListInstanceMigrationsOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				listInstanceMigrationsOptionsModel := brsMigrationService.NewListInstanceMigrationsOptions(brsInstance)
				listInstanceMigrationsOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listInstanceMigrationsOptionsModel.SetLimit(int64(10))
				listInstanceMigrationsOptionsModel.SetStart("testString")
				listInstanceMigrationsOptionsModel.SetState("active")
				listInstanceMigrationsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listInstanceMigrationsOptionsModel).ToNot(BeNil())
				Expect(listInstanceMigrationsOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listInstanceMigrationsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listInstanceMigrationsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listInstanceMigrationsOptionsModel.State).To(Equal(core.StringPtr("active")))
				Expect(listInstanceMigrationsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListMigrationsOptions successfully`, func() {
				// Construct an instance of the ListMigrationsOptions model
				listMigrationsOptionsModel := brsMigrationService.NewListMigrationsOptions()
				listMigrationsOptionsModel.SetLimit(int64(10))
				listMigrationsOptionsModel.SetStart("testString")
				listMigrationsOptionsModel.SetState("active")
				listMigrationsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listMigrationsOptionsModel).ToNot(BeNil())
				Expect(listMigrationsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listMigrationsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listMigrationsOptionsModel.State).To(Equal(core.StringPtr("active")))
				Expect(listMigrationsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListVolumesOptions successfully`, func() {
				// Construct an instance of the ListVolumesOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				listVolumesOptionsModel := brsMigrationService.NewListVolumesOptions(brsInstance, migrationID)
				listVolumesOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listVolumesOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listVolumesOptionsModel.SetLimit(int64(10))
				listVolumesOptionsModel.SetStart("testString")
				listVolumesOptionsModel.SetEnv("classic")
				listVolumesOptionsModel.SetStorageType("block")
				listVolumesOptionsModel.SetMigrated(true)
				listVolumesOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listVolumesOptionsModel).ToNot(BeNil())
				Expect(listVolumesOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listVolumesOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listVolumesOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listVolumesOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listVolumesOptionsModel.Env).To(Equal(core.StringPtr("classic")))
				Expect(listVolumesOptionsModel.StorageType).To(Equal(core.StringPtr("block")))
				Expect(listVolumesOptionsModel.Migrated).To(Equal(core.BoolPtr(true)))
				Expect(listVolumesOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListWorkloadHistoryOptions successfully`, func() {
				// Construct an instance of the ListWorkloadHistoryOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				listWorkloadHistoryOptionsModel := brsMigrationService.NewListWorkloadHistoryOptions(brsInstance, migrationID, workloadID)
				listWorkloadHistoryOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listWorkloadHistoryOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadHistoryOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadHistoryOptionsModel.SetLimit(int64(10))
				listWorkloadHistoryOptionsModel.SetStart("testString")
				listWorkloadHistoryOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listWorkloadHistoryOptionsModel).ToNot(BeNil())
				Expect(listWorkloadHistoryOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listWorkloadHistoryOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listWorkloadHistoryOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(listWorkloadHistoryOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listWorkloadHistoryOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listWorkloadHistoryOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListWorkloadPayloadsOptions successfully`, func() {
				// Construct an instance of the ListWorkloadPayloadsOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				listWorkloadPayloadsOptionsModel := brsMigrationService.NewListWorkloadPayloadsOptions(brsInstance, migrationID, workloadID)
				listWorkloadPayloadsOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listWorkloadPayloadsOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadPayloadsOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadPayloadsOptionsModel.SetLimit(int64(10))
				listWorkloadPayloadsOptionsModel.SetStart("testString")
				listWorkloadPayloadsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listWorkloadPayloadsOptionsModel).ToNot(BeNil())
				Expect(listWorkloadPayloadsOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listWorkloadPayloadsOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listWorkloadPayloadsOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(listWorkloadPayloadsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listWorkloadPayloadsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listWorkloadPayloadsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListWorkloadRunsOptions successfully`, func() {
				// Construct an instance of the ListWorkloadRunsOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				listWorkloadRunsOptionsModel := brsMigrationService.NewListWorkloadRunsOptions(brsInstance, migrationID, workloadID)
				listWorkloadRunsOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listWorkloadRunsOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadRunsOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				listWorkloadRunsOptionsModel.SetLimit(int64(10))
				listWorkloadRunsOptionsModel.SetStart("testString")
				listWorkloadRunsOptionsModel.SetStatus([]string{"accepted"})
				listWorkloadRunsOptionsModel.SetRunType("scheduled")
				listWorkloadRunsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listWorkloadRunsOptionsModel).ToNot(BeNil())
				Expect(listWorkloadRunsOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listWorkloadRunsOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listWorkloadRunsOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(listWorkloadRunsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listWorkloadRunsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listWorkloadRunsOptionsModel.Status).To(Equal([]string{"accepted"}))
				Expect(listWorkloadRunsOptionsModel.RunType).To(Equal(core.StringPtr("scheduled")))
				Expect(listWorkloadRunsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewListWorkloadsOptions successfully`, func() {
				// Construct an instance of the ListWorkloadsOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				listWorkloadsOptionsModel := brsMigrationService.NewListWorkloadsOptions(brsInstance, migrationID)
				listWorkloadsOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				listWorkloadsOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				listWorkloadsOptionsModel.SetLimit(int64(10))
				listWorkloadsOptionsModel.SetStart("testString")
				listWorkloadsOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(listWorkloadsOptionsModel).ToNot(BeNil())
				Expect(listWorkloadsOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(listWorkloadsOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(listWorkloadsOptionsModel.Limit).To(Equal(core.Int64Ptr(int64(10))))
				Expect(listWorkloadsOptionsModel.Start).To(Equal(core.StringPtr("testString")))
				Expect(listWorkloadsOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewLogSchedule successfully`, func() {
				unit := "minutes"
				_model, err := brsMigrationService.NewLogSchedule(unit)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewMonthSchedule successfully`, func() {
				dayOfWeek := []string{"sunday"}
				weekOfMonth := "first"
				_model, err := brsMigrationService.NewMonthSchedule(dayOfWeek, weekOfMonth)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewRetention successfully`, func() {
				unit := "days"
				duration := int64(1)
				_model, err := brsMigrationService.NewRetention(unit, duration)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewSetWorkloadScheduleOptions successfully`, func() {
				// Construct an instance of the FrequencySchedule model
				frequencyScheduleModel := new(brsmigrationv1.FrequencySchedule)
				Expect(frequencyScheduleModel).ToNot(BeNil())
				frequencyScheduleModel.Frequency = core.Int64Ptr(int64(1))
				Expect(frequencyScheduleModel.Frequency).To(Equal(core.Int64Ptr(int64(1))))

				// Construct an instance of the WeekSchedule model
				weekScheduleModel := new(brsmigrationv1.WeekSchedule)
				Expect(weekScheduleModel).ToNot(BeNil())
				weekScheduleModel.DayOfWeek = []string{"sunday"}
				Expect(weekScheduleModel.DayOfWeek).To(Equal([]string{"sunday"}))

				// Construct an instance of the MonthSchedule model
				monthScheduleModel := new(brsmigrationv1.MonthSchedule)
				Expect(monthScheduleModel).ToNot(BeNil())
				monthScheduleModel.DayOfWeek = []string{"sunday"}
				monthScheduleModel.WeekOfMonth = core.StringPtr("first")
				monthScheduleModel.DayOfMonth = core.Int64Ptr(int64(1))
				Expect(monthScheduleModel.DayOfWeek).To(Equal([]string{"sunday"}))
				Expect(monthScheduleModel.WeekOfMonth).To(Equal(core.StringPtr("first")))
				Expect(monthScheduleModel.DayOfMonth).To(Equal(core.Int64Ptr(int64(1))))

				// Construct an instance of the YearSchedule model
				yearScheduleModel := new(brsmigrationv1.YearSchedule)
				Expect(yearScheduleModel).ToNot(BeNil())
				yearScheduleModel.DayOfYear = core.StringPtr("first")
				Expect(yearScheduleModel.DayOfYear).To(Equal(core.StringPtr("first")))

				// Construct an instance of the IncrementalSchedule model
				incrementalScheduleModel := new(brsmigrationv1.IncrementalSchedule)
				Expect(incrementalScheduleModel).ToNot(BeNil())
				incrementalScheduleModel.Unit = core.StringPtr("days")
				incrementalScheduleModel.MinuteSchedule = frequencyScheduleModel
				incrementalScheduleModel.HourSchedule = frequencyScheduleModel
				incrementalScheduleModel.DaySchedule = frequencyScheduleModel
				incrementalScheduleModel.WeekSchedule = weekScheduleModel
				incrementalScheduleModel.MonthSchedule = monthScheduleModel
				incrementalScheduleModel.YearSchedule = yearScheduleModel
				Expect(incrementalScheduleModel.Unit).To(Equal(core.StringPtr("days")))
				Expect(incrementalScheduleModel.MinuteSchedule).To(Equal(frequencyScheduleModel))
				Expect(incrementalScheduleModel.HourSchedule).To(Equal(frequencyScheduleModel))
				Expect(incrementalScheduleModel.DaySchedule).To(Equal(frequencyScheduleModel))
				Expect(incrementalScheduleModel.WeekSchedule).To(Equal(weekScheduleModel))
				Expect(incrementalScheduleModel.MonthSchedule).To(Equal(monthScheduleModel))
				Expect(incrementalScheduleModel.YearSchedule).To(Equal(yearScheduleModel))

				// Construct an instance of the IncrementalBackupPolicy model
				incrementalBackupPolicyModel := new(brsmigrationv1.IncrementalBackupPolicy)
				Expect(incrementalBackupPolicyModel).ToNot(BeNil())
				incrementalBackupPolicyModel.Schedule = incrementalScheduleModel
				Expect(incrementalBackupPolicyModel.Schedule).To(Equal(incrementalScheduleModel))

				// Construct an instance of the FullSchedule model
				fullScheduleModel := new(brsmigrationv1.FullSchedule)
				Expect(fullScheduleModel).ToNot(BeNil())
				fullScheduleModel.Unit = core.StringPtr("weeks")
				fullScheduleModel.DaySchedule = frequencyScheduleModel
				fullScheduleModel.WeekSchedule = weekScheduleModel
				fullScheduleModel.MonthSchedule = monthScheduleModel
				fullScheduleModel.YearSchedule = yearScheduleModel
				Expect(fullScheduleModel.Unit).To(Equal(core.StringPtr("weeks")))
				Expect(fullScheduleModel.DaySchedule).To(Equal(frequencyScheduleModel))
				Expect(fullScheduleModel.WeekSchedule).To(Equal(weekScheduleModel))
				Expect(fullScheduleModel.MonthSchedule).To(Equal(monthScheduleModel))
				Expect(fullScheduleModel.YearSchedule).To(Equal(yearScheduleModel))

				// Construct an instance of the FullBackupPolicy model
				fullBackupPolicyModel := new(brsmigrationv1.FullBackupPolicy)
				Expect(fullBackupPolicyModel).ToNot(BeNil())
				fullBackupPolicyModel.Schedule = fullScheduleModel
				Expect(fullBackupPolicyModel.Schedule).To(Equal(fullScheduleModel))

				// Construct an instance of the Retention model
				retentionModel := new(brsmigrationv1.Retention)
				Expect(retentionModel).ToNot(BeNil())
				retentionModel.Unit = core.StringPtr("days")
				retentionModel.Duration = core.Int64Ptr(int64(30))
				Expect(retentionModel.Unit).To(Equal(core.StringPtr("days")))
				Expect(retentionModel.Duration).To(Equal(core.Int64Ptr(int64(30))))

				// Construct an instance of the RegularBackupPolicy model
				regularBackupPolicyModel := new(brsmigrationv1.RegularBackupPolicy)
				Expect(regularBackupPolicyModel).ToNot(BeNil())
				regularBackupPolicyModel.Incremental = incrementalBackupPolicyModel
				regularBackupPolicyModel.Full = fullBackupPolicyModel
				regularBackupPolicyModel.Retention = retentionModel
				Expect(regularBackupPolicyModel.Incremental).To(Equal(incrementalBackupPolicyModel))
				Expect(regularBackupPolicyModel.Full).To(Equal(fullBackupPolicyModel))
				Expect(regularBackupPolicyModel.Retention).To(Equal(retentionModel))

				// Construct an instance of the LogSchedule model
				logScheduleModel := new(brsmigrationv1.LogSchedule)
				Expect(logScheduleModel).ToNot(BeNil())
				logScheduleModel.Unit = core.StringPtr("minutes")
				logScheduleModel.MinuteSchedule = frequencyScheduleModel
				logScheduleModel.HourSchedule = frequencyScheduleModel
				Expect(logScheduleModel.Unit).To(Equal(core.StringPtr("minutes")))
				Expect(logScheduleModel.MinuteSchedule).To(Equal(frequencyScheduleModel))
				Expect(logScheduleModel.HourSchedule).To(Equal(frequencyScheduleModel))

				// Construct an instance of the LogBackupPolicy model
				logBackupPolicyModel := new(brsmigrationv1.LogBackupPolicy)
				Expect(logBackupPolicyModel).ToNot(BeNil())
				logBackupPolicyModel.Schedule = logScheduleModel
				Expect(logBackupPolicyModel.Schedule).To(Equal(logScheduleModel))

				// Construct an instance of the BackupPolicy model
				backupPolicyModel := new(brsmigrationv1.BackupPolicy)
				Expect(backupPolicyModel).ToNot(BeNil())
				backupPolicyModel.Regular = regularBackupPolicyModel
				backupPolicyModel.Log = logBackupPolicyModel
				Expect(backupPolicyModel.Regular).To(Equal(regularBackupPolicyModel))
				Expect(backupPolicyModel.Log).To(Equal(logBackupPolicyModel))

				// Construct an instance of the TimeOfDay model
				timeOfDayModel := new(brsmigrationv1.TimeOfDay)
				Expect(timeOfDayModel).ToNot(BeNil())
				timeOfDayModel.Hour = core.Int64Ptr(int64(0))
				timeOfDayModel.Minute = core.Int64Ptr(int64(0))
				timeOfDayModel.Timezone = core.StringPtr("America/New_York")
				Expect(timeOfDayModel.Hour).To(Equal(core.Int64Ptr(int64(0))))
				Expect(timeOfDayModel.Minute).To(Equal(core.Int64Ptr(int64(0))))
				Expect(timeOfDayModel.Timezone).To(Equal(core.StringPtr("America/New_York")))

				// Construct an instance of the BlackoutWindow model
				blackoutWindowModel := new(brsmigrationv1.BlackoutWindow)
				Expect(blackoutWindowModel).ToNot(BeNil())
				blackoutWindowModel.Day = core.StringPtr("sunday")
				blackoutWindowModel.StartTime = timeOfDayModel
				blackoutWindowModel.EndTime = timeOfDayModel
				Expect(blackoutWindowModel.Day).To(Equal(core.StringPtr("sunday")))
				Expect(blackoutWindowModel.StartTime).To(Equal(timeOfDayModel))
				Expect(blackoutWindowModel.EndTime).To(Equal(timeOfDayModel))

				// Construct an instance of the ExtendedRetentionSchedule model
				extendedRetentionScheduleModel := new(brsmigrationv1.ExtendedRetentionSchedule)
				Expect(extendedRetentionScheduleModel).ToNot(BeNil())
				extendedRetentionScheduleModel.Unit = core.StringPtr("runs")
				extendedRetentionScheduleModel.Frequency = core.Int64Ptr(int64(1))
				Expect(extendedRetentionScheduleModel.Unit).To(Equal(core.StringPtr("runs")))
				Expect(extendedRetentionScheduleModel.Frequency).To(Equal(core.Int64Ptr(int64(1))))

				// Construct an instance of the ExtendedRetentionPolicy model
				extendedRetentionPolicyModel := new(brsmigrationv1.ExtendedRetentionPolicy)
				Expect(extendedRetentionPolicyModel).ToNot(BeNil())
				extendedRetentionPolicyModel.Schedule = extendedRetentionScheduleModel
				extendedRetentionPolicyModel.Retention = retentionModel
				extendedRetentionPolicyModel.RunType = core.StringPtr("regular")
				Expect(extendedRetentionPolicyModel.Schedule).To(Equal(extendedRetentionScheduleModel))
				Expect(extendedRetentionPolicyModel.Retention).To(Equal(retentionModel))
				Expect(extendedRetentionPolicyModel.RunType).To(Equal(core.StringPtr("regular")))

				// Construct an instance of the RetryOptions model
				retryOptionsModel := new(brsmigrationv1.RetryOptions)
				Expect(retryOptionsModel).ToNot(BeNil())
				retryOptionsModel.Retries = core.Int64Ptr(int64(0))
				retryOptionsModel.RetryIntervalMins = core.Int64Ptr(int64(1))
				Expect(retryOptionsModel.Retries).To(Equal(core.Int64Ptr(int64(0))))
				Expect(retryOptionsModel.RetryIntervalMins).To(Equal(core.Int64Ptr(int64(1))))

				// Construct an instance of the SetWorkloadScheduleOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				workloadID := "wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				var setWorkloadScheduleOptionsBackupPolicy *brsmigrationv1.BackupPolicy = nil
				setWorkloadScheduleOptionsBlackoutWindow := []brsmigrationv1.BlackoutWindow{}
				setWorkloadScheduleOptionsExtendedRetention := []brsmigrationv1.ExtendedRetentionPolicy{}
				setWorkloadScheduleOptionsModel := brsMigrationService.NewSetWorkloadScheduleOptions(brsInstance, migrationID, workloadID, setWorkloadScheduleOptionsBackupPolicy, setWorkloadScheduleOptionsBlackoutWindow, setWorkloadScheduleOptionsExtendedRetention)
				setWorkloadScheduleOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				setWorkloadScheduleOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				setWorkloadScheduleOptionsModel.SetWorkloadID("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				setWorkloadScheduleOptionsModel.SetBackupPolicy(backupPolicyModel)
				setWorkloadScheduleOptionsModel.SetBlackoutWindow([]brsmigrationv1.BlackoutWindow{*blackoutWindowModel})
				setWorkloadScheduleOptionsModel.SetExtendedRetention([]brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel})
				setWorkloadScheduleOptionsModel.SetName("daily-incremental-weekly-full")
				setWorkloadScheduleOptionsModel.SetDescription("Daily incremental with weekly full backup and 30-day retention")
				setWorkloadScheduleOptionsModel.SetRetryOptions(retryOptionsModel)
				setWorkloadScheduleOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(setWorkloadScheduleOptionsModel).ToNot(BeNil())
				Expect(setWorkloadScheduleOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(setWorkloadScheduleOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(setWorkloadScheduleOptionsModel.WorkloadID).To(Equal(core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(setWorkloadScheduleOptionsModel.BackupPolicy).To(Equal(backupPolicyModel))
				Expect(setWorkloadScheduleOptionsModel.BlackoutWindow).To(Equal([]brsmigrationv1.BlackoutWindow{*blackoutWindowModel}))
				Expect(setWorkloadScheduleOptionsModel.ExtendedRetention).To(Equal([]brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel}))
				Expect(setWorkloadScheduleOptionsModel.Name).To(Equal(core.StringPtr("daily-incremental-weekly-full")))
				Expect(setWorkloadScheduleOptionsModel.Description).To(Equal(core.StringPtr("Daily incremental with weekly full backup and 30-day retention")))
				Expect(setWorkloadScheduleOptionsModel.RetryOptions).To(Equal(retryOptionsModel))
				Expect(setWorkloadScheduleOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewTimeOfDay successfully`, func() {
				hour := int64(0)
				minute := int64(0)
				_model, err := brsMigrationService.NewTimeOfDay(hour, minute)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewUpdateMigrationOptions successfully`, func() {
				// Construct an instance of the UpdateMigrationOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				updateMigrationOptionsModel := brsMigrationService.NewUpdateMigrationOptions(brsInstance, migrationID)
				updateMigrationOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				updateMigrationOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateMigrationOptionsModel.SetName("prod-classic-to-vpc-v2")
				updateMigrationOptionsModel.SetDescription("Updated migration description")
				updateMigrationOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(updateMigrationOptionsModel).ToNot(BeNil())
				Expect(updateMigrationOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(updateMigrationOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(updateMigrationOptionsModel.Name).To(Equal(core.StringPtr("prod-classic-to-vpc-v2")))
				Expect(updateMigrationOptionsModel.Description).To(Equal(core.StringPtr("Updated migration description")))
				Expect(updateMigrationOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewUpdateVolumeOptions successfully`, func() {
				// Construct an instance of the HostAttachment model
				hostAttachmentModel := new(brsmigrationv1.HostAttachment)
				Expect(hostAttachmentModel).ToNot(BeNil())
				hostAttachmentModel.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
				hostAttachmentModel.MountPath = core.StringPtr("/mnt/data")
				hostAttachmentModel.Type = core.StringPtr("ext4")
				hostAttachmentModel.BlockDevice = core.StringPtr("/dev/xvdc")
				Expect(hostAttachmentModel.HostID).To(Equal(core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")))
				Expect(hostAttachmentModel.MountPath).To(Equal(core.StringPtr("/mnt/data")))
				Expect(hostAttachmentModel.Type).To(Equal(core.StringPtr("ext4")))
				Expect(hostAttachmentModel.BlockDevice).To(Equal(core.StringPtr("/dev/xvdc")))

				// Construct an instance of the UpdateVolumeOptions model
				brsInstance := "00000000-0000-4000-8000-000000000001"
				migrationID := "a1b2c3d4-e5f6-7890-abcd-ef12345678ab"
				volumeID := "vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"
				updateVolumeOptionsHostAttachments := []brsmigrationv1.HostAttachment{}
				updateVolumeOptionsModel := brsMigrationService.NewUpdateVolumeOptions(brsInstance, migrationID, volumeID, updateVolumeOptionsHostAttachments)
				updateVolumeOptionsModel.SetBrsInstance("00000000-0000-4000-8000-000000000001")
				updateVolumeOptionsModel.SetMigrationID("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")
				updateVolumeOptionsModel.SetVolumeID("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
				updateVolumeOptionsModel.SetHostAttachments([]brsmigrationv1.HostAttachment{*hostAttachmentModel})
				updateVolumeOptionsModel.SetHeaders(map[string]string{"foo": "bar"})
				Expect(updateVolumeOptionsModel).ToNot(BeNil())
				Expect(updateVolumeOptionsModel.BrsInstance).To(Equal(core.StringPtr("00000000-0000-4000-8000-000000000001")))
				Expect(updateVolumeOptionsModel.MigrationID).To(Equal(core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef12345678ab")))
				Expect(updateVolumeOptionsModel.VolumeID).To(Equal(core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")))
				Expect(updateVolumeOptionsModel.HostAttachments).To(Equal([]brsmigrationv1.HostAttachment{*hostAttachmentModel}))
				Expect(updateVolumeOptionsModel.Headers).To(Equal(map[string]string{"foo": "bar"}))
			})
			It(`Invoke NewWeekSchedule successfully`, func() {
				dayOfWeek := []string{"sunday"}
				_model, err := brsMigrationService.NewWeekSchedule(dayOfWeek)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewWorkloadPayloadMappingInput successfully`, func() {
				sourceHostID := "host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"
				destinationHostID := "host-b2c3d4e5-f6a7-8901-bcde-f01234567890"
				dataSpecs := []brsmigrationv1.DataSpec{}
				_model, err := brsMigrationService.NewWorkloadPayloadMappingInput(sourceHostID, destinationHostID, dataSpecs)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
			It(`Invoke NewWorkloadSchedule successfully`, func() {
				var backupPolicy *brsmigrationv1.BackupPolicy = nil
				blackoutWindow := []brsmigrationv1.BlackoutWindow{}
				extendedRetention := []brsmigrationv1.ExtendedRetentionPolicy{}
				_, err := brsMigrationService.NewWorkloadSchedule(backupPolicy, blackoutWindow, extendedRetention)
				Expect(err).ToNot(BeNil())
			})
			It(`Invoke NewYearSchedule successfully`, func() {
				dayOfYear := "first"
				_model, err := brsMigrationService.NewYearSchedule(dayOfYear)
				Expect(_model).ToNot(BeNil())
				Expect(err).To(BeNil())
			})
		})
	})
	Describe(`Model unmarshaling tests`, func() {
		It(`Invoke UnmarshalBackupPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.BackupPolicy)
			model.Regular = nil
			model.Log = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.BackupPolicy
			err = brsmigrationv1.UnmarshalBackupPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalBlackoutWindow successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.BlackoutWindow)
			model.Day = core.StringPtr("sunday")
			model.StartTime = nil
			model.EndTime = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.BlackoutWindow
			err = brsmigrationv1.UnmarshalBlackoutWindow(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalDataPayload successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.DataPayload)
			model.VolumeID = core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890")
			model.Type = core.StringPtr("ext4")
			model.Path = core.StringPtr("/mnt/data")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.DataPayload
			err = brsmigrationv1.UnmarshalDataPayload(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalDataSpec successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.DataSpec)
			model.DataFormat = core.StringPtr("file_system")
			model.Source = nil
			model.Destination = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.DataSpec
			err = brsmigrationv1.UnmarshalDataSpec(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalDiscoverJobPrototypeCompute successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.DiscoverJobPrototypeCompute)
			model.Types = []string{"virtual_server"}

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.DiscoverJobPrototypeCompute
			err = brsmigrationv1.UnmarshalDiscoverJobPrototypeCompute(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalDiscoverJobPrototypeStorage successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.DiscoverJobPrototypeStorage)
			model.Types = []string{"block"}

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.DiscoverJobPrototypeStorage
			err = brsmigrationv1.UnmarshalDiscoverJobPrototypeStorage(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalExtendedRetentionPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.ExtendedRetentionPolicy)
			model.Schedule = nil
			model.Retention = nil
			model.RunType = core.StringPtr("regular")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.ExtendedRetentionPolicy
			err = brsmigrationv1.UnmarshalExtendedRetentionPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalExtendedRetentionSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.ExtendedRetentionSchedule)
			model.Unit = core.StringPtr("runs")
			model.Frequency = core.Int64Ptr(int64(1))

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.ExtendedRetentionSchedule
			err = brsmigrationv1.UnmarshalExtendedRetentionSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalFrequencySchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.FrequencySchedule)
			model.Frequency = core.Int64Ptr(int64(1))

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.FrequencySchedule
			err = brsmigrationv1.UnmarshalFrequencySchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalFullBackupPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.FullBackupPolicy)
			model.Schedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.FullBackupPolicy
			err = brsmigrationv1.UnmarshalFullBackupPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalFullSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.FullSchedule)
			model.Unit = core.StringPtr("days")
			model.DaySchedule = nil
			model.WeekSchedule = nil
			model.MonthSchedule = nil
			model.YearSchedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.FullSchedule
			err = brsmigrationv1.UnmarshalFullSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalHostAttachment successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.HostAttachment)
			model.HostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
			model.MountPath = core.StringPtr("/mnt/data")
			model.Type = core.StringPtr("ext4")
			model.BlockDevice = core.StringPtr("/dev/vdb")
			model.DeviceID = core.StringPtr("0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.HostAttachment
			err = brsmigrationv1.UnmarshalHostAttachment(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalIncrementalBackupPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.IncrementalBackupPolicy)
			model.Schedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.IncrementalBackupPolicy
			err = brsmigrationv1.UnmarshalIncrementalBackupPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalIncrementalSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.IncrementalSchedule)
			model.Unit = core.StringPtr("minutes")
			model.MinuteSchedule = nil
			model.HourSchedule = nil
			model.DaySchedule = nil
			model.WeekSchedule = nil
			model.MonthSchedule = nil
			model.YearSchedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.IncrementalSchedule
			err = brsmigrationv1.UnmarshalIncrementalSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalLogBackupPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.LogBackupPolicy)
			model.Schedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.LogBackupPolicy
			err = brsmigrationv1.UnmarshalLogBackupPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalLogSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.LogSchedule)
			model.Unit = core.StringPtr("minutes")
			model.MinuteSchedule = nil
			model.HourSchedule = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.LogSchedule
			err = brsmigrationv1.UnmarshalLogSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalMonthSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.MonthSchedule)
			model.DayOfWeek = []string{"sunday"}
			model.WeekOfMonth = core.StringPtr("first")
			model.DayOfMonth = core.Int64Ptr(int64(1))

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.MonthSchedule
			err = brsmigrationv1.UnmarshalMonthSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalRegularBackupPolicy successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.RegularBackupPolicy)
			model.Incremental = nil
			model.Full = nil
			model.Retention = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.RegularBackupPolicy
			err = brsmigrationv1.UnmarshalRegularBackupPolicy(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalRetention successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.Retention)
			model.Unit = core.StringPtr("days")
			model.Duration = core.Int64Ptr(int64(1))

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.Retention
			err = brsmigrationv1.UnmarshalRetention(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalRetryOptions successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.RetryOptions)
			model.Retries = core.Int64Ptr(int64(0))
			model.RetryIntervalMins = core.Int64Ptr(int64(1))

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.RetryOptions
			err = brsmigrationv1.UnmarshalRetryOptions(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalTimeOfDay successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.TimeOfDay)
			model.Hour = core.Int64Ptr(int64(0))
			model.Minute = core.Int64Ptr(int64(0))
			model.Timezone = core.StringPtr("America/New_York")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.TimeOfDay
			err = brsmigrationv1.UnmarshalTimeOfDay(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalWeekSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.WeekSchedule)
			model.DayOfWeek = []string{"sunday"}

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.WeekSchedule
			err = brsmigrationv1.UnmarshalWeekSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalWorkloadPayloadMappingInput successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.WorkloadPayloadMappingInput)
			model.SourceHostID = core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890")
			model.DestinationHostID = core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890")
			model.DataSpecs = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.WorkloadPayloadMappingInput
			err = brsmigrationv1.UnmarshalWorkloadPayloadMappingInput(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalWorkloadSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.WorkloadSchedule)
			model.Name = core.StringPtr("daily-incremental-weekly-full")
			model.Description = core.StringPtr("Daily incremental with weekly full backup and 30-day retention")
			model.BackupPolicy = nil
			model.BlackoutWindow = nil
			model.ExtendedRetention = nil
			model.RetryOptions = nil

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.WorkloadSchedule
			err = brsmigrationv1.UnmarshalWorkloadSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
		It(`Invoke UnmarshalYearSchedule successfully`, func() {
			// Construct an instance of the model.
			model := new(brsmigrationv1.YearSchedule)
			model.DayOfYear = core.StringPtr("first")

			b, err := json.Marshal(model)
			Expect(err).To(BeNil())

			var raw map[string]json.RawMessage
			err = json.Unmarshal(b, &raw)
			Expect(err).To(BeNil())

			var result *brsmigrationv1.YearSchedule
			err = brsmigrationv1.UnmarshalYearSchedule(raw, &result)
			Expect(err).To(BeNil())
			Expect(result).ToNot(BeNil())
			Expect(result).To(Equal(model))
		})
	})
	Describe(`Utility function tests`, func() {
		It(`Invoke CreateMockByteArray() successfully`, func() {
			mockByteArray := CreateMockByteArray("VGhpcyBpcyBhIHRlc3Qgb2YgdGhlIGVtZXJnZW5jeSBicm9hZGNhc3Qgc3lzdGVt")
			Expect(mockByteArray).ToNot(BeNil())
		})
		It(`Invoke CreateMockUUID() successfully`, func() {
			mockUUID := CreateMockUUID("9fab83da-98cb-4f18-a7ba-b6f0435c9673")
			Expect(mockUUID).ToNot(BeNil())
		})
		It(`Invoke CreateMockReader() successfully`, func() {
			mockReader := CreateMockReader("This is a test.")
			Expect(mockReader).ToNot(BeNil())
		})
		It(`Invoke CreateMockDate() successfully`, func() {
			mockDate := CreateMockDate("2019-01-01")
			Expect(mockDate).ToNot(BeNil())
		})
		It(`Invoke CreateMockDateTime() successfully`, func() {
			mockDateTime := CreateMockDateTime("2019-01-01T12:00:00.000Z")
			Expect(mockDateTime).ToNot(BeNil())
		})
	})
})

//
// Utility functions used by the generated test code
//

func CreateMockByteArray(encodedString string) *[]byte {
	ba, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		panic(err)
	}
	return &ba
}

func CreateMockUUID(mockData string) *strfmt.UUID {
	uuid := strfmt.UUID(mockData)
	return &uuid
}

func CreateMockReader(mockData string) io.ReadCloser {
	return io.NopCloser(bytes.NewReader([]byte(mockData)))
}

func CreateMockDate(mockData string) *strfmt.Date {
	d, err := core.ParseDate(mockData)
	if err != nil {
		return nil
	}
	return &d
}

func CreateMockDateTime(mockData string) *strfmt.DateTime {
	d, err := core.ParseDateTime(mockData)
	if err != nil {
		return nil
	}
	return &d
}

func SetTestEnvironment(testEnvironment map[string]string) {
	for key, value := range testEnvironment {
		os.Setenv(key, value)
	}
}

func ClearTestEnvironment(testEnvironment map[string]string) {
	for key := range testEnvironment {
		os.Unsetenv(key)
	}
}
