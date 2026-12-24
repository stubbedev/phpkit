<?php

namespace ObjectTexts;

interface Texted
{
    /** @return non-empty-string */
    public function __toString(): string;
}

interface Plain
{
    public function __toString(): string;
}

/**
 * @template T of Texted
 * @param T $x
 * @return non-empty-string
 */
function template(object $x): string
{
    return (string) $x;
}

/**
 * @param Texted&\Countable $x
 * @return non-empty-string
 */
function intersected(object $x): string
{
    return "$x";
}

/**
 * @param Plain&Texted $x
 * @return non-empty-string
 */
function either(object $x): string
{
    return $x . '';
}

/**
 * @template T of Texted&\Countable
 * @param T $x
 * @return non-empty-string
 */
function both(object $x): string
{
    return strval($x);
}

/**
 * @template T of non-empty-string
 * @template U of int
 * @param T|U $x
 * @return non-empty-string
 */
function scalars(string|int $x): string
{
    return (string) $x;
}

/**
 * @template T of Plain
 * @param T $x
 * @return non-empty-string
 */
function plain(object $x): string
{
    return (string) $x;
}

/**
 * @param Plain&\Countable $x
 * @return non-empty-string
 */
function plainIntersected(object $x): string
{
    return (string) $x;
}
