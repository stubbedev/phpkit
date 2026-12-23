<?php

function wp_mail(): bool
{
    return true;
}

mkdir("$work/wp-content");
copy("$vendor/aaemnnosttv/wp-sqlite-db/src/db.php", "$work/wp-content/db.php");
foreach ([
    'ABSPATH' => "$vendor/roots/wordpress-no-content/",
    'WP_CONTENT_DIR' => "$work/wp-content",
    'WP_CONTENT_URL' => 'http://localhost/wp-content',
    'DB_DIR' => "$work/",
    'DB_FILE' => 'app.sqlite',
    'DB_NAME' => 'app',
    'DB_USER' => '',
    'DB_PASSWORD' => '',
    'DB_HOST' => '',
    'DB_CHARSET' => 'utf8mb4',
    'DB_COLLATE' => '',
    'AUTH_KEY' => 'a',
    'SECURE_AUTH_KEY' => 'b',
    'LOGGED_IN_KEY' => 'c',
    'NONCE_KEY' => 'd',
    'AUTH_SALT' => 'e',
    'SECURE_AUTH_SALT' => 'f',
    'LOGGED_IN_SALT' => 'g',
    'NONCE_SALT' => 'h',
    'DISABLE_WP_CRON' => true,
    'WP_HTTP_BLOCK_EXTERNAL' => true,
    'WP_INSTALLING' => true,
    'WP_DISABLE_FATAL_ERROR_HANDLER' => true,
] as $name => $value) {
    define($name, $value);
}
$_SERVER += ['HTTP_HOST' => 'localhost', 'SERVER_NAME' => 'localhost', 'REQUEST_URI' => '/', 'REQUEST_METHOD' => 'GET', 'SERVER_PROTOCOL' => 'HTTP/1.1'];
$GLOBALS['table_prefix'] = 'wp_';
require ABSPATH . 'wp-settings.php';
