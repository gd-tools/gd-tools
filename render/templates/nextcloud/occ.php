<?php
// Supply arguments to the native Nextcloud console without exposing them in process arguments.
ini_set('zend.exception_ignore_args', '1');
// The native console records its arguments when profiling is enabled.
putenv('NC_profiler=0');
$args = json_decode(stream_get_contents(STDIN), true);
if (!is_array($args) || !array_is_list($args) || array_filter($args, 'is_string') !== $args) {
    exit(1);
}
if (($args[0] ?? '') === '--password-input') {
    array_shift($args);
    putenv('OC_PASS=' . array_shift($args));
}
$_SERVER['argv'] = $argv = array_merge(['occ'], $args);
$_SERVER['argc'] = $argc = count($argv);
require '/var/www/html/console.php';
