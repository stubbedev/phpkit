<?php

declare(strict_types=1);

namespace NarrowedArgumentsStrict;

enum Suit
{
    case Hearts;
    case Spades;
    case Clubs;
}

/** @template T */
final class Box
{
    /** @param T $value */
    public function __construct(public mixed $value)
    {
    }
}

/**
 * @template T of object
 * @param T $value
 * @return Box<T>
 */
function object(mixed $value): Box
{
    if ($value instanceof \Countable) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int|string
 * @param T $value
 * @return Box<T>
 */
function whole(mixed $value): Box
{
    if (is_int($value)) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int|string
 * @param T $value
 * @return Box<T>
 */
function whole1(mixed $value): Box
{
    if ($value !== 5) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int|string
 * @param T $value
 * @return Box<T>
 */
function whole2(mixed $value): Box
{
    if ((bool) $value) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int|null
 * @param T $value
 * @return Box<T>
 */
function maybe(mixed $value): Box
{
    if ($value !== null) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of string
 * @param T $value
 * @return Box<T>
 */
function text(mixed $value): Box
{
    if ($value !== '') {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of string
 * @param T $value
 * @return Box<T>
 */
function text1(mixed $value): Box
{
    if ($value === 'x') {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of string
 * @param T $value
 * @return Box<T>
 */
function text2(mixed $value): Box
{
    if (is_numeric($value)) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int
 * @param T $value
 * @return Box<T>
 */
function number(mixed $value): Box
{
    if ($value > 3) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of int
 * @param T $value
 * @return Box<T>
 */
function number1(mixed $value): Box
{
    if ($value !== 3) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T
 * @param T $value
 * @return Box<T>
 */
function anything(mixed $value): Box
{
    if ($value !== null) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T
 * @param T $value
 * @return Box<T>
 */
function anything1(mixed $value): Box
{
    if (is_int($value)) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T
 * @param T $value
 * @return Box<T>
 */
function anything2(mixed $value): Box
{
    if ((bool) $value) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of list<int>
 * @param T $value
 * @return Box<T>
 */
function rows(mixed $value): Box
{
    if ($value !== []) {
        return new Box($value);
    }

    return new Box($value);
}

/**
 * @template T of Suit
 * @param T $value
 * @return Box<T>
 */
function member(mixed $value): Box
{
    if ($value === Suit::Hearts) {
        return new Box($value);
    }

    return new Box($value);
}
