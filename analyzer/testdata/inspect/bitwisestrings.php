<?php

namespace Inspect\BitwiseStrings;

/**
 * @param 'ab'|'c' $pair
 */
function strings(string $plain, string $pair): void
{
    $seen = '3' & '1';
    $seen = '3' | '1';
    $seen = '3' ^ '1';
    $seen = 'abc' | 'A';
    $seen = 'abc' & 'A';
    $seen = 'abc' ^ 'AB';
    $seen = $pair & 'x';
    $seen = $pair | 'x';
    $seen = $plain & 'x';
}
