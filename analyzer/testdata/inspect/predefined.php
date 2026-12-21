<?php

namespace Inspect\Predefined;

function predefined(): void
{
    $max = PHP_INT_MAX;
    $size = PHP_INT_SIZE;
    $separator = DIRECTORY_SEPARATOR;
    $family = PHP_OS_FAMILY;
    $version = PHP_VERSION_ID;
    $os = PHP_OS;
    $written = fwrite(STDERR, 'x');
    $extra = PHP_EXTRA_VERSION;
    $epsilon = PHP_FLOAT_EPSILON;
    $largest = PHP_FLOAT_MAX;
    $debug = ZEND_DEBUG_BUILD;
    $all = E_ALL;
    $include = DEFAULT_INCLUDE_PATH;
    $nan = NAN;
    $stillNan = NAN * 2;
    $nanText = (string) NAN;
}

final class Cache extends \Memcached
{
}

function dynamicClassConstants(): void
{
    $json = \Memcached::HAVE_JSON;
    $lowercase = \memcached::HAVE_SASL;
    $inherited = Cache::HAVE_JSON;
    $fixed = \Memcached::OPT_COMPRESSION;
}
