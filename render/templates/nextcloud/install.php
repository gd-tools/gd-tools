<?php
// The Agent invokes the installer only after a successful uninstalled occ status.
define('OC_CONSOLE', true);
chdir('/var/www/html');
ini_set('zend.exception_ignore_args', '1');
$values = json_decode(stream_get_contents(STDIN), true);
if (!is_array($values) || !array_is_list($values) || count($values) !== 5 ||
    array_filter($values, 'is_string') !== $values) {
    echo "initialization refused: invalid identity input\n";
    exit(1);
}

try {
    $db = new PDO(
        'mysql:host=' . getenv('MYSQL_HOST') . ';dbname=' . getenv('MYSQL_DATABASE'),
        getenv('MYSQL_USER'),
        getenv('MYSQL_PASSWORD'),
        [PDO::ATTR_TIMEOUT => 5, PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION],
    );
    if ($db->query('SHOW TABLES')->fetchColumn() !== false) {
        echo "initialization refused: database is not empty\n";
        exit(1);
    }
} catch (Throwable $e) {
    echo "initialization refused: database is not reachable with configured credentials\n";
    exit(1);
}

try {
    require_once 'lib/base.php';
    $config = \OCP\Server::get(\OCP\IConfig::class);
    if ($config->getSystemValue('installed', false) !== false ||
        $config->getSystemValue('datadirectory', '/var/www/html/data') !== '/var/www/html/data') {
        echo "initialization refused: unexpected existing configuration\n";
        exit(1);
    }
    if (file_exists('data')) {
        $contents = scandir('data');
        if ($contents === false || array_diff($contents, ['.', '..'])) {
            echo "initialization refused: data directory is not empty\n";
            exit(1);
        }
    }

    [$instanceID, $salt, $secret, $admin, $adminPassword] = $values;
    $identity = ['instanceid' => $instanceID, 'passwordsalt' => $salt, 'secret' => $secret];
    foreach ($identity as $key => $want) {
        $have = $config->getSystemValue($key, '');
        if ($have !== '' && $have !== $want) {
            echo "initialization refused: existing instance identity differs\n";
            exit(1);
        }
    }
    foreach (['dbhost' => 'MYSQL_HOST', 'dbname' => 'MYSQL_DATABASE', 'dbuser' => 'MYSQL_USER',
        'dbpassword' => 'MYSQL_PASSWORD'] as $key => $environment) {
        $have = $config->getSystemValue($key, '');
        if ($have !== '' && $have !== getenv($environment)) {
            echo "initialization refused: existing database configuration differs\n";
            exit(1);
        }
    }
    $dbType = $config->getSystemValue('dbtype', 'mysql');
    if ($dbType !== 'mysql') {
        echo "initialization refused: existing database type differs\n";
        exit(1);
    }
    $config->setSystemValue('instanceid', $identity['instanceid']);

    $options = [
        'maintenance:install', '--no-interaction', '--database=mysql',
        '--database-host=' . getenv('MYSQL_HOST'),
        '--database-name=' . getenv('MYSQL_DATABASE'),
        '--database-user=' . getenv('MYSQL_USER'),
        '--database-pass=' . getenv('MYSQL_PASSWORD'),
        '--admin-user=' . $admin,
        '--admin-pass=' . $adminPassword,
        '--password-salt=' . $identity['passwordsalt'],
        '--server-secret=' . $identity['secret'],
    ];
    $input = json_encode($options, JSON_THROW_ON_ERROR);
    $process = proc_open([PHP_BINARY, '/etc/gd-tools/occ.php'], [0 => ['pipe', 'r'], 1 => STDOUT, 2 => STDERR], $pipes);
    if ($process === false) {
        exit(1);
    }
    $written = fwrite($pipes[0], $input);
    fclose($pipes[0]);
    $code = proc_close($process);
    exit($written === strlen($input) ? $code : 1);
} catch (Throwable $e) {
    echo "initialization refused: could not read or prepare Nextcloud configuration\n";
    exit(1);
}
