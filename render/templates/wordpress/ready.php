<?php
// Report only fixed states. The agent checks the corresponding page via Apache.
ob_start(static fn () => '');
ini_set('display_errors', '0');
ini_set('zend.exception_ignore_args', '1');
ini_set('mysqli.connect_timeout', '5');

function gd_tools_wordpress_state(string $state): never {
    fwrite(STDOUT, $state . "\n");
    exit(0);
}

if (!is_readable('/var/www/html/wp-config.php')) {
    gd_tools_wordpress_state('configuration-error');
}

$loaded = false;
register_shutdown_function(static function () use (&$loaded): void {
    if (!$loaded) {
        if (mysqli_connect_errno() !== 0) {
            fwrite(STDOUT, "database-error\n");
        } elseif (function_exists('wp_is_maintenance_mode') && wp_is_maintenance_mode()) {
            fwrite(STDOUT, "initializing\n");
        } else {
            fwrite(STDOUT, "bootstrap-error\n");
        }
    }
});

define('SHORTINIT', true);
try {
    require '/var/www/html/wp-load.php';
} catch (mysqli_sql_exception) {
    $loaded = true;
    gd_tools_wordpress_state('database-error');
} catch (Throwable) {
    $loaded = true;
    gd_tools_wordpress_state('bootstrap-error');
}
$loaded = true;

if (!isset($wpdb, $wp_db_version) || is_multisite()) {
    gd_tools_wordpress_state('configuration-error');
}
$wpdb->suppress_errors();
if ((string) $wpdb->get_var('SELECT 1') !== '1') {
    gd_tools_wordpress_state('database-error');
}
$tables = $wpdb->get_col('SHOW TABLES');
if ($wpdb->last_error !== '') {
    gd_tools_wordpress_state('database-error');
}
if ($tables === []) {
    gd_tools_wordpress_state('installer');
}
if (!in_array($wpdb->options, $tables, true)) {
    gd_tools_wordpress_state('incomplete-database');
}

$options = $wpdb->get_results(
    $wpdb->prepare("SELECT option_name, option_value FROM %i WHERE option_name IN ('siteurl', 'db_version')", $wpdb->options),
    OBJECT_K
);
if ($wpdb->last_error !== '') {
    gd_tools_wordpress_state('database-error');
}
$site = $options['siteurl']->option_value ?? '';
$version = $options['db_version']->option_value ?? '';
if ($site === '' || !ctype_digit($version) || (int) $version <= 0) {
    gd_tools_wordpress_state('incomplete-database');
}
if ((int) $version < $wp_db_version) {
    gd_tools_wordpress_state('database-upgrade');
}
if ((int) $version > $wp_db_version) {
    gd_tools_wordpress_state('database-newer');
}
if (array_diff($wpdb->tables(), $tables)) {
    gd_tools_wordpress_state('incomplete-database');
}
$user = $wpdb->get_var($wpdb->prepare('SELECT ID FROM %i LIMIT 1', $wpdb->users));
if ($wpdb->last_error !== '') {
    gd_tools_wordpress_state('database-error');
}
if ($user === null) {
    gd_tools_wordpress_state('incomplete-database');
}
gd_tools_wordpress_state('installed');
