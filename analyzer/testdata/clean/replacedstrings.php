<?php

namespace ReplacedStrings;

/**
 * @param non-empty-string $hex
 * @return non-empty-string
 */
function dashed(string $hex): string
{
    return substr_replace($hex, '-', 8, 0);
}

/**
 * @param non-falsy-string $base32
 * @return non-empty-string
 */
function upper(string $base32): string
{
    return strtr($base32, 'abcdefghijklmnopqrstuv', 'ABCDEFGHJKMNPQRSTVWXYZ');
}

/**
 * @param non-empty-string $name
 * @return non-empty-string
 */
function renamed(string $name): string
{
    return strtr($name, ['_' => '-']);
}
