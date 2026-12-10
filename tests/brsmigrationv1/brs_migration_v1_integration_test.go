//go:build integration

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
	"fmt"
	"log"
	"os"
	"time"

	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/ibm-brs-migration-sdk-go/brsmigrationv1"
	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"
)

/**
 * This file contains an integration test for the brsmigrationv1 package.
 *
 * Notes:
 *
 * The integration test will automatically skip tests if the required config file is not available.
 */

var _ = Describe(`BrsMigrationV1 Integration Tests`, func() {
	const externalConfigFile = "../brs_migration_v1.env"

	var (
		err          error
		brsMigrationService *brsmigrationv1.BrsMigrationV1
		serviceURL   string
		config       map[string]string
	)

	var shouldSkipTest = func() {
		Skip("External configuration is not available, skipping tests...")
	}

	Describe(`External configuration`, func() {
		It("Successfully load the configuration", func() {
			_, err = os.Stat(externalConfigFile)
			if err != nil {
				Skip("External configuration file not found, skipping tests: " + err.Error())
			}

			os.Setenv("IBM_CREDENTIALS_FILE", externalConfigFile)
			config, err = core.GetServiceProperties(brsmigrationv1.DefaultServiceName)
			if err != nil {
				Skip("Error loading service properties, skipping tests: " + err.Error())
			}
			serviceURL = config["URL"]
			if serviceURL == "" {
				Skip("Unable to load service URL configuration property, skipping tests")
			}

			fmt.Fprintf(GinkgoWriter, "Service URL: %v\n", serviceURL)
			shouldSkipTest = func() {}
		})
	})

	Describe(`Client initialization`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It("Successfully construct the service client instance", func() {
			brsMigrationServiceOptions := &brsmigrationv1.BrsMigrationV1Options{}

			brsMigrationService, err = brsmigrationv1.NewBrsMigrationV1UsingExternalConfig(brsMigrationServiceOptions)
			Expect(err).To(BeNil())
			Expect(brsMigrationService).ToNot(BeNil())
			Expect(brsMigrationService.Service.Options.URL).To(Equal(serviceURL))

			core.SetLogger(core.NewLogger(core.LevelDebug, log.New(GinkgoWriter, "", log.LstdFlags), log.New(GinkgoWriter, "", log.LstdFlags)))
			brsMigrationService.EnableRetries(4, 30*time.Second)
		})
	})

	Describe(`CreateMigration - Create a migration`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CreateMigration(createMigrationOptions *CreateMigrationOptions)`, func() {
			createMigrationOptions := &brsmigrationv1.CreateMigrationOptions{
				Name: core.StringPtr("prod-classic-to-vpc"),
				BrsCrn: core.StringPtr("crn:v1:bluemix:public:backup-recovery:us-south:a/123456:abcdef01-2345-6789-abcd-ef0123456789::"),
				Description: core.StringPtr("Migrate production Classic workloads to VPC"),
			}

			migration, response, err := brsMigrationService.CreateMigration(createMigrationOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(201))
			Expect(migration).ToNot(BeNil())
		})
	})

	Describe(`ListMigrations - List migrations`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListMigrations(listMigrationsOptions *ListMigrationsOptions) with pagination`, func(){
			listMigrationsOptions := &brsmigrationv1.ListMigrationsOptions{
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
				State: core.StringPtr("active"),
			}

			listMigrationsOptions.Start = nil
			listMigrationsOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.Migration
			for {
				migrationCollection, response, err := brsMigrationService.ListMigrations(listMigrationsOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(migrationCollection).ToNot(BeNil())
				allResults = append(allResults, migrationCollection.Migrations...)

				listMigrationsOptions.Start, err = migrationCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listMigrationsOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListMigrations(listMigrationsOptions *ListMigrationsOptions) using MigrationsPager`, func(){
			listMigrationsOptions := &brsmigrationv1.ListMigrationsOptions{
				Limit: core.Int64Ptr(int64(10)),
				State: core.StringPtr("active"),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewMigrationsPager(listMigrationsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.Migration
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewMigrationsPager(listMigrationsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListMigrations() returned a total of %d item(s) using MigrationsPager.\n", len(allResults))
		})
	})

	Describe(`GetMigration - Get a migration`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetMigration(getMigrationOptions *GetMigrationOptions)`, func() {
			getMigrationOptions := &brsmigrationv1.GetMigrationOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
			}

			migration, response, err := brsMigrationService.GetMigration(getMigrationOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(migration).ToNot(BeNil())
		})
	})

	Describe(`UpdateMigration - Update a migration`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`UpdateMigration(updateMigrationOptions *UpdateMigrationOptions)`, func() {
			updateMigrationOptions := &brsmigrationv1.UpdateMigrationOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Name: core.StringPtr("prod-classic-to-vpc-v2"),
				Description: core.StringPtr("Updated migration description"),
			}

			migration, response, err := brsMigrationService.UpdateMigration(updateMigrationOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(migration).ToNot(BeNil())
		})
	})

	Describe(`RegisterHost - Register a host`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`RegisterHost(registerHostOptions *RegisterHostOptions)`, func() {
			registerHostOptions := &brsmigrationv1.RegisterHostOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Type: core.StringPtr("virtual_server"),
				Env: core.StringPtr("classic"),
				GlobalIdentifier: core.StringPtr("a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Datacenter: core.StringPtr("dal10"),
				Region: core.StringPtr("testString"),
				Zone: core.StringPtr("testString"),
			}

			host, response, err := brsMigrationService.RegisterHost(registerHostOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(201))
			Expect(host).ToNot(BeNil())
		})
	})

	Describe(`ListHosts - List hosts`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListHosts(listHostsOptions *ListHostsOptions) with pagination`, func(){
			listHostsOptions := &brsmigrationv1.ListHostsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
				Env: core.StringPtr("classic"),
				Type: core.StringPtr("virtual_server"),
				Migrated: core.BoolPtr(true),
			}

			listHostsOptions.Start = nil
			listHostsOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.Host
			for {
				hostCollection, response, err := brsMigrationService.ListHosts(listHostsOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(hostCollection).ToNot(BeNil())
				allResults = append(allResults, hostCollection.Hosts...)

				listHostsOptions.Start, err = hostCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listHostsOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListHosts(listHostsOptions *ListHostsOptions) using HostsPager`, func(){
			listHostsOptions := &brsmigrationv1.ListHostsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Env: core.StringPtr("classic"),
				Type: core.StringPtr("virtual_server"),
				Migrated: core.BoolPtr(true),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewHostsPager(listHostsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.Host
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewHostsPager(listHostsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListHosts() returned a total of %d item(s) using HostsPager.\n", len(allResults))
		})
	})

	Describe(`GetHost - Get a host`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetHost(getHostOptions *GetHostOptions)`, func() {
			getHostOptions := &brsmigrationv1.GetHostOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				HostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			host, response, err := brsMigrationService.GetHost(getHostOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(host).ToNot(BeNil())
		})
	})

	Describe(`GetHostStatus - Get the live status of a host`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetHostStatus(getHostStatusOptions *GetHostStatusOptions)`, func() {
			getHostStatusOptions := &brsmigrationv1.GetHostStatusOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				HostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			host, response, err := brsMigrationService.GetHostStatus(getHostStatusOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(host).ToNot(BeNil())
		})
	})

	Describe(`RegisterVolume - Register a volume`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`RegisterVolume(registerVolumeOptions *RegisterVolumeOptions)`, func() {
			registerVolumeOptions := &brsmigrationv1.RegisterVolumeOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Env: core.StringPtr("vpc"),
				StorageType: core.StringPtr("block"),
				GlobalIdentifier: core.StringPtr("r134-abcdef01-2345-6789-abcd-ef0123456789"),
				Datacenter: core.StringPtr("testString"),
				Region: core.StringPtr("us-south"),
				Zone: core.StringPtr("us-south-1"),
			}

			volume, response, err := brsMigrationService.RegisterVolume(registerVolumeOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(201))
			Expect(volume).ToNot(BeNil())
		})
	})

	Describe(`ListVolumes - List volumes`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListVolumes(listVolumesOptions *ListVolumesOptions) with pagination`, func(){
			listVolumesOptions := &brsmigrationv1.ListVolumesOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
				Env: core.StringPtr("classic"),
				StorageType: core.StringPtr("block"),
				Migrated: core.BoolPtr(true),
			}

			listVolumesOptions.Start = nil
			listVolumesOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.Volume
			for {
				volumeCollection, response, err := brsMigrationService.ListVolumes(listVolumesOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(volumeCollection).ToNot(BeNil())
				allResults = append(allResults, volumeCollection.Volumes...)

				listVolumesOptions.Start, err = volumeCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listVolumesOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListVolumes(listVolumesOptions *ListVolumesOptions) using VolumesPager`, func(){
			listVolumesOptions := &brsmigrationv1.ListVolumesOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Env: core.StringPtr("classic"),
				StorageType: core.StringPtr("block"),
				Migrated: core.BoolPtr(true),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewVolumesPager(listVolumesOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.Volume
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewVolumesPager(listVolumesOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListVolumes() returned a total of %d item(s) using VolumesPager.\n", len(allResults))
		})
	})

	Describe(`GetVolume - Get a volume`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetVolume(getVolumeOptions *GetVolumeOptions)`, func() {
			getVolumeOptions := &brsmigrationv1.GetVolumeOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				VolumeID: core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"),
			}

			volume, response, err := brsMigrationService.GetVolume(getVolumeOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(volume).ToNot(BeNil())
		})
	})

	Describe(`UpdateVolume - Update a volume's host attachments`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`UpdateVolume(updateVolumeOptions *UpdateVolumeOptions)`, func() {
			hostAttachmentModel := &brsmigrationv1.HostAttachment{
				HostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				MountPath: core.StringPtr("/mnt/data"),
				Type: core.StringPtr("ext4"),
				BlockDevice: core.StringPtr("/dev/xvdc"),
				DeviceID: core.StringPtr("0717-80b3e36e-41f4-40e9-bd56-beae81792a68-679qb"),
			}

			updateVolumeOptions := &brsmigrationv1.UpdateVolumeOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				VolumeID: core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"),
				HostAttachments: []brsmigrationv1.HostAttachment{*hostAttachmentModel},
			}

			volume, response, err := brsMigrationService.UpdateVolume(updateVolumeOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(volume).ToNot(BeNil())
		})
	})

	Describe(`CreateWorkload - Create a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CreateWorkload(createWorkloadOptions *CreateWorkloadOptions)`, func() {
			dataPayloadModel := &brsmigrationv1.DataPayload{
				VolumeID: core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"),
				Type: core.StringPtr("ext4"),
				Path: core.StringPtr("/mnt/data"),
			}

			dataSpecModel := &brsmigrationv1.DataSpec{
				DataFormat: core.StringPtr("raw"),
				Source: dataPayloadModel,
				Destination: dataPayloadModel,
			}

			workloadPayloadMappingInputModel := &brsmigrationv1.WorkloadPayloadMappingInput{
				SourceHostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				DestinationHostID: core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890"),
				DataSpecs: []brsmigrationv1.DataSpec{*dataSpecModel},
			}

			createWorkloadOptions := &brsmigrationv1.CreateWorkloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Payloads: []brsmigrationv1.WorkloadPayloadMappingInput{*workloadPayloadMappingInputModel},
				Name: core.StringPtr("prod-to-vpc-migration"),
			}

			workload, response, err := brsMigrationService.CreateWorkload(createWorkloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(201))
			Expect(workload).ToNot(BeNil())
		})
	})

	Describe(`ListWorkloads - List workloads`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListWorkloads(listWorkloadsOptions *ListWorkloadsOptions) with pagination`, func(){
			listWorkloadsOptions := &brsmigrationv1.ListWorkloadsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
			}

			listWorkloadsOptions.Start = nil
			listWorkloadsOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.Workload
			for {
				workloadCollection, response, err := brsMigrationService.ListWorkloads(listWorkloadsOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(workloadCollection).ToNot(BeNil())
				allResults = append(allResults, workloadCollection.Workloads...)

				listWorkloadsOptions.Start, err = workloadCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listWorkloadsOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListWorkloads(listWorkloadsOptions *ListWorkloadsOptions) using WorkloadsPager`, func(){
			listWorkloadsOptions := &brsmigrationv1.ListWorkloadsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewWorkloadsPager(listWorkloadsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.Workload
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewWorkloadsPager(listWorkloadsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListWorkloads() returned a total of %d item(s) using WorkloadsPager.\n", len(allResults))
		})
	})

	Describe(`GetWorkload - Get a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetWorkload(getWorkloadOptions *GetWorkloadOptions)`, func() {
			getWorkloadOptions := &brsmigrationv1.GetWorkloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			workload, response, err := brsMigrationService.GetWorkload(getWorkloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(workload).ToNot(BeNil())
		})
	})

	Describe(`CompleteWorkload - Mark a workload as complete`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CompleteWorkload(completeWorkloadOptions *CompleteWorkloadOptions)`, func() {
			completeWorkloadOptions := &brsmigrationv1.CompleteWorkloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				DeleteSourceResources: core.BoolPtr(false),
			}

			response, err := brsMigrationService.CompleteWorkload(completeWorkloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
		})
	})

	Describe(`CreateWorkloadPayload - Add payload mappings to a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CreateWorkloadPayload(createWorkloadPayloadOptions *CreateWorkloadPayloadOptions)`, func() {
			dataPayloadModel := &brsmigrationv1.DataPayload{
				VolumeID: core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"),
				Type: core.StringPtr("ext4"),
				Path: core.StringPtr("/mnt/data"),
			}

			dataSpecModel := &brsmigrationv1.DataSpec{
				DataFormat: core.StringPtr("raw"),
				Source: dataPayloadModel,
				Destination: dataPayloadModel,
			}

			createWorkloadPayloadOptions := &brsmigrationv1.CreateWorkloadPayloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				SourceHostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				DestinationHostID: core.StringPtr("host-b2c3d4e5-f6a7-8901-bcde-f01234567890"),
				DataSpecs: []brsmigrationv1.DataSpec{*dataSpecModel},
			}

			workloadPayloadMapping, response, err := brsMigrationService.CreateWorkloadPayload(createWorkloadPayloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(201))
			Expect(workloadPayloadMapping).ToNot(BeNil())
		})
	})

	Describe(`ListWorkloadPayloads - List payloads for a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListWorkloadPayloads(listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions) with pagination`, func(){
			listWorkloadPayloadsOptions := &brsmigrationv1.ListWorkloadPayloadsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
			}

			listWorkloadPayloadsOptions.Start = nil
			listWorkloadPayloadsOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.WorkloadPayloadMapping
			for {
				workloadPayloadListResponse, response, err := brsMigrationService.ListWorkloadPayloads(listWorkloadPayloadsOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(workloadPayloadListResponse).ToNot(BeNil())
				allResults = append(allResults, workloadPayloadListResponse.Payloads...)

				listWorkloadPayloadsOptions.Start, err = workloadPayloadListResponse.GetNextStart()
				Expect(err).To(BeNil())

				if listWorkloadPayloadsOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListWorkloadPayloads(listWorkloadPayloadsOptions *ListWorkloadPayloadsOptions) using WorkloadPayloadsPager`, func(){
			listWorkloadPayloadsOptions := &brsmigrationv1.ListWorkloadPayloadsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewWorkloadPayloadsPager(listWorkloadPayloadsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.WorkloadPayloadMapping
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewWorkloadPayloadsPager(listWorkloadPayloadsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListWorkloadPayloads() returned a total of %d item(s) using WorkloadPayloadsPager.\n", len(allResults))
		})
	})

	Describe(`GetWorkloadSchedule - Get the schedule for a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetWorkloadSchedule(getWorkloadScheduleOptions *GetWorkloadScheduleOptions)`, func() {
			getWorkloadScheduleOptions := &brsmigrationv1.GetWorkloadScheduleOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			workloadSchedule, response, err := brsMigrationService.GetWorkloadSchedule(getWorkloadScheduleOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(workloadSchedule).ToNot(BeNil())
		})
	})

	Describe(`SetWorkloadSchedule - Set or replace the schedule for a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`SetWorkloadSchedule(setWorkloadScheduleOptions *SetWorkloadScheduleOptions)`, func() {
			incrementalScheduleMinuteScheduleModel := &brsmigrationv1.IncrementalScheduleMinuteSchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			incrementalScheduleHourScheduleModel := &brsmigrationv1.IncrementalScheduleHourSchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			incrementalScheduleDayScheduleModel := &brsmigrationv1.IncrementalScheduleDaySchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			incrementalScheduleWeekScheduleModel := &brsmigrationv1.IncrementalScheduleWeekSchedule{
				DayOfWeek: []string{"sunday"},
			}

			incrementalScheduleMonthScheduleModel := &brsmigrationv1.IncrementalScheduleMonthSchedule{
				DayOfWeek: []string{"sunday"},
				WeekOfMonth: core.StringPtr("first"),
				DayOfMonth: core.Int64Ptr(int64(1)),
			}

			incrementalScheduleYearScheduleModel := &brsmigrationv1.IncrementalScheduleYearSchedule{
				DayOfYear: core.StringPtr("first"),
			}

			incrementalScheduleModel := &brsmigrationv1.IncrementalSchedule{
				Unit: core.StringPtr("days"),
				MinuteSchedule: incrementalScheduleMinuteScheduleModel,
				HourSchedule: incrementalScheduleHourScheduleModel,
				DaySchedule: incrementalScheduleDayScheduleModel,
				WeekSchedule: incrementalScheduleWeekScheduleModel,
				MonthSchedule: incrementalScheduleMonthScheduleModel,
				YearSchedule: incrementalScheduleYearScheduleModel,
			}

			regularBackupPolicyIncrementalModel := &brsmigrationv1.RegularBackupPolicyIncremental{
				Schedule: incrementalScheduleModel,
			}

			fullScheduleDayScheduleModel := &brsmigrationv1.FullScheduleDaySchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			fullScheduleWeekScheduleModel := &brsmigrationv1.FullScheduleWeekSchedule{
				DayOfWeek: []string{"sunday"},
			}

			fullScheduleMonthScheduleModel := &brsmigrationv1.FullScheduleMonthSchedule{
				DayOfWeek: []string{"sunday"},
				WeekOfMonth: core.StringPtr("first"),
				DayOfMonth: core.Int64Ptr(int64(1)),
			}

			fullScheduleYearScheduleModel := &brsmigrationv1.FullScheduleYearSchedule{
				DayOfYear: core.StringPtr("first"),
			}

			fullBackupPolicyScheduleModel := &brsmigrationv1.FullBackupPolicySchedule{
				Unit: core.StringPtr("weeks"),
				DaySchedule: fullScheduleDayScheduleModel,
				WeekSchedule: fullScheduleWeekScheduleModel,
				MonthSchedule: fullScheduleMonthScheduleModel,
				YearSchedule: fullScheduleYearScheduleModel,
			}

			regularBackupPolicyFullModel := &brsmigrationv1.RegularBackupPolicyFull{
				Schedule: fullBackupPolicyScheduleModel,
			}

			regularBackupPolicyRetentionModel := &brsmigrationv1.RegularBackupPolicyRetention{
				Unit: core.StringPtr("days"),
				Duration: core.Int64Ptr(int64(30)),
			}

			regularBackupPolicyModel := &brsmigrationv1.RegularBackupPolicy{
				Incremental: regularBackupPolicyIncrementalModel,
				Full: regularBackupPolicyFullModel,
				Retention: regularBackupPolicyRetentionModel,
			}

			logScheduleMinuteScheduleModel := &brsmigrationv1.LogScheduleMinuteSchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			logScheduleHourScheduleModel := &brsmigrationv1.LogScheduleHourSchedule{
				Frequency: core.Int64Ptr(int64(1)),
			}

			logBackupPolicyScheduleModel := &brsmigrationv1.LogBackupPolicySchedule{
				Unit: core.StringPtr("minutes"),
				MinuteSchedule: logScheduleMinuteScheduleModel,
				HourSchedule: logScheduleHourScheduleModel,
			}

			backupPolicyLogModel := &brsmigrationv1.BackupPolicyLog{
				Schedule: logBackupPolicyScheduleModel,
			}

			backupPolicyModel := &brsmigrationv1.BackupPolicy{
				Regular: regularBackupPolicyModel,
				Log: backupPolicyLogModel,
			}

			timeOfDayModel := &brsmigrationv1.TimeOfDay{
				Hour: core.Int64Ptr(int64(0)),
				Minute: core.Int64Ptr(int64(0)),
				Timezone: core.StringPtr("America/New_York"),
			}

			blackoutWindowModel := &brsmigrationv1.BlackoutWindow{
				Day: core.StringPtr("sunday"),
				StartTime: timeOfDayModel,
				EndTime: timeOfDayModel,
			}

			extendedRetentionScheduleModel := &brsmigrationv1.ExtendedRetentionSchedule{
				Unit: core.StringPtr("runs"),
				Frequency: core.Int64Ptr(int64(1)),
			}

			retentionModel := &brsmigrationv1.Retention{
				Unit: core.StringPtr("days"),
				Duration: core.Int64Ptr(int64(1)),
			}

			extendedRetentionPolicyModel := &brsmigrationv1.ExtendedRetentionPolicy{
				Schedule: extendedRetentionScheduleModel,
				Retention: retentionModel,
				RunType: core.StringPtr("regular"),
			}

			workloadScheduleRetryOptionsModel := &brsmigrationv1.WorkloadScheduleRetryOptions{
				Retries: core.Int64Ptr(int64(0)),
				RetryIntervalMins: core.Int64Ptr(int64(1)),
			}

			setWorkloadScheduleOptions := &brsmigrationv1.SetWorkloadScheduleOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				BackupPolicy: backupPolicyModel,
				BlackoutWindow: []brsmigrationv1.BlackoutWindow{*blackoutWindowModel},
				ExtendedRetention: []brsmigrationv1.ExtendedRetentionPolicy{*extendedRetentionPolicyModel},
				Name: core.StringPtr("daily-incremental-weekly-full"),
				Description: core.StringPtr("Daily incremental with weekly full backup and 30-day retention"),
				RetryOptions: workloadScheduleRetryOptionsModel,
			}

			response, err := brsMigrationService.SetWorkloadSchedule(setWorkloadScheduleOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
		})
	})

	Describe(`CreateWorkloadRun - Trigger an on-demand run for a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CreateWorkloadRun(createWorkloadRunOptions *CreateWorkloadRunOptions)`, func() {
			createWorkloadRunOptions := &brsmigrationv1.CreateWorkloadRunOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				BackupType: core.StringPtr("incremental"),
			}

			workloadRunAccepted, response, err := brsMigrationService.CreateWorkloadRun(createWorkloadRunOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
			Expect(workloadRunAccepted).ToNot(BeNil())
		})
	})

	Describe(`ListWorkloadRuns - List runs for a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListWorkloadRuns(listWorkloadRunsOptions *ListWorkloadRunsOptions) with pagination`, func(){
			listWorkloadRunsOptions := &brsmigrationv1.ListWorkloadRunsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
				Status: []string{"accepted"},
				RunType: core.StringPtr("scheduled"),
			}

			listWorkloadRunsOptions.Start = nil
			listWorkloadRunsOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.WorkloadRun
			for {
				workloadRunCollection, response, err := brsMigrationService.ListWorkloadRuns(listWorkloadRunsOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(workloadRunCollection).ToNot(BeNil())
				allResults = append(allResults, workloadRunCollection.Runs...)

				listWorkloadRunsOptions.Start, err = workloadRunCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listWorkloadRunsOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListWorkloadRuns(listWorkloadRunsOptions *ListWorkloadRunsOptions) using WorkloadRunsPager`, func(){
			listWorkloadRunsOptions := &brsmigrationv1.ListWorkloadRunsOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
				Status: []string{"accepted"},
				RunType: core.StringPtr("scheduled"),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewWorkloadRunsPager(listWorkloadRunsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.WorkloadRun
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewWorkloadRunsPager(listWorkloadRunsOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListWorkloadRuns() returned a total of %d item(s) using WorkloadRunsPager.\n", len(allResults))
		})
	})

	Describe(`GetWorkloadRun - Get a single run`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetWorkloadRun(getWorkloadRunOptions *GetWorkloadRunOptions)`, func() {
			getWorkloadRunOptions := &brsmigrationv1.GetWorkloadRunOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				RunID: core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123"),
			}

			workloadRun, response, err := brsMigrationService.GetWorkloadRun(getWorkloadRunOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(workloadRun).ToNot(BeNil())
		})
	})

	Describe(`CancelWorkloadRun - Cancel a workload run`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CancelWorkloadRun(cancelWorkloadRunOptions *CancelWorkloadRunOptions)`, func() {
			cancelWorkloadRunOptions := &brsmigrationv1.CancelWorkloadRunOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				RunID: core.StringPtr("run-e5f6a7b8-c9d0-1234-ef01-234567890123"),
			}

			response, err := brsMigrationService.CancelWorkloadRun(cancelWorkloadRunOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
		})
	})

	Describe(`ListWorkloadHistory - Get workload execution history`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListWorkloadHistory(listWorkloadHistoryOptions *ListWorkloadHistoryOptions) with pagination`, func(){
			listWorkloadHistoryOptions := &brsmigrationv1.ListWorkloadHistoryOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
			}

			listWorkloadHistoryOptions.Start = nil
			listWorkloadHistoryOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.WorkloadHistoryEntry
			for {
				workloadHistoryListResponse, response, err := brsMigrationService.ListWorkloadHistory(listWorkloadHistoryOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(workloadHistoryListResponse).ToNot(BeNil())
				allResults = append(allResults, workloadHistoryListResponse.History...)

				listWorkloadHistoryOptions.Start, err = workloadHistoryListResponse.GetNextStart()
				Expect(err).To(BeNil())

				if listWorkloadHistoryOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListWorkloadHistory(listWorkloadHistoryOptions *ListWorkloadHistoryOptions) using WorkloadHistoryPager`, func(){
			listWorkloadHistoryOptions := &brsmigrationv1.ListWorkloadHistoryOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Limit: core.Int64Ptr(int64(10)),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewWorkloadHistoryPager(listWorkloadHistoryOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.WorkloadHistoryEntry
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewWorkloadHistoryPager(listWorkloadHistoryOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListWorkloadHistory() returned a total of %d item(s) using WorkloadHistoryPager.\n", len(allResults))
		})
	})

	Describe(`CreateDiscover - Start a discovery job`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CreateDiscover(createDiscoverOptions *CreateDiscoverOptions)`, func() {
			discoverJobPrototypeLocationModel := &brsmigrationv1.DiscoverJobPrototypeLocation{
				Datacenters: []string{"testString"},
				Regions: []string{"testString"},
				Zones: []string{"testString"},
			}

			discoverJobPrototypeComputeModel := &brsmigrationv1.DiscoverJobPrototypeCompute{
				Types: []string{"virtual_server"},
			}

			discoverJobPrototypeStorageModel := &brsmigrationv1.DiscoverJobPrototypeStorage{
				Types: []string{"block"},
			}

			createDiscoverOptions := &brsmigrationv1.CreateDiscoverOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Env: core.StringPtr("classic"),
				CredentialsCrn: core.StringPtr("crn:v1:bluemix:public:secrets-manager:us-south:a/123456789:abcdef01-2345-6789-abcd-ef0123456789:secret:a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				Location: discoverJobPrototypeLocationModel,
				Compute: discoverJobPrototypeComputeModel,
				Storage: discoverJobPrototypeStorageModel,
			}

			discoverJobAccepted, response, err := brsMigrationService.CreateDiscover(createDiscoverOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
			Expect(discoverJobAccepted).ToNot(BeNil())
		})
	})

	Describe(`ListDiscover - List discovery jobs`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`ListDiscover(listDiscoverOptions *ListDiscoverOptions) with pagination`, func(){
			listDiscoverOptions := &brsmigrationv1.ListDiscoverOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Start: core.StringPtr("testString"),
				Env: core.StringPtr("classic"),
				State: core.StringPtr("pending"),
			}

			listDiscoverOptions.Start = nil
			listDiscoverOptions.Limit = core.Int64Ptr(1)

			var allResults []brsmigrationv1.DiscoverJob
			for {
				discoverJobCollection, response, err := brsMigrationService.ListDiscover(listDiscoverOptions)
				Expect(err).To(BeNil())
				Expect(response.StatusCode).To(Equal(200))
				Expect(discoverJobCollection).ToNot(BeNil())
				allResults = append(allResults, discoverJobCollection.Discover...)

				listDiscoverOptions.Start, err = discoverJobCollection.GetNextStart()
				Expect(err).To(BeNil())

				if listDiscoverOptions.Start == nil {
					break
				}
			}
			fmt.Fprintf(GinkgoWriter, "Retrieved a total of %d item(s) with pagination.\n", len(allResults))
		})
		It(`ListDiscover(listDiscoverOptions *ListDiscoverOptions) using DiscoverPager`, func(){
			listDiscoverOptions := &brsmigrationv1.ListDiscoverOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				Limit: core.Int64Ptr(int64(10)),
				Env: core.StringPtr("classic"),
				State: core.StringPtr("pending"),
			}

			// Test GetNext().
			pager, err := brsMigrationService.NewDiscoverPager(listDiscoverOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			var allResults []brsmigrationv1.DiscoverJob
			for pager.HasNext() {
				nextPage, nextPageErr := pager.GetNext()
				Expect(nextPageErr).To(BeNil())
				Expect(nextPage).ToNot(BeNil())
				allResults = append(allResults, nextPage...)
			}

			// Test GetAll().
			pager, err = brsMigrationService.NewDiscoverPager(listDiscoverOptions)
			Expect(err).To(BeNil())
			Expect(pager).ToNot(BeNil())

			allItems, err := pager.GetAll()
			Expect(err).To(BeNil())
			Expect(allItems).ToNot(BeNil())

			Expect(len(allItems)).To(Equal(len(allResults)))
			fmt.Fprintf(GinkgoWriter, "ListDiscover() returned a total of %d item(s) using DiscoverPager.\n", len(allResults))
		})
	})

	Describe(`GetDiscover - Get a discovery job`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`GetDiscover(getDiscoverOptions *GetDiscoverOptions)`, func() {
			getDiscoverOptions := &brsmigrationv1.GetDiscoverOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				JobID: core.StringPtr("job-12345678-abcd-ef01-2345-678901234567"),
			}

			discoverJob, response, err := brsMigrationService.GetDiscover(getDiscoverOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(200))
			Expect(discoverJob).ToNot(BeNil())
		})
	})

	Describe(`CancelDiscover - Cancel a discovery job`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`CancelDiscover(cancelDiscoverOptions *CancelDiscoverOptions)`, func() {
			cancelDiscoverOptions := &brsmigrationv1.CancelDiscoverOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				JobID: core.StringPtr("job-12345678-abcd-ef01-2345-678901234567"),
			}

			response, err := brsMigrationService.CancelDiscover(cancelDiscoverOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(202))
		})
	})

	Describe(`DeleteMigration - Delete a migration`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteMigration(deleteMigrationOptions *DeleteMigrationOptions)`, func() {
			deleteMigrationOptions := &brsmigrationv1.DeleteMigrationOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
			}

			response, err := brsMigrationService.DeleteMigration(deleteMigrationOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})

	Describe(`DeleteHost - Delete a host`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteHost(deleteHostOptions *DeleteHostOptions)`, func() {
			deleteHostOptions := &brsmigrationv1.DeleteHostOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				HostID: core.StringPtr("host-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			response, err := brsMigrationService.DeleteHost(deleteHostOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})

	Describe(`DeleteVolume - Delete a volume`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteVolume(deleteVolumeOptions *DeleteVolumeOptions)`, func() {
			deleteVolumeOptions := &brsmigrationv1.DeleteVolumeOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				VolumeID: core.StringPtr("vol-b1c2d3e4-f5a6-7890-bcde-f01234567890"),
			}

			response, err := brsMigrationService.DeleteVolume(deleteVolumeOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})

	Describe(`DeleteWorkload - Delete a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteWorkload(deleteWorkloadOptions *DeleteWorkloadOptions)`, func() {
			deleteWorkloadOptions := &brsmigrationv1.DeleteWorkloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			response, err := brsMigrationService.DeleteWorkload(deleteWorkloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})

	Describe(`DeleteWorkloadPayload - Delete a workload payload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteWorkloadPayload(deleteWorkloadPayloadOptions *DeleteWorkloadPayloadOptions)`, func() {
			deleteWorkloadPayloadOptions := &brsmigrationv1.DeleteWorkloadPayloadOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
				PayloadID: core.StringPtr("pl-c3d4e5f6-a7b8-9012-cdef-012345678901"),
			}

			response, err := brsMigrationService.DeleteWorkloadPayload(deleteWorkloadPayloadOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})

	Describe(`DeleteWorkloadSchedule - Remove the schedule from a workload`, func() {
		BeforeEach(func() {
			shouldSkipTest()
		})
		It(`DeleteWorkloadSchedule(deleteWorkloadScheduleOptions *DeleteWorkloadScheduleOptions)`, func() {
			deleteWorkloadScheduleOptions := &brsmigrationv1.DeleteWorkloadScheduleOptions{
				MigrationID: core.StringPtr("mgr-a1b2c3d4-e5f6-7890-abcd-ef12345678ab"),
				WorkloadID: core.StringPtr("wl-a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
			}

			response, err := brsMigrationService.DeleteWorkloadSchedule(deleteWorkloadScheduleOptions)
			Expect(err).To(BeNil())
			Expect(response.StatusCode).To(Equal(204))
		})
	})
})

//
// Utility functions are declared in the unit test file
//
