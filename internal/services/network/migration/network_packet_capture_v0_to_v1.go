// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package migration

import (
	"context"
	"log"
	"strings"

	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

var _ pluginsdk.StateUpgrade = NetworkPacketCaptureV0ToV1{}

type NetworkPacketCaptureV0ToV1 struct{}

func (NetworkPacketCaptureV0ToV1) Schema() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"resource_group_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"network_watcher_name": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"target_resource_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
		},

		"maximum_bytes_per_packet": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"maximum_bytes_per_session": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		"maximum_capture_duration": {
			Type:     pluginsdk.TypeInt,
			Optional: true,
		},

		// lintignore:XS003
		"storage_location": {
			Type:     pluginsdk.TypeList,
			Required: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"file_path": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"storage_account_id": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"storage_path": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"filter": {
			Type:     pluginsdk.TypeList,
			Optional: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"local_ip_address": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"local_port": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"protocol": {
						Type:     pluginsdk.TypeString,
						Required: true,
					},

					"remote_ip_address": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},

					"remote_port": {
						Type:     pluginsdk.TypeString,
						Optional: true,
					},
				},
			},
		},
	}
}

func (NetworkPacketCaptureV0ToV1) UpgradeFunc() pluginsdk.StateUpgraderFunc {
	return func(ctx context.Context, rawState map[string]any, meta any) (map[string]any, error) {
		oldId := rawState["id"].(string)
		newId := strings.Replace(rawState["id"].(string), "/NetworkPacketCaptures/", "/packetCaptures/", 1)

		log.Printf("[DEBUG] Updating ID from %q to %q", oldId, newId)

		rawState["id"] = newId

		return rawState, nil
	}
}
