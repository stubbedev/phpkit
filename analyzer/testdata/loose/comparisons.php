<?php

namespace App\Comparisons;

/**
 * @template T of int
 * @template U of array
 * @param T $t
 * @param U $u
 * @param numeric-string $numeric
 * @param numeric-string|null $maybeNumeric
 * @param array-key $key
 * @param list<int>|null $list
 * @param array<int>|\stdClass $either
 */
function numbers(
    float $float,
    int $int,
    array $array,
    object $object,
    ?array $maybeArray,
    ?object $maybeObject,
    ?int $maybeInt,
    int|string $intOrString,
    int|bool $intOrBool,
    string $string,
    bool $bool,
    mixed $mixed,
    iterable $iterable,
    callable $callable,
    \SimpleXMLElement $xml,
    \GMP $gmp,
    ?\GMP $maybeGmp,
    \BcMath\Number $number,
    \DateTime $date,
    $t,
    $u,
    $numeric,
    $maybeNumeric,
    $key,
    $list,
    $either,
): void {
    $_ = $float == $array;
    $_ = $maybeInt == $array;
    $_ = $intOrString == $array;
    $_ = $intOrBool == $array;
    $_ = $maybeNumeric == $array;
    $_ = $maybeGmp == $array;
}
