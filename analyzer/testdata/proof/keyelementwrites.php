<?php

namespace Proof\KeyElementWrites;

/** @param array<array-key> $keys */
function named(array $keys): void
{
    $keys['a']['b'] = 'x';
}

/** @param array<string, bool> $given */
function appended(array $given): void
{
    foreach ($given as $key => $value) {
        /** @var array-key $key */
        $key[] = 'x';
    }
}

/** @param array<array-key> $keys */
function removed(array $keys): void
{
    unset($keys['a']['b']);
}

/** @param array<array-key> $keys */
function placed(array $keys): void
{
    $keys['a'][0] = 'x';
}
