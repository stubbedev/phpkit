<?php

namespace Checks\BoundTemplates;

/**
 * @template T of int
 * @param T $value
 * @return T
 */
function bounded($value)
{
    return $value;
}

/**
 * @template T of int
 * @param T|null $value
 * @return T
 */
function nullable($value)
{
    return $value ?? throw new \LogicException();
}

/**
 * @template T
 * @param T|null $value
 * @return T
 */
function free($value)
{
    return $value ?? throw new \LogicException();
}

/**
 * @template T of \Countable
 * @param T $value
 * @return T
 */
function counted($value)
{
    return $value;
}

/**
 * @template T of int
 * @param T $first
 * @param T $second
 * @return T
 */
function either($first, $second)
{
    return $first;
}

/**
 * @return list<mixed>
 */
function calls(string $text, int $number, ?string $maybe): array
{
    return [
        bounded($text),
        bounded('x'),
        bounded($maybe),
        bounded($number),
        nullable($text),
        nullable(null),
        free(null),
        counted($text),
        either($text, $number),
    ];
}
