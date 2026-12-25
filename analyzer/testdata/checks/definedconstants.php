<?php

const E_ALL = 1, OWN = 2;

define('PHP_VERSION', '1');
define('PHP_EOL', "\r\n");
define(constant_name: 'JSON_ERROR_NONE', value: 1);
define('TRUE', 0);
define('Null', 0);
define('A::B', 1);
define('::', 1);
if (!defined('PHP_VERSION_ID')) {
    define('PHP_VERSION_ID', 70000);
}
defined('PHP_INT_SIZE') || define('PHP_INT_SIZE', 8);

define('php_version', 1);
define('Checks\E_ALL', 1);
define('SODIUM_LIBRARY_VERSION', '1');
define('STDIN', 1);
define('OTHER', 1);

function named(string $name = 'x'): void
{
    define($name, 1);
    define('E_STRICT', 1);
}

named();
define('E_NOTICE', 1);
