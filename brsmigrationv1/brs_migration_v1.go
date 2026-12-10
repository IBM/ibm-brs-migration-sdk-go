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

/*
 * IBM OpenAPI SDK Code Generator Version: 3.117.3-3e91ab11-20261028-182643
 */

// Package brsmigrationv1 : Operations and models for the BrsMigrationV1 service
package brsmigrationv1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	common "github.com/IBM/ibm-brs-migration-sdk-go/common"
	"github.com/go-openapi/strfmt"
)

// BrsMigrationV1 : The IBM Cloud Backup and Recovery Migration API provides a RESTful interface for orchestrating
// Classic-to-VPC infrastructure migrations backed by IBM Cloud Backup and Recovery (BRS).
//
// ## Target Users
//
// This API is intended for **System Administrators**, **DevOps Engineers**, and
// **Cloud Architects** who need to migrate existing workloads from IBM Cloud Classic Infrastructure to IBM Cloud VPC
// (Virtual Private Cloud) with minimal downtime and full data integrity guarantees.
//
// ## Problem Statement
//
// Moving production workloads from Classic to VPC involves coordinating compute hosts, storage volumes, replication
// schedules, and cutover windows across potentially dozens of interdependent resources. This API automates and tracks
// that coordination — from initial resource discovery through data replication runs to final cutover — under a single
// migration project umbrella.
//
// ## Typical Use Cases
//
// ### 1. Lift-and-shift a single application server A system administrator creates a migration project, registers the
// Classic VSI
// (host) and its attached block volumes, defines a workload that maps each Classic volume to its pre-provisioned VPC
// counterpart, sets a daily replication schedule, then triggers an on-demand run immediately before the maintenance
// window and confirms success before decommissioning the Classic resources.
//
// ### 2. Bulk migration of a multi-tier application A DevOps engineer uses the discovery endpoint to enumerate all
// Classic hosts and volumes tagged with a specific application tag. The discovered resources are registered into a
// migration project in bulk. Separate workloads are created for each tier (database, application, web), each with
// independent schedules, so that replication can run in parallel and tiers can be cut over independently.
//
// ### 3. Incremental migration with rollback safety A cloud architect sets up a workload with a weekly full-backup
// schedule and daily incremental replications. The `runs` and `history` endpoints are polled by a CI/CD pipeline to
// validate replication health before advancing to the next migration phase. If a run fails, the pipeline cancels it and
// retries rather than proceeding to cutover, ensuring no data loss.
//
// API Version: 1.0.0
type BrsMigrationV1 struct {
	Service *core.BaseService
}

// DefaultServiceURL is the default URL to make service requests to.
const DefaultServiceURL = ""

// DefaultServiceName is the default key used to find external configuration information.
const DefaultServiceName = "brs_migration"

// BrsMigrationV1Options : Service options
type BrsMigrationV1Options struct {
	ServiceName   string
	URL           string
	Authenticator core.Authenticator
}

// NewBrsMigrationV1UsingExternalConfig : constructs an instance of BrsMigrationV1 with passed in options and external configuration.
func NewBrsMigrationV1UsingExternalConfig(options *BrsMigrationV1Options) (brsMigration *BrsMigrationV1, err error) {
	if options.ServiceName == "" {
		options.ServiceName = DefaultServiceName
	}

	if options.Authenticator == nil {
		options.Authenticator, err = core.GetAuthenticatorFromEnvironment(options.ServiceName)
		if err != nil {
			err = core.SDKErrorf(err, "", "env-auth-error", common.GetComponentInfo())
			return
		}
	}

	brsMigration, err = NewBrsMigrationV1(options)
	err = core.RepurposeSDKProblem(err, "new-client-error")
	if err != nil {
		return
	}

	err = brsMigration.Service.ConfigureService(options.ServiceName)
	if err != nil {
		err = core.SDKErrorf(err, "", "client-config-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = brsMigration.Service.SetServiceURL(options.URL)
		err = core.RepurposeSDKProblem(err, "url-set-error")
	}
	return
}

// NewBrsMigrationV1 : constructs an instance of BrsMigrationV1 with passed in options.
func NewBrsMigrationV1(options *BrsMigrationV1Options) (service *BrsMigrationV1, err error) {
	serviceOptions := &core.ServiceOptions{
		URL:           DefaultServiceURL,
		Authenticator: options.Authenticator,
	}

	baseService, err := core.NewBaseService(serviceOptions)
	if err != nil {
		err = core.SDKErrorf(err, "", "new-base-error", common.GetComponentInfo())
		return
	}

	if options.URL != "" {
		err = baseService.SetServiceURL(options.URL)
		if err != nil {
			err = core.SDKErrorf(err, "", "set-url-error", common.GetComponentInfo())
			return
		}
	}

	service = &BrsMigrationV1{
		Service: baseService,
	}

	return
}

// GetServiceURLForRegion returns the service URL to be used for the specified region
func GetServiceURLForRegion(region string) (string, error) {
	return "", core.SDKErrorf(nil, "service does not support regional URLs", "no-regional-support", common.GetComponentInfo())
}

// Clone makes a copy of "brsMigration" suitable for processing requests.
func (brsMigration *BrsMigrationV1) Clone() *BrsMigrationV1 {
	if core.IsNil(brsMigration) {
		return nil
	}
	clone := *brsMigration
	clone.Service = brsMigration.Service.Clone()
	return &clone
}

// SetServiceURL sets the service URL
func (brsMigration *BrsMigrationV1) SetServiceURL(url string) error {
	err := brsMigration.Service.SetServiceURL(url)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-set-error", common.GetComponentInfo())
	}
	return err
}

// GetServiceURL returns the service URL
func (brsMigration *BrsMigrationV1) GetServiceURL() string {
	return brsMigration.Service.GetServiceURL()
}

// SetDefaultHeaders sets HTTP headers to be sent in every request
func (brsMigration *BrsMigrationV1) SetDefaultHeaders(headers http.Header) {
	brsMigration.Service.SetDefaultHeaders(headers)
}

// SetEnableGzipCompression sets the service's EnableGzipCompression field
func (brsMigration *BrsMigrationV1) SetEnableGzipCompression(enableGzip bool) {
	brsMigration.Service.SetEnableGzipCompression(enableGzip)
}

// GetEnableGzipCompression returns the service's EnableGzipCompression field
func (brsMigration *BrsMigrationV1) GetEnableGzipCompression() bool {
	return brsMigration.Service.GetEnableGzipCompression()
}

// EnableRetries enables automatic retries for requests invoked for this service instance.
// If either parameter is specified as 0, then a default value is used instead.
func (brsMigration *BrsMigrationV1) EnableRetries(maxRetries int, maxRetryInterval time.Duration) {
	brsMigration.Service.EnableRetries(maxRetries, maxRetryInterval)
}

// DisableRetries disables automatic retries for requests invoked for this service instance.
func (brsMigration *BrsMigrationV1) DisableRetries() {
	brsMigration.Service.DisableRetries()
}

// CreateMigration : Create a migration
// Creates a new migration project. All hosts, volumes, workloads, and discovery jobs are scoped to this migration.
// Returns the assigned `id` and `crn`.
func (brsMigration *BrsMigrationV1) CreateMigration(createMigrationOptions *CreateMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.CreateMigrationWithContext(context.Background(), createMigrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateMigrationWithContext is an alternate form of the CreateMigration method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CreateMigrationWithContext(ctx context.Context, createMigrationOptions *CreateMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createMigrationOptions, "createMigrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createMigrationOptions, "createMigrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/migrations`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CreateMigration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createMigrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createMigrationOptions.Name != nil {
		body["name"] = createMigrationOptions.Name
	}
	if createMigrationOptions.BrsCrn != nil {
		body["brs_crn"] = createMigrationOptions.BrsCrn
	}
	if createMigrationOptions.Description != nil {
		body["description"] = createMigrationOptions.Description
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_migration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMigration)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListMigrations : List migrations
// Returns a paginated list of all migration projects for this account.
func (brsMigration *BrsMigrationV1) ListMigrations(listMigrationsOptions *ListMigrationsOptions) (result *MigrationCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListMigrationsWithContext(context.Background(), listMigrationsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListMigrationsWithContext is an alternate form of the ListMigrations method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListMigrationsWithContext(ctx context.Context, listMigrationsOptions *ListMigrationsOptions) (result *MigrationCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateStruct(listMigrationsOptions, "listMigrationsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/migrations`, nil)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListMigrations")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listMigrationsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listMigrationsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listMigrationsOptions.Limit))
	}
	if listMigrationsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listMigrationsOptions.Start))
	}
	if listMigrationsOptions.State != nil {
		builder.AddQuery("state", fmt.Sprint(*listMigrationsOptions.State))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_migrations", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMigrationCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListInstanceMigrations : List migrations for a BRS instance
// Returns a paginated list of migration projects under the BRS service instance identified by the `brs_instance` path
// parameter.
func (brsMigration *BrsMigrationV1) ListInstanceMigrations(listInstanceMigrationsOptions *ListInstanceMigrationsOptions) (result *MigrationCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListInstanceMigrationsWithContext(context.Background(), listInstanceMigrationsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListInstanceMigrationsWithContext is an alternate form of the ListInstanceMigrations method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListInstanceMigrationsWithContext(ctx context.Context, listInstanceMigrationsOptions *ListInstanceMigrationsOptions) (result *MigrationCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listInstanceMigrationsOptions, "listInstanceMigrationsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listInstanceMigrationsOptions, "listInstanceMigrationsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listInstanceMigrationsOptions.BrsInstance,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListInstanceMigrations")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listInstanceMigrationsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listInstanceMigrationsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listInstanceMigrationsOptions.Limit))
	}
	if listInstanceMigrationsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listInstanceMigrationsOptions.Start))
	}
	if listInstanceMigrationsOptions.State != nil {
		builder.AddQuery("state", fmt.Sprint(*listInstanceMigrationsOptions.State))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_instance_migrations", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMigrationCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetMigration : Get a migration
// Returns the full detail record for a migration project.
func (brsMigration *BrsMigrationV1) GetMigration(getMigrationOptions *GetMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetMigrationWithContext(context.Background(), getMigrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetMigrationWithContext is an alternate form of the GetMigration method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetMigrationWithContext(ctx context.Context, getMigrationOptions *GetMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getMigrationOptions, "getMigrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getMigrationOptions, "getMigrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getMigrationOptions.BrsInstance,
		"migration_id": *getMigrationOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetMigration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getMigrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_migration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMigration)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateMigration : Update a migration
// Updates the `name` or `description` of a migration project.
func (brsMigration *BrsMigrationV1) UpdateMigration(updateMigrationOptions *UpdateMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.UpdateMigrationWithContext(context.Background(), updateMigrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateMigrationWithContext is an alternate form of the UpdateMigration method which supports a Context parameter
func (brsMigration *BrsMigrationV1) UpdateMigrationWithContext(ctx context.Context, updateMigrationOptions *UpdateMigrationOptions) (result *Migration, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateMigrationOptions, "updateMigrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateMigrationOptions, "updateMigrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *updateMigrationOptions.BrsInstance,
		"migration_id": *updateMigrationOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "UpdateMigration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateMigrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateMigrationOptions.Name != nil {
		body["name"] = updateMigrationOptions.Name
	}
	if updateMigrationOptions.Description != nil {
		body["description"] = updateMigrationOptions.Description
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_migration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalMigration)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteMigration : Delete a migration
// Deletes a migration project. The outcome depends on whether the migration ever executed a workload run. A migration
// that never ran (draft) is permanently purged, including its hosts, volumes, discovery jobs, workloads and action
// triggers, and the BRS constructs provisioned for its workloads are released. A migration with at least one run (any
// status) is soft-deleted so it remains auditable: discovery jobs, hosts and volumes not referenced by any workload,
// and pending action triggers are purged, and infrastructure re-registration locks are released, while workloads, runs,
// payload states and referenced hosts and volumes are retained. Returns 409 if any child workload is in an active state
// (setting_up, running, canceling, completing) or is still being deleted (deleting). Returns 404 if the migration does
// not exist or was already deleted. The operation is idempotent, so a failed delete can be retried. The checks and the
// purge are not atomic: do not create workloads, runs, hosts or volumes under a migration while it is being deleted. A
// resource created concurrently may be missed by the active-workload check or purged as unreferenced.
func (brsMigration *BrsMigrationV1) DeleteMigration(deleteMigrationOptions *DeleteMigrationOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.DeleteMigrationWithContext(context.Background(), deleteMigrationOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteMigrationWithContext is an alternate form of the DeleteMigration method which supports a Context parameter
func (brsMigration *BrsMigrationV1) DeleteMigrationWithContext(ctx context.Context, deleteMigrationOptions *DeleteMigrationOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteMigrationOptions, "deleteMigrationOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteMigrationOptions, "deleteMigrationOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *deleteMigrationOptions.BrsInstance,
		"migration_id": *deleteMigrationOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "DeleteMigration")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteMigrationOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_migration", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// ListHosts : List hosts
// Returns a paginated list of all registered hosts for this migration.
func (brsMigration *BrsMigrationV1) ListHosts(listHostsOptions *ListHostsOptions) (result *HostCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListHostsWithContext(context.Background(), listHostsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListHostsWithContext is an alternate form of the ListHosts method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListHostsWithContext(ctx context.Context, listHostsOptions *ListHostsOptions) (result *HostCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listHostsOptions, "listHostsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listHostsOptions, "listHostsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listHostsOptions.BrsInstance,
		"migration_id": *listHostsOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/hosts`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListHosts")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listHostsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listHostsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listHostsOptions.Limit))
	}
	if listHostsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listHostsOptions.Start))
	}
	if listHostsOptions.Env != nil {
		builder.AddQuery("env", fmt.Sprint(*listHostsOptions.Env))
	}
	if listHostsOptions.Type != nil {
		builder.AddQuery("type", fmt.Sprint(*listHostsOptions.Type))
	}
	if listHostsOptions.Migrated != nil {
		builder.AddQuery("migrated", fmt.Sprint(*listHostsOptions.Migrated))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_hosts", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalHostCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetHost : Get a host
// Retrieves the full record for a registered host.
func (brsMigration *BrsMigrationV1) GetHost(getHostOptions *GetHostOptions) (result *Host, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetHostWithContext(context.Background(), getHostOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetHostWithContext is an alternate form of the GetHost method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetHostWithContext(ctx context.Context, getHostOptions *GetHostOptions) (result *Host, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getHostOptions, "getHostOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getHostOptions, "getHostOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getHostOptions.BrsInstance,
		"migration_id": *getHostOptions.MigrationID,
		"host_id": *getHostOptions.HostID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/hosts/{host_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetHost")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getHostOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_host", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalHost)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetHostStatus : Get the live status of a host
// Returns the current state and resource details of the host. Uses the same `Host` schema as the get host endpoint.
func (brsMigration *BrsMigrationV1) GetHostStatus(getHostStatusOptions *GetHostStatusOptions) (result *Host, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetHostStatusWithContext(context.Background(), getHostStatusOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetHostStatusWithContext is an alternate form of the GetHostStatus method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetHostStatusWithContext(ctx context.Context, getHostStatusOptions *GetHostStatusOptions) (result *Host, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getHostStatusOptions, "getHostStatusOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getHostStatusOptions, "getHostStatusOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getHostStatusOptions.BrsInstance,
		"migration_id": *getHostStatusOptions.MigrationID,
		"host_id": *getHostStatusOptions.HostID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/hosts/{host_id}/status`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetHostStatus")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getHostStatusOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_host_status", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalHost)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListVolumes : List volumes
// Returns a paginated list of all registered volumes for this migration.
func (brsMigration *BrsMigrationV1) ListVolumes(listVolumesOptions *ListVolumesOptions) (result *VolumeCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListVolumesWithContext(context.Background(), listVolumesOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListVolumesWithContext is an alternate form of the ListVolumes method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListVolumesWithContext(ctx context.Context, listVolumesOptions *ListVolumesOptions) (result *VolumeCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listVolumesOptions, "listVolumesOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listVolumesOptions, "listVolumesOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listVolumesOptions.BrsInstance,
		"migration_id": *listVolumesOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/volumes`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListVolumes")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listVolumesOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listVolumesOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listVolumesOptions.Limit))
	}
	if listVolumesOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listVolumesOptions.Start))
	}
	if listVolumesOptions.Env != nil {
		builder.AddQuery("env", fmt.Sprint(*listVolumesOptions.Env))
	}
	if listVolumesOptions.StorageType != nil {
		builder.AddQuery("storage_type", fmt.Sprint(*listVolumesOptions.StorageType))
	}
	if listVolumesOptions.Migrated != nil {
		builder.AddQuery("migrated", fmt.Sprint(*listVolumesOptions.Migrated))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_volumes", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalVolumeCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetVolume : Get a volume
// Retrieves the full record for a registered volume.
func (brsMigration *BrsMigrationV1) GetVolume(getVolumeOptions *GetVolumeOptions) (result *Volume, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetVolumeWithContext(context.Background(), getVolumeOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetVolumeWithContext is an alternate form of the GetVolume method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetVolumeWithContext(ctx context.Context, getVolumeOptions *GetVolumeOptions) (result *Volume, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getVolumeOptions, "getVolumeOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getVolumeOptions, "getVolumeOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getVolumeOptions.BrsInstance,
		"migration_id": *getVolumeOptions.MigrationID,
		"volume_id": *getVolumeOptions.VolumeID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/volumes/{volume_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetVolume")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getVolumeOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_volume", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalVolume)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// UpdateVolume : Update a volume's host attachments
// Replaces the `host_attachments` array on a registered volume. The full replacement array must be supplied — this is
// not a merge patch. Use an empty array to clear all attachments.
func (brsMigration *BrsMigrationV1) UpdateVolume(updateVolumeOptions *UpdateVolumeOptions) (result *Volume, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.UpdateVolumeWithContext(context.Background(), updateVolumeOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// UpdateVolumeWithContext is an alternate form of the UpdateVolume method which supports a Context parameter
func (brsMigration *BrsMigrationV1) UpdateVolumeWithContext(ctx context.Context, updateVolumeOptions *UpdateVolumeOptions) (result *Volume, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(updateVolumeOptions, "updateVolumeOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(updateVolumeOptions, "updateVolumeOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *updateVolumeOptions.BrsInstance,
		"migration_id": *updateVolumeOptions.MigrationID,
		"volume_id": *updateVolumeOptions.VolumeID,
	}

	builder := core.NewRequestBuilder(core.PATCH)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/volumes/{volume_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "UpdateVolume")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range updateVolumeOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if updateVolumeOptions.HostAttachments != nil {
		body["host_attachments"] = updateVolumeOptions.HostAttachments
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "update_volume", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalVolume)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateWorkload : Create a workload
// Creates a migration workload. A workload groups one or more payloads and an optional schedule.
func (brsMigration *BrsMigrationV1) CreateWorkload(createWorkloadOptions *CreateWorkloadOptions) (result *Workload, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.CreateWorkloadWithContext(context.Background(), createWorkloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateWorkloadWithContext is an alternate form of the CreateWorkload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CreateWorkloadWithContext(ctx context.Context, createWorkloadOptions *CreateWorkloadOptions) (result *Workload, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createWorkloadOptions, "createWorkloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createWorkloadOptions, "createWorkloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *createWorkloadOptions.BrsInstance,
		"migration_id": *createWorkloadOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CreateWorkload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createWorkloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createWorkloadOptions.Payloads != nil {
		body["payloads"] = createWorkloadOptions.Payloads
	}
	if createWorkloadOptions.Name != nil {
		body["name"] = createWorkloadOptions.Name
	}
	if createWorkloadOptions.WorkloadType != nil {
		body["workload_type"] = createWorkloadOptions.WorkloadType
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_workload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkload)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListWorkloads : List workloads
// Returns a paginated list of all migration workloads for this migration.
func (brsMigration *BrsMigrationV1) ListWorkloads(listWorkloadsOptions *ListWorkloadsOptions) (result *WorkloadCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListWorkloadsWithContext(context.Background(), listWorkloadsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListWorkloadsWithContext is an alternate form of the ListWorkloads method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListWorkloadsWithContext(ctx context.Context, listWorkloadsOptions *ListWorkloadsOptions) (result *WorkloadCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listWorkloadsOptions, "listWorkloadsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listWorkloadsOptions, "listWorkloadsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listWorkloadsOptions.BrsInstance,
		"migration_id": *listWorkloadsOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListWorkloads")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listWorkloadsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listWorkloadsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listWorkloadsOptions.Limit))
	}
	if listWorkloadsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listWorkloadsOptions.Start))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_workloads", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetWorkload : Get a workload
// Returns a migration workload, including its state, payloads, and schedule.
func (brsMigration *BrsMigrationV1) GetWorkload(getWorkloadOptions *GetWorkloadOptions) (result *Workload, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetWorkloadWithContext(context.Background(), getWorkloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetWorkloadWithContext is an alternate form of the GetWorkload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetWorkloadWithContext(ctx context.Context, getWorkloadOptions *GetWorkloadOptions) (result *Workload, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getWorkloadOptions, "getWorkloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getWorkloadOptions, "getWorkloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getWorkloadOptions.BrsInstance,
		"migration_id": *getWorkloadOptions.MigrationID,
		"workload_id": *getWorkloadOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetWorkload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getWorkloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_workload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkload)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteWorkload : Delete a workload
// Deletion is asynchronous. The workload moves to `state: deleting` and the call returns `202`. If deletion fails, the
// workload stays in `state: deleting`; repeating `DELETE` retries the cleanup. Backup resources created for the
// workload are removed. Source resources (Classic and VPC servers, volumes) are **not** deleted. Call `POST
// .../complete` first to mark hosts and volumes as migrated. Returns 409 if the workload has an active run. Cancel the
// run or wait for it to finish.
func (brsMigration *BrsMigrationV1) DeleteWorkload(deleteWorkloadOptions *DeleteWorkloadOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.DeleteWorkloadWithContext(context.Background(), deleteWorkloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteWorkloadWithContext is an alternate form of the DeleteWorkload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) DeleteWorkloadWithContext(ctx context.Context, deleteWorkloadOptions *DeleteWorkloadOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteWorkloadOptions, "deleteWorkloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteWorkloadOptions, "deleteWorkloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *deleteWorkloadOptions.BrsInstance,
		"migration_id": *deleteWorkloadOptions.MigrationID,
		"workload_id": *deleteWorkloadOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "DeleteWorkload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteWorkloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_workload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// CompleteWorkload : Mark a workload as complete
// Marks the migration as complete. The workload must have at least one successful run. This call: 1. Marks the source
// hosts and volumes in the workload as `migrated`. 2. Removes the backup resources created for the workload. 3. If
// `delete_source_resources` is `true`, deletes the original source servers and volumes. This cannot be undone. The
// workload moves to `state: completing`, then `state: completed` on success. Poll `GET
// /migrations/{migration_id}/workloads/{workload_id}` to check the state. `completed_at` is set when the operation
// finishes.
func (brsMigration *BrsMigrationV1) CompleteWorkload(completeWorkloadOptions *CompleteWorkloadOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.CompleteWorkloadWithContext(context.Background(), completeWorkloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CompleteWorkloadWithContext is an alternate form of the CompleteWorkload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CompleteWorkloadWithContext(ctx context.Context, completeWorkloadOptions *CompleteWorkloadOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(completeWorkloadOptions, "completeWorkloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(completeWorkloadOptions, "completeWorkloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *completeWorkloadOptions.BrsInstance,
		"migration_id": *completeWorkloadOptions.MigrationID,
		"workload_id": *completeWorkloadOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/complete`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CompleteWorkload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range completeWorkloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if completeWorkloadOptions.DeleteSourceResources != nil {
		body["delete_source_resources"] = completeWorkloadOptions.DeleteSourceResources
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "complete_workload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// CreateWorkloadPayload : Add payload mappings to a workload
// Adds a payload to the workload. A payload maps a source volume to a destination. Allowed only when the workload is
// `created`, `succeeded`, or `failed` with no active schedule, and no run is active. Otherwise returns 409. Also
// returns 409 if the source host is already used by another active workload.
func (brsMigration *BrsMigrationV1) CreateWorkloadPayload(createWorkloadPayloadOptions *CreateWorkloadPayloadOptions) (result *WorkloadPayloadMapping, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.CreateWorkloadPayloadWithContext(context.Background(), createWorkloadPayloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateWorkloadPayloadWithContext is an alternate form of the CreateWorkloadPayload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CreateWorkloadPayloadWithContext(ctx context.Context, createWorkloadPayloadOptions *CreateWorkloadPayloadOptions) (result *WorkloadPayloadMapping, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createWorkloadPayloadOptions, "createWorkloadPayloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createWorkloadPayloadOptions, "createWorkloadPayloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *createWorkloadPayloadOptions.BrsInstance,
		"migration_id": *createWorkloadPayloadOptions.MigrationID,
		"workload_id": *createWorkloadPayloadOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/payloads`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CreateWorkloadPayload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createWorkloadPayloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createWorkloadPayloadOptions.SourceHostID != nil {
		body["source_host_id"] = createWorkloadPayloadOptions.SourceHostID
	}
	if createWorkloadPayloadOptions.DestinationHostID != nil {
		body["destination_host_id"] = createWorkloadPayloadOptions.DestinationHostID
	}
	if createWorkloadPayloadOptions.DataSpecs != nil {
		body["data_specs"] = createWorkloadPayloadOptions.DataSpecs
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_workload_payload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadPayloadMapping)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListWorkloadPayloads : List payloads for a workload
// Returns all data-payload mappings registered against the specified workload.
func (brsMigration *BrsMigrationV1) ListWorkloadPayloads(listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions) (result *WorkloadPayloadListResponse, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListWorkloadPayloadsWithContext(context.Background(), listWorkloadPayloadsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListWorkloadPayloadsWithContext is an alternate form of the ListWorkloadPayloads method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListWorkloadPayloadsWithContext(ctx context.Context, listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions) (result *WorkloadPayloadListResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listWorkloadPayloadsOptions, "listWorkloadPayloadsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listWorkloadPayloadsOptions, "listWorkloadPayloadsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listWorkloadPayloadsOptions.BrsInstance,
		"migration_id": *listWorkloadPayloadsOptions.MigrationID,
		"workload_id": *listWorkloadPayloadsOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/payloads`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListWorkloadPayloads")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listWorkloadPayloadsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listWorkloadPayloadsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listWorkloadPayloadsOptions.Limit))
	}
	if listWorkloadPayloadsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listWorkloadPayloadsOptions.Start))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_workload_payloads", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadPayloadListResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// DeleteWorkloadPayload : Delete a workload payload
// Removes a payload mapping from the workload. Allowed only while the workload is `created`, `succeeded`, or `failed`
// without an active schedule, and has no active run; any other state returns 409.
func (brsMigration *BrsMigrationV1) DeleteWorkloadPayload(deleteWorkloadPayloadOptions *DeleteWorkloadPayloadOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.DeleteWorkloadPayloadWithContext(context.Background(), deleteWorkloadPayloadOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteWorkloadPayloadWithContext is an alternate form of the DeleteWorkloadPayload method which supports a Context parameter
func (brsMigration *BrsMigrationV1) DeleteWorkloadPayloadWithContext(ctx context.Context, deleteWorkloadPayloadOptions *DeleteWorkloadPayloadOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteWorkloadPayloadOptions, "deleteWorkloadPayloadOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteWorkloadPayloadOptions, "deleteWorkloadPayloadOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *deleteWorkloadPayloadOptions.BrsInstance,
		"migration_id": *deleteWorkloadPayloadOptions.MigrationID,
		"workload_id": *deleteWorkloadPayloadOptions.WorkloadID,
		"payload_id": *deleteWorkloadPayloadOptions.PayloadID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/payloads/{payload_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "DeleteWorkloadPayload")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteWorkloadPayloadOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_workload_payload", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// GetWorkloadSchedule : Get the schedule for a workload
// Returns the current backup-and-replication schedule for the specified workload.
func (brsMigration *BrsMigrationV1) GetWorkloadSchedule(getWorkloadScheduleOptions *GetWorkloadScheduleOptions) (result *WorkloadSchedule, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetWorkloadScheduleWithContext(context.Background(), getWorkloadScheduleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetWorkloadScheduleWithContext is an alternate form of the GetWorkloadSchedule method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetWorkloadScheduleWithContext(ctx context.Context, getWorkloadScheduleOptions *GetWorkloadScheduleOptions) (result *WorkloadSchedule, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getWorkloadScheduleOptions, "getWorkloadScheduleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getWorkloadScheduleOptions, "getWorkloadScheduleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getWorkloadScheduleOptions.BrsInstance,
		"migration_id": *getWorkloadScheduleOptions.MigrationID,
		"workload_id": *getWorkloadScheduleOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/schedule`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetWorkloadSchedule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getWorkloadScheduleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_workload_schedule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadSchedule)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// SetWorkloadSchedule : Set or replace the schedule for a workload
// Creates or replaces the schedule for a workload. If the workload is `created`, it moves to `setting_up`, then to
// `scheduled` when ready.
func (brsMigration *BrsMigrationV1) SetWorkloadSchedule(setWorkloadScheduleOptions *SetWorkloadScheduleOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.SetWorkloadScheduleWithContext(context.Background(), setWorkloadScheduleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// SetWorkloadScheduleWithContext is an alternate form of the SetWorkloadSchedule method which supports a Context parameter
func (brsMigration *BrsMigrationV1) SetWorkloadScheduleWithContext(ctx context.Context, setWorkloadScheduleOptions *SetWorkloadScheduleOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(setWorkloadScheduleOptions, "setWorkloadScheduleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(setWorkloadScheduleOptions, "setWorkloadScheduleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *setWorkloadScheduleOptions.BrsInstance,
		"migration_id": *setWorkloadScheduleOptions.MigrationID,
		"workload_id": *setWorkloadScheduleOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/schedule`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "SetWorkloadSchedule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range setWorkloadScheduleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if setWorkloadScheduleOptions.BackupPolicy != nil {
		body["backup_policy"] = setWorkloadScheduleOptions.BackupPolicy
	}
	if setWorkloadScheduleOptions.BlackoutWindow != nil {
		body["blackout_window"] = setWorkloadScheduleOptions.BlackoutWindow
	}
	if setWorkloadScheduleOptions.ExtendedRetention != nil {
		body["extended_retention"] = setWorkloadScheduleOptions.ExtendedRetention
	}
	if setWorkloadScheduleOptions.Name != nil {
		body["name"] = setWorkloadScheduleOptions.Name
	}
	if setWorkloadScheduleOptions.Description != nil {
		body["description"] = setWorkloadScheduleOptions.Description
	}
	if setWorkloadScheduleOptions.RetryOptions != nil {
		body["retry_options"] = setWorkloadScheduleOptions.RetryOptions
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "set_workload_schedule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// DeleteWorkloadSchedule : Remove the schedule from a workload
// Removes the replication schedule from a workload, returning it to the `created` state. Any in-progress run is allowed
// to finish.
func (brsMigration *BrsMigrationV1) DeleteWorkloadSchedule(deleteWorkloadScheduleOptions *DeleteWorkloadScheduleOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.DeleteWorkloadScheduleWithContext(context.Background(), deleteWorkloadScheduleOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// DeleteWorkloadScheduleWithContext is an alternate form of the DeleteWorkloadSchedule method which supports a Context parameter
func (brsMigration *BrsMigrationV1) DeleteWorkloadScheduleWithContext(ctx context.Context, deleteWorkloadScheduleOptions *DeleteWorkloadScheduleOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(deleteWorkloadScheduleOptions, "deleteWorkloadScheduleOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(deleteWorkloadScheduleOptions, "deleteWorkloadScheduleOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *deleteWorkloadScheduleOptions.BrsInstance,
		"migration_id": *deleteWorkloadScheduleOptions.MigrationID,
		"workload_id": *deleteWorkloadScheduleOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/schedule`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "DeleteWorkloadSchedule")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range deleteWorkloadScheduleOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "delete_workload_schedule", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// CreateWorkloadRun : Trigger an on-demand run for a workload
// Starts a run of the workload now, without waiting for its schedule. Allowed from `created`, `scheduled`, `succeeded`,
// or from `failed` when no schedule is active. Returns a run ID. Poll `GET
// /migrations/{migration_id}/workloads/{workload_id}/runs/{run_id}` for status.
func (brsMigration *BrsMigrationV1) CreateWorkloadRun(createWorkloadRunOptions *CreateWorkloadRunOptions) (result *WorkloadRunAccepted, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.CreateWorkloadRunWithContext(context.Background(), createWorkloadRunOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateWorkloadRunWithContext is an alternate form of the CreateWorkloadRun method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CreateWorkloadRunWithContext(ctx context.Context, createWorkloadRunOptions *CreateWorkloadRunOptions) (result *WorkloadRunAccepted, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createWorkloadRunOptions, "createWorkloadRunOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createWorkloadRunOptions, "createWorkloadRunOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *createWorkloadRunOptions.BrsInstance,
		"migration_id": *createWorkloadRunOptions.MigrationID,
		"workload_id": *createWorkloadRunOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/runs`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CreateWorkloadRun")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createWorkloadRunOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createWorkloadRunOptions.BackupType != nil {
		body["backup_type"] = createWorkloadRunOptions.BackupType
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_workload_run", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadRunAccepted)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListWorkloadRuns : List runs for a workload
// Returns the history of all runs (scheduled and on-demand) for the given workload, ordered by `started_at` descending.
func (brsMigration *BrsMigrationV1) ListWorkloadRuns(listWorkloadRunsOptions *ListWorkloadRunsOptions) (result *WorkloadRunCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListWorkloadRunsWithContext(context.Background(), listWorkloadRunsOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListWorkloadRunsWithContext is an alternate form of the ListWorkloadRuns method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListWorkloadRunsWithContext(ctx context.Context, listWorkloadRunsOptions *ListWorkloadRunsOptions) (result *WorkloadRunCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listWorkloadRunsOptions, "listWorkloadRunsOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listWorkloadRunsOptions, "listWorkloadRunsOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listWorkloadRunsOptions.BrsInstance,
		"migration_id": *listWorkloadRunsOptions.MigrationID,
		"workload_id": *listWorkloadRunsOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/runs`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListWorkloadRuns")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listWorkloadRunsOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listWorkloadRunsOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listWorkloadRunsOptions.Limit))
	}
	if listWorkloadRunsOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listWorkloadRunsOptions.Start))
	}
	if listWorkloadRunsOptions.Status != nil {
		builder.AddQuery("status", strings.Join(listWorkloadRunsOptions.Status, ","))
	}
	if listWorkloadRunsOptions.RunType != nil {
		builder.AddQuery("run_type", fmt.Sprint(*listWorkloadRunsOptions.RunType))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_workload_runs", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadRunCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetWorkloadRun : Get a single run
// Returns the current state and metadata for a specific workload run. Use this to poll status after triggering an
// on-demand run.
func (brsMigration *BrsMigrationV1) GetWorkloadRun(getWorkloadRunOptions *GetWorkloadRunOptions) (result *WorkloadRun, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetWorkloadRunWithContext(context.Background(), getWorkloadRunOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetWorkloadRunWithContext is an alternate form of the GetWorkloadRun method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetWorkloadRunWithContext(ctx context.Context, getWorkloadRunOptions *GetWorkloadRunOptions) (result *WorkloadRun, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getWorkloadRunOptions, "getWorkloadRunOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getWorkloadRunOptions, "getWorkloadRunOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getWorkloadRunOptions.BrsInstance,
		"migration_id": *getWorkloadRunOptions.MigrationID,
		"workload_id": *getWorkloadRunOptions.WorkloadID,
		"run_id": *getWorkloadRunOptions.RunID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/runs/{run_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetWorkloadRun")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getWorkloadRunOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_workload_run", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadRun)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CancelWorkloadRun : Cancel a workload run
// Cancels an accepted or running workload run. Transitions the run to `canceling`. Returns 409 if the run is already
// canceling or in a terminal state.
func (brsMigration *BrsMigrationV1) CancelWorkloadRun(cancelWorkloadRunOptions *CancelWorkloadRunOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.CancelWorkloadRunWithContext(context.Background(), cancelWorkloadRunOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CancelWorkloadRunWithContext is an alternate form of the CancelWorkloadRun method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CancelWorkloadRunWithContext(ctx context.Context, cancelWorkloadRunOptions *CancelWorkloadRunOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(cancelWorkloadRunOptions, "cancelWorkloadRunOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(cancelWorkloadRunOptions, "cancelWorkloadRunOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *cancelWorkloadRunOptions.BrsInstance,
		"migration_id": *cancelWorkloadRunOptions.MigrationID,
		"workload_id": *cancelWorkloadRunOptions.WorkloadID,
		"run_id": *cancelWorkloadRunOptions.RunID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/runs/{run_id}/cancel`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CancelWorkloadRun")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range cancelWorkloadRunOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "cancel_workload_run", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}

// ListWorkloadHistory : Get workload execution history
// Returns a chronological list of all completed and in-progress runs for the specified workload, including state
// transitions and error messages.
func (brsMigration *BrsMigrationV1) ListWorkloadHistory(listWorkloadHistoryOptions *ListWorkloadHistoryOptions) (result *WorkloadHistoryListResponse, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListWorkloadHistoryWithContext(context.Background(), listWorkloadHistoryOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListWorkloadHistoryWithContext is an alternate form of the ListWorkloadHistory method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListWorkloadHistoryWithContext(ctx context.Context, listWorkloadHistoryOptions *ListWorkloadHistoryOptions) (result *WorkloadHistoryListResponse, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listWorkloadHistoryOptions, "listWorkloadHistoryOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listWorkloadHistoryOptions, "listWorkloadHistoryOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listWorkloadHistoryOptions.BrsInstance,
		"migration_id": *listWorkloadHistoryOptions.MigrationID,
		"workload_id": *listWorkloadHistoryOptions.WorkloadID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/workloads/{workload_id}/history`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListWorkloadHistory")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listWorkloadHistoryOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listWorkloadHistoryOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listWorkloadHistoryOptions.Limit))
	}
	if listWorkloadHistoryOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listWorkloadHistoryOptions.Start))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_workload_history", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalWorkloadHistoryListResponse)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CreateDiscover : Start a discovery job
// Starts a discovery job for `classic` or `vpc` resources in the specified environment. Returns a `job_id` immediately.
// Poll `GET /migrations/{migration_id}/discover/{job_id}` for status and counts. Classic discovery (`env=classic`)
// requires `credentials_crn`: the CRN of an IAM trusted profile in the account that owns the Classic resources. The
// profile must trust this BRS service instance and have these Classic permissions: View Virtual Server Details, View
// Hardware Details, and Storage Manage. No secret is stored. If the profile cannot be used, the job fails with a
// `message` explaining why. `credentials_crn` is not allowed for `env=vpc`.
func (brsMigration *BrsMigrationV1) CreateDiscover(createDiscoverOptions *CreateDiscoverOptions) (result *DiscoverJobAccepted, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.CreateDiscoverWithContext(context.Background(), createDiscoverOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CreateDiscoverWithContext is an alternate form of the CreateDiscover method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CreateDiscoverWithContext(ctx context.Context, createDiscoverOptions *CreateDiscoverOptions) (result *DiscoverJobAccepted, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(createDiscoverOptions, "createDiscoverOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(createDiscoverOptions, "createDiscoverOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *createDiscoverOptions.BrsInstance,
		"migration_id": *createDiscoverOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/discover`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CreateDiscover")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range createDiscoverOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	body := make(map[string]interface{})
	if createDiscoverOptions.Env != nil {
		body["env"] = createDiscoverOptions.Env
	}
	if createDiscoverOptions.Location != nil {
		body["location"] = createDiscoverOptions.Location
	}
	if createDiscoverOptions.VpcID != nil {
		body["vpc_id"] = createDiscoverOptions.VpcID
	}
	if createDiscoverOptions.CredentialsCrn != nil {
		body["credentials_crn"] = createDiscoverOptions.CredentialsCrn
	}
	if createDiscoverOptions.Compute != nil {
		body["compute"] = createDiscoverOptions.Compute
	}
	if createDiscoverOptions.Storage != nil {
		body["storage"] = createDiscoverOptions.Storage
	}
	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		err = core.SDKErrorf(err, "", "set-json-body-error", common.GetComponentInfo())
		return
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "create_discover", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalDiscoverJobAccepted)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// ListDiscover : List discovery jobs
// Returns all discovery jobs for this migration, ordered by `createdAt` descending.
func (brsMigration *BrsMigrationV1) ListDiscover(listDiscoverOptions *ListDiscoverOptions) (result *DiscoverJobCollection, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.ListDiscoverWithContext(context.Background(), listDiscoverOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// ListDiscoverWithContext is an alternate form of the ListDiscover method which supports a Context parameter
func (brsMigration *BrsMigrationV1) ListDiscoverWithContext(ctx context.Context, listDiscoverOptions *ListDiscoverOptions) (result *DiscoverJobCollection, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(listDiscoverOptions, "listDiscoverOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(listDiscoverOptions, "listDiscoverOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *listDiscoverOptions.BrsInstance,
		"migration_id": *listDiscoverOptions.MigrationID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/discover`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "ListDiscover")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range listDiscoverOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	if listDiscoverOptions.Limit != nil {
		builder.AddQuery("limit", fmt.Sprint(*listDiscoverOptions.Limit))
	}
	if listDiscoverOptions.Start != nil {
		builder.AddQuery("start", fmt.Sprint(*listDiscoverOptions.Start))
	}
	if listDiscoverOptions.Env != nil {
		builder.AddQuery("env", fmt.Sprint(*listDiscoverOptions.Env))
	}
	if listDiscoverOptions.State != nil {
		builder.AddQuery("state", fmt.Sprint(*listDiscoverOptions.State))
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "list_discover", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalDiscoverJobCollection)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// GetDiscover : Get a discovery job
// Returns the current state and summary counts of a discovery job.
func (brsMigration *BrsMigrationV1) GetDiscover(getDiscoverOptions *GetDiscoverOptions) (result *DiscoverJob, response *core.DetailedResponse, err error) {
	result, response, err = brsMigration.GetDiscoverWithContext(context.Background(), getDiscoverOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetDiscoverWithContext is an alternate form of the GetDiscover method which supports a Context parameter
func (brsMigration *BrsMigrationV1) GetDiscoverWithContext(ctx context.Context, getDiscoverOptions *GetDiscoverOptions) (result *DiscoverJob, response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(getDiscoverOptions, "getDiscoverOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(getDiscoverOptions, "getDiscoverOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *getDiscoverOptions.BrsInstance,
		"migration_id": *getDiscoverOptions.MigrationID,
		"job_id": *getDiscoverOptions.JobID,
	}

	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/discover/{job_id}`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "GetDiscover")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range getDiscoverOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}
	builder.AddHeader("Accept", "application/json")

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	var rawResponse map[string]json.RawMessage
	response, err = brsMigration.Service.Request(request, &rawResponse)
	if err != nil {
		core.EnrichHTTPProblem(err, "get_discover", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}
	if rawResponse != nil {
		err = core.UnmarshalModel(rawResponse, "", &result, UnmarshalDiscoverJob)
		if err != nil {
			err = core.SDKErrorf(err, "", "unmarshal-resp-error", common.GetComponentInfo())
			return
		}
		response.Result = result
	}

	return
}

// CancelDiscover : Cancel a discovery job
// Cancels a pending or running discovery job. Already-registered hosts are not affected. Returns 409 if the job is
// already in a terminal state (`completed`, `failed`, or `canceled`).
func (brsMigration *BrsMigrationV1) CancelDiscover(cancelDiscoverOptions *CancelDiscoverOptions) (response *core.DetailedResponse, err error) {
	response, err = brsMigration.CancelDiscoverWithContext(context.Background(), cancelDiscoverOptions)
	err = core.RepurposeSDKProblem(err, "")
	return
}

// CancelDiscoverWithContext is an alternate form of the CancelDiscover method which supports a Context parameter
func (brsMigration *BrsMigrationV1) CancelDiscoverWithContext(ctx context.Context, cancelDiscoverOptions *CancelDiscoverOptions) (response *core.DetailedResponse, err error) {
	err = core.ValidateNotNil(cancelDiscoverOptions, "cancelDiscoverOptions cannot be nil")
	if err != nil {
		err = core.SDKErrorf(err, "", "unexpected-nil-param", common.GetComponentInfo())
		return
	}
	err = core.ValidateStruct(cancelDiscoverOptions, "cancelDiscoverOptions")
	if err != nil {
		err = core.SDKErrorf(err, "", "struct-validation-error", common.GetComponentInfo())
		return
	}

	pathParamsMap := map[string]string{
		"brs_instance": *cancelDiscoverOptions.BrsInstance,
		"migration_id": *cancelDiscoverOptions.MigrationID,
		"job_id": *cancelDiscoverOptions.JobID,
	}

	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = brsMigration.GetEnableGzipCompression()
	_, err = builder.ResolveRequestURL(brsMigration.Service.Options.URL, `/{brs_instance}/migrations/{migration_id}/discover/{job_id}/cancel`, pathParamsMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "url-resolve-error", common.GetComponentInfo())
		return
	}

	sdkHeaders := common.GetSdkHeaders("brs_migration", "V1", "CancelDiscover")
	for headerName, headerValue := range sdkHeaders {
		builder.AddHeader(headerName, headerValue)
	}

	for headerName, headerValue := range cancelDiscoverOptions.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	request, err := builder.Build()
	if err != nil {
		err = core.SDKErrorf(err, "", "build-error", common.GetComponentInfo())
		return
	}

	response, err = brsMigration.Service.Request(request, nil)
	if err != nil {
		core.EnrichHTTPProblem(err, "cancel_discover", getServiceComponentInfo())
		err = core.SDKErrorf(err, "", "http-request-err", common.GetComponentInfo())
		return
	}

	return
}
func getServiceComponentInfo() *core.ProblemComponent {
	return core.NewProblemComponent(DefaultServiceName, "1.0.0")
}

// BackupPolicy : Specifies the backup schedule and retentions of a protection policy.
type BackupPolicy struct {
	// Incremental and full backup schedules with retention. If `incremental` or `full` is set, `retention` is required. If
	// neither is set, a default daily incremental backup with 30-day retention is used.
	Regular *RegularBackupPolicy `json:"regular" validate:"required"`

	// Specifies log backup schedule settings for database workloads.
	Log *LogBackupPolicy `json:"log,omitempty"`
}

// NewBackupPolicy : Instantiate BackupPolicy (Generic Model Constructor)
func (*BrsMigrationV1) NewBackupPolicy(regular *RegularBackupPolicy) (_model *BackupPolicy, err error) {
	_model = &BackupPolicy{
		Regular: regular,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalBackupPolicy unmarshals an instance of BackupPolicy from the specified map of raw messages.
func UnmarshalBackupPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(BackupPolicy)
	err = core.UnmarshalModel(m, "regular", &obj.Regular, UnmarshalRegularBackupPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "regular-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "log", &obj.Log, UnmarshalLogBackupPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "log-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// BlackoutWindow : A time range on a specific weekday during which new runs will not be started.
type BlackoutWindow struct {
	// Day of the week the blackout applies to.
	Day *string `json:"day" validate:"required"`

	// Specifies a time of day used in scheduling and blackout windows.
	StartTime *TimeOfDay `json:"start_time" validate:"required"`

	// Specifies a time of day used in scheduling and blackout windows.
	EndTime *TimeOfDay `json:"end_time" validate:"required"`
}

// Constants associated with the BlackoutWindow.Day property.
// Day of the week the blackout applies to.
const (
	BlackoutWindow_Day_Friday = "friday"
	BlackoutWindow_Day_Monday = "monday"
	BlackoutWindow_Day_Saturday = "saturday"
	BlackoutWindow_Day_Sunday = "sunday"
	BlackoutWindow_Day_Thursday = "thursday"
	BlackoutWindow_Day_Tuesday = "tuesday"
	BlackoutWindow_Day_Wednesday = "wednesday"
)

// NewBlackoutWindow : Instantiate BlackoutWindow (Generic Model Constructor)
func (*BrsMigrationV1) NewBlackoutWindow(day string, startTime *TimeOfDay, endTime *TimeOfDay) (_model *BlackoutWindow, err error) {
	_model = &BlackoutWindow{
		Day: core.StringPtr(day),
		StartTime: startTime,
		EndTime: endTime,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalBlackoutWindow unmarshals an instance of BlackoutWindow from the specified map of raw messages.
func UnmarshalBlackoutWindow(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(BlackoutWindow)
	err = core.UnmarshalPrimitive(m, "day", &obj.Day)
	if err != nil {
		err = core.SDKErrorf(err, "", "day-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "start_time", &obj.StartTime, UnmarshalTimeOfDay)
	if err != nil {
		err = core.SDKErrorf(err, "", "start_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "end_time", &obj.EndTime, UnmarshalTimeOfDay)
	if err != nil {
		err = core.SDKErrorf(err, "", "end_time-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// CancelDiscoverOptions : The CancelDiscover options.
type CancelDiscoverOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The unique ID of the discovery job (job-{uuid4} format).
	JobID *string `json:"job_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCancelDiscoverOptions : Instantiate CancelDiscoverOptions
func (*BrsMigrationV1) NewCancelDiscoverOptions(brsInstance string, migrationID string, jobID string) *CancelDiscoverOptions {
	return &CancelDiscoverOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		JobID: core.StringPtr(jobID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CancelDiscoverOptions) SetBrsInstance(brsInstance string) *CancelDiscoverOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CancelDiscoverOptions) SetMigrationID(migrationID string) *CancelDiscoverOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetJobID : Allow user to set JobID
func (_options *CancelDiscoverOptions) SetJobID(jobID string) *CancelDiscoverOptions {
	_options.JobID = core.StringPtr(jobID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CancelDiscoverOptions) SetHeaders(param map[string]string) *CancelDiscoverOptions {
	options.Headers = param
	return options
}

// CancelWorkloadRunOptions : The CancelWorkloadRun options.
type CancelWorkloadRunOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// The migration service run ID (run-{uuid4} format).
	RunID *string `json:"run_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCancelWorkloadRunOptions : Instantiate CancelWorkloadRunOptions
func (*BrsMigrationV1) NewCancelWorkloadRunOptions(brsInstance string, migrationID string, workloadID string, runID string) *CancelWorkloadRunOptions {
	return &CancelWorkloadRunOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		RunID: core.StringPtr(runID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CancelWorkloadRunOptions) SetBrsInstance(brsInstance string) *CancelWorkloadRunOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CancelWorkloadRunOptions) SetMigrationID(migrationID string) *CancelWorkloadRunOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *CancelWorkloadRunOptions) SetWorkloadID(workloadID string) *CancelWorkloadRunOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetRunID : Allow user to set RunID
func (_options *CancelWorkloadRunOptions) SetRunID(runID string) *CancelWorkloadRunOptions {
	_options.RunID = core.StringPtr(runID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CancelWorkloadRunOptions) SetHeaders(param map[string]string) *CancelWorkloadRunOptions {
	options.Headers = param
	return options
}

// CompleteWorkloadOptions : The CompleteWorkload options.
type CompleteWorkloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// When `true`, deletes the original source servers and volumes. This cannot be undone.
	DeleteSourceResources *bool `json:"delete_source_resources,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCompleteWorkloadOptions : Instantiate CompleteWorkloadOptions
func (*BrsMigrationV1) NewCompleteWorkloadOptions(brsInstance string, migrationID string, workloadID string) *CompleteWorkloadOptions {
	return &CompleteWorkloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CompleteWorkloadOptions) SetBrsInstance(brsInstance string) *CompleteWorkloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CompleteWorkloadOptions) SetMigrationID(migrationID string) *CompleteWorkloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *CompleteWorkloadOptions) SetWorkloadID(workloadID string) *CompleteWorkloadOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetDeleteSourceResources : Allow user to set DeleteSourceResources
func (_options *CompleteWorkloadOptions) SetDeleteSourceResources(deleteSourceResources bool) *CompleteWorkloadOptions {
	_options.DeleteSourceResources = core.BoolPtr(deleteSourceResources)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CompleteWorkloadOptions) SetHeaders(param map[string]string) *CompleteWorkloadOptions {
	options.Headers = param
	return options
}

// CreateDiscoverOptions : The CreateDiscover options.
type CreateDiscoverOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Infrastructure environment to discover.
	Env *string `json:"env" validate:"required"`

	// Location to discover. For `env=classic`: a Classic Infrastructure datacenter code (three letters and two digits,
	// e.g. `dal10`, `wdc07`). For `env=vpc`: a VPC availability zone (e.g. `us-south-1`, `eu-de-2`). The format must match
	// `env`; a Classic datacenter with `env=vpc`, or a VPC zone with `env=classic`, returns 400.
	Location *string `json:"location" validate:"required"`

	// VPC resource ID scoping discovery to a specific VPC. Required when `env=vpc`; must not be provided when
	// `env=classic`.
	VpcID *string `json:"vpc_id,omitempty"`

	// CRN of an IAM trusted profile in the account that owns the Classic resources. Required when `env=classic`; not
	// allowed when `env=vpc`. Expected form: `crn:v1:bluemix:public:iam-identity::a/<account-id>::profile:Profile-<uuid>`.
	// The profile must trust this BRS service instance and have these Classic permissions: View Virtual Server Details,
	// View Hardware Details, and Storage Manage. No secret is stored.
	CredentialsCrn *string `json:"credentials_crn,omitempty"`

	// Compute type filter for a discovery job.
	Compute *DiscoverJobPrototypeCompute `json:"compute,omitempty"`

	// Storage type filter for a discovery job.
	Storage *DiscoverJobPrototypeStorage `json:"storage,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateDiscoverOptions.Env property.
// Infrastructure environment to discover.
const (
	CreateDiscoverOptions_Env_Classic = "classic"
	CreateDiscoverOptions_Env_Vpc = "vpc"
)

// NewCreateDiscoverOptions : Instantiate CreateDiscoverOptions
func (*BrsMigrationV1) NewCreateDiscoverOptions(brsInstance string, migrationID string, env string, location string) *CreateDiscoverOptions {
	return &CreateDiscoverOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		Env: core.StringPtr(env),
		Location: core.StringPtr(location),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CreateDiscoverOptions) SetBrsInstance(brsInstance string) *CreateDiscoverOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CreateDiscoverOptions) SetMigrationID(migrationID string) *CreateDiscoverOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetEnv : Allow user to set Env
func (_options *CreateDiscoverOptions) SetEnv(env string) *CreateDiscoverOptions {
	_options.Env = core.StringPtr(env)
	return _options
}

// SetLocation : Allow user to set Location
func (_options *CreateDiscoverOptions) SetLocation(location string) *CreateDiscoverOptions {
	_options.Location = core.StringPtr(location)
	return _options
}

// SetVpcID : Allow user to set VpcID
func (_options *CreateDiscoverOptions) SetVpcID(vpcID string) *CreateDiscoverOptions {
	_options.VpcID = core.StringPtr(vpcID)
	return _options
}

// SetCredentialsCrn : Allow user to set CredentialsCrn
func (_options *CreateDiscoverOptions) SetCredentialsCrn(credentialsCrn string) *CreateDiscoverOptions {
	_options.CredentialsCrn = core.StringPtr(credentialsCrn)
	return _options
}

// SetCompute : Allow user to set Compute
func (_options *CreateDiscoverOptions) SetCompute(compute *DiscoverJobPrototypeCompute) *CreateDiscoverOptions {
	_options.Compute = compute
	return _options
}

// SetStorage : Allow user to set Storage
func (_options *CreateDiscoverOptions) SetStorage(storage *DiscoverJobPrototypeStorage) *CreateDiscoverOptions {
	_options.Storage = storage
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateDiscoverOptions) SetHeaders(param map[string]string) *CreateDiscoverOptions {
	options.Headers = param
	return options
}

// CreateMigrationOptions : The CreateMigration options.
type CreateMigrationOptions struct {
	// Human-readable name for this migration project.
	Name *string `json:"name" validate:"required"`

	// CRN of the IBM Cloud Backup and Recovery instance backing this migration.
	BrsCrn *string `json:"brs_crn" validate:"required"`

	// Optional human-readable description of this migration.
	Description *string `json:"description,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateMigrationOptions : Instantiate CreateMigrationOptions
func (*BrsMigrationV1) NewCreateMigrationOptions(name string, brsCrn string) *CreateMigrationOptions {
	return &CreateMigrationOptions{
		Name: core.StringPtr(name),
		BrsCrn: core.StringPtr(brsCrn),
	}
}

// SetName : Allow user to set Name
func (_options *CreateMigrationOptions) SetName(name string) *CreateMigrationOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetBrsCrn : Allow user to set BrsCrn
func (_options *CreateMigrationOptions) SetBrsCrn(brsCrn string) *CreateMigrationOptions {
	_options.BrsCrn = core.StringPtr(brsCrn)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *CreateMigrationOptions) SetDescription(description string) *CreateMigrationOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateMigrationOptions) SetHeaders(param map[string]string) *CreateMigrationOptions {
	options.Headers = param
	return options
}

// CreateWorkloadOptions : The CreateWorkload options.
type CreateWorkloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// One or more source-to-destination host mappings with data specifications.
	Payloads []WorkloadPayloadMappingInput `json:"payloads" validate:"required"`

	// Optional human-readable name for the workload.
	Name *string `json:"name,omitempty"`

	// Migration type. Determines the allowed source and destination host environments.
	WorkloadType *string `json:"workload_type,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateWorkloadOptions.WorkloadType property.
// Migration type. Determines the allowed source and destination host environments.
const (
	CreateWorkloadOptions_WorkloadType_ClassicToVpc = "classic_to_vpc"
	CreateWorkloadOptions_WorkloadType_VpcToVpc = "vpc_to_vpc"
)

// NewCreateWorkloadOptions : Instantiate CreateWorkloadOptions
func (*BrsMigrationV1) NewCreateWorkloadOptions(brsInstance string, migrationID string, payloads []WorkloadPayloadMappingInput) *CreateWorkloadOptions {
	return &CreateWorkloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		Payloads: payloads,
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CreateWorkloadOptions) SetBrsInstance(brsInstance string) *CreateWorkloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CreateWorkloadOptions) SetMigrationID(migrationID string) *CreateWorkloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetPayloads : Allow user to set Payloads
func (_options *CreateWorkloadOptions) SetPayloads(payloads []WorkloadPayloadMappingInput) *CreateWorkloadOptions {
	_options.Payloads = payloads
	return _options
}

// SetName : Allow user to set Name
func (_options *CreateWorkloadOptions) SetName(name string) *CreateWorkloadOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetWorkloadType : Allow user to set WorkloadType
func (_options *CreateWorkloadOptions) SetWorkloadType(workloadType string) *CreateWorkloadOptions {
	_options.WorkloadType = core.StringPtr(workloadType)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateWorkloadOptions) SetHeaders(param map[string]string) *CreateWorkloadOptions {
	options.Headers = param
	return options
}

// CreateWorkloadPayloadOptions : The CreateWorkloadPayload options.
type CreateWorkloadPayloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Migration service ID of the source host.
	SourceHostID *string `json:"source_host_id" validate:"required"`

	// Migration service ID of the destination host.
	DestinationHostID *string `json:"destination_host_id" validate:"required"`

	// One or more data specifications for this payload.
	DataSpecs []DataSpec `json:"data_specs" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewCreateWorkloadPayloadOptions : Instantiate CreateWorkloadPayloadOptions
func (*BrsMigrationV1) NewCreateWorkloadPayloadOptions(brsInstance string, migrationID string, workloadID string, sourceHostID string, destinationHostID string, dataSpecs []DataSpec) *CreateWorkloadPayloadOptions {
	return &CreateWorkloadPayloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		SourceHostID: core.StringPtr(sourceHostID),
		DestinationHostID: core.StringPtr(destinationHostID),
		DataSpecs: dataSpecs,
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CreateWorkloadPayloadOptions) SetBrsInstance(brsInstance string) *CreateWorkloadPayloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CreateWorkloadPayloadOptions) SetMigrationID(migrationID string) *CreateWorkloadPayloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *CreateWorkloadPayloadOptions) SetWorkloadID(workloadID string) *CreateWorkloadPayloadOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetSourceHostID : Allow user to set SourceHostID
func (_options *CreateWorkloadPayloadOptions) SetSourceHostID(sourceHostID string) *CreateWorkloadPayloadOptions {
	_options.SourceHostID = core.StringPtr(sourceHostID)
	return _options
}

// SetDestinationHostID : Allow user to set DestinationHostID
func (_options *CreateWorkloadPayloadOptions) SetDestinationHostID(destinationHostID string) *CreateWorkloadPayloadOptions {
	_options.DestinationHostID = core.StringPtr(destinationHostID)
	return _options
}

// SetDataSpecs : Allow user to set DataSpecs
func (_options *CreateWorkloadPayloadOptions) SetDataSpecs(dataSpecs []DataSpec) *CreateWorkloadPayloadOptions {
	_options.DataSpecs = dataSpecs
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateWorkloadPayloadOptions) SetHeaders(param map[string]string) *CreateWorkloadPayloadOptions {
	options.Headers = param
	return options
}

// CreateWorkloadRunOptions : The CreateWorkloadRun options.
type CreateWorkloadRunOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Type of backup to execute.
	BackupType *string `json:"backup_type" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the CreateWorkloadRunOptions.BackupType property.
// Type of backup to execute.
const (
	CreateWorkloadRunOptions_BackupType_Full = "full"
	CreateWorkloadRunOptions_BackupType_Incremental = "incremental"
)

// NewCreateWorkloadRunOptions : Instantiate CreateWorkloadRunOptions
func (*BrsMigrationV1) NewCreateWorkloadRunOptions(brsInstance string, migrationID string, workloadID string, backupType string) *CreateWorkloadRunOptions {
	return &CreateWorkloadRunOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		BackupType: core.StringPtr(backupType),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *CreateWorkloadRunOptions) SetBrsInstance(brsInstance string) *CreateWorkloadRunOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *CreateWorkloadRunOptions) SetMigrationID(migrationID string) *CreateWorkloadRunOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *CreateWorkloadRunOptions) SetWorkloadID(workloadID string) *CreateWorkloadRunOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetBackupType : Allow user to set BackupType
func (_options *CreateWorkloadRunOptions) SetBackupType(backupType string) *CreateWorkloadRunOptions {
	_options.BackupType = core.StringPtr(backupType)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *CreateWorkloadRunOptions) SetHeaders(param map[string]string) *CreateWorkloadRunOptions {
	options.Headers = param
	return options
}

// DataPayload : A source or destination data location within a DataSpec.
type DataPayload struct {
	// Migration service `vol-*` ID of the volume.
	VolumeID *string `json:"volume_id,omitempty"`

	// Filesystem type or database engine.
	Type *string `json:"type,omitempty"`

	// OS mount path or database data directory path.
	Path *string `json:"path,omitempty"`
}

// UnmarshalDataPayload unmarshals an instance of DataPayload from the specified map of raw messages.
func UnmarshalDataPayload(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DataPayload)
	err = core.UnmarshalPrimitive(m, "volume_id", &obj.VolumeID)
	if err != nil {
		err = core.SDKErrorf(err, "", "volume_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "path", &obj.Path)
	if err != nil {
		err = core.SDKErrorf(err, "", "path-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DataSpec : One source→destination data mapping within a payload.
type DataSpec struct {
	// How this data unit is structured. Use `file_system` to migrate a file system (mount path or directory) and
	// `database` to migrate a database data directory.
	DataFormat *string `json:"data_format" validate:"required"`

	// Source data location and format for this mapping.
	Source *DataPayload `json:"source" validate:"required"`

	// Destination data location and format for this mapping.
	Destination *DataPayload `json:"destination" validate:"required"`
}

// Constants associated with the DataSpec.DataFormat property.
// How this data unit is structured. Use `file_system` to migrate a file system (mount path or directory) and `database`
// to migrate a database data directory.
const (
	DataSpec_DataFormat_Database = "database"
	DataSpec_DataFormat_FileSystem = "file_system"
)

// NewDataSpec : Instantiate DataSpec (Generic Model Constructor)
func (*BrsMigrationV1) NewDataSpec(dataFormat string, source *DataPayload, destination *DataPayload) (_model *DataSpec, err error) {
	_model = &DataSpec{
		DataFormat: core.StringPtr(dataFormat),
		Source: source,
		Destination: destination,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalDataSpec unmarshals an instance of DataSpec from the specified map of raw messages.
func UnmarshalDataSpec(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DataSpec)
	err = core.UnmarshalPrimitive(m, "data_format", &obj.DataFormat)
	if err != nil {
		err = core.SDKErrorf(err, "", "data_format-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "source", &obj.Source, UnmarshalDataPayload)
	if err != nil {
		err = core.SDKErrorf(err, "", "source-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "destination", &obj.Destination, UnmarshalDataPayload)
	if err != nil {
		err = core.SDKErrorf(err, "", "destination-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DeleteMigrationOptions : The DeleteMigration options.
type DeleteMigrationOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteMigrationOptions : Instantiate DeleteMigrationOptions
func (*BrsMigrationV1) NewDeleteMigrationOptions(brsInstance string, migrationID string) *DeleteMigrationOptions {
	return &DeleteMigrationOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *DeleteMigrationOptions) SetBrsInstance(brsInstance string) *DeleteMigrationOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *DeleteMigrationOptions) SetMigrationID(migrationID string) *DeleteMigrationOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteMigrationOptions) SetHeaders(param map[string]string) *DeleteMigrationOptions {
	options.Headers = param
	return options
}

// DeleteWorkloadOptions : The DeleteWorkload options.
type DeleteWorkloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteWorkloadOptions : Instantiate DeleteWorkloadOptions
func (*BrsMigrationV1) NewDeleteWorkloadOptions(brsInstance string, migrationID string, workloadID string) *DeleteWorkloadOptions {
	return &DeleteWorkloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *DeleteWorkloadOptions) SetBrsInstance(brsInstance string) *DeleteWorkloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *DeleteWorkloadOptions) SetMigrationID(migrationID string) *DeleteWorkloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *DeleteWorkloadOptions) SetWorkloadID(workloadID string) *DeleteWorkloadOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteWorkloadOptions) SetHeaders(param map[string]string) *DeleteWorkloadOptions {
	options.Headers = param
	return options
}

// DeleteWorkloadPayloadOptions : The DeleteWorkloadPayload options.
type DeleteWorkloadPayloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// The migration service payload ID (pl-{uuid4} format).
	PayloadID *string `json:"payload_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteWorkloadPayloadOptions : Instantiate DeleteWorkloadPayloadOptions
func (*BrsMigrationV1) NewDeleteWorkloadPayloadOptions(brsInstance string, migrationID string, workloadID string, payloadID string) *DeleteWorkloadPayloadOptions {
	return &DeleteWorkloadPayloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		PayloadID: core.StringPtr(payloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *DeleteWorkloadPayloadOptions) SetBrsInstance(brsInstance string) *DeleteWorkloadPayloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *DeleteWorkloadPayloadOptions) SetMigrationID(migrationID string) *DeleteWorkloadPayloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *DeleteWorkloadPayloadOptions) SetWorkloadID(workloadID string) *DeleteWorkloadPayloadOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetPayloadID : Allow user to set PayloadID
func (_options *DeleteWorkloadPayloadOptions) SetPayloadID(payloadID string) *DeleteWorkloadPayloadOptions {
	_options.PayloadID = core.StringPtr(payloadID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteWorkloadPayloadOptions) SetHeaders(param map[string]string) *DeleteWorkloadPayloadOptions {
	options.Headers = param
	return options
}

// DeleteWorkloadScheduleOptions : The DeleteWorkloadSchedule options.
type DeleteWorkloadScheduleOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewDeleteWorkloadScheduleOptions : Instantiate DeleteWorkloadScheduleOptions
func (*BrsMigrationV1) NewDeleteWorkloadScheduleOptions(brsInstance string, migrationID string, workloadID string) *DeleteWorkloadScheduleOptions {
	return &DeleteWorkloadScheduleOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *DeleteWorkloadScheduleOptions) SetBrsInstance(brsInstance string) *DeleteWorkloadScheduleOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *DeleteWorkloadScheduleOptions) SetMigrationID(migrationID string) *DeleteWorkloadScheduleOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *DeleteWorkloadScheduleOptions) SetWorkloadID(workloadID string) *DeleteWorkloadScheduleOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *DeleteWorkloadScheduleOptions) SetHeaders(param map[string]string) *DeleteWorkloadScheduleOptions {
	options.Headers = param
	return options
}

// DiscoverJob : Current state and summary counts of a discovery job.
type DiscoverJob struct {
	// Unique discovery job ID (job-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Infrastructure environment being discovered.
	Env *string `json:"env" validate:"required"`

	// Current lifecycle state of the discovery job.
	State *string `json:"state" validate:"required"`

	// Location scope used for this discovery job (datacenter or zone).
	Location *string `json:"location" validate:"required"`

	// VPC ID used to scope discovery. Present for env=vpc only.
	VpcID *string `json:"vpc_id,omitempty"`

	// Start of the time window used for this discovery run.
	StartTime *strfmt.DateTime `json:"start_time,omitempty"`

	// End of the time window used for this discovery run.
	EndTime *strfmt.DateTime `json:"end_time,omitempty"`

	// Status or error message. For a completed Classic job, may include a warning when a resource type returned nothing,
	// which can mean the trusted profile lacks the related permission.
	Message *string `json:"message,omitempty"`

	// Counts of discovered resources by compute and storage type.
	Summary *DiscoverJobSummary `json:"summary,omitempty"`
}

// Constants associated with the DiscoverJob.Env property.
// Infrastructure environment being discovered.
const (
	DiscoverJob_Env_Classic = "classic"
	DiscoverJob_Env_Vpc = "vpc"
)

// Constants associated with the DiscoverJob.State property.
// Current lifecycle state of the discovery job.
const (
	DiscoverJob_State_Canceled = "canceled"
	DiscoverJob_State_Completed = "completed"
	DiscoverJob_State_Failed = "failed"
	DiscoverJob_State_Pending = "pending"
	DiscoverJob_State_Running = "running"
)

// UnmarshalDiscoverJob unmarshals an instance of DiscoverJob from the specified map of raw messages.
func UnmarshalDiscoverJob(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJob)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "env", &obj.Env)
	if err != nil {
		err = core.SDKErrorf(err, "", "env-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "location", &obj.Location)
	if err != nil {
		err = core.SDKErrorf(err, "", "location-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_id", &obj.VpcID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "start_time", &obj.StartTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "start_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "end_time", &obj.EndTime)
	if err != nil {
		err = core.SDKErrorf(err, "", "end_time-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "summary", &obj.Summary, UnmarshalDiscoverJobSummary)
	if err != nil {
		err = core.SDKErrorf(err, "", "summary-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobAccepted : Returned immediately when a discovery job is accepted.
type DiscoverJobAccepted struct {
	// Unique ID of the discovery job (job-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Infrastructure environment being discovered.
	Env *string `json:"env" validate:"required"`

	// Initial lifecycle state of the discovery job.
	State *string `json:"state" validate:"required"`

	// Location scope used for this discovery job (datacenter or zone).
	Location *string `json:"location" validate:"required"`

	// VPC ID used to scope discovery. Present for env=vpc only.
	VpcID *string `json:"vpc_id,omitempty"`
}

// Constants associated with the DiscoverJobAccepted.Env property.
// Infrastructure environment being discovered.
const (
	DiscoverJobAccepted_Env_Classic = "classic"
	DiscoverJobAccepted_Env_Vpc = "vpc"
)

// Constants associated with the DiscoverJobAccepted.State property.
// Initial lifecycle state of the discovery job.
const (
	DiscoverJobAccepted_State_Canceled = "canceled"
	DiscoverJobAccepted_State_Completed = "completed"
	DiscoverJobAccepted_State_Failed = "failed"
	DiscoverJobAccepted_State_Pending = "pending"
	DiscoverJobAccepted_State_Running = "running"
)

// UnmarshalDiscoverJobAccepted unmarshals an instance of DiscoverJobAccepted from the specified map of raw messages.
func UnmarshalDiscoverJobAccepted(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobAccepted)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "env", &obj.Env)
	if err != nil {
		err = core.SDKErrorf(err, "", "env-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "location", &obj.Location)
	if err != nil {
		err = core.SDKErrorf(err, "", "location-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_id", &obj.VpcID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobCollection : A paginated collection of discovery jobs.
type DiscoverJobCollection struct {
	// Discovery jobs on this page.
	Discover []DiscoverJob `json:"discover" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalDiscoverJobCollection unmarshals an instance of DiscoverJobCollection from the specified map of raw messages.
func UnmarshalDiscoverJobCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobCollection)
	err = core.UnmarshalModel(m, "discover", &obj.Discover, UnmarshalDiscoverJob)
	if err != nil {
		err = core.SDKErrorf(err, "", "discover-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *DiscoverJobCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// DiscoverJobComputeCounts : Compute resource counts by type.
type DiscoverJobComputeCounts struct {
	// Number of Virtual Server Instances discovered.
	VirtualServer *int64 `json:"virtual_server,omitempty"`

	// Number of bare metal servers discovered.
	BareMetal *int64 `json:"bare_metal,omitempty"`
}

// UnmarshalDiscoverJobComputeCounts unmarshals an instance of DiscoverJobComputeCounts from the specified map of raw messages.
func UnmarshalDiscoverJobComputeCounts(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobComputeCounts)
	err = core.UnmarshalPrimitive(m, "virtual_server", &obj.VirtualServer)
	if err != nil {
		err = core.SDKErrorf(err, "", "virtual_server-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bare_metal", &obj.BareMetal)
	if err != nil {
		err = core.SDKErrorf(err, "", "bare_metal-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobPrototypeCompute : Compute type filter for a discovery job.
type DiscoverJobPrototypeCompute struct {
	// Compute types to include. Omit to include all types.
	Types []string `json:"types,omitempty"`
}

// Constants associated with the DiscoverJobPrototypeCompute.Types property.
const (
	DiscoverJobPrototypeCompute_Types_BareMetal = "bare_metal"
	DiscoverJobPrototypeCompute_Types_VirtualServer = "virtual_server"
)

// UnmarshalDiscoverJobPrototypeCompute unmarshals an instance of DiscoverJobPrototypeCompute from the specified map of raw messages.
func UnmarshalDiscoverJobPrototypeCompute(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobPrototypeCompute)
	err = core.UnmarshalPrimitive(m, "types", &obj.Types)
	if err != nil {
		err = core.SDKErrorf(err, "", "types-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobPrototypeStorage : Storage type filter for a discovery job.
type DiscoverJobPrototypeStorage struct {
	// Storage types to include. Omit to include all types.
	Types []string `json:"types,omitempty"`
}

// Constants associated with the DiscoverJobPrototypeStorage.Types property.
const (
	DiscoverJobPrototypeStorage_Types_Block = "block"
	DiscoverJobPrototypeStorage_Types_File = "file"
	DiscoverJobPrototypeStorage_Types_Local = "local"
	DiscoverJobPrototypeStorage_Types_San = "san"
)

// UnmarshalDiscoverJobPrototypeStorage unmarshals an instance of DiscoverJobPrototypeStorage from the specified map of raw messages.
func UnmarshalDiscoverJobPrototypeStorage(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobPrototypeStorage)
	err = core.UnmarshalPrimitive(m, "types", &obj.Types)
	if err != nil {
		err = core.SDKErrorf(err, "", "types-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobStorageCounts : Storage volume counts by type.
type DiscoverJobStorageCounts struct {
	// Number of block volumes discovered.
	Block *int64 `json:"block,omitempty"`

	// Number of file shares discovered.
	File *int64 `json:"file,omitempty"`

	// Number of SAN volumes discovered (Classic only).
	San *int64 `json:"san,omitempty"`

	// Number of local disks discovered.
	Local *int64 `json:"local,omitempty"`
}

// UnmarshalDiscoverJobStorageCounts unmarshals an instance of DiscoverJobStorageCounts from the specified map of raw messages.
func UnmarshalDiscoverJobStorageCounts(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobStorageCounts)
	err = core.UnmarshalPrimitive(m, "block", &obj.Block)
	if err != nil {
		err = core.SDKErrorf(err, "", "block-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "file", &obj.File)
	if err != nil {
		err = core.SDKErrorf(err, "", "file-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "san", &obj.San)
	if err != nil {
		err = core.SDKErrorf(err, "", "san-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "local", &obj.Local)
	if err != nil {
		err = core.SDKErrorf(err, "", "local-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// DiscoverJobSummary : Counts of discovered resources by compute and storage type.
type DiscoverJobSummary struct {
	// Total number of compute resources discovered.
	Total *int64 `json:"total,omitempty"`

	// Compute resource counts by type.
	Compute *DiscoverJobComputeCounts `json:"compute,omitempty"`

	// Storage volume counts by type.
	Storage *DiscoverJobStorageCounts `json:"storage,omitempty"`
}

// UnmarshalDiscoverJobSummary unmarshals an instance of DiscoverJobSummary from the specified map of raw messages.
func UnmarshalDiscoverJobSummary(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(DiscoverJobSummary)
	err = core.UnmarshalPrimitive(m, "total", &obj.Total)
	if err != nil {
		err = core.SDKErrorf(err, "", "total-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "compute", &obj.Compute, UnmarshalDiscoverJobComputeCounts)
	if err != nil {
		err = core.SDKErrorf(err, "", "compute-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "storage", &obj.Storage, UnmarshalDiscoverJobStorageCounts)
	if err != nil {
		err = core.SDKErrorf(err, "", "storage-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ExtendedRetentionPolicy : An additional retention rule applied on top of regular retention.
type ExtendedRetentionPolicy struct {
	// Frequency at which the extended retention rule applies.
	Schedule *ExtendedRetentionSchedule `json:"schedule" validate:"required"`

	// Specifies how long backup snapshots are retained.
	Retention *Retention `json:"retention" validate:"required"`

	// The backup run type this extended retention applies to.
	RunType *string `json:"run_type" validate:"required"`
}

// Constants associated with the ExtendedRetentionPolicy.RunType property.
// The backup run type this extended retention applies to.
const (
	ExtendedRetentionPolicy_RunType_Full = "full"
	ExtendedRetentionPolicy_RunType_Log = "log"
	ExtendedRetentionPolicy_RunType_Regular = "regular"
	ExtendedRetentionPolicy_RunType_StorageArraySnapshot = "storage_array_snapshot"
	ExtendedRetentionPolicy_RunType_System = "system"
)

// NewExtendedRetentionPolicy : Instantiate ExtendedRetentionPolicy (Generic Model Constructor)
func (*BrsMigrationV1) NewExtendedRetentionPolicy(schedule *ExtendedRetentionSchedule, retention *Retention, runType string) (_model *ExtendedRetentionPolicy, err error) {
	_model = &ExtendedRetentionPolicy{
		Schedule: schedule,
		Retention: retention,
		RunType: core.StringPtr(runType),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalExtendedRetentionPolicy unmarshals an instance of ExtendedRetentionPolicy from the specified map of raw messages.
func UnmarshalExtendedRetentionPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ExtendedRetentionPolicy)
	err = core.UnmarshalModel(m, "schedule", &obj.Schedule, UnmarshalExtendedRetentionSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "retention", &obj.Retention, UnmarshalRetention)
	if err != nil {
		err = core.SDKErrorf(err, "", "retention-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "run_type", &obj.RunType)
	if err != nil {
		err = core.SDKErrorf(err, "", "run_type-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ExtendedRetentionSchedule : Frequency at which the extended retention rule applies.
type ExtendedRetentionSchedule struct {
	// Schedule unit for extended retention.
	Unit *string `json:"unit" validate:"required"`

	// Multiplier applied to the unit.
	Frequency *int64 `json:"frequency,omitempty"`
}

// Constants associated with the ExtendedRetentionSchedule.Unit property.
// Schedule unit for extended retention.
const (
	ExtendedRetentionSchedule_Unit_Days = "days"
	ExtendedRetentionSchedule_Unit_Hours = "hours"
	ExtendedRetentionSchedule_Unit_Months = "months"
	ExtendedRetentionSchedule_Unit_Runs = "runs"
	ExtendedRetentionSchedule_Unit_Weeks = "weeks"
	ExtendedRetentionSchedule_Unit_Years = "years"
)

// NewExtendedRetentionSchedule : Instantiate ExtendedRetentionSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewExtendedRetentionSchedule(unit string) (_model *ExtendedRetentionSchedule, err error) {
	_model = &ExtendedRetentionSchedule{
		Unit: core.StringPtr(unit),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalExtendedRetentionSchedule unmarshals an instance of ExtendedRetentionSchedule from the specified map of raw messages.
func UnmarshalExtendedRetentionSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(ExtendedRetentionSchedule)
	err = core.UnmarshalPrimitive(m, "unit", &obj.Unit)
	if err != nil {
		err = core.SDKErrorf(err, "", "unit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "frequency", &obj.Frequency)
	if err != nil {
		err = core.SDKErrorf(err, "", "frequency-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FrequencySchedule : A simple multiplier schedule — repeat every N units.
type FrequencySchedule struct {
	// How many units between each run.
	Frequency *int64 `json:"frequency" validate:"required"`
}

// NewFrequencySchedule : Instantiate FrequencySchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewFrequencySchedule(frequency int64) (_model *FrequencySchedule, err error) {
	_model = &FrequencySchedule{
		Frequency: core.Int64Ptr(frequency),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalFrequencySchedule unmarshals an instance of FrequencySchedule from the specified map of raw messages.
func UnmarshalFrequencySchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FrequencySchedule)
	err = core.UnmarshalPrimitive(m, "frequency", &obj.Frequency)
	if err != nil {
		err = core.SDKErrorf(err, "", "frequency-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FullBackupPolicy : Specifies full backup schedule settings.
type FullBackupPolicy struct {
	// Defines when full backup runs are started. Provide the sub-schedule that matches `unit`: `days` → `day_schedule`,
	// `weeks` → `week_schedule` (with at least one day), `months` → `month_schedule`, `years` → `year_schedule`.
	Schedule *FullSchedule `json:"schedule,omitempty"`
}

// UnmarshalFullBackupPolicy unmarshals an instance of FullBackupPolicy from the specified map of raw messages.
func UnmarshalFullBackupPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FullBackupPolicy)
	err = core.UnmarshalModel(m, "schedule", &obj.Schedule, UnmarshalFullSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// FullSchedule : Defines when full backup runs are started. Provide the sub-schedule that matches `unit`: `days` → `day_schedule`,
// `weeks` → `week_schedule` (with at least one day), `months` → `month_schedule`, `years` → `year_schedule`.
type FullSchedule struct {
	// Frequency unit for the full backup schedule.
	Unit *string `json:"unit" validate:"required"`

	// A simple multiplier schedule — repeat every N units.
	DaySchedule *FrequencySchedule `json:"day_schedule,omitempty"`

	// Runs on specific days of the week. At least one day must be specified.
	WeekSchedule *WeekSchedule `json:"week_schedule,omitempty"`

	// Runs on a specific week and day within a month, or on a fixed day-of-month. Use `week_of_month` + `day_of_week` for
	// a week-relative run (e.g. "first Sunday"), or `day_of_month` alone for a fixed calendar date. These two forms are
	// mutually exclusive; `day_of_month` takes precedence when both are supplied.
	MonthSchedule *MonthSchedule `json:"month_schedule,omitempty"`

	// Runs on the first or last day of the year.
	YearSchedule *YearSchedule `json:"year_schedule,omitempty"`
}

// Constants associated with the FullSchedule.Unit property.
// Frequency unit for the full backup schedule.
const (
	FullSchedule_Unit_Days = "days"
	FullSchedule_Unit_Months = "months"
	FullSchedule_Unit_Weeks = "weeks"
	FullSchedule_Unit_Years = "years"
)

// NewFullSchedule : Instantiate FullSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewFullSchedule(unit string) (_model *FullSchedule, err error) {
	_model = &FullSchedule{
		Unit: core.StringPtr(unit),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalFullSchedule unmarshals an instance of FullSchedule from the specified map of raw messages.
func UnmarshalFullSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(FullSchedule)
	err = core.UnmarshalPrimitive(m, "unit", &obj.Unit)
	if err != nil {
		err = core.SDKErrorf(err, "", "unit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "day_schedule", &obj.DaySchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "week_schedule", &obj.WeekSchedule, UnmarshalWeekSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "week_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "month_schedule", &obj.MonthSchedule, UnmarshalMonthSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "month_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "year_schedule", &obj.YearSchedule, UnmarshalYearSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "year_schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// GetDiscoverOptions : The GetDiscover options.
type GetDiscoverOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The unique ID of the discovery job (job-{uuid4} format).
	JobID *string `json:"job_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetDiscoverOptions : Instantiate GetDiscoverOptions
func (*BrsMigrationV1) NewGetDiscoverOptions(brsInstance string, migrationID string, jobID string) *GetDiscoverOptions {
	return &GetDiscoverOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		JobID: core.StringPtr(jobID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetDiscoverOptions) SetBrsInstance(brsInstance string) *GetDiscoverOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetDiscoverOptions) SetMigrationID(migrationID string) *GetDiscoverOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetJobID : Allow user to set JobID
func (_options *GetDiscoverOptions) SetJobID(jobID string) *GetDiscoverOptions {
	_options.JobID = core.StringPtr(jobID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetDiscoverOptions) SetHeaders(param map[string]string) *GetDiscoverOptions {
	options.Headers = param
	return options
}

// GetHostOptions : The GetHost options.
type GetHostOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service host ID (host-{uuid4} format).
	HostID *string `json:"host_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetHostOptions : Instantiate GetHostOptions
func (*BrsMigrationV1) NewGetHostOptions(brsInstance string, migrationID string, hostID string) *GetHostOptions {
	return &GetHostOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		HostID: core.StringPtr(hostID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetHostOptions) SetBrsInstance(brsInstance string) *GetHostOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetHostOptions) SetMigrationID(migrationID string) *GetHostOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetHostID : Allow user to set HostID
func (_options *GetHostOptions) SetHostID(hostID string) *GetHostOptions {
	_options.HostID = core.StringPtr(hostID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetHostOptions) SetHeaders(param map[string]string) *GetHostOptions {
	options.Headers = param
	return options
}

// GetHostStatusOptions : The GetHostStatus options.
type GetHostStatusOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service host ID (host-{uuid4} format).
	HostID *string `json:"host_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetHostStatusOptions : Instantiate GetHostStatusOptions
func (*BrsMigrationV1) NewGetHostStatusOptions(brsInstance string, migrationID string, hostID string) *GetHostStatusOptions {
	return &GetHostStatusOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		HostID: core.StringPtr(hostID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetHostStatusOptions) SetBrsInstance(brsInstance string) *GetHostStatusOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetHostStatusOptions) SetMigrationID(migrationID string) *GetHostStatusOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetHostID : Allow user to set HostID
func (_options *GetHostStatusOptions) SetHostID(hostID string) *GetHostStatusOptions {
	_options.HostID = core.StringPtr(hostID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetHostStatusOptions) SetHeaders(param map[string]string) *GetHostStatusOptions {
	options.Headers = param
	return options
}

// GetMigrationOptions : The GetMigration options.
type GetMigrationOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetMigrationOptions : Instantiate GetMigrationOptions
func (*BrsMigrationV1) NewGetMigrationOptions(brsInstance string, migrationID string) *GetMigrationOptions {
	return &GetMigrationOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetMigrationOptions) SetBrsInstance(brsInstance string) *GetMigrationOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetMigrationOptions) SetMigrationID(migrationID string) *GetMigrationOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetMigrationOptions) SetHeaders(param map[string]string) *GetMigrationOptions {
	options.Headers = param
	return options
}

// GetVolumeOptions : The GetVolume options.
type GetVolumeOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service volume ID (vol-{uuid4} format).
	VolumeID *string `json:"volume_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetVolumeOptions : Instantiate GetVolumeOptions
func (*BrsMigrationV1) NewGetVolumeOptions(brsInstance string, migrationID string, volumeID string) *GetVolumeOptions {
	return &GetVolumeOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		VolumeID: core.StringPtr(volumeID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetVolumeOptions) SetBrsInstance(brsInstance string) *GetVolumeOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetVolumeOptions) SetMigrationID(migrationID string) *GetVolumeOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetVolumeID : Allow user to set VolumeID
func (_options *GetVolumeOptions) SetVolumeID(volumeID string) *GetVolumeOptions {
	_options.VolumeID = core.StringPtr(volumeID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetVolumeOptions) SetHeaders(param map[string]string) *GetVolumeOptions {
	options.Headers = param
	return options
}

// GetWorkloadOptions : The GetWorkload options.
type GetWorkloadOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetWorkloadOptions : Instantiate GetWorkloadOptions
func (*BrsMigrationV1) NewGetWorkloadOptions(brsInstance string, migrationID string, workloadID string) *GetWorkloadOptions {
	return &GetWorkloadOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetWorkloadOptions) SetBrsInstance(brsInstance string) *GetWorkloadOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetWorkloadOptions) SetMigrationID(migrationID string) *GetWorkloadOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *GetWorkloadOptions) SetWorkloadID(workloadID string) *GetWorkloadOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetWorkloadOptions) SetHeaders(param map[string]string) *GetWorkloadOptions {
	options.Headers = param
	return options
}

// GetWorkloadRunOptions : The GetWorkloadRun options.
type GetWorkloadRunOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// The migration service run ID (run-{uuid4} format).
	RunID *string `json:"run_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetWorkloadRunOptions : Instantiate GetWorkloadRunOptions
func (*BrsMigrationV1) NewGetWorkloadRunOptions(brsInstance string, migrationID string, workloadID string, runID string) *GetWorkloadRunOptions {
	return &GetWorkloadRunOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		RunID: core.StringPtr(runID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetWorkloadRunOptions) SetBrsInstance(brsInstance string) *GetWorkloadRunOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetWorkloadRunOptions) SetMigrationID(migrationID string) *GetWorkloadRunOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *GetWorkloadRunOptions) SetWorkloadID(workloadID string) *GetWorkloadRunOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetRunID : Allow user to set RunID
func (_options *GetWorkloadRunOptions) SetRunID(runID string) *GetWorkloadRunOptions {
	_options.RunID = core.StringPtr(runID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetWorkloadRunOptions) SetHeaders(param map[string]string) *GetWorkloadRunOptions {
	options.Headers = param
	return options
}

// GetWorkloadScheduleOptions : The GetWorkloadSchedule options.
type GetWorkloadScheduleOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewGetWorkloadScheduleOptions : Instantiate GetWorkloadScheduleOptions
func (*BrsMigrationV1) NewGetWorkloadScheduleOptions(brsInstance string, migrationID string, workloadID string) *GetWorkloadScheduleOptions {
	return &GetWorkloadScheduleOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *GetWorkloadScheduleOptions) SetBrsInstance(brsInstance string) *GetWorkloadScheduleOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *GetWorkloadScheduleOptions) SetMigrationID(migrationID string) *GetWorkloadScheduleOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *GetWorkloadScheduleOptions) SetWorkloadID(workloadID string) *GetWorkloadScheduleOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *GetWorkloadScheduleOptions) SetHeaders(param map[string]string) *GetWorkloadScheduleOptions {
	options.Headers = param
	return options
}

// Host : A registered compute host (Virtual Server Instance or bare metal server) in the migration service.
type Host struct {
	// Migration service host ID (host-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Whether the host is a Virtual Server Instance or bare metal server.
	Type *string `json:"type" validate:"required"`

	// Infrastructure environment this host belongs to.
	Env *string `json:"env" validate:"required"`

	// Compute details. The shape depends on `env`.
	Compute HostComputeIntf `json:"compute" validate:"required"`

	// Per-volume attachment records for this host.
	VolumeAttachments []VolumeAttachment `json:"volume_attachments" validate:"required"`

	// Set to true when the workload that includes this host has been completed.
	Migrated *bool `json:"migrated" validate:"required"`

	// Workload this host belongs to. Null if the host is not in a workload.
	WorkloadID *string `json:"workload_id,omitempty"`

	// Timestamp when this host was registered in the Migration API.
	RegisteredAt *strfmt.DateTime `json:"registered_at" validate:"required"`

	// Status of the connector agent on the host.
	Agent *HostAgent `json:"agent,omitempty"`
}

// Constants associated with the Host.Type property.
// Whether the host is a Virtual Server Instance or bare metal server.
const (
	Host_Type_BareMetal = "bare_metal"
	Host_Type_VirtualServer = "virtual_server"
)

// Constants associated with the Host.Env property.
// Infrastructure environment this host belongs to.
const (
	Host_Env_Classic = "classic"
	Host_Env_Vpc = "vpc"
)

// UnmarshalHost unmarshals an instance of Host from the specified map of raw messages.
func UnmarshalHost(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Host)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "env", &obj.Env)
	if err != nil {
		err = core.SDKErrorf(err, "", "env-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "compute", &obj.Compute, UnmarshalHostCompute)
	if err != nil {
		err = core.SDKErrorf(err, "", "compute-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "volume_attachments", &obj.VolumeAttachments, UnmarshalVolumeAttachment)
	if err != nil {
		err = core.SDKErrorf(err, "", "volume_attachments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "migrated", &obj.Migrated)
	if err != nil {
		err = core.SDKErrorf(err, "", "migrated-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workload_id", &obj.WorkloadID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workload_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "registered_at", &obj.RegisteredAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "registered_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "agent", &obj.Agent, UnmarshalHostAgent)
	if err != nil {
		err = core.SDKErrorf(err, "", "agent-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HostAgent : Status of the connector agent on the host.
type HostAgent struct {
	// `connected`: agent is reachable. `disconnected`: agent is not reachable. `unknown`: status could not be determined.
	Status *string `json:"status" validate:"required"`

	// Human-readable reason for a `disconnected` or `unknown` status.
	Message *string `json:"message,omitempty"`
}

// Constants associated with the HostAgent.Status property.
// `connected`: agent is reachable. `disconnected`: agent is not reachable. `unknown`: status could not be determined.
const (
	HostAgent_Status_Connected = "connected"
	HostAgent_Status_Disconnected = "disconnected"
	HostAgent_Status_Unknown = "unknown"
)

// UnmarshalHostAgent unmarshals an instance of HostAgent from the specified map of raw messages.
func UnmarshalHostAgent(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostAgent)
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HostAttachment : A per-host attachment record on a volume.
type HostAttachment struct {
	// Migration service host ID (host-{uuid4} format).
	HostID *string `json:"host_id" validate:"required"`

	// OS-level mount path of the volume on this host (e.g. /mnt/data).
	MountPath *string `json:"mount_path,omitempty"`

	// The filesystem type of this volume on the host (e.g. ext4, xfs, nfs4).
	Type *string `json:"type,omitempty"`

	// Block device path on this host. Present for block/local volumes; empty for file/NFS.
	BlockDevice *string `json:"block_device,omitempty"`

	// Device identifier of the volume on this host. Not present for all volume types. Populated by infrastructure
	// discovery; read-only. Must start with a letter or digit and contain only letters, digits, `-` and `_`. Classic SAN
	// and local volumes use a numeric disk slot index (0-25).
	DeviceID *string `json:"device_id,omitempty"`
}

// NewHostAttachment : Instantiate HostAttachment (Generic Model Constructor)
func (*BrsMigrationV1) NewHostAttachment(hostID string) (_model *HostAttachment, err error) {
	_model = &HostAttachment{
		HostID: core.StringPtr(hostID),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalHostAttachment unmarshals an instance of HostAttachment from the specified map of raw messages.
func UnmarshalHostAttachment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostAttachment)
	err = core.UnmarshalPrimitive(m, "host_id", &obj.HostID)
	if err != nil {
		err = core.SDKErrorf(err, "", "host_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "mount_path", &obj.MountPath)
	if err != nil {
		err = core.SDKErrorf(err, "", "mount_path-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "type", &obj.Type)
	if err != nil {
		err = core.SDKErrorf(err, "", "type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "block_device", &obj.BlockDevice)
	if err != nil {
		err = core.SDKErrorf(err, "", "block_device-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "device_id", &obj.DeviceID)
	if err != nil {
		err = core.SDKErrorf(err, "", "device_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HostCollection : A paginated collection of registered hosts.
type HostCollection struct {
	// The list of registered hosts on this page.
	Hosts []Host `json:"hosts" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalHostCollection unmarshals an instance of HostCollection from the specified map of raw messages.
func UnmarshalHostCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostCollection)
	err = core.UnmarshalModel(m, "hosts", &obj.Hosts, UnmarshalHost)
	if err != nil {
		err = core.SDKErrorf(err, "", "hosts-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *HostCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// HostCompute : Compute details. The shape depends on `env`.
// Models which "extend" this model:
// - HostComputeClassicComputeDetails
// - HostComputeVPCComputeDetails
type HostCompute struct {
	// Current power or lifecycle status.
	Status *string `json:"status,omitempty"`

	// OS family of the instance.
	OsFamily *string `json:"os_family,omitempty"`

	// GUID that uniquely identifies this instance in the infrastructure.
	GlobalIdentifier *string `json:"global_identifier,omitempty"`

	// Total network throughput in Mbps. Required on both VPC Virtual Server Instance and bare metal.
	ThroughputMbps *int64 `json:"throughput_mbps,omitempty"`

	// Public IP addresses of the host. Empty when none.
	PublicIps []string `json:"public_ips,omitempty"`

	// Display name or hostname of the instance.
	Name *string `json:"name,omitempty"`

	// Operating system image identifier.
	OsType *string `json:"os_type,omitempty"`

	// Primary IP address of the instance.
	IpAddress *string `json:"ip_address,omitempty"`

	// Instance profile name.
	Profile *string `json:"profile,omitempty"`

	// Number of virtual CPUs.
	VcpuCount *int64 `json:"vcpu_count,omitempty"`

	// Memory in gibibytes (GiB).
	MemoryGib *int64 `json:"memory_gib,omitempty"`

	// Boot image ID. Optional — VPC Virtual Server Instance only, not present on bare metal.
	ImageID *string `json:"image_id,omitempty"`

	// Classic datacenter (e.g. dal10).
	Datacenter *string `json:"datacenter,omitempty"`

	// VPC region.
	Region *string `json:"region,omitempty"`

	// VPC zone.
	Zone *string `json:"zone,omitempty"`

	// Lifecycle state of the instance.
	LifecycleState *string `json:"lifecycle_state,omitempty"`

	// Health state of the instance.
	HealthState *string `json:"health_state,omitempty"`

	// CPU architecture of the instance.
	CpuArchitecture *string `json:"cpu_architecture,omitempty"`

	// ID of the subnet the primary network interface is attached to.
	SubnetID *string `json:"subnet_id,omitempty"`

	// Security group IDs on the primary network interface. Empty array when none.
	SecurityGroups []string `json:"security_groups,omitempty"`

	// ID of the IBM Cloud resource group this instance belongs to.
	ResourceGroupID *string `json:"resource_group_id,omitempty"`

	// IBM Cloud Resource Name for this instance.
	Crn *string `json:"crn,omitempty"`

	// ID of the VPC this instance belongs to.
	VpcID *string `json:"vpc_id,omitempty"`

	// Name of the VPC.
	VpcName *string `json:"vpc_name,omitempty"`

	// Migration service `vol-*` ID of the boot volume.
	BootVolumeID *string `json:"boot_volume_id,omitempty"`
}

// Constants associated with the HostCompute.Status property.
// Current power or lifecycle status.
const (
	HostCompute_Status_Deleting = "deleting"
	HostCompute_Status_Failed = "failed"
	HostCompute_Status_Maintenance = "maintenance"
	HostCompute_Status_Pending = "pending"
	HostCompute_Status_Restarting = "restarting"
	HostCompute_Status_Running = "running"
	HostCompute_Status_Starting = "starting"
	HostCompute_Status_Stopped = "stopped"
	HostCompute_Status_Stopping = "stopping"
	HostCompute_Status_Unknown = "unknown"
)

// Constants associated with the HostCompute.OsFamily property.
// OS family of the instance.
const (
	HostCompute_OsFamily_Linux = "linux"
	HostCompute_OsFamily_Windows = "windows"
)

// Constants associated with the HostCompute.LifecycleState property.
// Lifecycle state of the instance.
const (
	HostCompute_LifecycleState_Deleting = "deleting"
	HostCompute_LifecycleState_Failed = "failed"
	HostCompute_LifecycleState_Pending = "pending"
	HostCompute_LifecycleState_Stable = "stable"
	HostCompute_LifecycleState_Suspended = "suspended"
	HostCompute_LifecycleState_Updating = "updating"
	HostCompute_LifecycleState_Waiting = "waiting"
)

// Constants associated with the HostCompute.HealthState property.
// Health state of the instance.
const (
	HostCompute_HealthState_Degraded = "degraded"
	HostCompute_HealthState_Faulted = "faulted"
	HostCompute_HealthState_Inapplicable = "inapplicable"
	HostCompute_HealthState_Ok = "ok"
)

// Constants associated with the HostCompute.CpuArchitecture property.
// CPU architecture of the instance.
const (
	HostCompute_CpuArchitecture_Amd64 = "amd64"
	HostCompute_CpuArchitecture_S390x = "s390x"
)
func (*HostCompute) isaHostCompute() bool {
	return true
}

type HostComputeIntf interface {
	isaHostCompute() bool
}

// UnmarshalHostCompute unmarshals an instance of HostCompute from the specified map of raw messages.
func UnmarshalHostCompute(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostCompute)
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_family", &obj.OsFamily)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_family-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "public_ips", &obj.PublicIps)
	if err != nil {
		err = core.SDKErrorf(err, "", "public_ips-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_type", &obj.OsType)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ip_address", &obj.IpAddress)
	if err != nil {
		err = core.SDKErrorf(err, "", "ip_address-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vcpu_count", &obj.VcpuCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "vcpu_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "memory_gib", &obj.MemoryGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "memory_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "image_id", &obj.ImageID)
	if err != nil {
		err = core.SDKErrorf(err, "", "image_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "datacenter", &obj.Datacenter)
	if err != nil {
		err = core.SDKErrorf(err, "", "datacenter-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "region", &obj.Region)
	if err != nil {
		err = core.SDKErrorf(err, "", "region-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "zone", &obj.Zone)
	if err != nil {
		err = core.SDKErrorf(err, "", "zone-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lifecycle_state", &obj.LifecycleState)
	if err != nil {
		err = core.SDKErrorf(err, "", "lifecycle_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "health_state", &obj.HealthState)
	if err != nil {
		err = core.SDKErrorf(err, "", "health_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "cpu_architecture", &obj.CpuArchitecture)
	if err != nil {
		err = core.SDKErrorf(err, "", "cpu_architecture-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "subnet_id", &obj.SubnetID)
	if err != nil {
		err = core.SDKErrorf(err, "", "subnet_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "security_groups", &obj.SecurityGroups)
	if err != nil {
		err = core.SDKErrorf(err, "", "security_groups-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_group_id", &obj.ResourceGroupID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_group_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn", &obj.Crn)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_id", &obj.VpcID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_name", &obj.VpcName)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "boot_volume_id", &obj.BootVolumeID)
	if err != nil {
		err = core.SDKErrorf(err, "", "boot_volume_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// IncrementalBackupPolicy : Specifies incremental backup schedule settings.
type IncrementalBackupPolicy struct {
	// Defines how frequently incremental backup runs are started. Provide the sub-schedule that matches `unit`: `minutes`
	// → `minute_schedule`, `hours` → `hour_schedule`, `days` → `day_schedule`, `weeks` → `week_schedule` (with at least
	// one day), `months` → `month_schedule`, `years` → `year_schedule`.
	Schedule *IncrementalSchedule `json:"schedule" validate:"required"`
}

// NewIncrementalBackupPolicy : Instantiate IncrementalBackupPolicy (Generic Model Constructor)
func (*BrsMigrationV1) NewIncrementalBackupPolicy(schedule *IncrementalSchedule) (_model *IncrementalBackupPolicy, err error) {
	_model = &IncrementalBackupPolicy{
		Schedule: schedule,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalIncrementalBackupPolicy unmarshals an instance of IncrementalBackupPolicy from the specified map of raw messages.
func UnmarshalIncrementalBackupPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IncrementalBackupPolicy)
	err = core.UnmarshalModel(m, "schedule", &obj.Schedule, UnmarshalIncrementalSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// IncrementalSchedule : Defines how frequently incremental backup runs are started. Provide the sub-schedule that matches `unit`: `minutes` →
// `minute_schedule`, `hours` → `hour_schedule`, `days` → `day_schedule`, `weeks` → `week_schedule` (with at least one
// day), `months` → `month_schedule`, `years` → `year_schedule`.
type IncrementalSchedule struct {
	// Frequency unit for the incremental schedule.
	Unit *string `json:"unit" validate:"required"`

	// A simple multiplier schedule — repeat every N units.
	MinuteSchedule *FrequencySchedule `json:"minute_schedule,omitempty"`

	// A simple multiplier schedule — repeat every N units.
	HourSchedule *FrequencySchedule `json:"hour_schedule,omitempty"`

	// A simple multiplier schedule — repeat every N units.
	DaySchedule *FrequencySchedule `json:"day_schedule,omitempty"`

	// Runs on specific days of the week. At least one day must be specified.
	WeekSchedule *WeekSchedule `json:"week_schedule,omitempty"`

	// Runs on a specific week and day within a month, or on a fixed day-of-month. Use `week_of_month` + `day_of_week` for
	// a week-relative run (e.g. "first Sunday"), or `day_of_month` alone for a fixed calendar date. These two forms are
	// mutually exclusive; `day_of_month` takes precedence when both are supplied.
	MonthSchedule *MonthSchedule `json:"month_schedule,omitempty"`

	// Runs on the first or last day of the year.
	YearSchedule *YearSchedule `json:"year_schedule,omitempty"`
}

// Constants associated with the IncrementalSchedule.Unit property.
// Frequency unit for the incremental schedule.
const (
	IncrementalSchedule_Unit_Days = "days"
	IncrementalSchedule_Unit_Hours = "hours"
	IncrementalSchedule_Unit_Minutes = "minutes"
	IncrementalSchedule_Unit_Months = "months"
	IncrementalSchedule_Unit_Weeks = "weeks"
	IncrementalSchedule_Unit_Years = "years"
)

// NewIncrementalSchedule : Instantiate IncrementalSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewIncrementalSchedule(unit string) (_model *IncrementalSchedule, err error) {
	_model = &IncrementalSchedule{
		Unit: core.StringPtr(unit),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalIncrementalSchedule unmarshals an instance of IncrementalSchedule from the specified map of raw messages.
func UnmarshalIncrementalSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(IncrementalSchedule)
	err = core.UnmarshalPrimitive(m, "unit", &obj.Unit)
	if err != nil {
		err = core.SDKErrorf(err, "", "unit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "minute_schedule", &obj.MinuteSchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "minute_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "hour_schedule", &obj.HourSchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "hour_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "day_schedule", &obj.DaySchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "week_schedule", &obj.WeekSchedule, UnmarshalWeekSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "week_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "month_schedule", &obj.MonthSchedule, UnmarshalMonthSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "month_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "year_schedule", &obj.YearSchedule, UnmarshalYearSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "year_schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// ListDiscoverOptions : The ListDiscover options.
type ListDiscoverOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter discovery jobs by infrastructure environment.
	Env *string `json:"env,omitempty"`

	// Filter discovery jobs by current state.
	State *string `json:"state,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListDiscoverOptions.Env property.
// Filter discovery jobs by infrastructure environment.
const (
	ListDiscoverOptions_Env_Classic = "classic"
	ListDiscoverOptions_Env_Vpc = "vpc"
)

// Constants associated with the ListDiscoverOptions.State property.
// Filter discovery jobs by current state.
const (
	ListDiscoverOptions_State_Canceled = "canceled"
	ListDiscoverOptions_State_Completed = "completed"
	ListDiscoverOptions_State_Failed = "failed"
	ListDiscoverOptions_State_Pending = "pending"
	ListDiscoverOptions_State_Running = "running"
)

// NewListDiscoverOptions : Instantiate ListDiscoverOptions
func (*BrsMigrationV1) NewListDiscoverOptions(brsInstance string, migrationID string) *ListDiscoverOptions {
	return &ListDiscoverOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListDiscoverOptions) SetBrsInstance(brsInstance string) *ListDiscoverOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListDiscoverOptions) SetMigrationID(migrationID string) *ListDiscoverOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListDiscoverOptions) SetLimit(limit int64) *ListDiscoverOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListDiscoverOptions) SetStart(start string) *ListDiscoverOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetEnv : Allow user to set Env
func (_options *ListDiscoverOptions) SetEnv(env string) *ListDiscoverOptions {
	_options.Env = core.StringPtr(env)
	return _options
}

// SetState : Allow user to set State
func (_options *ListDiscoverOptions) SetState(state string) *ListDiscoverOptions {
	_options.State = core.StringPtr(state)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListDiscoverOptions) SetHeaders(param map[string]string) *ListDiscoverOptions {
	options.Headers = param
	return options
}

// ListHostsOptions : The ListHosts options.
type ListHostsOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter by infrastructure environment.
	Env *string `json:"env,omitempty"`

	// Filter by compute type.
	Type *string `json:"type,omitempty"`

	// Filter by migration status.
	Migrated *bool `json:"migrated,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListHostsOptions.Env property.
// Filter by infrastructure environment.
const (
	ListHostsOptions_Env_Classic = "classic"
	ListHostsOptions_Env_Vpc = "vpc"
)

// Constants associated with the ListHostsOptions.Type property.
// Filter by compute type.
const (
	ListHostsOptions_Type_BareMetal = "bare_metal"
	ListHostsOptions_Type_VirtualServer = "virtual_server"
)

// NewListHostsOptions : Instantiate ListHostsOptions
func (*BrsMigrationV1) NewListHostsOptions(brsInstance string, migrationID string) *ListHostsOptions {
	return &ListHostsOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListHostsOptions) SetBrsInstance(brsInstance string) *ListHostsOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListHostsOptions) SetMigrationID(migrationID string) *ListHostsOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListHostsOptions) SetLimit(limit int64) *ListHostsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListHostsOptions) SetStart(start string) *ListHostsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetEnv : Allow user to set Env
func (_options *ListHostsOptions) SetEnv(env string) *ListHostsOptions {
	_options.Env = core.StringPtr(env)
	return _options
}

// SetType : Allow user to set Type
func (_options *ListHostsOptions) SetType(typeVar string) *ListHostsOptions {
	_options.Type = core.StringPtr(typeVar)
	return _options
}

// SetMigrated : Allow user to set Migrated
func (_options *ListHostsOptions) SetMigrated(migrated bool) *ListHostsOptions {
	_options.Migrated = core.BoolPtr(migrated)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListHostsOptions) SetHeaders(param map[string]string) *ListHostsOptions {
	options.Headers = param
	return options
}

// ListInstanceMigrationsOptions : The ListInstanceMigrations options.
type ListInstanceMigrationsOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter by migration state.
	State *string `json:"state,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListInstanceMigrationsOptions.State property.
// Filter by migration state.
const (
	ListInstanceMigrationsOptions_State_Active = "active"
	ListInstanceMigrationsOptions_State_Completed = "completed"
	ListInstanceMigrationsOptions_State_Deleted = "deleted"
)

// NewListInstanceMigrationsOptions : Instantiate ListInstanceMigrationsOptions
func (*BrsMigrationV1) NewListInstanceMigrationsOptions(brsInstance string) *ListInstanceMigrationsOptions {
	return &ListInstanceMigrationsOptions{
		BrsInstance: core.StringPtr(brsInstance),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListInstanceMigrationsOptions) SetBrsInstance(brsInstance string) *ListInstanceMigrationsOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListInstanceMigrationsOptions) SetLimit(limit int64) *ListInstanceMigrationsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListInstanceMigrationsOptions) SetStart(start string) *ListInstanceMigrationsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetState : Allow user to set State
func (_options *ListInstanceMigrationsOptions) SetState(state string) *ListInstanceMigrationsOptions {
	_options.State = core.StringPtr(state)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListInstanceMigrationsOptions) SetHeaders(param map[string]string) *ListInstanceMigrationsOptions {
	options.Headers = param
	return options
}

// ListMigrationsOptions : The ListMigrations options.
type ListMigrationsOptions struct {
	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter by migration state.
	State *string `json:"state,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListMigrationsOptions.State property.
// Filter by migration state.
const (
	ListMigrationsOptions_State_Active = "active"
	ListMigrationsOptions_State_Completed = "completed"
	ListMigrationsOptions_State_Deleted = "deleted"
)

// NewListMigrationsOptions : Instantiate ListMigrationsOptions
func (*BrsMigrationV1) NewListMigrationsOptions() *ListMigrationsOptions {
	return &ListMigrationsOptions{}
}

// SetLimit : Allow user to set Limit
func (_options *ListMigrationsOptions) SetLimit(limit int64) *ListMigrationsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListMigrationsOptions) SetStart(start string) *ListMigrationsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetState : Allow user to set State
func (_options *ListMigrationsOptions) SetState(state string) *ListMigrationsOptions {
	_options.State = core.StringPtr(state)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListMigrationsOptions) SetHeaders(param map[string]string) *ListMigrationsOptions {
	options.Headers = param
	return options
}

// ListVolumesOptions : The ListVolumes options.
type ListVolumesOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter by infrastructure environment.
	Env *string `json:"env,omitempty"`

	// Filter by storage type.
	StorageType *string `json:"storage_type,omitempty"`

	// Filter by migration status.
	Migrated *bool `json:"migrated,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListVolumesOptions.Env property.
// Filter by infrastructure environment.
const (
	ListVolumesOptions_Env_Classic = "classic"
	ListVolumesOptions_Env_Vpc = "vpc"
)

// Constants associated with the ListVolumesOptions.StorageType property.
// Filter by storage type.
const (
	ListVolumesOptions_StorageType_Block = "block"
	ListVolumesOptions_StorageType_File = "file"
	ListVolumesOptions_StorageType_Local = "local"
	ListVolumesOptions_StorageType_San = "san"
)

// NewListVolumesOptions : Instantiate ListVolumesOptions
func (*BrsMigrationV1) NewListVolumesOptions(brsInstance string, migrationID string) *ListVolumesOptions {
	return &ListVolumesOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListVolumesOptions) SetBrsInstance(brsInstance string) *ListVolumesOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListVolumesOptions) SetMigrationID(migrationID string) *ListVolumesOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListVolumesOptions) SetLimit(limit int64) *ListVolumesOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListVolumesOptions) SetStart(start string) *ListVolumesOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetEnv : Allow user to set Env
func (_options *ListVolumesOptions) SetEnv(env string) *ListVolumesOptions {
	_options.Env = core.StringPtr(env)
	return _options
}

// SetStorageType : Allow user to set StorageType
func (_options *ListVolumesOptions) SetStorageType(storageType string) *ListVolumesOptions {
	_options.StorageType = core.StringPtr(storageType)
	return _options
}

// SetMigrated : Allow user to set Migrated
func (_options *ListVolumesOptions) SetMigrated(migrated bool) *ListVolumesOptions {
	_options.Migrated = core.BoolPtr(migrated)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListVolumesOptions) SetHeaders(param map[string]string) *ListVolumesOptions {
	options.Headers = param
	return options
}

// ListWorkloadHistoryOptions : The ListWorkloadHistory options.
type ListWorkloadHistoryOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListWorkloadHistoryOptions : Instantiate ListWorkloadHistoryOptions
func (*BrsMigrationV1) NewListWorkloadHistoryOptions(brsInstance string, migrationID string, workloadID string) *ListWorkloadHistoryOptions {
	return &ListWorkloadHistoryOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListWorkloadHistoryOptions) SetBrsInstance(brsInstance string) *ListWorkloadHistoryOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListWorkloadHistoryOptions) SetMigrationID(migrationID string) *ListWorkloadHistoryOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *ListWorkloadHistoryOptions) SetWorkloadID(workloadID string) *ListWorkloadHistoryOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListWorkloadHistoryOptions) SetLimit(limit int64) *ListWorkloadHistoryOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListWorkloadHistoryOptions) SetStart(start string) *ListWorkloadHistoryOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListWorkloadHistoryOptions) SetHeaders(param map[string]string) *ListWorkloadHistoryOptions {
	options.Headers = param
	return options
}

// ListWorkloadPayloadsOptions : The ListWorkloadPayloads options.
type ListWorkloadPayloadsOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListWorkloadPayloadsOptions : Instantiate ListWorkloadPayloadsOptions
func (*BrsMigrationV1) NewListWorkloadPayloadsOptions(brsInstance string, migrationID string, workloadID string) *ListWorkloadPayloadsOptions {
	return &ListWorkloadPayloadsOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListWorkloadPayloadsOptions) SetBrsInstance(brsInstance string) *ListWorkloadPayloadsOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListWorkloadPayloadsOptions) SetMigrationID(migrationID string) *ListWorkloadPayloadsOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *ListWorkloadPayloadsOptions) SetWorkloadID(workloadID string) *ListWorkloadPayloadsOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListWorkloadPayloadsOptions) SetLimit(limit int64) *ListWorkloadPayloadsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListWorkloadPayloadsOptions) SetStart(start string) *ListWorkloadPayloadsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListWorkloadPayloadsOptions) SetHeaders(param map[string]string) *ListWorkloadPayloadsOptions {
	options.Headers = param
	return options
}

// ListWorkloadRunsOptions : The ListWorkloadRuns options.
type ListWorkloadRunsOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Filter by run status.
	Status []string `json:"status,omitempty"`

	// Filter by run type (scheduled or on-demand).
	RunType *string `json:"run_type,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// Constants associated with the ListWorkloadRunsOptions.Status property.
const (
	ListWorkloadRunsOptions_Status_Accepted = "accepted"
	ListWorkloadRunsOptions_Status_Canceled = "canceled"
	ListWorkloadRunsOptions_Status_Canceling = "canceling"
	ListWorkloadRunsOptions_Status_Failed = "failed"
	ListWorkloadRunsOptions_Status_Running = "running"
	ListWorkloadRunsOptions_Status_Succeeded = "succeeded"
)

// Constants associated with the ListWorkloadRunsOptions.RunType property.
// Filter by run type (scheduled or on-demand).
const (
	ListWorkloadRunsOptions_RunType_OnDemand = "on_demand"
	ListWorkloadRunsOptions_RunType_Scheduled = "scheduled"
)

// NewListWorkloadRunsOptions : Instantiate ListWorkloadRunsOptions
func (*BrsMigrationV1) NewListWorkloadRunsOptions(brsInstance string, migrationID string, workloadID string) *ListWorkloadRunsOptions {
	return &ListWorkloadRunsOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListWorkloadRunsOptions) SetBrsInstance(brsInstance string) *ListWorkloadRunsOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListWorkloadRunsOptions) SetMigrationID(migrationID string) *ListWorkloadRunsOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *ListWorkloadRunsOptions) SetWorkloadID(workloadID string) *ListWorkloadRunsOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListWorkloadRunsOptions) SetLimit(limit int64) *ListWorkloadRunsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListWorkloadRunsOptions) SetStart(start string) *ListWorkloadRunsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetStatus : Allow user to set Status
func (_options *ListWorkloadRunsOptions) SetStatus(status []string) *ListWorkloadRunsOptions {
	_options.Status = status
	return _options
}

// SetRunType : Allow user to set RunType
func (_options *ListWorkloadRunsOptions) SetRunType(runType string) *ListWorkloadRunsOptions {
	_options.RunType = core.StringPtr(runType)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListWorkloadRunsOptions) SetHeaders(param map[string]string) *ListWorkloadRunsOptions {
	options.Headers = param
	return options
}

// ListWorkloadsOptions : The ListWorkloads options.
type ListWorkloadsOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// Maximum number of resources to return per page (1–100).
	Limit *int64 `json:"limit,omitempty"`

	// Pagination cursor — the value of `next` from the previous response.
	Start *string `json:"start,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewListWorkloadsOptions : Instantiate ListWorkloadsOptions
func (*BrsMigrationV1) NewListWorkloadsOptions(brsInstance string, migrationID string) *ListWorkloadsOptions {
	return &ListWorkloadsOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *ListWorkloadsOptions) SetBrsInstance(brsInstance string) *ListWorkloadsOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *ListWorkloadsOptions) SetMigrationID(migrationID string) *ListWorkloadsOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetLimit : Allow user to set Limit
func (_options *ListWorkloadsOptions) SetLimit(limit int64) *ListWorkloadsOptions {
	_options.Limit = core.Int64Ptr(limit)
	return _options
}

// SetStart : Allow user to set Start
func (_options *ListWorkloadsOptions) SetStart(start string) *ListWorkloadsOptions {
	_options.Start = core.StringPtr(start)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *ListWorkloadsOptions) SetHeaders(param map[string]string) *ListWorkloadsOptions {
	options.Headers = param
	return options
}

// LogBackupPolicy : Specifies log backup schedule settings for database workloads.
type LogBackupPolicy struct {
	// Defines how frequently log backup runs are started.
	Schedule *LogSchedule `json:"schedule,omitempty"`
}

// UnmarshalLogBackupPolicy unmarshals an instance of LogBackupPolicy from the specified map of raw messages.
func UnmarshalLogBackupPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(LogBackupPolicy)
	err = core.UnmarshalModel(m, "schedule", &obj.Schedule, UnmarshalLogSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// LogSchedule : Defines how frequently log backup runs are started.
type LogSchedule struct {
	// Frequency unit for the log backup schedule.
	Unit *string `json:"unit" validate:"required"`

	// A simple multiplier schedule — repeat every N units.
	MinuteSchedule *FrequencySchedule `json:"minute_schedule,omitempty"`

	// A simple multiplier schedule — repeat every N units.
	HourSchedule *FrequencySchedule `json:"hour_schedule,omitempty"`
}

// Constants associated with the LogSchedule.Unit property.
// Frequency unit for the log backup schedule.
const (
	LogSchedule_Unit_Hours = "hours"
	LogSchedule_Unit_Minutes = "minutes"
)

// NewLogSchedule : Instantiate LogSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewLogSchedule(unit string) (_model *LogSchedule, err error) {
	_model = &LogSchedule{
		Unit: core.StringPtr(unit),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalLogSchedule unmarshals an instance of LogSchedule from the specified map of raw messages.
func UnmarshalLogSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(LogSchedule)
	err = core.UnmarshalPrimitive(m, "unit", &obj.Unit)
	if err != nil {
		err = core.SDKErrorf(err, "", "unit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "minute_schedule", &obj.MinuteSchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "minute_schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "hour_schedule", &obj.HourSchedule, UnmarshalFrequencySchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "hour_schedule-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Migration : A migration project scoping all related hosts, volumes, workloads, and discovery jobs.
type Migration struct {
	// Migration project ID (uuid4 format).
	ID *string `json:"id" validate:"required"`

	// Human-readable name for this migration project.
	Name *string `json:"name" validate:"required"`

	// CRN of the IBM Cloud Backup and Recovery instance backing this migration.
	BrsCrn *string `json:"brs_crn" validate:"required"`

	// Server-assigned CRN for this migration resource.
	Crn *string `json:"crn" validate:"required"`

	// Current lifecycle state of the migration project.
	State *string `json:"state" validate:"required"`

	// Optional human-readable description.
	Description *string `json:"description,omitempty"`

	// Timestamp when this migration was created.
	CreatedAt *strfmt.DateTime `json:"created_at" validate:"required"`

	// Timestamp of the last update to this migration.
	UpdatedAt *strfmt.DateTime `json:"updated_at,omitempty"`
}

// Constants associated with the Migration.State property.
// Current lifecycle state of the migration project.
const (
	Migration_State_Active = "active"
	Migration_State_Completed = "completed"
	Migration_State_Deleted = "deleted"
)

// UnmarshalMigration unmarshals an instance of Migration from the specified map of raw messages.
func UnmarshalMigration(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Migration)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "brs_crn", &obj.BrsCrn)
	if err != nil {
		err = core.SDKErrorf(err, "", "brs_crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn", &obj.Crn)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_at", &obj.CreatedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_at", &obj.UpdatedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_at-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// MigrationCollection : A paginated collection of migration projects.
type MigrationCollection struct {
	// The list of migration projects on this page.
	Migrations []Migration `json:"migrations" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalMigrationCollection unmarshals an instance of MigrationCollection from the specified map of raw messages.
func UnmarshalMigrationCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MigrationCollection)
	err = core.UnmarshalModel(m, "migrations", &obj.Migrations, UnmarshalMigration)
	if err != nil {
		err = core.SDKErrorf(err, "", "migrations-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *MigrationCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// MonthSchedule : Runs on a specific week and day within a month, or on a fixed day-of-month. Use `week_of_month` + `day_of_week` for a
// week-relative run (e.g. "first Sunday"), or `day_of_month` alone for a fixed calendar date. These two forms are
// mutually exclusive; `day_of_month` takes precedence when both are supplied.
type MonthSchedule struct {
	// Days of the week when runs are started (used with `week_of_month`). Must contain at least one entry.
	DayOfWeek []string `json:"day_of_week" validate:"required"`

	// Which week of the month the run falls on. Use with `day_of_week`.
	WeekOfMonth *string `json:"week_of_month" validate:"required"`

	// Exact day of the month (1-31) for the run. When set, `week_of_month` and `day_of_week` are ignored.
	DayOfMonth *int64 `json:"day_of_month,omitempty"`
}

// Constants associated with the MonthSchedule.DayOfWeek property.
const (
	MonthSchedule_DayOfWeek_Friday = "friday"
	MonthSchedule_DayOfWeek_Monday = "monday"
	MonthSchedule_DayOfWeek_Saturday = "saturday"
	MonthSchedule_DayOfWeek_Sunday = "sunday"
	MonthSchedule_DayOfWeek_Thursday = "thursday"
	MonthSchedule_DayOfWeek_Tuesday = "tuesday"
	MonthSchedule_DayOfWeek_Wednesday = "wednesday"
)

// Constants associated with the MonthSchedule.WeekOfMonth property.
// Which week of the month the run falls on. Use with `day_of_week`.
const (
	MonthSchedule_WeekOfMonth_First = "first"
	MonthSchedule_WeekOfMonth_Fourth = "fourth"
	MonthSchedule_WeekOfMonth_Last = "last"
	MonthSchedule_WeekOfMonth_Second = "second"
	MonthSchedule_WeekOfMonth_Third = "third"
)

// NewMonthSchedule : Instantiate MonthSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewMonthSchedule(dayOfWeek []string, weekOfMonth string) (_model *MonthSchedule, err error) {
	_model = &MonthSchedule{
		DayOfWeek: dayOfWeek,
		WeekOfMonth: core.StringPtr(weekOfMonth),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalMonthSchedule unmarshals an instance of MonthSchedule from the specified map of raw messages.
func UnmarshalMonthSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(MonthSchedule)
	err = core.UnmarshalPrimitive(m, "day_of_week", &obj.DayOfWeek)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_of_week-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "week_of_month", &obj.WeekOfMonth)
	if err != nil {
		err = core.SDKErrorf(err, "", "week_of_month-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "day_of_month", &obj.DayOfMonth)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_of_month-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PageLink : A hyperlink to a page of paginated results.
type PageLink struct {
	// The URL of the linked page.
	Href *string `json:"href,omitempty"`
}

// UnmarshalPageLink unmarshals an instance of PageLink from the specified map of raw messages.
func UnmarshalPageLink(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PageLink)
	err = core.UnmarshalPrimitive(m, "href", &obj.Href)
	if err != nil {
		err = core.SDKErrorf(err, "", "href-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PayloadResult : Per-payload transfer result within a workload run.
type PayloadResult struct {
	// ID of the workload payload this result belongs to.
	PayloadID *string `json:"payload_id" validate:"required"`

	// Status of this individual payload transfer.
	Status *string `json:"status" validate:"required"`

	// Error or warning detail specific to this payload.
	Message *string `json:"message,omitempty"`

	// Data-transfer statistics for a workload run or payload.
	Stats *PayloadResultStats `json:"stats,omitempty"`
}

// Constants associated with the PayloadResult.Status property.
// Status of this individual payload transfer.
const (
	PayloadResult_Status_Accepted = "accepted"
	PayloadResult_Status_Canceled = "canceled"
	PayloadResult_Status_Canceling = "canceling"
	PayloadResult_Status_Failed = "failed"
	PayloadResult_Status_Running = "running"
	PayloadResult_Status_Succeeded = "succeeded"
)

// UnmarshalPayloadResult unmarshals an instance of PayloadResult from the specified map of raw messages.
func UnmarshalPayloadResult(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PayloadResult)
	err = core.UnmarshalPrimitive(m, "payload_id", &obj.PayloadID)
	if err != nil {
		err = core.SDKErrorf(err, "", "payload_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "stats", &obj.Stats, UnmarshalPayloadResultStats)
	if err != nil {
		err = core.SDKErrorf(err, "", "stats-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// PayloadResultStats : Data-transfer statistics for a workload run or payload.
type PayloadResultStats struct {
	// Total logical size of all data processed, in bytes.
	LogicalSizeBytes *int64 `json:"logical_size_bytes,omitempty"`

	// Number of bytes successfully transferred.
	BytesTransferred *int64 `json:"bytes_transferred,omitempty"`

	// Number of bytes read from the source.
	BytesRead *int64 `json:"bytes_read,omitempty"`

	// Total number of files or objects processed.
	TotalFileCount *int64 `json:"total_file_count,omitempty"`

	// Number of files or objects successfully transferred.
	TransferredFileCount *int64 `json:"transferred_file_count,omitempty"`
}

// UnmarshalPayloadResultStats unmarshals an instance of PayloadResultStats from the specified map of raw messages.
func UnmarshalPayloadResultStats(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(PayloadResultStats)
	err = core.UnmarshalPrimitive(m, "logical_size_bytes", &obj.LogicalSizeBytes)
	if err != nil {
		err = core.SDKErrorf(err, "", "logical_size_bytes-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bytes_transferred", &obj.BytesTransferred)
	if err != nil {
		err = core.SDKErrorf(err, "", "bytes_transferred-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bytes_read", &obj.BytesRead)
	if err != nil {
		err = core.SDKErrorf(err, "", "bytes_read-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_file_count", &obj.TotalFileCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_file_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "transferred_file_count", &obj.TransferredFileCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "transferred_file_count-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RegularBackupPolicy : Incremental and full backup schedules with retention. If `incremental` or `full` is set, `retention` is required. If
// neither is set, a default daily incremental backup with 30-day retention is used.
type RegularBackupPolicy struct {
	// Specifies incremental backup schedule settings.
	Incremental *IncrementalBackupPolicy `json:"incremental,omitempty"`

	// Specifies full backup schedule settings.
	Full *FullBackupPolicy `json:"full,omitempty"`

	// Specifies how long backup snapshots are retained.
	Retention *Retention `json:"retention,omitempty"`
}

// UnmarshalRegularBackupPolicy unmarshals an instance of RegularBackupPolicy from the specified map of raw messages.
func UnmarshalRegularBackupPolicy(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RegularBackupPolicy)
	err = core.UnmarshalModel(m, "incremental", &obj.Incremental, UnmarshalIncrementalBackupPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "incremental-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "full", &obj.Full, UnmarshalFullBackupPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "full-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "retention", &obj.Retention, UnmarshalRetention)
	if err != nil {
		err = core.SDKErrorf(err, "", "retention-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retention : Specifies how long backup snapshots are retained.
type Retention struct {
	// Retention time unit.
	Unit *string `json:"unit" validate:"required"`

	// Number of `unit`s to retain the snapshot.
	Duration *int64 `json:"duration" validate:"required"`
}

// Constants associated with the Retention.Unit property.
// Retention time unit.
const (
	Retention_Unit_Days = "days"
	Retention_Unit_Months = "months"
	Retention_Unit_Weeks = "weeks"
	Retention_Unit_Years = "years"
)

// NewRetention : Instantiate Retention (Generic Model Constructor)
func (*BrsMigrationV1) NewRetention(unit string, duration int64) (_model *Retention, err error) {
	_model = &Retention{
		Unit: core.StringPtr(unit),
		Duration: core.Int64Ptr(duration),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalRetention unmarshals an instance of Retention from the specified map of raw messages.
func UnmarshalRetention(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Retention)
	err = core.UnmarshalPrimitive(m, "unit", &obj.Unit)
	if err != nil {
		err = core.SDKErrorf(err, "", "unit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration", &obj.Duration)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// RetryOptions : Controls how failed runs are retried.
type RetryOptions struct {
	// Number of retry attempts before the run is marked failed.
	Retries *int64 `json:"retries,omitempty"`

	// Minutes to wait between retry attempts.
	RetryIntervalMins *int64 `json:"retry_interval_mins,omitempty"`
}

// UnmarshalRetryOptions unmarshals an instance of RetryOptions from the specified map of raw messages.
func UnmarshalRetryOptions(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(RetryOptions)
	err = core.UnmarshalPrimitive(m, "retries", &obj.Retries)
	if err != nil {
		err = core.SDKErrorf(err, "", "retries-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "retry_interval_mins", &obj.RetryIntervalMins)
	if err != nil {
		err = core.SDKErrorf(err, "", "retry_interval_mins-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// SetWorkloadScheduleOptions : The SetWorkloadSchedule options.
type SetWorkloadScheduleOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service workload ID (wl-{uuid4} format).
	WorkloadID *string `json:"workload_id" validate:"required,ne="`

	// Specifies the backup schedule and retentions of a protection policy.
	BackupPolicy *BackupPolicy `json:"backup_policy" validate:"required"`

	// Time windows when new runs are not started.
	BlackoutWindow []BlackoutWindow `json:"blackout_window" validate:"required"`

	// Extra retention rules applied on top of regular retention.
	ExtendedRetention []ExtendedRetentionPolicy `json:"extended_retention" validate:"required"`

	// Human-readable name for the schedule / protection policy.
	Name *string `json:"name,omitempty"`

	// Optional description of the schedule.
	Description *string `json:"description,omitempty"`

	// Controls how failed runs are retried.
	RetryOptions *RetryOptions `json:"retry_options,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewSetWorkloadScheduleOptions : Instantiate SetWorkloadScheduleOptions
func (*BrsMigrationV1) NewSetWorkloadScheduleOptions(brsInstance string, migrationID string, workloadID string, backupPolicy *BackupPolicy, blackoutWindow []BlackoutWindow, extendedRetention []ExtendedRetentionPolicy) *SetWorkloadScheduleOptions {
	return &SetWorkloadScheduleOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		WorkloadID: core.StringPtr(workloadID),
		BackupPolicy: backupPolicy,
		BlackoutWindow: blackoutWindow,
		ExtendedRetention: extendedRetention,
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *SetWorkloadScheduleOptions) SetBrsInstance(brsInstance string) *SetWorkloadScheduleOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *SetWorkloadScheduleOptions) SetMigrationID(migrationID string) *SetWorkloadScheduleOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetWorkloadID : Allow user to set WorkloadID
func (_options *SetWorkloadScheduleOptions) SetWorkloadID(workloadID string) *SetWorkloadScheduleOptions {
	_options.WorkloadID = core.StringPtr(workloadID)
	return _options
}

// SetBackupPolicy : Allow user to set BackupPolicy
func (_options *SetWorkloadScheduleOptions) SetBackupPolicy(backupPolicy *BackupPolicy) *SetWorkloadScheduleOptions {
	_options.BackupPolicy = backupPolicy
	return _options
}

// SetBlackoutWindow : Allow user to set BlackoutWindow
func (_options *SetWorkloadScheduleOptions) SetBlackoutWindow(blackoutWindow []BlackoutWindow) *SetWorkloadScheduleOptions {
	_options.BlackoutWindow = blackoutWindow
	return _options
}

// SetExtendedRetention : Allow user to set ExtendedRetention
func (_options *SetWorkloadScheduleOptions) SetExtendedRetention(extendedRetention []ExtendedRetentionPolicy) *SetWorkloadScheduleOptions {
	_options.ExtendedRetention = extendedRetention
	return _options
}

// SetName : Allow user to set Name
func (_options *SetWorkloadScheduleOptions) SetName(name string) *SetWorkloadScheduleOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *SetWorkloadScheduleOptions) SetDescription(description string) *SetWorkloadScheduleOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetRetryOptions : Allow user to set RetryOptions
func (_options *SetWorkloadScheduleOptions) SetRetryOptions(retryOptions *RetryOptions) *SetWorkloadScheduleOptions {
	_options.RetryOptions = retryOptions
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *SetWorkloadScheduleOptions) SetHeaders(param map[string]string) *SetWorkloadScheduleOptions {
	options.Headers = param
	return options
}

// SourcePath : NFS mount path of a file volume. VPC file volumes have one entry per mount target.
type SourcePath struct {
	// NFS mount path (host:/export format).
	Path *string `json:"path" validate:"required"`

	// VPC ID of this mount path. Present for VPC file volumes only.
	VpcID *string `json:"vpc_id,omitempty"`

	// Mount target ID of this mount path. Present for VPC file volumes only.
	MountTargetID *string `json:"mount_target_id,omitempty"`
}

// UnmarshalSourcePath unmarshals an instance of SourcePath from the specified map of raw messages.
func UnmarshalSourcePath(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(SourcePath)
	err = core.UnmarshalPrimitive(m, "path", &obj.Path)
	if err != nil {
		err = core.SDKErrorf(err, "", "path-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_id", &obj.VpcID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "mount_target_id", &obj.MountTargetID)
	if err != nil {
		err = core.SDKErrorf(err, "", "mount_target_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// TimeOfDay : Specifies a time of day used in scheduling and blackout windows.
type TimeOfDay struct {
	// Hour of the day (0-23).
	Hour *int64 `json:"hour" validate:"required"`

	// Minute of the hour (0-59).
	Minute *int64 `json:"minute" validate:"required"`

	// IANA time zone name. Defaults to `America/Los_Angeles` if omitted.
	Timezone *string `json:"timezone,omitempty"`
}

// NewTimeOfDay : Instantiate TimeOfDay (Generic Model Constructor)
func (*BrsMigrationV1) NewTimeOfDay(hour int64, minute int64) (_model *TimeOfDay, err error) {
	_model = &TimeOfDay{
		Hour: core.Int64Ptr(hour),
		Minute: core.Int64Ptr(minute),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalTimeOfDay unmarshals an instance of TimeOfDay from the specified map of raw messages.
func UnmarshalTimeOfDay(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(TimeOfDay)
	err = core.UnmarshalPrimitive(m, "hour", &obj.Hour)
	if err != nil {
		err = core.SDKErrorf(err, "", "hour-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "minute", &obj.Minute)
	if err != nil {
		err = core.SDKErrorf(err, "", "minute-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "timezone", &obj.Timezone)
	if err != nil {
		err = core.SDKErrorf(err, "", "timezone-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// UpdateMigrationOptions : The UpdateMigration options.
type UpdateMigrationOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// New name for the migration project.
	Name *string `json:"name,omitempty"`

	// New description for the migration project.
	Description *string `json:"description,omitempty"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateMigrationOptions : Instantiate UpdateMigrationOptions
func (*BrsMigrationV1) NewUpdateMigrationOptions(brsInstance string, migrationID string) *UpdateMigrationOptions {
	return &UpdateMigrationOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *UpdateMigrationOptions) SetBrsInstance(brsInstance string) *UpdateMigrationOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *UpdateMigrationOptions) SetMigrationID(migrationID string) *UpdateMigrationOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetName : Allow user to set Name
func (_options *UpdateMigrationOptions) SetName(name string) *UpdateMigrationOptions {
	_options.Name = core.StringPtr(name)
	return _options
}

// SetDescription : Allow user to set Description
func (_options *UpdateMigrationOptions) SetDescription(description string) *UpdateMigrationOptions {
	_options.Description = core.StringPtr(description)
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateMigrationOptions) SetHeaders(param map[string]string) *UpdateMigrationOptions {
	options.Headers = param
	return options
}

// UpdateVolumeOptions : The UpdateVolume options.
type UpdateVolumeOptions struct {
	// The BRS service instance ID (UUID) or full service instance CRN. URL-encode the CRN.
	BrsInstance *string `json:"brs_instance" validate:"required,ne="`

	// The migration project ID (uuid4 format).
	MigrationID *string `json:"migration_id" validate:"required,ne="`

	// The migration service volume ID (vol-{uuid4} format).
	VolumeID *string `json:"volume_id" validate:"required,ne="`

	// Full replacement array of HostAttachment records.
	HostAttachments []HostAttachment `json:"host_attachments" validate:"required"`

	// Allows users to set headers on API requests.
	Headers map[string]string
}

// NewUpdateVolumeOptions : Instantiate UpdateVolumeOptions
func (*BrsMigrationV1) NewUpdateVolumeOptions(brsInstance string, migrationID string, volumeID string, hostAttachments []HostAttachment) *UpdateVolumeOptions {
	return &UpdateVolumeOptions{
		BrsInstance: core.StringPtr(brsInstance),
		MigrationID: core.StringPtr(migrationID),
		VolumeID: core.StringPtr(volumeID),
		HostAttachments: hostAttachments,
	}
}

// SetBrsInstance : Allow user to set BrsInstance
func (_options *UpdateVolumeOptions) SetBrsInstance(brsInstance string) *UpdateVolumeOptions {
	_options.BrsInstance = core.StringPtr(brsInstance)
	return _options
}

// SetMigrationID : Allow user to set MigrationID
func (_options *UpdateVolumeOptions) SetMigrationID(migrationID string) *UpdateVolumeOptions {
	_options.MigrationID = core.StringPtr(migrationID)
	return _options
}

// SetVolumeID : Allow user to set VolumeID
func (_options *UpdateVolumeOptions) SetVolumeID(volumeID string) *UpdateVolumeOptions {
	_options.VolumeID = core.StringPtr(volumeID)
	return _options
}

// SetHostAttachments : Allow user to set HostAttachments
func (_options *UpdateVolumeOptions) SetHostAttachments(hostAttachments []HostAttachment) *UpdateVolumeOptions {
	_options.HostAttachments = hostAttachments
	return _options
}

// SetHeaders : Allow user to set Headers
func (options *UpdateVolumeOptions) SetHeaders(param map[string]string) *UpdateVolumeOptions {
	options.Headers = param
	return options
}

// Volume : A registered storage volume.
type Volume struct {
	// Migration service volume ID (vol-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Infrastructure environment this volume belongs to.
	Env *string `json:"env" validate:"required"`

	// Storage type of the volume.
	StorageType *string `json:"storage_type" validate:"required"`

	// Whether the volume is attached to at least one host.
	AttachmentState *string `json:"attachment_state" validate:"required"`

	// Storage details. The shape depends on `env` and `storage_type`.
	Storage VolumeStorageIntf `json:"storage" validate:"required"`

	// Per-host attachment records for this volume.
	HostAttachments []HostAttachment `json:"host_attachments" validate:"required"`

	// Set to true when the workload that includes this volume has been completed.
	Migrated *bool `json:"migrated" validate:"required"`

	// ID of the workload this volume is associated with.
	WorkloadID *string `json:"workload_id,omitempty"`

	// Timestamp when this volume was registered in the Migration API.
	RegisteredAt *strfmt.DateTime `json:"registered_at" validate:"required"`
}

// Constants associated with the Volume.Env property.
// Infrastructure environment this volume belongs to.
const (
	Volume_Env_Classic = "classic"
	Volume_Env_Vpc = "vpc"
)

// Constants associated with the Volume.StorageType property.
// Storage type of the volume.
const (
	Volume_StorageType_Block = "block"
	Volume_StorageType_File = "file"
	Volume_StorageType_Local = "local"
	Volume_StorageType_San = "san"
)

// Constants associated with the Volume.AttachmentState property.
// Whether the volume is attached to at least one host.
const (
	Volume_AttachmentState_Attached = "attached"
	Volume_AttachmentState_Unattached = "unattached"
)

// UnmarshalVolume unmarshals an instance of Volume from the specified map of raw messages.
func UnmarshalVolume(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Volume)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "env", &obj.Env)
	if err != nil {
		err = core.SDKErrorf(err, "", "env-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "storage_type", &obj.StorageType)
	if err != nil {
		err = core.SDKErrorf(err, "", "storage_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "attachment_state", &obj.AttachmentState)
	if err != nil {
		err = core.SDKErrorf(err, "", "attachment_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "storage", &obj.Storage, UnmarshalVolumeStorage)
	if err != nil {
		err = core.SDKErrorf(err, "", "storage-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "host_attachments", &obj.HostAttachments, UnmarshalHostAttachment)
	if err != nil {
		err = core.SDKErrorf(err, "", "host_attachments-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "migrated", &obj.Migrated)
	if err != nil {
		err = core.SDKErrorf(err, "", "migrated-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workload_id", &obj.WorkloadID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workload_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "registered_at", &obj.RegisteredAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "registered_at-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// VolumeAttachment : A volume attached to this host. Mount and device details are on the volume.
type VolumeAttachment struct {
	// Migration service volume ID (vol-{uuid4} format).
	VolumeID *string `json:"volume_id" validate:"required"`
}

// UnmarshalVolumeAttachment unmarshals an instance of VolumeAttachment from the specified map of raw messages.
func UnmarshalVolumeAttachment(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(VolumeAttachment)
	err = core.UnmarshalPrimitive(m, "volume_id", &obj.VolumeID)
	if err != nil {
		err = core.SDKErrorf(err, "", "volume_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// VolumeCollection : A paginated collection of registered volumes.
type VolumeCollection struct {
	// The list of registered volumes on this page.
	Volumes []Volume `json:"volumes" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalVolumeCollection unmarshals an instance of VolumeCollection from the specified map of raw messages.
func UnmarshalVolumeCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(VolumeCollection)
	err = core.UnmarshalModel(m, "volumes", &obj.Volumes, UnmarshalVolume)
	if err != nil {
		err = core.SDKErrorf(err, "", "volumes-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *VolumeCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// VolumeStorage : Storage details. The shape depends on `env` and `storage_type`.
// Models which "extend" this model:
// - VolumeStorageClassicVolumeStorageDetails
// - VolumeStorageVPCVolumeStorageDetails
type VolumeStorage struct {
	// Volume ID in IBM Cloud.
	GlobalIdentifier *string `json:"global_identifier,omitempty"`

	// Human-readable name of the volume as set in IBM Cloud.
	Name *string `json:"name,omitempty"`

	// Provisioned capacity in gibibytes (GiB).
	CapacityGib *int64 `json:"capacity_gib,omitempty"`

	// Maximum I/O operations per second. Not present when not reported for the volume type.
	Iops *int64 `json:"iops,omitempty"`

	// Volume profile or tier.
	Profile *string `json:"profile,omitempty"`

	// Lifecycle state of the volume.
	LifecycleState *string `json:"lifecycle_state,omitempty"`

	// Encryption type of the volume, `provider_managed` or `user_managed`.
	Encryption *string `json:"encryption,omitempty"`

	// Maximum throughput in Mbps. Not present when not applicable.
	ThroughputMbps *int64 `json:"throughput_mbps,omitempty"`

	// NFS mount paths of a file volume. Empty for block, SAN, and local volumes. VPC file volumes have one entry per mount
	// target.
	SourcePaths []SourcePath `json:"source_paths,omitempty"`

	// Classic datacenter slug where this volume is provisioned (e.g. dal10).
	Datacenter *string `json:"datacenter,omitempty"`

	// iSCSI portal IP addresses. Populated for Classic block (iSCSI) volumes only.
	IscsiTargetIps []string `json:"iscsi_target_ips,omitempty"`

	// VPC region (e.g. us-south).
	Region *string `json:"region,omitempty"`

	// VPC zone (e.g. us-south-1).
	Zone *string `json:"zone,omitempty"`

	// IBM Cloud CRN for this VPC volume.
	Crn *string `json:"crn,omitempty"`

	// ID of the IBM Cloud resource group this volume belongs to.
	ResourceGroupID *string `json:"resource_group_id,omitempty"`

	// Replication role of the file share: `none`, `source`, or `replica`.
	ReplicationRole *string `json:"replication_role,omitempty"`

	// Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.
	AccessControlMode *string `json:"access_control_mode,omitempty"`

	// Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.
	AvailabilityMode *string `json:"availability_mode,omitempty"`
}

// Constants associated with the VolumeStorage.LifecycleState property.
// Lifecycle state of the volume.
const (
	VolumeStorage_LifecycleState_Deleting = "deleting"
	VolumeStorage_LifecycleState_Failed = "failed"
	VolumeStorage_LifecycleState_Pending = "pending"
	VolumeStorage_LifecycleState_Stable = "stable"
	VolumeStorage_LifecycleState_Suspended = "suspended"
	VolumeStorage_LifecycleState_Unusable = "unusable"
	VolumeStorage_LifecycleState_Updating = "updating"
	VolumeStorage_LifecycleState_Waiting = "waiting"
)

// Constants associated with the VolumeStorage.ReplicationRole property.
// Replication role of the file share: `none`, `source`, or `replica`.
const (
	VolumeStorage_ReplicationRole_None = "none"
	VolumeStorage_ReplicationRole_Replica = "replica"
	VolumeStorage_ReplicationRole_Source = "source"
)

// Constants associated with the VolumeStorage.AccessControlMode property.
// Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.
const (
	VolumeStorage_AccessControlMode_None = "none"
	VolumeStorage_AccessControlMode_SecurityGroup = "security_group"
	VolumeStorage_AccessControlMode_Vpc = "vpc"
)

// Constants associated with the VolumeStorage.AvailabilityMode property.
// Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.
const (
	VolumeStorage_AvailabilityMode_None = "none"
	VolumeStorage_AvailabilityMode_Regional = "regional"
	VolumeStorage_AvailabilityMode_Zonal = "zonal"
)
func (*VolumeStorage) isaVolumeStorage() bool {
	return true
}

type VolumeStorageIntf interface {
	isaVolumeStorage() bool
}

// UnmarshalVolumeStorage unmarshals an instance of VolumeStorage from the specified map of raw messages.
func UnmarshalVolumeStorage(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(VolumeStorage)
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "capacity_gib", &obj.CapacityGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "capacity_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "iops", &obj.Iops)
	if err != nil {
		err = core.SDKErrorf(err, "", "iops-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lifecycle_state", &obj.LifecycleState)
	if err != nil {
		err = core.SDKErrorf(err, "", "lifecycle_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "encryption", &obj.Encryption)
	if err != nil {
		err = core.SDKErrorf(err, "", "encryption-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "source_paths", &obj.SourcePaths, UnmarshalSourcePath)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_paths-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "datacenter", &obj.Datacenter)
	if err != nil {
		err = core.SDKErrorf(err, "", "datacenter-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "iscsi_target_ips", &obj.IscsiTargetIps)
	if err != nil {
		err = core.SDKErrorf(err, "", "iscsi_target_ips-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "region", &obj.Region)
	if err != nil {
		err = core.SDKErrorf(err, "", "region-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "zone", &obj.Zone)
	if err != nil {
		err = core.SDKErrorf(err, "", "zone-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn", &obj.Crn)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_group_id", &obj.ResourceGroupID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_group_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "replication_role", &obj.ReplicationRole)
	if err != nil {
		err = core.SDKErrorf(err, "", "replication_role-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "access_control_mode", &obj.AccessControlMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "access_control_mode-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "availability_mode", &obj.AvailabilityMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "availability_mode-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WeekSchedule : Runs on specific days of the week. At least one day must be specified.
type WeekSchedule struct {
	// Days of the week on which runs are started. At least one day is required.
	DayOfWeek []string `json:"day_of_week" validate:"required"`
}

// Constants associated with the WeekSchedule.DayOfWeek property.
const (
	WeekSchedule_DayOfWeek_Friday = "friday"
	WeekSchedule_DayOfWeek_Monday = "monday"
	WeekSchedule_DayOfWeek_Saturday = "saturday"
	WeekSchedule_DayOfWeek_Sunday = "sunday"
	WeekSchedule_DayOfWeek_Thursday = "thursday"
	WeekSchedule_DayOfWeek_Tuesday = "tuesday"
	WeekSchedule_DayOfWeek_Wednesday = "wednesday"
)

// NewWeekSchedule : Instantiate WeekSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewWeekSchedule(dayOfWeek []string) (_model *WeekSchedule, err error) {
	_model = &WeekSchedule{
		DayOfWeek: dayOfWeek,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWeekSchedule unmarshals an instance of WeekSchedule from the specified map of raw messages.
func UnmarshalWeekSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WeekSchedule)
	err = core.UnmarshalPrimitive(m, "day_of_week", &obj.DayOfWeek)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_of_week-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Workload : A migration workload grouping source hosts, data payloads, and a replication schedule.
type Workload struct {
	// Migration service workload ID (wl-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Human-readable name for this workload.
	Name *string `json:"name,omitempty"`

	// Maps each `vol-*` volume ID to the payload that owns it. Present only when the same volume appears in more than one
	// payload. Null otherwise.
	VolumeOwnershipMap map[string]string `json:"volume_ownership_map,omitempty"`

	// Current lifecycle state of the workload.
	State *string `json:"state" validate:"required"`

	// List of source-to-destination payload mappings.
	Payloads []WorkloadPayloadMapping `json:"payloads" validate:"required"`

	// Schedule of the workload. Null until setup completes.
	Schedule *WorkloadSchedule `json:"schedule,omitempty"`

	// Reason the workload is `failed`, when setup failed.
	SchedulingError *string `json:"scheduling_error,omitempty"`

	// Timestamp when this workload was created.
	CreatedAt *strfmt.DateTime `json:"created_at" validate:"required"`

	// Timestamp of the last update to this workload.
	UpdatedAt *strfmt.DateTime `json:"updated_at,omitempty"`

	// Timestamp when `POST /migrations/{migration_id}/workloads/{workload_id}/complete` finished.
	CompletedAt *strfmt.DateTime `json:"completed_at,omitempty"`
}

// Constants associated with the Workload.State property.
// Current lifecycle state of the workload.
const (
	Workload_State_Canceled = "canceled"
	Workload_State_Canceling = "canceling"
	Workload_State_Completed = "completed"
	Workload_State_Completing = "completing"
	Workload_State_Created = "created"
	Workload_State_Failed = "failed"
	Workload_State_Running = "running"
	Workload_State_Scheduled = "scheduled"
	Workload_State_SettingUp = "setting_up"
	Workload_State_Succeeded = "succeeded"
)

// UnmarshalWorkload unmarshals an instance of Workload from the specified map of raw messages.
func UnmarshalWorkload(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(Workload)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "volume_ownership_map", &obj.VolumeOwnershipMap)
	if err != nil {
		err = core.SDKErrorf(err, "", "volume_ownership_map-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "payloads", &obj.Payloads, UnmarshalWorkloadPayloadMapping)
	if err != nil {
		err = core.SDKErrorf(err, "", "payloads-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "schedule", &obj.Schedule, UnmarshalWorkloadSchedule)
	if err != nil {
		err = core.SDKErrorf(err, "", "schedule-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "scheduling_error", &obj.SchedulingError)
	if err != nil {
		err = core.SDKErrorf(err, "", "scheduling_error-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "created_at", &obj.CreatedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "created_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "updated_at", &obj.UpdatedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "updated_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "completed_at", &obj.CompletedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "completed_at-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadCollection : A paginated collection of migration workloads.
type WorkloadCollection struct {
	// The list of workloads on this page.
	Workloads []Workload `json:"workloads" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalWorkloadCollection unmarshals an instance of WorkloadCollection from the specified map of raw messages.
func UnmarshalWorkloadCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadCollection)
	err = core.UnmarshalModel(m, "workloads", &obj.Workloads, UnmarshalWorkload)
	if err != nil {
		err = core.SDKErrorf(err, "", "workloads-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *WorkloadCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// WorkloadHistoryEntry : WorkloadHistoryEntry struct
type WorkloadHistoryEntry struct {
	// Unique identifier for this history entry.
	ID *string `json:"id" validate:"required"`

	// Final execution state of this history entry.
	State *string `json:"state" validate:"required"`

	// Timestamp when this run started.
	StartedAt *strfmt.DateTime `json:"started_at" validate:"required"`

	// Timestamp when this run completed.
	CompletedAt *strfmt.DateTime `json:"completed_at,omitempty"`

	// Human-readable status or error message.
	Message *string `json:"message,omitempty"`
}

// Constants associated with the WorkloadHistoryEntry.State property.
// Final execution state of this history entry.
const (
	WorkloadHistoryEntry_State_Canceled = "canceled"
	WorkloadHistoryEntry_State_Failed = "failed"
	WorkloadHistoryEntry_State_Succeeded = "succeeded"
)

// UnmarshalWorkloadHistoryEntry unmarshals an instance of WorkloadHistoryEntry from the specified map of raw messages.
func UnmarshalWorkloadHistoryEntry(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadHistoryEntry)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "state", &obj.State)
	if err != nil {
		err = core.SDKErrorf(err, "", "state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "started_at", &obj.StartedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "started_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "completed_at", &obj.CompletedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "completed_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadHistoryListResponse : A paginated collection of workload execution history entries.
type WorkloadHistoryListResponse struct {
	// Workload execution history entries on this page.
	History []WorkloadHistoryEntry `json:"history" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalWorkloadHistoryListResponse unmarshals an instance of WorkloadHistoryListResponse from the specified map of raw messages.
func UnmarshalWorkloadHistoryListResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadHistoryListResponse)
	err = core.UnmarshalModel(m, "history", &obj.History, UnmarshalWorkloadHistoryEntry)
	if err != nil {
		err = core.SDKErrorf(err, "", "history-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *WorkloadHistoryListResponse) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// WorkloadPayloadListResponse : A paginated collection of workload payload mappings.
type WorkloadPayloadListResponse struct {
	// The list of payload mappings on this page.
	Payloads []WorkloadPayloadMapping `json:"payloads" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalWorkloadPayloadListResponse unmarshals an instance of WorkloadPayloadListResponse from the specified map of raw messages.
func UnmarshalWorkloadPayloadListResponse(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadPayloadListResponse)
	err = core.UnmarshalModel(m, "payloads", &obj.Payloads, UnmarshalWorkloadPayloadMapping)
	if err != nil {
		err = core.SDKErrorf(err, "", "payloads-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *WorkloadPayloadListResponse) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// WorkloadPayloadMapping : A resolved source-to-destination data payload mapping within a workload.
type WorkloadPayloadMapping struct {
	// Migration service payload ID (pl-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// Migration service ID of the source host.
	SourceHostID *string `json:"source_host_id" validate:"required"`

	// Migration service ID of the destination host.
	DestinationHostID *string `json:"destination_host_id" validate:"required"`

	// One or more data specifications for this payload.
	DataSpecs []DataSpec `json:"data_specs" validate:"required"`
}

// UnmarshalWorkloadPayloadMapping unmarshals an instance of WorkloadPayloadMapping from the specified map of raw messages.
func UnmarshalWorkloadPayloadMapping(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadPayloadMapping)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "source_host_id", &obj.SourceHostID)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_host_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "destination_host_id", &obj.DestinationHostID)
	if err != nil {
		err = core.SDKErrorf(err, "", "destination_host_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "data_specs", &obj.DataSpecs, UnmarshalDataSpec)
	if err != nil {
		err = core.SDKErrorf(err, "", "data_specs-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadPayloadMappingInput : WorkloadPayloadMappingInput struct
type WorkloadPayloadMappingInput struct {
	// Migration service ID of the source host.
	SourceHostID *string `json:"source_host_id" validate:"required"`

	// Migration service ID of the destination host.
	DestinationHostID *string `json:"destination_host_id" validate:"required"`

	// One or more data specifications for this payload.
	DataSpecs []DataSpec `json:"data_specs" validate:"required"`
}

// NewWorkloadPayloadMappingInput : Instantiate WorkloadPayloadMappingInput (Generic Model Constructor)
func (*BrsMigrationV1) NewWorkloadPayloadMappingInput(sourceHostID string, destinationHostID string, dataSpecs []DataSpec) (_model *WorkloadPayloadMappingInput, err error) {
	_model = &WorkloadPayloadMappingInput{
		SourceHostID: core.StringPtr(sourceHostID),
		DestinationHostID: core.StringPtr(destinationHostID),
		DataSpecs: dataSpecs,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkloadPayloadMappingInput unmarshals an instance of WorkloadPayloadMappingInput from the specified map of raw messages.
func UnmarshalWorkloadPayloadMappingInput(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadPayloadMappingInput)
	err = core.UnmarshalPrimitive(m, "source_host_id", &obj.SourceHostID)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_host_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "destination_host_id", &obj.DestinationHostID)
	if err != nil {
		err = core.SDKErrorf(err, "", "destination_host_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "data_specs", &obj.DataSpecs, UnmarshalDataSpec)
	if err != nil {
		err = core.SDKErrorf(err, "", "data_specs-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadRun : Represents a single execution of a workload.
type WorkloadRun struct {
	// Unique run ID (run-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// ID of the parent workload.
	WorkloadID *string `json:"workload_id" validate:"required"`

	// Whether this run was triggered on-demand or by the schedule.
	RunType *string `json:"run_type" validate:"required"`

	// Type of backup executed (full or incremental).
	BackupType *string `json:"backup_type" validate:"required"`

	// Current execution status of the run.
	Status *string `json:"status" validate:"required"`

	// Time the run started (ISO 8601 UTC).
	StartedAt *strfmt.DateTime `json:"started_at" validate:"required"`

	// Time the run completed. Absent while the run is still in progress.
	CompletedAt *strfmt.DateTime `json:"completed_at,omitempty"`

	// Wall-clock duration of the run in seconds.
	DurationSeconds *int64 `json:"duration_seconds,omitempty"`

	// Human-readable status message or error detail.
	Message *string `json:"message,omitempty"`

	// Data-transfer statistics for a workload run or payload.
	Stats *WorkloadRunStats `json:"stats,omitempty"`

	// Per-payload breakdown of the run.
	PayloadResults []PayloadResult `json:"payload_results" validate:"required"`
}

// Constants associated with the WorkloadRun.RunType property.
// Whether this run was triggered on-demand or by the schedule.
const (
	WorkloadRun_RunType_OnDemand = "on_demand"
	WorkloadRun_RunType_Scheduled = "scheduled"
)

// Constants associated with the WorkloadRun.BackupType property.
// Type of backup executed (full or incremental).
const (
	WorkloadRun_BackupType_Full = "full"
	WorkloadRun_BackupType_Incremental = "incremental"
)

// Constants associated with the WorkloadRun.Status property.
// Current execution status of the run.
const (
	WorkloadRun_Status_Accepted = "accepted"
	WorkloadRun_Status_Canceled = "canceled"
	WorkloadRun_Status_Canceling = "canceling"
	WorkloadRun_Status_Failed = "failed"
	WorkloadRun_Status_Running = "running"
	WorkloadRun_Status_Succeeded = "succeeded"
)

// UnmarshalWorkloadRun unmarshals an instance of WorkloadRun from the specified map of raw messages.
func UnmarshalWorkloadRun(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadRun)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workload_id", &obj.WorkloadID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workload_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "run_type", &obj.RunType)
	if err != nil {
		err = core.SDKErrorf(err, "", "run_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "backup_type", &obj.BackupType)
	if err != nil {
		err = core.SDKErrorf(err, "", "backup_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "started_at", &obj.StartedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "started_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "completed_at", &obj.CompletedAt)
	if err != nil {
		err = core.SDKErrorf(err, "", "completed_at-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "duration_seconds", &obj.DurationSeconds)
	if err != nil {
		err = core.SDKErrorf(err, "", "duration_seconds-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "message", &obj.Message)
	if err != nil {
		err = core.SDKErrorf(err, "", "message-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "stats", &obj.Stats, UnmarshalWorkloadRunStats)
	if err != nil {
		err = core.SDKErrorf(err, "", "stats-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "payload_results", &obj.PayloadResults, UnmarshalPayloadResult)
	if err != nil {
		err = core.SDKErrorf(err, "", "payload_results-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadRunAccepted : Returned immediately when an on-demand run request is accepted.
type WorkloadRunAccepted struct {
	// Unique ID of the queued run (run-{uuid4} format).
	ID *string `json:"id" validate:"required"`

	// ID of the workload for which the run was triggered.
	WorkloadID *string `json:"workload_id" validate:"required"`
}

// UnmarshalWorkloadRunAccepted unmarshals an instance of WorkloadRunAccepted from the specified map of raw messages.
func UnmarshalWorkloadRunAccepted(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadRunAccepted)
	err = core.UnmarshalPrimitive(m, "id", &obj.ID)
	if err != nil {
		err = core.SDKErrorf(err, "", "id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "workload_id", &obj.WorkloadID)
	if err != nil {
		err = core.SDKErrorf(err, "", "workload_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadRunCollection : A paginated collection of workload runs.
type WorkloadRunCollection struct {
	// List of runs ordered by `started_at` descending.
	Runs []WorkloadRun `json:"runs" validate:"required"`

	// Maximum number of resources returned per page.
	Limit *int64 `json:"limit" validate:"required"`

	// A hyperlink to a page of paginated results.
	First *PageLink `json:"first,omitempty"`

	// Link to the next page. Absent on the last page.
	Next *PageLink `json:"next,omitempty"`
}

// UnmarshalWorkloadRunCollection unmarshals an instance of WorkloadRunCollection from the specified map of raw messages.
func UnmarshalWorkloadRunCollection(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadRunCollection)
	err = core.UnmarshalModel(m, "runs", &obj.Runs, UnmarshalWorkloadRun)
	if err != nil {
		err = core.SDKErrorf(err, "", "runs-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "limit", &obj.Limit)
	if err != nil {
		err = core.SDKErrorf(err, "", "limit-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "first", &obj.First, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "first-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "next", &obj.Next, UnmarshalPageLink)
	if err != nil {
		err = core.SDKErrorf(err, "", "next-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// Retrieve the value to be passed to a request to access the next page of results
func (resp *WorkloadRunCollection) GetNextStart() (*string, error) {
	if core.IsNil(resp.Next) {
		return nil, nil
	}
	start, err := core.GetQueryParam(resp.Next.Href, "start")
	if err != nil {
		err = core.SDKErrorf(err, "", "read-query-param-error", common.GetComponentInfo())
		return nil, err
	} else if start == nil {
		return nil, nil
	}
	return start, nil
}

// WorkloadRunStats : Data-transfer statistics for a workload run or payload.
type WorkloadRunStats struct {
	// Total logical size of all data processed, in bytes.
	LogicalSizeBytes *int64 `json:"logical_size_bytes,omitempty"`

	// Number of bytes successfully transferred.
	BytesTransferred *int64 `json:"bytes_transferred,omitempty"`

	// Number of bytes read from the source.
	BytesRead *int64 `json:"bytes_read,omitempty"`

	// Total number of files or objects processed.
	TotalFileCount *int64 `json:"total_file_count,omitempty"`

	// Number of files or objects successfully transferred.
	TransferredFileCount *int64 `json:"transferred_file_count,omitempty"`
}

// UnmarshalWorkloadRunStats unmarshals an instance of WorkloadRunStats from the specified map of raw messages.
func UnmarshalWorkloadRunStats(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadRunStats)
	err = core.UnmarshalPrimitive(m, "logical_size_bytes", &obj.LogicalSizeBytes)
	if err != nil {
		err = core.SDKErrorf(err, "", "logical_size_bytes-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bytes_transferred", &obj.BytesTransferred)
	if err != nil {
		err = core.SDKErrorf(err, "", "bytes_transferred-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "bytes_read", &obj.BytesRead)
	if err != nil {
		err = core.SDKErrorf(err, "", "bytes_read-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "total_file_count", &obj.TotalFileCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "total_file_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "transferred_file_count", &obj.TransferredFileCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "transferred_file_count-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// WorkloadSchedule : Schedule definition for the workload.
type WorkloadSchedule struct {
	// Human-readable name for the schedule / protection policy.
	Name *string `json:"name,omitempty"`

	// Optional description of the schedule.
	Description *string `json:"description,omitempty"`

	// Specifies the backup schedule and retentions of a protection policy.
	BackupPolicy *BackupPolicy `json:"backup_policy" validate:"required"`

	// Time windows when new runs are not started.
	BlackoutWindow []BlackoutWindow `json:"blackout_window" validate:"required"`

	// Extra retention rules applied on top of regular retention.
	ExtendedRetention []ExtendedRetentionPolicy `json:"extended_retention" validate:"required"`

	// Controls how failed runs are retried.
	RetryOptions *RetryOptions `json:"retry_options,omitempty"`
}

// NewWorkloadSchedule : Instantiate WorkloadSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewWorkloadSchedule(backupPolicy *BackupPolicy, blackoutWindow []BlackoutWindow, extendedRetention []ExtendedRetentionPolicy) (_model *WorkloadSchedule, err error) {
	_model = &WorkloadSchedule{
		BackupPolicy: backupPolicy,
		BlackoutWindow: blackoutWindow,
		ExtendedRetention: extendedRetention,
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalWorkloadSchedule unmarshals an instance of WorkloadSchedule from the specified map of raw messages.
func UnmarshalWorkloadSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(WorkloadSchedule)
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "description", &obj.Description)
	if err != nil {
		err = core.SDKErrorf(err, "", "description-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "backup_policy", &obj.BackupPolicy, UnmarshalBackupPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "backup_policy-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "blackout_window", &obj.BlackoutWindow, UnmarshalBlackoutWindow)
	if err != nil {
		err = core.SDKErrorf(err, "", "blackout_window-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "extended_retention", &obj.ExtendedRetention, UnmarshalExtendedRetentionPolicy)
	if err != nil {
		err = core.SDKErrorf(err, "", "extended_retention-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "retry_options", &obj.RetryOptions, UnmarshalRetryOptions)
	if err != nil {
		err = core.SDKErrorf(err, "", "retry_options-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// YearSchedule : Runs on the first or last day of the year.
type YearSchedule struct {
	// Day of the year when the run starts.
	DayOfYear *string `json:"day_of_year" validate:"required"`
}

// Constants associated with the YearSchedule.DayOfYear property.
// Day of the year when the run starts.
const (
	YearSchedule_DayOfYear_First = "first"
	YearSchedule_DayOfYear_Last = "last"
)

// NewYearSchedule : Instantiate YearSchedule (Generic Model Constructor)
func (*BrsMigrationV1) NewYearSchedule(dayOfYear string) (_model *YearSchedule, err error) {
	_model = &YearSchedule{
		DayOfYear: core.StringPtr(dayOfYear),
	}
	err = core.ValidateStruct(_model, "required parameters")
	if err != nil {
		err = core.SDKErrorf(err, "", "model-missing-required", common.GetComponentInfo())
	}
	return
}

// UnmarshalYearSchedule unmarshals an instance of YearSchedule from the specified map of raw messages.
func UnmarshalYearSchedule(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(YearSchedule)
	err = core.UnmarshalPrimitive(m, "day_of_year", &obj.DayOfYear)
	if err != nil {
		err = core.SDKErrorf(err, "", "day_of_year-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HostComputeClassicComputeDetails : Compute details for a Classic host.
// This model "extends" HostCompute
type HostComputeClassicComputeDetails struct {
	// Current power or lifecycle status.
	Status *string `json:"status" validate:"required"`

	// OS family of the instance.
	OsFamily *string `json:"os_family" validate:"required"`

	// GUID that uniquely identifies this instance in the infrastructure.
	GlobalIdentifier *string `json:"global_identifier" validate:"required"`

	// Total network throughput in Mbps. Required on both VPC Virtual Server Instance and bare metal.
	ThroughputMbps *int64 `json:"throughput_mbps" validate:"required"`

	// Public IP addresses of the host. Empty when none.
	PublicIps []string `json:"public_ips" validate:"required"`

	// Display name or hostname of the instance.
	Name *string `json:"name,omitempty"`

	// Operating system image identifier.
	OsType *string `json:"os_type,omitempty"`

	// Primary IP address of the instance.
	IpAddress *string `json:"ip_address,omitempty"`

	// Instance profile name.
	Profile *string `json:"profile,omitempty"`

	// Number of virtual CPUs.
	VcpuCount *int64 `json:"vcpu_count,omitempty"`

	// Memory in gibibytes (GiB).
	MemoryGib *int64 `json:"memory_gib,omitempty"`

	// Boot image ID. Optional — VPC Virtual Server Instance only, not present on bare metal.
	ImageID *string `json:"image_id,omitempty"`

	// Classic datacenter (e.g. dal10).
	Datacenter *string `json:"datacenter" validate:"required"`
}

// Constants associated with the HostComputeClassicComputeDetails.Status property.
// Current power or lifecycle status.
const (
	HostComputeClassicComputeDetails_Status_Deleting = "deleting"
	HostComputeClassicComputeDetails_Status_Failed = "failed"
	HostComputeClassicComputeDetails_Status_Maintenance = "maintenance"
	HostComputeClassicComputeDetails_Status_Pending = "pending"
	HostComputeClassicComputeDetails_Status_Restarting = "restarting"
	HostComputeClassicComputeDetails_Status_Running = "running"
	HostComputeClassicComputeDetails_Status_Starting = "starting"
	HostComputeClassicComputeDetails_Status_Stopped = "stopped"
	HostComputeClassicComputeDetails_Status_Stopping = "stopping"
	HostComputeClassicComputeDetails_Status_Unknown = "unknown"
)

// Constants associated with the HostComputeClassicComputeDetails.OsFamily property.
// OS family of the instance.
const (
	HostComputeClassicComputeDetails_OsFamily_Linux = "linux"
	HostComputeClassicComputeDetails_OsFamily_Windows = "windows"
)

func (*HostComputeClassicComputeDetails) isaHostCompute() bool {
	return true
}

// UnmarshalHostComputeClassicComputeDetails unmarshals an instance of HostComputeClassicComputeDetails from the specified map of raw messages.
func UnmarshalHostComputeClassicComputeDetails(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostComputeClassicComputeDetails)
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_family", &obj.OsFamily)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_family-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "public_ips", &obj.PublicIps)
	if err != nil {
		err = core.SDKErrorf(err, "", "public_ips-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_type", &obj.OsType)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ip_address", &obj.IpAddress)
	if err != nil {
		err = core.SDKErrorf(err, "", "ip_address-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vcpu_count", &obj.VcpuCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "vcpu_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "memory_gib", &obj.MemoryGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "memory_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "image_id", &obj.ImageID)
	if err != nil {
		err = core.SDKErrorf(err, "", "image_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "datacenter", &obj.Datacenter)
	if err != nil {
		err = core.SDKErrorf(err, "", "datacenter-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// HostComputeVPCComputeDetails : Compute details for a VPC host.
// This model "extends" HostCompute
type HostComputeVPCComputeDetails struct {
	// Current power or lifecycle status.
	Status *string `json:"status" validate:"required"`

	// OS family of the instance.
	OsFamily *string `json:"os_family" validate:"required"`

	// GUID that uniquely identifies this instance in the infrastructure.
	GlobalIdentifier *string `json:"global_identifier" validate:"required"`

	// Total network throughput in Mbps. Required on both VPC Virtual Server Instance and bare metal.
	ThroughputMbps *int64 `json:"throughput_mbps" validate:"required"`

	// Public IP addresses of the host. Empty when none.
	PublicIps []string `json:"public_ips" validate:"required"`

	// Display name or hostname of the instance.
	Name *string `json:"name,omitempty"`

	// Operating system image identifier.
	OsType *string `json:"os_type,omitempty"`

	// Primary IP address of the instance.
	IpAddress *string `json:"ip_address,omitempty"`

	// Instance profile name.
	Profile *string `json:"profile,omitempty"`

	// Number of virtual CPUs.
	VcpuCount *int64 `json:"vcpu_count,omitempty"`

	// Memory in gibibytes (GiB).
	MemoryGib *int64 `json:"memory_gib,omitempty"`

	// Boot image ID. Optional — VPC Virtual Server Instance only, not present on bare metal.
	ImageID *string `json:"image_id,omitempty"`

	// VPC region.
	Region *string `json:"region" validate:"required"`

	// VPC zone.
	Zone *string `json:"zone" validate:"required"`

	// Lifecycle state of the instance.
	LifecycleState *string `json:"lifecycle_state" validate:"required"`

	// Health state of the instance.
	HealthState *string `json:"health_state" validate:"required"`

	// CPU architecture of the instance.
	CpuArchitecture *string `json:"cpu_architecture" validate:"required"`

	// ID of the subnet the primary network interface is attached to.
	SubnetID *string `json:"subnet_id" validate:"required"`

	// Security group IDs on the primary network interface. Empty array when none.
	SecurityGroups []string `json:"security_groups" validate:"required"`

	// ID of the IBM Cloud resource group this instance belongs to.
	ResourceGroupID *string `json:"resource_group_id" validate:"required"`

	// IBM Cloud Resource Name for this instance.
	Crn *string `json:"crn,omitempty"`

	// ID of the VPC this instance belongs to.
	VpcID *string `json:"vpc_id,omitempty"`

	// Name of the VPC.
	VpcName *string `json:"vpc_name,omitempty"`

	// Migration service `vol-*` ID of the boot volume.
	BootVolumeID *string `json:"boot_volume_id,omitempty"`
}

// Constants associated with the HostComputeVPCComputeDetails.Status property.
// Current power or lifecycle status.
const (
	HostComputeVPCComputeDetails_Status_Deleting = "deleting"
	HostComputeVPCComputeDetails_Status_Failed = "failed"
	HostComputeVPCComputeDetails_Status_Maintenance = "maintenance"
	HostComputeVPCComputeDetails_Status_Pending = "pending"
	HostComputeVPCComputeDetails_Status_Restarting = "restarting"
	HostComputeVPCComputeDetails_Status_Running = "running"
	HostComputeVPCComputeDetails_Status_Starting = "starting"
	HostComputeVPCComputeDetails_Status_Stopped = "stopped"
	HostComputeVPCComputeDetails_Status_Stopping = "stopping"
	HostComputeVPCComputeDetails_Status_Unknown = "unknown"
)

// Constants associated with the HostComputeVPCComputeDetails.OsFamily property.
// OS family of the instance.
const (
	HostComputeVPCComputeDetails_OsFamily_Linux = "linux"
	HostComputeVPCComputeDetails_OsFamily_Windows = "windows"
)

// Constants associated with the HostComputeVPCComputeDetails.LifecycleState property.
// Lifecycle state of the instance.
const (
	HostComputeVPCComputeDetails_LifecycleState_Deleting = "deleting"
	HostComputeVPCComputeDetails_LifecycleState_Failed = "failed"
	HostComputeVPCComputeDetails_LifecycleState_Pending = "pending"
	HostComputeVPCComputeDetails_LifecycleState_Stable = "stable"
	HostComputeVPCComputeDetails_LifecycleState_Suspended = "suspended"
	HostComputeVPCComputeDetails_LifecycleState_Updating = "updating"
	HostComputeVPCComputeDetails_LifecycleState_Waiting = "waiting"
)

// Constants associated with the HostComputeVPCComputeDetails.HealthState property.
// Health state of the instance.
const (
	HostComputeVPCComputeDetails_HealthState_Degraded = "degraded"
	HostComputeVPCComputeDetails_HealthState_Faulted = "faulted"
	HostComputeVPCComputeDetails_HealthState_Inapplicable = "inapplicable"
	HostComputeVPCComputeDetails_HealthState_Ok = "ok"
)

// Constants associated with the HostComputeVPCComputeDetails.CpuArchitecture property.
// CPU architecture of the instance.
const (
	HostComputeVPCComputeDetails_CpuArchitecture_Amd64 = "amd64"
	HostComputeVPCComputeDetails_CpuArchitecture_S390x = "s390x"
)

func (*HostComputeVPCComputeDetails) isaHostCompute() bool {
	return true
}

// UnmarshalHostComputeVPCComputeDetails unmarshals an instance of HostComputeVPCComputeDetails from the specified map of raw messages.
func UnmarshalHostComputeVPCComputeDetails(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(HostComputeVPCComputeDetails)
	err = core.UnmarshalPrimitive(m, "status", &obj.Status)
	if err != nil {
		err = core.SDKErrorf(err, "", "status-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_family", &obj.OsFamily)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_family-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "public_ips", &obj.PublicIps)
	if err != nil {
		err = core.SDKErrorf(err, "", "public_ips-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "os_type", &obj.OsType)
	if err != nil {
		err = core.SDKErrorf(err, "", "os_type-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "ip_address", &obj.IpAddress)
	if err != nil {
		err = core.SDKErrorf(err, "", "ip_address-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vcpu_count", &obj.VcpuCount)
	if err != nil {
		err = core.SDKErrorf(err, "", "vcpu_count-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "memory_gib", &obj.MemoryGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "memory_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "image_id", &obj.ImageID)
	if err != nil {
		err = core.SDKErrorf(err, "", "image_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "region", &obj.Region)
	if err != nil {
		err = core.SDKErrorf(err, "", "region-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "zone", &obj.Zone)
	if err != nil {
		err = core.SDKErrorf(err, "", "zone-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lifecycle_state", &obj.LifecycleState)
	if err != nil {
		err = core.SDKErrorf(err, "", "lifecycle_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "health_state", &obj.HealthState)
	if err != nil {
		err = core.SDKErrorf(err, "", "health_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "cpu_architecture", &obj.CpuArchitecture)
	if err != nil {
		err = core.SDKErrorf(err, "", "cpu_architecture-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "subnet_id", &obj.SubnetID)
	if err != nil {
		err = core.SDKErrorf(err, "", "subnet_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "security_groups", &obj.SecurityGroups)
	if err != nil {
		err = core.SDKErrorf(err, "", "security_groups-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_group_id", &obj.ResourceGroupID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_group_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn", &obj.Crn)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_id", &obj.VpcID)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "vpc_name", &obj.VpcName)
	if err != nil {
		err = core.SDKErrorf(err, "", "vpc_name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "boot_volume_id", &obj.BootVolumeID)
	if err != nil {
		err = core.SDKErrorf(err, "", "boot_volume_id-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// VolumeStorageClassicVolumeStorageDetails : Storage details common to all volumes.
// This model "extends" VolumeStorage
type VolumeStorageClassicVolumeStorageDetails struct {
	// Volume ID in IBM Cloud.
	GlobalIdentifier *string `json:"global_identifier" validate:"required"`

	// Human-readable name of the volume as set in IBM Cloud.
	Name *string `json:"name,omitempty"`

	// Provisioned capacity in gibibytes (GiB).
	CapacityGib *int64 `json:"capacity_gib,omitempty"`

	// Maximum I/O operations per second. Not present when not reported for the volume type.
	Iops *int64 `json:"iops,omitempty"`

	// Volume profile or tier.
	Profile *string `json:"profile,omitempty"`

	// Lifecycle state of the volume.
	LifecycleState *string `json:"lifecycle_state" validate:"required"`

	// Encryption type of the volume, `provider_managed` or `user_managed`.
	Encryption *string `json:"encryption,omitempty"`

	// Maximum throughput in Mbps. Not present when not applicable.
	ThroughputMbps *int64 `json:"throughput_mbps,omitempty"`

	// NFS mount paths of a file volume. Empty for block, SAN, and local volumes. VPC file volumes have one entry per mount
	// target.
	SourcePaths []SourcePath `json:"source_paths" validate:"required"`

	// Classic datacenter slug where this volume is provisioned (e.g. dal10).
	Datacenter *string `json:"datacenter" validate:"required"`

	// iSCSI portal IP addresses. Populated for Classic block (iSCSI) volumes only.
	IscsiTargetIps []string `json:"iscsi_target_ips" validate:"required"`
}

// Constants associated with the VolumeStorageClassicVolumeStorageDetails.LifecycleState property.
// Lifecycle state of the volume.
const (
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Deleting = "deleting"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Failed = "failed"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Pending = "pending"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Stable = "stable"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Suspended = "suspended"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Unusable = "unusable"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Updating = "updating"
	VolumeStorageClassicVolumeStorageDetails_LifecycleState_Waiting = "waiting"
)

func (*VolumeStorageClassicVolumeStorageDetails) isaVolumeStorage() bool {
	return true
}

// UnmarshalVolumeStorageClassicVolumeStorageDetails unmarshals an instance of VolumeStorageClassicVolumeStorageDetails from the specified map of raw messages.
func UnmarshalVolumeStorageClassicVolumeStorageDetails(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(VolumeStorageClassicVolumeStorageDetails)
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "capacity_gib", &obj.CapacityGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "capacity_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "iops", &obj.Iops)
	if err != nil {
		err = core.SDKErrorf(err, "", "iops-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lifecycle_state", &obj.LifecycleState)
	if err != nil {
		err = core.SDKErrorf(err, "", "lifecycle_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "encryption", &obj.Encryption)
	if err != nil {
		err = core.SDKErrorf(err, "", "encryption-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "source_paths", &obj.SourcePaths, UnmarshalSourcePath)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_paths-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "datacenter", &obj.Datacenter)
	if err != nil {
		err = core.SDKErrorf(err, "", "datacenter-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "iscsi_target_ips", &obj.IscsiTargetIps)
	if err != nil {
		err = core.SDKErrorf(err, "", "iscsi_target_ips-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

// VolumeStorageVPCVolumeStorageDetails : Storage details common to all volumes.
// This model "extends" VolumeStorage
type VolumeStorageVPCVolumeStorageDetails struct {
	// Volume ID in IBM Cloud.
	GlobalIdentifier *string `json:"global_identifier" validate:"required"`

	// Human-readable name of the volume as set in IBM Cloud.
	Name *string `json:"name,omitempty"`

	// Provisioned capacity in gibibytes (GiB).
	CapacityGib *int64 `json:"capacity_gib,omitempty"`

	// Maximum I/O operations per second. Not present when not reported for the volume type.
	Iops *int64 `json:"iops,omitempty"`

	// Volume profile or tier.
	Profile *string `json:"profile,omitempty"`

	// Lifecycle state of the volume.
	LifecycleState *string `json:"lifecycle_state" validate:"required"`

	// Encryption type of the volume, `provider_managed` or `user_managed`.
	Encryption *string `json:"encryption,omitempty"`

	// Maximum throughput in Mbps. Not present when not applicable.
	ThroughputMbps *int64 `json:"throughput_mbps,omitempty"`

	// NFS mount paths of a file volume. Empty for block, SAN, and local volumes. VPC file volumes have one entry per mount
	// target.
	SourcePaths []SourcePath `json:"source_paths" validate:"required"`

	// VPC region (e.g. us-south).
	Region *string `json:"region" validate:"required"`

	// VPC zone (e.g. us-south-1).
	Zone *string `json:"zone" validate:"required"`

	// IBM Cloud CRN for this VPC volume.
	Crn *string `json:"crn,omitempty"`

	// ID of the IBM Cloud resource group this volume belongs to.
	ResourceGroupID *string `json:"resource_group_id,omitempty"`

	// Replication role of the file share: `none`, `source`, or `replica`.
	ReplicationRole *string `json:"replication_role" validate:"required"`

	// Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.
	AccessControlMode *string `json:"access_control_mode" validate:"required"`

	// Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.
	AvailabilityMode *string `json:"availability_mode" validate:"required"`
}

// Constants associated with the VolumeStorageVPCVolumeStorageDetails.LifecycleState property.
// Lifecycle state of the volume.
const (
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Deleting = "deleting"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Failed = "failed"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Pending = "pending"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Stable = "stable"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Suspended = "suspended"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Unusable = "unusable"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Updating = "updating"
	VolumeStorageVPCVolumeStorageDetails_LifecycleState_Waiting = "waiting"
)

// Constants associated with the VolumeStorageVPCVolumeStorageDetails.ReplicationRole property.
// Replication role of the file share: `none`, `source`, or `replica`.
const (
	VolumeStorageVPCVolumeStorageDetails_ReplicationRole_None = "none"
	VolumeStorageVPCVolumeStorageDetails_ReplicationRole_Replica = "replica"
	VolumeStorageVPCVolumeStorageDetails_ReplicationRole_Source = "source"
)

// Constants associated with the VolumeStorageVPCVolumeStorageDetails.AccessControlMode property.
// Access control mode of the file share: `security_group` or `vpc`. `none` when not applicable.
const (
	VolumeStorageVPCVolumeStorageDetails_AccessControlMode_None = "none"
	VolumeStorageVPCVolumeStorageDetails_AccessControlMode_SecurityGroup = "security_group"
	VolumeStorageVPCVolumeStorageDetails_AccessControlMode_Vpc = "vpc"
)

// Constants associated with the VolumeStorageVPCVolumeStorageDetails.AvailabilityMode property.
// Availability scope of the file share: `regional` or `zonal`. `none` when not applicable.
const (
	VolumeStorageVPCVolumeStorageDetails_AvailabilityMode_None = "none"
	VolumeStorageVPCVolumeStorageDetails_AvailabilityMode_Regional = "regional"
	VolumeStorageVPCVolumeStorageDetails_AvailabilityMode_Zonal = "zonal"
)

func (*VolumeStorageVPCVolumeStorageDetails) isaVolumeStorage() bool {
	return true
}

// UnmarshalVolumeStorageVPCVolumeStorageDetails unmarshals an instance of VolumeStorageVPCVolumeStorageDetails from the specified map of raw messages.
func UnmarshalVolumeStorageVPCVolumeStorageDetails(m map[string]json.RawMessage, result interface{}) (err error) {
	obj := new(VolumeStorageVPCVolumeStorageDetails)
	err = core.UnmarshalPrimitive(m, "global_identifier", &obj.GlobalIdentifier)
	if err != nil {
		err = core.SDKErrorf(err, "", "global_identifier-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "name", &obj.Name)
	if err != nil {
		err = core.SDKErrorf(err, "", "name-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "capacity_gib", &obj.CapacityGib)
	if err != nil {
		err = core.SDKErrorf(err, "", "capacity_gib-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "iops", &obj.Iops)
	if err != nil {
		err = core.SDKErrorf(err, "", "iops-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "profile", &obj.Profile)
	if err != nil {
		err = core.SDKErrorf(err, "", "profile-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "lifecycle_state", &obj.LifecycleState)
	if err != nil {
		err = core.SDKErrorf(err, "", "lifecycle_state-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "encryption", &obj.Encryption)
	if err != nil {
		err = core.SDKErrorf(err, "", "encryption-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "throughput_mbps", &obj.ThroughputMbps)
	if err != nil {
		err = core.SDKErrorf(err, "", "throughput_mbps-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalModel(m, "source_paths", &obj.SourcePaths, UnmarshalSourcePath)
	if err != nil {
		err = core.SDKErrorf(err, "", "source_paths-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "region", &obj.Region)
	if err != nil {
		err = core.SDKErrorf(err, "", "region-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "zone", &obj.Zone)
	if err != nil {
		err = core.SDKErrorf(err, "", "zone-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "crn", &obj.Crn)
	if err != nil {
		err = core.SDKErrorf(err, "", "crn-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "resource_group_id", &obj.ResourceGroupID)
	if err != nil {
		err = core.SDKErrorf(err, "", "resource_group_id-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "replication_role", &obj.ReplicationRole)
	if err != nil {
		err = core.SDKErrorf(err, "", "replication_role-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "access_control_mode", &obj.AccessControlMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "access_control_mode-error", common.GetComponentInfo())
		return
	}
	err = core.UnmarshalPrimitive(m, "availability_mode", &obj.AvailabilityMode)
	if err != nil {
		err = core.SDKErrorf(err, "", "availability_mode-error", common.GetComponentInfo())
		return
	}
	reflect.ValueOf(result).Elem().Set(reflect.ValueOf(obj))
	return
}

//
// MigrationsPager can be used to simplify the use of the "ListMigrations" method.
//
type MigrationsPager struct {
	hasNext bool
	options *ListMigrationsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewMigrationsPager returns a new MigrationsPager instance.
func (brsMigration *BrsMigrationV1) NewMigrationsPager(options *ListMigrationsOptions) (pager *MigrationsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &MigrationsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *MigrationsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *MigrationsPager) GetNextWithContext(ctx context.Context) (page []Migration, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *MigrationCollection
	result, _, err = pager.client.ListMigrationsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Migrations

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *MigrationsPager) GetAllWithContext(ctx context.Context) (allItems []Migration, err error) {
	for pager.HasNext() {
		var nextPage []Migration
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *MigrationsPager) GetNext() (page []Migration, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *MigrationsPager) GetAll() (allItems []Migration, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// InstanceMigrationsPager can be used to simplify the use of the "ListInstanceMigrations" method.
//
type InstanceMigrationsPager struct {
	hasNext bool
	options *ListInstanceMigrationsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewInstanceMigrationsPager returns a new InstanceMigrationsPager instance.
func (brsMigration *BrsMigrationV1) NewInstanceMigrationsPager(options *ListInstanceMigrationsOptions) (pager *InstanceMigrationsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &InstanceMigrationsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *InstanceMigrationsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *InstanceMigrationsPager) GetNextWithContext(ctx context.Context) (page []Migration, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *MigrationCollection
	result, _, err = pager.client.ListInstanceMigrationsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Migrations

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *InstanceMigrationsPager) GetAllWithContext(ctx context.Context) (allItems []Migration, err error) {
	for pager.HasNext() {
		var nextPage []Migration
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *InstanceMigrationsPager) GetNext() (page []Migration, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *InstanceMigrationsPager) GetAll() (allItems []Migration, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// HostsPager can be used to simplify the use of the "ListHosts" method.
//
type HostsPager struct {
	hasNext bool
	options *ListHostsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewHostsPager returns a new HostsPager instance.
func (brsMigration *BrsMigrationV1) NewHostsPager(options *ListHostsOptions) (pager *HostsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &HostsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *HostsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *HostsPager) GetNextWithContext(ctx context.Context) (page []Host, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *HostCollection
	result, _, err = pager.client.ListHostsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Hosts

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *HostsPager) GetAllWithContext(ctx context.Context) (allItems []Host, err error) {
	for pager.HasNext() {
		var nextPage []Host
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *HostsPager) GetNext() (page []Host, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *HostsPager) GetAll() (allItems []Host, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// VolumesPager can be used to simplify the use of the "ListVolumes" method.
//
type VolumesPager struct {
	hasNext bool
	options *ListVolumesOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewVolumesPager returns a new VolumesPager instance.
func (brsMigration *BrsMigrationV1) NewVolumesPager(options *ListVolumesOptions) (pager *VolumesPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &VolumesPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *VolumesPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *VolumesPager) GetNextWithContext(ctx context.Context) (page []Volume, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *VolumeCollection
	result, _, err = pager.client.ListVolumesWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Volumes

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *VolumesPager) GetAllWithContext(ctx context.Context) (allItems []Volume, err error) {
	for pager.HasNext() {
		var nextPage []Volume
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *VolumesPager) GetNext() (page []Volume, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *VolumesPager) GetAll() (allItems []Volume, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// WorkloadsPager can be used to simplify the use of the "ListWorkloads" method.
//
type WorkloadsPager struct {
	hasNext bool
	options *ListWorkloadsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewWorkloadsPager returns a new WorkloadsPager instance.
func (brsMigration *BrsMigrationV1) NewWorkloadsPager(options *ListWorkloadsOptions) (pager *WorkloadsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &WorkloadsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *WorkloadsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *WorkloadsPager) GetNextWithContext(ctx context.Context) (page []Workload, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *WorkloadCollection
	result, _, err = pager.client.ListWorkloadsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Workloads

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *WorkloadsPager) GetAllWithContext(ctx context.Context) (allItems []Workload, err error) {
	for pager.HasNext() {
		var nextPage []Workload
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadsPager) GetNext() (page []Workload, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadsPager) GetAll() (allItems []Workload, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// WorkloadPayloadsPager can be used to simplify the use of the "ListWorkloadPayloads" method.
//
type WorkloadPayloadsPager struct {
	hasNext bool
	options *ListWorkloadPayloadsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewWorkloadPayloadsPager returns a new WorkloadPayloadsPager instance.
func (brsMigration *BrsMigrationV1) NewWorkloadPayloadsPager(options *ListWorkloadPayloadsOptions) (pager *WorkloadPayloadsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &WorkloadPayloadsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *WorkloadPayloadsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *WorkloadPayloadsPager) GetNextWithContext(ctx context.Context) (page []WorkloadPayloadMapping, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *WorkloadPayloadListResponse
	result, _, err = pager.client.ListWorkloadPayloadsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Payloads

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *WorkloadPayloadsPager) GetAllWithContext(ctx context.Context) (allItems []WorkloadPayloadMapping, err error) {
	for pager.HasNext() {
		var nextPage []WorkloadPayloadMapping
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadPayloadsPager) GetNext() (page []WorkloadPayloadMapping, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadPayloadsPager) GetAll() (allItems []WorkloadPayloadMapping, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// WorkloadRunsPager can be used to simplify the use of the "ListWorkloadRuns" method.
//
type WorkloadRunsPager struct {
	hasNext bool
	options *ListWorkloadRunsOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewWorkloadRunsPager returns a new WorkloadRunsPager instance.
func (brsMigration *BrsMigrationV1) NewWorkloadRunsPager(options *ListWorkloadRunsOptions) (pager *WorkloadRunsPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &WorkloadRunsPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *WorkloadRunsPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *WorkloadRunsPager) GetNextWithContext(ctx context.Context) (page []WorkloadRun, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *WorkloadRunCollection
	result, _, err = pager.client.ListWorkloadRunsWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Runs

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *WorkloadRunsPager) GetAllWithContext(ctx context.Context) (allItems []WorkloadRun, err error) {
	for pager.HasNext() {
		var nextPage []WorkloadRun
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadRunsPager) GetNext() (page []WorkloadRun, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadRunsPager) GetAll() (allItems []WorkloadRun, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// WorkloadHistoryPager can be used to simplify the use of the "ListWorkloadHistory" method.
//
type WorkloadHistoryPager struct {
	hasNext bool
	options *ListWorkloadHistoryOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewWorkloadHistoryPager returns a new WorkloadHistoryPager instance.
func (brsMigration *BrsMigrationV1) NewWorkloadHistoryPager(options *ListWorkloadHistoryOptions) (pager *WorkloadHistoryPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &WorkloadHistoryPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *WorkloadHistoryPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *WorkloadHistoryPager) GetNextWithContext(ctx context.Context) (page []WorkloadHistoryEntry, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *WorkloadHistoryListResponse
	result, _, err = pager.client.ListWorkloadHistoryWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.History

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *WorkloadHistoryPager) GetAllWithContext(ctx context.Context) (allItems []WorkloadHistoryEntry, err error) {
	for pager.HasNext() {
		var nextPage []WorkloadHistoryEntry
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadHistoryPager) GetNext() (page []WorkloadHistoryEntry, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *WorkloadHistoryPager) GetAll() (allItems []WorkloadHistoryEntry, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

//
// DiscoverPager can be used to simplify the use of the "ListDiscover" method.
//
type DiscoverPager struct {
	hasNext bool
	options *ListDiscoverOptions
	client  *BrsMigrationV1
	pageContext struct {
		next *string
	}
}

// NewDiscoverPager returns a new DiscoverPager instance.
func (brsMigration *BrsMigrationV1) NewDiscoverPager(options *ListDiscoverOptions) (pager *DiscoverPager, err error) {
	if options.Start != nil && *options.Start != "" {
		err = core.SDKErrorf(nil, "the 'options.Start' field should not be set", "no-query-setting", common.GetComponentInfo())
		return
	}

	optionsCopy := *options
	pager = &DiscoverPager{
		hasNext: true,
		options: &optionsCopy,
		client:  brsMigration,
	}
	return
}

// HasNext returns true if there are potentially more results to be retrieved.
func (pager *DiscoverPager) HasNext() bool {
	return pager.hasNext
}

// GetNextWithContext returns the next page of results using the specified Context.
func (pager *DiscoverPager) GetNextWithContext(ctx context.Context) (page []DiscoverJob, err error) {
	if !pager.HasNext() {
		return nil, fmt.Errorf("no more results available")
	}

	pager.options.Start = pager.pageContext.next

	var result *DiscoverJobCollection
	result, _, err = pager.client.ListDiscoverWithContext(ctx, pager.options)
	if err != nil {
		err = core.RepurposeSDKProblem(err, "error-getting-next-page")
		return
	}

	var next *string
	if result.Next != nil {
		var start *string
		start, err = core.GetQueryParam(result.Next.Href, "start")
		if err != nil {
			errMsg := fmt.Sprintf("error retrieving 'start' query parameter from URL '%s': %s", *result.Next.Href, err.Error())
			err = core.SDKErrorf(err, errMsg, "get-query-error", common.GetComponentInfo())
			return
		}
		next = start
	}
	pager.pageContext.next = next
	pager.hasNext = (pager.pageContext.next != nil)
	page = result.Discover

	return
}

// GetAllWithContext returns all results by invoking GetNextWithContext() repeatedly
// until all pages of results have been retrieved.
func (pager *DiscoverPager) GetAllWithContext(ctx context.Context) (allItems []DiscoverJob, err error) {
	for pager.HasNext() {
		var nextPage []DiscoverJob
		nextPage, err = pager.GetNextWithContext(ctx)
		if err != nil {
			err = core.RepurposeSDKProblem(err, "error-getting-next-page")
			return
		}
		allItems = append(allItems, nextPage...)
	}
	return
}

// GetNext invokes GetNextWithContext() using context.Background() as the Context parameter.
func (pager *DiscoverPager) GetNext() (page []DiscoverJob, err error) {
	page, err = pager.GetNextWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}

// GetAll invokes GetAllWithContext() using context.Background() as the Context parameter.
func (pager *DiscoverPager) GetAll() (allItems []DiscoverJob, err error) {
	allItems, err = pager.GetAllWithContext(context.Background())
	err = core.RepurposeSDKProblem(err, "")
	return
}
