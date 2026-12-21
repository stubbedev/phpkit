<?php

namespace Checks\Power;

/**
 * @param int|array<int> $intOrArray
 * @param 'abc'|'1' $maybeNumeric
 * @param int|\stdClass $intOrObject
 * @param callable $callable
 */
function power(string $s, int $i, \stdClass $o, object $any, \Closure $c, $intOrArray, $maybeNumeric, $intOrObject, $callable): void
{
    echo $s ** 2;
    echo 2 ** $s;
    echo $s ** $s;
    echo $o ** $o;
    echo $c ** $o;
    echo $any ** 2;
    echo ' 1' ** $i;
    echo $intOrArray ** 2;
    echo 2 ** $intOrArray;
    echo $maybeNumeric ** 2;
    echo $i ** $maybeNumeric;
    echo '' ** 2;
    echo $o ** 2;
    echo $c ** 2;
    echo $i ** $o;
    echo $intOrObject ** 2;
    echo $callable ** $o;
    $intOrArray **= 2;
}
