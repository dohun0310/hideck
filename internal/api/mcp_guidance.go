package api

const mcpInstructions = `HiDeck manages devices, SIM/eSIM, SMS, calls, contacts, proxies and tasks.
Call hideck_device_list first to get a device_id; read the device overview/config when you need the current SIM identity. Never guess device_id, ICCID or IMSI, and never reuse an identity from before a SIM switch.
Results carry both structuredContent and an equivalent JSON text. Check isError first; ordinary business results are {status_code,data}, where data is the original business response (null for 204). File decoding, MBN upload and web audio connections return {activation}, {asset} and {connections} respectively, without the business envelope.
isError=true means failure; the original error, data.code, data.message, data.error and similar reasons are preserved. 202 only means accepted, not that the task finished; 200 does not guarantee an SMS was delivered or a call was connected.
SMS: when hideck_sms_send returns a non-empty data.message_id, query it with hideck_sms_delivery; acked only means the sender accepted it. Without a message_id you cannot claim delivery was confirmed.
Web phone: call hideck_phone_audio_connections first to get the connection IDs the current token may use, then pass audio_connection_id to dial/answer/call control; if there are none, ask the user to authorize one on the Phone page. call_id comes from the dial result or hideck_phone_active; the actual call state is whatever the query returns. Do not pass media leases or bypass call ownership. hideck_phone_announce places a browserless call that plays uploaded audio, records the reply and hangs up by itself.
eSIM: check hideck_esim_overview/hideck_esim_profiles first; download and scan can stream in-request progress, but only the final result indicates completion. Re-read device and profile state after a switch. A client disconnect or timeout does not mean the hardware rolled back.
Commands: check hideck_command_catalog, then run hideck_command_execute; keep data.execution.id, read events with the after_id cursor of hideck_command_results and match them by execution_id; result/error events and execution.state indicate completion.
Automated tasks: hideck_task_run returns data.id, data.task_id and a queued state; query hideck_task_runs by task_id and match the run id. queued/running is not completion. Balance and MBN operations should likewise be polled with the returned query/operation ID instead of being started again.
No write operation is retried automatically. On a timeout or output contract error for send, dial, SIM switch or download, query the real state before deciding what to do next, to avoid running it twice. Pagination uses each tool's limit/offset or event cursor.
Read recordings through hideck://recordings/... resource references; imports take a filename and file content in an explicit format, never an arbitrary server path. Do not log or commit SMS bodies, tokens or eSIM activation codes.
Connection errors: HTTP 401 means the token is invalid, revoked, or a web login credential was used by mistake; 503 may mean MCP is disabled or storage is not ready; 403 means check Host/Origin. Keep the actual cause of TLS, network and client protocol errors; business health status is not a substitute for a connectivity conclusion. The web "Check connection" view shows service readiness and the real requests/calls of the current process; it does not probe the network of the machine running the agent.`

func mcpToolGuidance(name string) string {
	guidance := map[string]string{
		"hideck_device_list":             "Returns data.devices; pick a real device_id from it.",
		"hideck_sms_send":                "Check the device and current SIM identity first. Use data.message_id with hideck_sms_delivery; acked/submitted is not delivered. On timeout, query the state first instead of resending.",
		"hideck_sms_delivery":            "message_id comes from the send result; a missing record does not mean you should resend.",
		"hideck_phone_audio_connections": "Pick a valid ID from connections as audio_connection_id; an empty list needs authorization on the Phone page.",
		"hideck_phone_dial":              "Select a web audio connection first. Returns data.call_id; 202 means the call started; confirm the actual state with hideck_phone_active.",
		"hideck_phone_announce":          "Needs no audio connection. Confirm the callee and audio with the user first. 202 returns data.call_id; the call ends on its own, so read the result with hideck_phone_history instead of dialing again.",
		"hideck_phone_active":            "Returns data.calls; use call_id for further control. read_only reflects media ownership at query time; actual control still requires a valid audio connection and server-side validation.",
		"hideck_esim_download":           "In-request progress is not final success; only data.step=done means the download finished. Keep warning/warning_code and re-query profiles; do not re-download automatically after a failure or disconnect.",
		"hideck_esim_switch":             "ICCID/AID come from the profiles; after switching, re-query the device and profiles and do not reuse the old SIM identity.",
		"hideck_command_execute":         "Check the command catalog first; 202 returns data.execution.id. Query events with hideck_command_results and match execution_id; do not re-run the command to wait for a result.",
		"hideck_command_results":         "Returns data.events; correlate executions by execution_id and advance the after_id cursor with the event id. kind=result/error or execution.state gives the execution result.",
		"hideck_task_run":                "202 returns data.id (run ID) and data.task_id; query hideck_task_runs and match the id. Accepted does not mean finished.",
		"hideck_task_runs":               "Filter by task_id; returns data.runs, total, limit, offset. Match by run id and check status, output, error.",
		"hideck_balance_query":           "Keep data.query.id and poll the final state with hideck_balance_get instead of starting another query.",
		"hideck_mbn_start":               "Keep data.operation_id and poll with hideck_mbn_operations; accepted does not mean the network registration succeeded.",
	}
	if text := guidance[name]; text != "" {
		return "\nUsage: " + text
	}
	return ""
}
