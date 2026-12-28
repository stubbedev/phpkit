<?php

namespace FixedVersion;

function compared(): int
{
    $id = PHP_VERSION_ID;
    if (PHP_VERSION_ID < 80200) {
        echo 'older';
    }
    if (PHP_VERSION_ID >= 80200 && PHP_VERSION_ID < 80300) {
        echo 'only 8.2';
    }
    if (PHP_VERSION_ID === 80117) {
        echo 'one release of 8.1';
    }

    return $id;
}

function parts(): string
{
    if (PHP_MAJOR_VERSION === 8 && PHP_MINOR_VERSION > 2) {
        return 'newer';
    }

    return PHP_MAJOR_VERSION . '.' . PHP_MINOR_VERSION;
}

function text(): void
{
    if (version_compare(PHP_VERSION, '8.3.0', '>=')) {
        echo 'newer';
    }
    if (version_compare(PHP_VERSION, '8.3.0') < 0) {
        echo 'older';
    }
}

function chosen(): string
{
    if (PHP_VERSION_ID < 80200) {
        return 'a';
    }
    echo 'after';

    return 'b';
}

function sameMinor(string $wanted): void
{
    if (version_compare(PHP_VERSION, '8.4.7', '>=')) {
        echo 'some release of 8.4';
    }
    if (version_compare(PHP_VERSION, '8.4.7', '==')) {
        echo 'one release of 8.4';
    }
    if (version_compare(PHP_VERSION, $wanted, '>=')) {
        echo 'as asked for';
    }
}

/** @param '7.4' $tagged */
function tagged(string $tagged): void
{
    if (version_compare($tagged, '8.0', '>=')) {
        echo 'only against the tag';
    }
}
