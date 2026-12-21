<?php

namespace InferredGeneralization;

/** @template T */
class Box
{
    /** @param T $value */
    public function __construct(public $value)
    {
    }
}

/** @template-covariant T */
class Producer
{
    /** @param T $value */
    public function __construct($value)
    {
    }
}

/** @template T of array-key */
class Keyed
{
    /** @param T $value */
    public function __construct(public $value)
    {
    }
}

/** @template T of int */
class Number
{
    /** @param T $value */
    public function __construct(public $value)
    {
    }
}

/**
 * @param int<0, max> $count
 * @param 1|2 $literal
 * @param list<5> $list
 * @param array{int<0, 3>, 'x'} $shape
 * @param 1|string $partly
 * @param non-empty-string $text
 */
function inferred(int $count, int $literal, array $list, array $shape, int|string $partly, string $text): void
{
    $kept = [new Box($count), new Box($list), new Box($partly), new Box($text), new Number($count), new Number(5), new Producer($literal)];
    $widened = [new Box($literal), new Box($shape), new Box(Box::class), new Keyed($count), new Keyed($text)];
}
