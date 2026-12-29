<?php

namespace YieldedKeys;

function keysOf(string $key)
{
    foreach ([$key => 1] as $k => $v) {
        yield $k;
    }
}

function isInt(string $key)
{
    foreach (keysOf($key) as $k) {
        return is_int($k);
    }
    return false;
}

function firstOf(string $key)
{
    $kept = [$key => 1];
    return array_key_first($kept);
}

function firstIsInt(string $key)
{
    return is_int(firstOf($key));
}

isInt('42');
firstIsInt('42');
