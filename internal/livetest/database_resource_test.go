/*
 *  Copyright (c) "Neo4j"
 *  Neo4j Sweden AB [https://neo4j.com]
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package livetest

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// TestLive_database_lifecycle creates a business-critical Aura instance with
// multiple databases enabled, creates a database on it, verifies the database
// resource and the databases data source, and destroys everything.
//
// Requires: AURA_CLIENT_ID, AURA_CLIENT_SECRET, AURA_PROJECT_ID, AURA_ORGANIZATION_ID, TF_ACC=1
// Typical runtime: 5–15 minutes.
func TestLive_database_lifecycle(t *testing.T) {
	t.Parallel()
	projectID := liveProjectID(t)
	organizationID := liveOrganizationID(t)

	config := liveProviderConfig + `
resource "neo4jaura_instance" "this" {
  name            = "tf-live-database"
  cloud_provider  = "gcp"
  region          = "europe-west1"
  memory          = "4GB"
  storage         = "8GB"
  type            = "business-critical"
  organization_id = "` + organizationID + `"
  project_id      = "` + projectID + `"
  multi_database  = true
}

resource "neo4jaura_database" "this" {
  organization_id = neo4jaura_instance.this.organization_id
  project_id      = neo4jaura_instance.this.project_id
  instance_id     = neo4jaura_instance.this.instance_id
  name            = "live-test-database"
}

data "neo4jaura_databases" "on_instance" {
  organization_id = neo4jaura_instance.this.organization_id
  project_id      = neo4jaura_instance.this.project_id
  instance_id     = neo4jaura_instance.this.instance_id

  depends_on = [neo4jaura_database.this]
}
`

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"neo4jaura_instance.this",
						tfjsonpath.New("multi_database"),
						knownvalue.Bool(true),
					),
					statecheck.ExpectKnownValue(
						"neo4jaura_database.this",
						tfjsonpath.New("name"),
						knownvalue.StringExact("live-test-database"),
					),
					statecheck.ExpectKnownValue(
						"neo4jaura_database.this",
						tfjsonpath.New("database_id"),
						knownvalue.NotNull(),
					),
				},
				// The data source lists the new database. The number of default databases the
				// API also lists is not checked.
				Check: resource.TestCheckTypeSetElemNestedAttrs(
					"data.neo4jaura_databases.on_instance",
					"databases.*",
					map[string]string{"name": "live-test-database"},
				),
			},
			{
				// Fails with "the plan was not empty" if Read does not refresh the same values the
				// configuration sets, e.g. when the API omits the database name from its response.
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}
