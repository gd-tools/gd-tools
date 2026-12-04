<?php
$context = stream_context_create(['http' => [
    'timeout' => 3,
    'follow_location' => 0,
    'ignore_errors' => true,
    'header' => 'Host: {{ .FQDN }}',
]]);
$body = @file_get_contents('http://' . $argv[1] . '/status.php', false, $context);
$headers = http_get_last_response_headers();
$status = $body === false ? null : json_decode($body, true);
if (!preg_match('/^HTTP\/\S+ 200(?: |$)/', $headers[0] ?? '')) {
    exit(1);
}
if (!is_array($status) || !is_bool($status['installed'] ?? null) ||
    !is_bool($status['maintenance'] ?? null) || !is_bool($status['needsDbUpgrade'] ?? null)) {
    exit(1);
}
// Compose must expose occ before the Agent can perform the installation.
if (($argv[2] ?? '') === 'bootstrap') {
    exit(0);
}
exit($status['installed'] && !$status['maintenance'] && !$status['needsDbUpgrade'] ? 0 : 1);
