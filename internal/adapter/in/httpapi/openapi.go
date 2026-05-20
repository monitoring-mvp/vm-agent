package httpapi

import (
	"encoding/json"
	"net/http"
)

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>VM Agent API Docs</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
  <style>
    html, body {
      margin: 0;
      padding: 0;
      background: #f6f8fb;
    }

    .topbar {
      display: none;
    }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js" crossorigin="anonymous"></script>
  <script>
    window.addEventListener("load", function () {
      SwaggerUIBundle({
        url: "/swagger/openapi.json",
        dom_id: "#swagger-ui",
        deepLinking: true,
        displayRequestDuration: true,
        presets: [
          SwaggerUIBundle.presets.apis
        ],
        layout: "BaseLayout"
      });
    });
  </script>
</body>
</html>
`

func (s *Server) handleSwaggerRedirect(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/swagger" {
		s.writeError(w, http.StatusNotFound, "not found")
		return
	}

	http.Redirect(w, r, "/swagger/", http.StatusMovedPermanently)
}

func (s *Server) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/swagger/" {
		s.writeError(w, http.StatusNotFound, "not found")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(swaggerUIHTML)); err != nil {
		s.logger.Error("failed to write swagger ui response", "error", err)
	}
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(buildOpenAPIDocument()); err != nil {
		s.logger.Error("failed to write openapi response", "error", err)
	}
}

func buildOpenAPIDocument() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "VM Agent API",
			"description": "MVP API that exposes machine metrics directly from the vm-agent process for frontend consumption.",
			"version":     "1.0.0",
		},
		"servers": []map[string]any{
			{
				"url": "/",
			},
		},
		"tags": []map[string]any{
			{
				"name":        "health",
				"description": "Service health endpoints.",
			},
			{
				"name":        "metrics",
				"description": "Machine metric snapshot endpoints.",
			},
		},
		"paths": map[string]any{
			"/healthz": map[string]any{
				"get": map[string]any{
					"tags":        []string{"health"},
					"summary":     "Health check",
					"description": "Returns the current API health status and server time.",
					"responses": map[string]any{
						"200": responseRef("HealthResponse"),
					},
				},
			},
			"/api/v1/metrics": map[string]any{
				"get": map[string]any{
					"tags":        []string{"metrics"},
					"summary":     "Get metrics overview",
					"description": "Returns the latest snapshot plus a recent local history.",
					"parameters":  []map[string]any{limitParameter()},
					"responses": map[string]any{
						"200": responseRef("OverviewResponse"),
						"400": responseRef("ErrorResponse"),
					},
				},
			},
			"/api/v1/metrics/latest": map[string]any{
				"get": map[string]any{
					"tags":        []string{"metrics"},
					"summary":     "Get latest snapshot",
					"description": "Returns the most recent metric snapshot collected by the agent.",
					"responses": map[string]any{
						"200": responseRef("LatestResponse"),
						"404": responseRef("ErrorResponse"),
					},
				},
			},
			"/api/v1/metrics/history": map[string]any{
				"get": map[string]any{
					"tags":        []string{"metrics"},
					"summary":     "Get snapshot history",
					"description": "Returns a recent local metric history. The history size is limited by SNAPSHOT_HISTORY_LIMIT.",
					"parameters":  []map[string]any{limitParameter()},
					"responses": map[string]any{
						"200": responseRef("HistoryResponse"),
						"400": responseRef("ErrorResponse"),
					},
				},
			},
			"/api/v1/metrics/ws": map[string]any{
				"get": map[string]any{
					"tags":        []string{"metrics"},
					"summary":     "Upgrade to realtime metric stream",
					"description": "Upgrades the HTTP connection to WebSocket and pushes the latest metric overview whenever a new snapshot is collected.",
					"responses": map[string]any{
						"101": map[string]any{
							"description": "WebSocket upgrade completed successfully.",
						},
						"403": responseRef("ErrorResponse"),
						"426": map[string]any{
							"description": "The request did not include the required WebSocket upgrade headers.",
						},
					},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"MetricSnapshot": map[string]any{
					"type":     "object",
					"required": []string{"agentId", "hostname", "capturedAt", "cpuUsagePercent", "memoryUsedBytes", "memoryTotalBytes", "memoryUsagePercent", "diskUsedBytes", "diskTotalBytes", "diskUsagePercent", "networkRxBytes", "networkTxBytes", "uptimeSeconds"},
					"properties": map[string]any{
						"agentId":            stringProperty("Unique agent identifier."),
						"hostname":           stringProperty("Machine hostname."),
						"ipAddress":          stringProperty("Primary machine IP address."),
						"osName":             stringProperty("Operating system name."),
						"osVersion":          stringProperty("Operating system version."),
						"architecture":       stringProperty("CPU architecture."),
						"environment":        stringProperty("Deployment environment."),
						"agentVersion":       stringProperty("Agent version."),
						"capturedAt":         dateTimeProperty("UTC timestamp when the snapshot was collected."),
						"cpuUsagePercent":    numberProperty("CPU usage percentage.", 0, 100),
						"load1":              map[string]any{"type": "number", "format": "double", "description": "System load average over 1 minute."},
						"load5":              map[string]any{"type": "number", "format": "double", "description": "System load average over 5 minutes."},
						"load15":             map[string]any{"type": "number", "format": "double", "description": "System load average over 15 minutes."},
						"memoryUsedBytes":    uint64Property("Used memory in bytes."),
						"memoryTotalBytes":   uint64Property("Total memory in bytes."),
						"memoryUsagePercent": numberProperty("Memory usage percentage.", 0, 100),
						"diskUsedBytes":      uint64Property("Used disk space in bytes."),
						"diskTotalBytes":     uint64Property("Total disk space in bytes."),
						"diskUsagePercent":   numberProperty("Disk usage percentage.", 0, 100),
						"networkRxBytes":     uint64Property("Total received bytes."),
						"networkTxBytes":     uint64Property("Total transmitted bytes."),
						"uptimeSeconds":      uint64Property("Machine uptime in seconds."),
					},
				},
				"HealthResponse": map[string]any{
					"type":     "object",
					"required": []string{"status", "serverTime"},
					"properties": map[string]any{
						"status":     stringProperty("Health status."),
						"serverTime": dateTimeProperty("Current UTC server time."),
					},
				},
				"LatestResponse": map[string]any{
					"type":     "object",
					"required": []string{"data"},
					"properties": map[string]any{
						"data": map[string]any{
							"$ref": "#/components/schemas/MetricSnapshot",
						},
					},
				},
				"HistoryResponse": map[string]any{
					"type":     "object",
					"required": []string{"data", "count"},
					"properties": map[string]any{
						"data": arrayOfRef("MetricSnapshot", "Recent metric snapshots."),
						"count": map[string]any{
							"type":        "integer",
							"format":      "int32",
							"description": "Number of items returned.",
						},
					},
				},
				"OverviewResponse": map[string]any{
					"type":     "object",
					"required": []string{"history", "count"},
					"properties": map[string]any{
						"latest": map[string]any{
							"allOf": []map[string]any{
								{
									"$ref": "#/components/schemas/MetricSnapshot",
								},
							},
							"nullable":    true,
							"description": "Most recent metric snapshot when available.",
						},
						"history": arrayOfRef("MetricSnapshot", "Recent metric snapshots."),
						"count": map[string]any{
							"type":        "integer",
							"format":      "int32",
							"description": "Number of history items returned.",
						},
					},
				},
				"ErrorResponse": map[string]any{
					"type":     "object",
					"required": []string{"error"},
					"properties": map[string]any{
						"error": stringProperty("Error message."),
					},
				},
			},
		},
	}
}

func responseRef(name string) map[string]any {
	return map[string]any{
		"description": name,
		"content": map[string]any{
			"application/json": map[string]any{
				"schema": map[string]any{
					"$ref": "#/components/schemas/" + name,
				},
			},
		},
	}
}

func limitParameter() map[string]any {
	return map[string]any{
		"name":        "limit",
		"in":          "query",
		"required":    false,
		"description": "Maximum number of history items to return.",
		"schema": map[string]any{
			"type":    "integer",
			"format":  "int32",
			"minimum": 1,
		},
	}
}

func stringProperty(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"description": description,
	}
}

func dateTimeProperty(description string) map[string]any {
	return map[string]any{
		"type":        "string",
		"format":      "date-time",
		"description": description,
	}
}

func numberProperty(description string, min, max int) map[string]any {
	return map[string]any{
		"type":        "number",
		"format":      "double",
		"description": description,
		"minimum":     min,
		"maximum":     max,
	}
}

func uint64Property(description string) map[string]any {
	return map[string]any{
		"type":        "integer",
		"format":      "int64",
		"description": description,
		"minimum":     0,
	}
}

func arrayOfRef(name, description string) map[string]any {
	return map[string]any{
		"type":        "array",
		"description": description,
		"items": map[string]any{
			"$ref": "#/components/schemas/" + name,
		},
	}
}
