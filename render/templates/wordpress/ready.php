<?php
// Created by gd-tools - do not edit.

$context = stream_context_create([
    'http' => [
        'timeout' => 3,
        'follow_location' => 0,
        'header' =>
            'Host: ' . getenv('WORDPRESS_PUBLIC_FQDN') . "\r\n" .
            "X-Forwarded-Proto: https\r\n"
    ]
]);

$headers = @get_headers(
    'http://127.0.0.1/wp-login.php',
    false,
    $context
);

$status = (int) (explode(' ', $headers[0] ?? '')[1] ?? 0);

exit(in_array($status, [200, 302], true) ? 0 : 1);

