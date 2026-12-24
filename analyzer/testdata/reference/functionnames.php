<?php

namespace FunctionNames;

/**
 * @param 'trim'|'nope' $name
 * @return 'trim'
 */
function declared(string $name): string
{
    if (function_exists($name)) {
        return $name;
    }
    return 'trim';
}

/**
 * @param 'trim'|'nope' $name
 * @return 'nope'
 */
function missing(string $name): string
{
    if (!function_exists($name)) {
        return $name;
    }
    return 'nope';
}

/**
 * @param 'trim'|'nope'|int $name
 */
function called(string|int $name): mixed
{
    if (is_int($name) || !function_exists($name)) {
        return null;
    }
    return $name(' a ');
}

/**
 * @param 'nopes'|'nope' $name
 * @return 'nope'
 */
function unknown(string $name): string
{
    if (function_exists($name)) {
        return $name;
    }
    return 'nope';
}
